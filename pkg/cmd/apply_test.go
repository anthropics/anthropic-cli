package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/anthropics/anthropic-cli/v2/internal/declarative/acctest"
	"github.com/anthropics/anthropic-cli/v2/internal/declarative/claude"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestCanPromptRefusesWithoutAHuman(t *testing.T) {
	// A script that forgot --yes is asking for a plan, not for its resources
	// to be rewritten unattended.
	require.NoError(t, canPrompt(true, false))

	for _, tc := range []struct {
		name             string
		stdoutIsTerminal bool
		stdinIsPiped     bool
	}{
		{"output is redirected", false, false},
		{"input is piped", true, true},
		{"neither", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := canPrompt(tc.stdoutIsTerminal, tc.stdinIsPiped)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "--yes")
			assert.Contains(t, err.Error(), "--dry-run")
		})
	}
}

// A prompt reads from the terminal, which only a process of its own can have,
// so this test re-runs itself under script(1).
func TestCtrlCEndsApplyAtAPrompt(t *testing.T) {
	const inChild = "ANT_TEST_APPLY_PROMPT"
	if path, ok := os.LookupEnv(inChild); ok {
		args := []string{"ant", "apply"}
		if path != "" {
			args = append(args, path)
		}
		fmt.Println(Command.Run(context.Background(), args))
		return
	}
	if runtime.GOOS != "linux" {
		t.Skip("script(1) takes other arguments here")
	}
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("script(1) is not installed")
	}

	executable, err := os.Executable()
	require.NoError(t, err)
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	for _, tc := range []struct{ name, path, question string }{
		{"apply these changes", "environments", "Apply these changes?"},
		{"add untracked files", "", "Add it to this apply?"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			acctest.WriteTree(t, dir, map[string]string{"environments/lobby.yml": "name: lobby\n"})
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			child := exec.CommandContext(ctx, "script", "--quiet", "--return", "--command", executable+" -test.run=TestCtrlCEndsApplyAtAPrompt", os.DevNull)
			child.Dir = dir
			child.Env = append(os.Environ(), inChild+"="+tc.path, "HOME="+dir, "XDG_CACHE_HOME="+dir, "ANTHROPIC_PROFILE=", "ANTHROPIC_API_KEY=fake", "ANTHROPIC_BASE_URL="+server.URL, "NO_COLOR=1")
			keyboard, err := child.StdinPipe()
			require.NoError(t, err)
			screen, err := child.StdoutPipe()
			require.NoError(t, err)
			require.NoError(t, child.Start())

			var shown strings.Builder
			buf := make([]byte, 1024)
			pressed := false
			for {
				n, err := screen.Read(buf)
				shown.Write(buf[:n])
				if !pressed && strings.Contains(shown.String(), tc.question) {
					_, err := keyboard.Write([]byte{0x03})
					require.NoError(t, err)
					pressed = true
				}
				if err != nil {
					break
				}
			}

			var exit *exec.ExitError
			require.ErrorAs(t, child.Wait(), &exit, shown.String())
			assert.Equal(t, 130, exit.ExitCode(), shown.String())
			assert.Contains(t, shown.String(), "Aborted.")
		})
	}
}

