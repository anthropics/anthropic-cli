package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

// captureStdout swaps os.Stdout for a pipe while fn runs and returns whatever
// fn wrote. Profile commands print to stdout directly; this lets tests assert
// on that output without restructuring the handlers.
func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	r, w, _ := os.Pipe()
	old := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = old }()

	runErr := fn()
	_ = w.Close()
	out, _ := io.ReadAll(r)
	return string(out), runErr
}

func profileCmd() *cli.Command {
	return &cli.Command{
		Name: "profile",
		Commands: []*cli.Command{
			{Name: "activate", ArgsUsage: "<name>", Action: profileActivate},
			{Name: "list", Action: profileList},
			{Name: "get", ArgsUsage: "[<key>]", Action: profileGet},
			{Name: "set", ArgsUsage: "<k> <v>", Action: profileSet},
		},
	}
}

func TestProfileActivate(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANTHROPIC_CONFIG_DIR", dir)
	require.NoError(t, config.SaveProfile(dir, "work", &config.Config{AuthenticationInfo: &config.AuthenticationInfo{Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{}}}))

	t.Run("writes active_config", func(t *testing.T) {
		require.NoError(t, run(t, profileCmd(), "profile", "activate", "work"))
		assert.Equal(t, "work", strings.TrimSpace(string(mustRead(t, config.ActiveConfigPath(dir)))))
	})

	t.Run("rejects nonexistent profile with login hint", func(t *testing.T) {
		err := run(t, profileCmd(), "profile", "activate", "nope")
		require.Error(t, err)
		assert.Contains(t, err.Error(), `profile "nope" doesn't exist`)
		assert.Contains(t, err.Error(), "ant auth login --profile nope")
		// Must not have clobbered active_config on a failed activate.
		assert.Equal(t, "work", strings.TrimSpace(string(mustRead(t, config.ActiveConfigPath(dir)))))
	})

	t.Run("goes by what exists, not by what can be read", func(t *testing.T) {
		assert.ErrorContains(t, run(t, profileCmd(), "profile", "activate", strings.Repeat("x", 300)), "doesn't exist")
		if runtime.GOOS == "windows" || os.Getuid() == 0 {
			t.Skip("no mode bits")
		}
		require.NoError(t, os.Chmod(config.ProfilePath(dir, "work"), 0))
		assert.NoError(t, run(t, profileCmd(), "profile", "activate", "work"))
		require.NoError(t, os.Chmod(config.ProfilesDir(dir), 0))
		t.Cleanup(func() { os.Chmod(config.ProfilesDir(dir), 0o700) })
		assert.ErrorContains(t, run(t, profileCmd(), "profile", "activate", "work"), "doesn't exist")
	})

	t.Run("requires exactly one arg", func(t *testing.T) {
		require.Error(t, run(t, profileCmd(), "profile", "activate"))
		require.Error(t, run(t, profileCmd(), "profile", "activate", "a", "b"))
	})
}

func TestProfileList(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANTHROPIC_CONFIG_DIR", dir)
	clearEnv(t, "ANTHROPIC_PROFILE")

	require.NoError(t, config.SaveProfile(dir, "default", &config.Config{AuthenticationInfo: &config.AuthenticationInfo{Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{}}}))
	require.NoError(t, config.SaveProfile(dir, "staging", &config.Config{AuthenticationInfo: &config.AuthenticationInfo{Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{}}}))
	require.NoError(t, config.SetActiveProfile(dir, "staging"))
	// Non-.json file in the profiles dir must be ignored.
	require.NoError(t, os.WriteFile(filepath.Join(config.ProfilesDir(dir), "README"), []byte("x"), 0o644))

	out, err := captureStdout(t, func() error { return run(t, profileCmd(), "profile", "list") })
	require.NoError(t, err)
	assert.Equal(t, "  default\n* staging\n", out)
}