// TestAccApplyCommand drives the real binary against the real API through a
// cold start, a converged re-plan and a prune. The reconciler has its own
// acceptance suite; this covers what only the command owns — flag wiring,
// credential resolution from the active profile, lockfile placement, the
// --yes gate, exit codes, and the rendered plan.
//
// It runs a subprocess because the package-level Command tree keeps parsed
// flag state between in-process runs.
func TestAccApplyCommand(t *testing.T) {
	acctest.SkipUnlessEnabled(t)
	bin := buildAnt(t)
	tree := t.TempDir()
	lockPath := filepath.Join(tree, claude.Registry().LockfileName())
	acctest.WriteTree(t, tree, acctest.Substitute(map[string]string{
		"skills/greeter/SKILL.md": "---\nname: greeter\ndescription: says hello\ndisplay_title: {{name}}\n---\nSay hello.\n",
		"agents/concierge.md":     "---\nname: {{name}}\nmodel: claude-sonnet-4-5\nskills:\n  - ../skills/greeter\n---\nBe helpful.\n",
		"environments/lobby.yml":  "name: {{name}}\n",
	}, acctest.UniqueName(t)))

	ant := func(args ...string) (string, error) {
		cmd := exec.Command(bin, append([]string{"apply", "--lock-file", lockPath}, args...)...)
		cmd.Dir = tree
		// apply creates its remote-skill cache on every run; keep that out of
		// the developer's own cache directory.
		cmd.Env = append(os.Environ(), "XDG_CACHE_HOME="+t.TempDir(), "NO_COLOR=1")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	t.Cleanup(func() {
		// With the files gone every tracked key is an orphan, so --prune tears
		// down whatever the test created, whichever step it stopped at.
		for _, dir := range []string{"skills", "agents", "environments"} {
			_ = os.RemoveAll(filepath.Join(tree, dir))
		}
		if out, err := ant("--yes", "--prune"); err != nil {
			t.Logf("cleanup: %v\n%s", err, out)
		}
	})

	out, err := ant("--dry-run", tree)
	require.NoError(t, err, out)
	assert.Contains(t, out, "No lockfile yet")
	assert.Contains(t, out, "+ ./agents/concierge.md")
	assert.Contains(t, out, "Plan: 3 to create, 0 to update, 0 to remove, 0 unchanged.")
	assert.NoFileExists(t, lockPath, "--dry-run must not write state")

	out, err = ant(tree)
	require.Error(t, err, "without a terminal and without --yes, apply must refuse")
	assert.Contains(t, out, "--yes")
	assert.NoFileExists(t, lockPath)

	out, err = ant("--yes", tree)
	require.NoError(t, err, out)
	assert.Contains(t, out, "Apply complete: 3 created, 0 updated, 0 removed, 0 unchanged.")
	assert.FileExists(t, lockPath)

	// No paths: everything tracked is reconciled, and it has converged.
	out, err = ant()
	require.NoError(t, err, out)
	assert.Contains(t, out, "Found lockfile at")
	assert.Contains(t, out, "Everything is up to date.")

	require.NoError(t, os.RemoveAll(filepath.Join(tree, "agents")))
	out, err = ant("--yes")
	require.NoError(t, err, out)
	assert.Contains(t, out, "--prune", "an orphan is reported with the flag that removes it")
	assert.Contains(t, out, "Everything is up to date.")

	out, err = ant("--yes", "--prune")
	require.NoError(t, err, out)
	assert.Contains(t, out, "- ./agents/concierge.md")
	assert.Contains(t, out, "0 created, 0 updated, 1 removed")
	data, err := os.ReadFile(lockPath)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "concierge")
	assert.Contains(t, string(data), "greeter")
}

// buildAnt compiles the CLI once for the whole test. go run would relink on
// every invocation and add its own exit-status line to the output under test.
// Tests run in their package directory, so the module root is two levels up.
func buildAnt(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ant")
	build := exec.Command("go", "build", "-o", bin, "./cmd/ant")
	build.Dir = "../.."
	out, err := build.CombinedOutput()
	require.NoError(t, err, "go build: %s", out)
	return bin
}

// Errors from apply name files and lockfile entries from the repository, so
// they print escaped, keep their line breaks and still unwrap.
func TestApplyErrorEscapesControlCharacters(t *testing.T) {
	cause := errors.New("cause")
	err := error(applyError{fmt.Errorf("./agents/a\x1b[2J.md: %w\n  try again", cause)})
	assert.Equal(t, "./agents/a\\x1b[2J.md: cause\n      try again", err.Error())
	assert.ErrorIs(t, err, cause)

	forged := applyError{errors.New("./agents/a\nError: forged.md: bad")}
	assert.Equal(t, "./agents/a\n    Error: forged.md: bad", forged.Error())
}