func TestProfileListFormat(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANTHROPIC_CONFIG_DIR", dir)
	clearEnv(t, "ANTHROPIC_PROFILE")
	list := func(t *testing.T, args string) string {
		t.Helper()
		root := &cli.Command{
			Name: "ant",
			Flags: []cli.Flag{
				&cli.StringFlag{Name: "format", Value: "auto"},
				&cli.StringFlag{Name: "transform"},
				&cli.BoolFlag{Name: "raw-output"},
			},
			Commands: []*cli.Command{profileCmd()},
		}
		out, err := captureStdout(t, func() error { return runRoot(root, args) })
		require.NoError(t, err)
		return out
	}

	assert.Equal(t, "[]\n", list(t, "profile list --format yaml"), "no profiles")

	for _, name := range []string{"default", "staging"} {
		require.NoError(t, config.SaveProfile(dir, name, &config.Config{AuthenticationInfo: &config.AuthenticationInfo{Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{}}}))
	}
	require.NoError(t, config.SetActiveProfile(dir, "staging"))

	const jsonl = `{"name":"default","active":false}` + "\n" + `{"name":"staging","active":true}` + "\n"
	for _, tc := range []struct{ args, want string }{
		{"--format jsonl profile list", jsonl},
		{"profile list --format jsonl", jsonl},
		{"profile list --transform name --raw-output", "default\nstaging\n"},
		{"profile list --raw-output", "  default\n* staging\n"},
	} {
		t.Run(tc.args, func(t *testing.T) {
			assert.Equal(t, tc.want, list(t, tc.args))
		})
	}
}

// TestProfileListEmpty doubles as the missing-dir case: a fresh tempdir has
// no configs/ subdirectory at all. config.ListProfiles handles ErrNotExist
// internally (returns nil, nil), so profileList renders the friendly hint
// rather than erroring.
func TestProfileListEmpty(t *testing.T) {
	t.Setenv("ANTHROPIC_CONFIG_DIR", t.TempDir())
	out, err := captureStdout(t, func() error { return run(t, profileCmd(), "profile", "list") })
	require.NoError(t, err)
	// "(no profiles ...)" goes to stderr; stdout is empty.
	assert.Empty(t, out)
}

func TestProfileGet(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANTHROPIC_CONFIG_DIR", dir)
	clearEnv(t, "ANTHROPIC_PROFILE")
	require.NoError(t, config.SaveProfile(dir, "default", &config.Config{
		AuthenticationInfo: &config.AuthenticationInfo{Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{}},
		BaseURL:            "https://x",
		WorkspaceID:        "wrkspc_01G",
	}))
	require.NoError(t, config.SetActiveProfile(dir, "default"))

	t.Run("no key dumps full config as JSON", func(t *testing.T) {
		out, err := captureStdout(t, func() error { return run(t, profileCmd(), "profile", "get") })
		require.NoError(t, err)
		var m map[string]any
		require.NoError(t, json.Unmarshal([]byte(out), &m))
		assert.Equal(t, "wrkspc_01G", m["workspace_id"])
		auth, ok := m["authentication"].(map[string]any)
		require.True(t, ok, "authentication block present")
		assert.Equal(t, "user_oauth", auth["type"])
	})

	t.Run("single key prints value", func(t *testing.T) {
		out, err := captureStdout(t, func() error { return run(t, profileCmd(), "profile", "get", "base_url") })
		require.NoError(t, err)
		assert.Equal(t, "https://x\n", out)
	})

	t.Run("nested key prints pretty JSON", func(t *testing.T) {
		out, err := captureStdout(t, func() error { return run(t, profileCmd(), "profile", "get", "authentication") })
		require.NoError(t, err)
		var m map[string]any
		require.NoError(t, json.Unmarshal([]byte(out), &m), "authentication block must be valid JSON, got %q", out)
		assert.Equal(t, "user_oauth", m["type"])
	})

	t.Run("known but unset key prints empty and exits 0", func(t *testing.T) {
		out, err := captureStdout(t, func() error { return run(t, profileCmd(), "profile", "get", "scope") })
		require.NoError(t, err)
		assert.Equal(t, "\n", out)
	})

	t.Run("unknown key errors", func(t *testing.T) {
		_, err := captureStdout(t, func() error { return run(t, profileCmd(), "profile", "get", "nope") })
		require.Error(t, err)
		assert.Contains(t, err.Error(), `no such field "nope"`)
	})
}