// handleApply returns its errors escaped, whichever step they come from.
func TestHandleApplyEscapesItsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a\x1b[2J.json")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0o600))
	cmd := &cli.Command{Flags: []cli.Flag{&cli.StringFlag{Name: "lock-file"}}, Action: handleApply}
	err := cmd.Run(context.Background(), []string{"apply", "--lock-file", path})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `a\x1b[2J.json`)
	assert.NotContains(t, err.Error(), "\x1b")
}

// The second apply starts while the first one's create is in flight.
func TestApplyRefusesToOverlapAnother(t *testing.T) {
	setupBedrockTest(t)
	setUserCacheDir(t)
	t.Setenv("ANTHROPIC_API_KEY", "fake-first-party-key")
	dir := t.TempDir()
	tree := filepath.Join(dir, "tree")
	acctest.WriteTree(t, tree, map[string]string{"memory_stores/m.yml": "description: notes\n"})
	run := func(args string) error {
		root := bedrockTestRoot(nil)
		root.Commands = append(root.Commands, &cli.Command{
			Name:   "apply",
			Flags:  []cli.Flag{&cli.BoolFlag{Name: "yes"}, &cli.BoolFlag{Name: "dry-run"}, &cli.StringFlag{Name: "lock-file"}},
			Action: handleApply,
		})
		return runRoot(root, "apply "+args+" "+tree)
	}
	lockFile := "--lock-file " + filepath.Join(dir, claude.Registry().LockfileName())

	var overlapping, dryRun, otherLockfile error
	creating := false
	orig := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = orig })
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method == http.MethodPost && !creating {
			creating = true
			overlapping = run("--yes " + lockFile)
			dryRun = run("--dry-run " + lockFile)
			otherLockfile = run("--yes --lock-file " + filepath.Join(dir, "other.json"))
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(fakeMemoryStore)),
			Request:    req,
		}, nil
	})

	_, err := captureStdout(t, func() error { return run("--yes " + lockFile) })

	require.NoError(t, err)
	assert.ErrorContains(t, overlapping, "another `ant apply` is using")
	assert.NoError(t, dryRun)
	assert.NoError(t, otherLockfile)
	_, err = captureStdout(t, func() error { return run("--yes " + lockFile) })
	assert.NoError(t, err, "the lock outlived the apply that held it")
}

const (
	fakeAgentID       = "agent_01AAAAAAAAAAAAAAAAAAAAAA"
	fakeRole          = `{"role_arn":"arn:aws:iam::000000000000:role/example","type":"aws_role"}`
	fakeAgent         = `{"id": "` + fakeAgentID + `", "type": "agent", "version": 1, "description": "old", "execution_identity": ` + fakeRole + `}`
	fakeMemoryStoreID = "memstore_01AAAAAAAAAAAAAAAAAAAAAA"
	fakeMemoryStore   = `{"id": "` + fakeMemoryStoreID + `", "type": "memory_store", "description": "old", "backend": {"type": "managed"}, "updated_at": "2026-01-01T00:00:00Z"}`
)

// runApply runs `ant <globalArgs> apply --yes --prune` on each tree in turn, with
// one lockfile, and returns the last run's requests, each as "METHOD URL BODY".
// None leaves the process: agent routes get fakeAgent, the rest fakeMemoryStore.
func runApply(t *testing.T, globalArgs string, trees ...map[string]string) (requests []string, err error) {
	t.Helper()
	setUserCacheDir(t)
	var mu sync.Mutex
	orig := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = orig })
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		var body []byte
		if req.Body != nil {
			body, _ = io.ReadAll(req.Body)
		}
		mu.Lock()
		requests = append(requests, strings.TrimSpace(req.Method+" "+req.URL.String()+" "+string(body)))
		mu.Unlock()
		answer := fakeMemoryStore
		if strings.Contains(req.URL.Path, "/v1/agents") {
			answer = fakeAgent
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(answer)),
			Request:    req,
		}, nil
	})

	dir := t.TempDir()
	tree := filepath.Join(dir, "tree")
	for _, files := range trees {
		require.NoError(t, err)
		requests = nil
		require.NoError(t, os.RemoveAll(tree))
		require.NoError(t, os.Mkdir(tree, 0o755))
		acctest.WriteTree(t, tree, files)
		root := bedrockTestRoot(nil)
		root.Commands = append(root.Commands, &cli.Command{
			Name:   "apply",
			Flags:  []cli.Flag{&cli.BoolFlag{Name: "yes"}, &cli.BoolFlag{Name: "prune"}, &cli.StringFlag{Name: "lock-file"}},
			Action: handleApply,
		})
		_, err = captureStdout(t, func() error {
			return runRoot(root, fmt.Sprintf("%s apply --yes --prune --lock-file %s %s", globalArgs, filepath.Join(dir, claude.Registry().LockfileName()), tree))
		})
	}
	return requests, err
}

func TestApplyOnBedrock(t *testing.T) {
	const base = "https://bedrock.us-east-1.amazonaws.com/anthropic/v1"
	created := map[string]string{
		"memory_stores/m.yml": "description: notes\nbackend: {type: managed}\n",
		"agents/a.md":         "---\nmodel: m\ndescription: d\nexecution_identity: " + fakeRole + "\n---\nsystem\n",
	}

	for _, tc := range []struct {
		name  string
		trees []map[string]string
		want  []string
	}{
		{
			name:  "creates",
			trees: []map[string]string{created},
			want: []string{
				"POST " + base + `/memory_stores {"backend":{"type":"managed"},"description":"notes","name":"m"}`,
				"POST " + base + `/agents {"description":"d","execution_identity":` + fakeRole + `,"model":"m","name":"a","system":"system"}`,
			},
		},
		{
			name: "updates, clearing what an agent's file dropped and sending no role, no backend and no null store description",
			trees: []map[string]string{created, {
				"memory_stores/m.yml": "name: renamed\nbackend: {type: managed}\n",
				"agents/a.md":         "---\nmodel: m\nexecution_identity: " + fakeRole + "\n---\nsystem\n",
			}},
			want: []string{
				"GET " + base + "/memory_stores/" + fakeMemoryStoreID,
				"GET " + base + "/agents/" + fakeAgentID,
				"POST " + base + "/memory_stores/" + fakeMemoryStoreID + ` {"name":"renamed"}`,
				"POST " + base + "/agents/" + fakeAgentID + ` {"description":null,"model":"m","name":"a","system":"system","version":1}`,
			},
		},
		{
			name:  "archives",
			trees: []map[string]string{created, {}},
			want: []string{
				"POST " + base + "/agents/" + fakeAgentID + "/archive",
				"POST " + base + "/memory_stores/" + fakeMemoryStoreID + "/archive",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupBedrockTest(t)

			requests, err := runApply(t, "--bedrock-region us-east-1", tc.trees...)

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.want, requests)
		})
	}
}

func TestApplyOnBedrockRefusesAKindBedrockDoesNotHave(t *testing.T) {
	for kind, files := range map[string]map[string]string{
		"skill":       {"skills/s/SKILL.md": "---\nname: s\ndescription: d\n---\nhow\n"},
		"environment": {"environments/e.yml": "name: e\n"},
		"vault":       {"vaults/v.yml": "display_name: v\n"},
		"deployment":  {"deployments/d.yml": "agent: " + fakeAgentID + "\n"},
	} {
		t.Run(kind, func(t *testing.T) {
			setupBedrockTest(t)

			requests, err := runApply(t, "--bedrock-region us-east-1", files)

			assert.ErrorContains(t, err, "this is a "+kind+", which Amazon Bedrock doesn't have")
			assert.Empty(t, requests)
		})
	}
}