func TestProfileSetValidation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANTHROPIC_CONFIG_DIR", dir)
	clearEnv(t, "ANTHROPIC_PROFILE")
	require.NoError(t, config.SaveProfile(dir, "default", &config.Config{AuthenticationInfo: &config.AuthenticationInfo{Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{}}}))
	require.NoError(t, config.SetActiveProfile(dir, "default"))

	t.Run("rejects unsupported key", func(t *testing.T) {
		err := run(t, profileCmd(), "profile", "set", "nope", "x")
		require.Error(t, err)
		assert.Contains(t, err.Error(), `unsupported key "nope"`)
	})

	t.Run("requires exactly two args", func(t *testing.T) {
		require.Error(t, run(t, profileCmd(), "profile", "set", "workspace_id"))
	})

	t.Run("each supported key persists", func(t *testing.T) {
		// organization_id before workspace_id: setting the org clears an
		// org-scoped workspace, so the workspace must be set after to persist.
		for _, tc := range []struct{ key, val string }{
			{"organization_id", "00000000-0000-0000-0000-000000000000"},
			{"workspace_id", "wrkspc_01S"},
			{"base_url", "https://s"},
			{"scope", "user:inference"},
			{"client_id", "client-x"},
			{"console_url", "https://console.example/"},
		} {
			require.NoError(t, run(t, profileCmd(), "profile", "set", tc.key, tc.val))
		}
		var m map[string]any
		require.NoError(t, json.Unmarshal(mustRead(t, config.ProfilePath(dir, "default")), &m))
		assert.Equal(t, "wrkspc_01S", m["workspace_id"])
		assert.Equal(t, "https://s", m["base_url"])
		assert.Equal(t, "00000000-0000-0000-0000-000000000000", m["organization_id"])
		auth, ok := m["authentication"].(map[string]any)
		require.True(t, ok, "authentication block present")
		assert.Equal(t, "user_oauth", auth["type"])
		assert.Equal(t, "user:inference", auth["scope"])
		assert.Equal(t, "client-x", auth["client_id"])
		assert.Equal(t, "https://console.example", auth["console_url"], "trailing slash trimmed on save")
	})
}

// TestProfileSetOrgClearsWorkspace covers the org/workspace coupling: a
// workspace is scoped to its organization, so changing organization_id must
// clear a now-stale workspace_id, but setting the same org must leave it alone.
func TestProfileSetOrgClearsWorkspace(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANTHROPIC_CONFIG_DIR", dir)
	clearEnv(t, "ANTHROPIC_PROFILE")

	seed := func(t *testing.T, name, org, ws string) {
		t.Helper()
		require.NoError(t, config.SaveProfile(dir, name, &config.Config{
			AuthenticationInfo: &config.AuthenticationInfo{
				Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{},
			},
			OrganizationID: org,
			WorkspaceID:    ws,
		}))
		require.NoError(t, config.SetActiveProfile(dir, name))
	}

	t.Run("changing org clears the org-scoped workspace", func(t *testing.T) {
		seed(t, "p1", "org-old", "wrkspc-old")
		require.NoError(t, run(t, profileCmd(), "profile", "set", "organization_id", "org-new"))
		var m map[string]any
		require.NoError(t, json.Unmarshal(mustRead(t, config.ProfilePath(dir, "p1")), &m))
		assert.Equal(t, "org-new", m["organization_id"])
		_, hasWs := m["workspace_id"]
		assert.False(t, hasWs, "workspace_id must be cleared when the org changes (it's org-scoped)")
	})

	t.Run("setting the same org keeps the workspace", func(t *testing.T) {
		seed(t, "p2", "org-x", "wrkspc-x")
		require.NoError(t, run(t, profileCmd(), "profile", "set", "organization_id", "org-x"))
		var m map[string]any
		require.NoError(t, json.Unmarshal(mustRead(t, config.ProfilePath(dir, "p2")), &m))
		assert.Equal(t, "wrkspc-x", m["workspace_id"], "an unchanged org must not clear the workspace")
	})
}