func TestApplyOffBedrockIsUnchanged(t *testing.T) {
	setupBedrockTest(t)
	t.Setenv("ANTHROPIC_API_KEY", "fake-first-party-key")

	requests, err := runApply(t, "", map[string]string{
		"memory_stores/m.yml": "description: notes\n",
		"agents/a.md":         "---\nmodel: m\n---\nsystem\n",
	})

	require.NoError(t, err)
	assert.Equal(t, []string{
		"GET https://api.anthropic.com/v1/models?limit=1",
		`POST https://api.anthropic.com/v1/memory_stores {"description":"notes","name":"m"}`,
		`POST https://api.anthropic.com/v1/agents {"model":"m","name":"a","system":"system"}`,
	}, requests)
}

func TestApplyWithAPipedCredentialIsOffBedrock(t *testing.T) {
	const foundryBase = "https://my-resource.services.ai.azure.com/anthropic"
	for flag, base := range map[string]string{
		"--api-key-stdin":            "https://api.anthropic.com",
		"--auth-token-stdin":         "https://api.anthropic.com",
		"--foundry-api-key-stdin":    foundryBase,
		"--foundry-auth-token-stdin": foundryBase,
	} {
		t.Run(flag, func(t *testing.T) {
			setupBedrockTest(t)
			t.Setenv("ANTHROPIC_BEDROCK_REGION", "us-east-1")
			t.Setenv("ANTHROPIC_FOUNDRY_RESOURCE", "my-resource")
			withStdinCredential(t, "fake-piped-credential\n")

			requests, err := runApply(t, flag, map[string]string{"environments/e.yml": "name: e\n"})

			require.NoError(t, err)
			assert.Equal(t, []string{
				"GET " + base + "/v1/models?limit=1",
				"POST " + base + `/v1/environments {"name":"e"}`,
			}, requests)
		})
	}
}

// environmentEntry is a lockfile for a tree whose environments/e.yml is
// "name: e". extra is appended to the entry after remote_hash, such as a stamp.
func environmentEntry(extra string) string {
	return `{
  "version": 1,
  "resources": {
    "./environments/e.yml": {
      "kind": "environment",
      "id": "env_1",
      "hash": "e85c3ffef78f159693819b2818859cf1",
      "remote_hash": "e85c3ffef78f159693819b2818859cf1"` + extra + `
    }
  }
}
`
}

func TestApplyWithNothingToSendSavesTheLockfileOnlyWhenAnEntryHasNoStamp(t *testing.T) {
	const stamp = `"stamp": "2026-01-01T00:00:00Z"`
	for name, tc := range map[string]struct {
		lockfile     string
		flag         string
		organization string
		saved        bool
		stamped      bool
		origin       bool
	}{
		"an entry with no stamp gets one":                    {lockfile: environmentEntry(""), flag: "--yes", saved: true, stamped: true},
		"a dry run leaves it without one":                    {lockfile: environmentEntry(""), flag: "--dry-run", saved: false, stamped: false},
		"an entry with the stamp is left alone":              {lockfile: environmentEntry(",\n      " + stamp), flag: "--yes", saved: false, stamped: true},
		"an origin is saved if the server names whose it is": {lockfile: environmentEntry(""), flag: "--yes", organization: "org-a", saved: true, stamped: true, origin: true},
	} {
		t.Run(name, func(t *testing.T) {
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method, r.URL.Path)
				if tc.organization != "" {
					w.Header().Set("Anthropic-Organization-Id", tc.organization)
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"id": "env_1", "type": "environment", "name": "e", "updated_at": "2026-01-01T00:00:00Z"}`)
			}))
			defer api.Close()
			setUserCacheDir(t)
			t.Setenv("ANTHROPIC_CONFIG_DIR", t.TempDir())
			t.Setenv("ANTHROPIC_API_KEY", "k")
			tree := t.TempDir()
			lockPath := filepath.Join(tree, claude.Registry().LockfileName())
			acctest.WriteTree(t, tree, map[string]string{
				"environments/e.yml":             "name: e\n",
				claude.Registry().LockfileName(): tc.lockfile,
			})
			cmd := &cli.Command{
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "base-url"}, &cli.StringFlag{Name: "lock-file"},
					&cli.BoolFlag{Name: "yes"}, &cli.BoolFlag{Name: "dry-run"},
				},
				Action: handleApply,
			}

			out, err := captureStdout(t, func() error {
				return cmd.Run(context.Background(), []string{"apply", "--base-url", api.URL, "--lock-file", lockPath, tc.flag})
			})

			require.NoError(t, err)
			after, err := os.ReadFile(lockPath)
			require.NoError(t, err)
			assert.Contains(t, out, "Everything is up to date.")
			assert.Equal(t, tc.saved, strings.Contains(out, "Added timestamps"), out)
			assert.Equal(t, tc.saved, string(after) != tc.lockfile, string(after))
			assert.Equal(t, tc.stamped, strings.Contains(string(after), stamp), string(after))
			assert.Equal(t, tc.origin, strings.Contains(string(after), `"origin"`), string(after))
		})
	}
}

func setUserCacheDir(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("LocalAppData", home)
	base, err := os.UserCacheDir()
	require.NoError(t, err)
	return base
}

func unsetUserCacheDir(t *testing.T) {
	t.Helper()
	for _, name := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(name, "")
	}
	if _, err := os.UserCacheDir(); err == nil {
		t.Skip("this platform finds a user cache directory without HOME")
	}
}

func setTempDir(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, tmp)
	}
	return tmp
}

// Without a user cache directory, another user on the machine must not be able
// to predict the cache's path, create it first, or read what is fetched into it.
func TestRemoteCacheDirWithoutAUserCacheDirIsPrivateToThisRun(t *testing.T) {
	unsetUserCacheDir(t)
	tmp := setTempDir(t)

	first, removeFirst, err := remoteCacheDir()
	require.NoError(t, err)
	second, removeSecond, err := remoteCacheDir()
	require.NoError(t, err)
	defer removeSecond()

	assert.Equal(t, tmp, filepath.Dir(first))
	assert.Equal(t, tmp, filepath.Dir(second))
	assert.NotEqual(t, first, second)
	assert.Equal(t, byte('.'), filepath.Base(first)[0], "a directory walk skips it")
	if runtime.GOOS != "windows" {
		for _, dir := range []string{first, second} {
			st, err := os.Stat(dir)
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0o700), st.Mode().Perm(), dir)
		}
	}

	removeFirst()
	assert.NoDirExists(t, first)
}

func TestRemoteCacheDirKeepsTheUserCacheBetweenRuns(t *testing.T) {
	base := setUserCacheDir(t)

	dir, remove, err := remoteCacheDir()
	require.NoError(t, err)
	remove()

	assert.Equal(t, filepath.Join(base, "anthropic", "apply-remote"), dir)
	assert.DirExists(t, dir)
}

func TestRemoteCacheDirInTheUserCacheIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no permission bits")
	}
	base := setUserCacheDir(t)
	mode := func(dir string) os.FileMode {
		st, err := os.Stat(dir)
		require.NoError(t, err)
		return st.Mode().Perm()
	}

	dir, _, err := remoteCacheDir()
	require.NoError(t, err)
	require.Equal(t, filepath.Join(base, "anthropic", "apply-remote"), dir)
	assert.Equal(t, os.FileMode(0o700), mode(dir))

	require.NoError(t, os.Chmod(dir, 0o755))
	_, _, err = remoteCacheDir()
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), mode(dir), "a cache an earlier version created is tightened")
}

func TestRemoteCacheDirIsPrivateToThisRunWhenTheUserCacheIsUnusable(t *testing.T) {
	base := setUserCacheDir(t)
	tmp := setTempDir(t)
	require.NoError(t, os.MkdirAll(base, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(base, "anthropic"), nil, 0o600))

	dir, remove, err := remoteCacheDir()
	require.NoError(t, err)
	assert.Equal(t, tmp, filepath.Dir(dir))

	remove()
	assert.NoDirExists(t, dir)
}