// TestMissingProfile runs the real binary, because getDefaultRequestOptions
// exits the process.
func TestMissingProfile(t *testing.T) {
	const loggedOut = "profile \"out\" isn't logged in. Run `ant auth login --profile out`\n"
	const missing = "profile \"nosuch\" doesn't exist. Run `ant auth login --profile nosuch` to create it\n"
	for _, tc := range []struct {
		name       string
		env        map[string]string
		argv       []string
		wantStderr string
	}{
		{name: "--profile", argv: []string{"--profile", "nosuch", "models", "list"}, wantStderr: missing},
		{name: "--profile after the subcommand", argv: []string{"models", "list", "--profile", "nosuch"}, wantStderr: missing},
		{name: "ANTHROPIC_PROFILE", env: map[string]string{"ANTHROPIC_PROFILE": "nosuch"}, argv: []string{"models", "list"}, wantStderr: missing},
		{
			name: "other credential sources", argv: []string{"--profile", "nosuch", "models", "list"},
			env:        map[string]string{"ANTHROPIC_FEDERATION_RULE_ID": "fdrl_x", "ANTHROPIC_GOOGLE_CLOUD_PROJECT": "p"},
			wantStderr: missing,
		},
		{
			name: "control characters", argv: []string{"--profile", "no\x1b[2Ksuch", "models", "list"},
			wantStderr: "profile \"no\\x1b[2Ksuch\" doesn't exist. Run `ant auth login --profile no\\x1b[2Ksuch` to create it\n",
		},
		{
			name: "ANTHROPIC_PROFILE and an API key", argv: []string{"models", "list"},
			env: map[string]string{"ANTHROPIC_PROFILE": "nosuch", "ANTHROPIC_API_KEY": "sk-env"},
		},
		{
			name: "logged out, with other credential sources", argv: []string{"--profile", "out", "models", "list"},
			env:        map[string]string{"ANTHROPIC_API_KEY": "sk-env", "ANTHROPIC_FEDERATION_RULE_ID": "fdrl_x", "ANTHROPIC_FOUNDRY_API_KEY": "k"},
			wantStderr: loggedOut,
		},
		{name: "logged out, from ANTHROPIC_PROFILE", env: map[string]string{"ANTHROPIC_PROFILE": "out"}, argv: []string{"models", "list"}},
		{name: "empty ANTHROPIC_PROFILE", env: map[string]string{"ANTHROPIC_PROFILE": ""}, argv: []string{"models", "list"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearCredentialEnv(t)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			require.NoError(t, config.SaveProfile(os.Getenv("ANTHROPIC_CONFIG_DIR"), "out", &config.Config{AuthenticationInfo: &config.AuthenticationInfo{
				Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{ClientID: "c"},
			}}))
			var requests atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"data":[],"has_more":false,"first_id":null,"last_id":null}`)
			}))
			defer srv.Close()
			cmd := exec.Command("go", append([]string{"run", "./cmd/ant", "--base-url", srv.URL}, tc.argv...)...)
			cmd.Dir = "../.."
			var stderr strings.Builder
			cmd.Stderr = &stderr

			err := cmd.Run()

			if tc.wantStderr == "" {
				require.NoError(t, err, "%s", stderr.String())
				assert.EqualValues(t, 1, requests.Load())
				return
			}
			require.Error(t, err)
			assert.Equal(t, tc.wantStderr+"exit status 1\n", stderr.String())
			assert.Zero(t, requests.Load())
		})
	}
}

func TestProfileSetDoesNotSaveBaseURLEnv(t *testing.T) {
	for _, args := range [][]string{{"--profile", "work"}, nil} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			clearCredentialEnv(t)
			dir := os.Getenv("ANTHROPIC_CONFIG_DIR")
			activeProfileWork(t, dir)
			t.Setenv("ANTHROPIC_BASE_URL", "https://env.invalid")

			require.NoError(t, run(t, profileCmd(), append(args, "profile", "set", "workspace_id", "wrkspc_x")...))

			saved := string(mustRead(t, config.ProfilePath(dir, "work")))
			assert.Contains(t, saved, "wrkspc_x")
			assert.NotContains(t, saved, "base_url")
		})
	}
}
