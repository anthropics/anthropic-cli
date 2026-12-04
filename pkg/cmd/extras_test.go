package cmd

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/config"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// TestBaseURLEnvRealTree drives the production Command tree end to end: a
// probe subcommand runs getDefaultRequestOptions and issues a request through
// the real SDK client, asserting which host it reaches. Guards the v1.5.0
// regression where ANTHROPIC_BASE_URL was silently ignored and the env
// credential was sent to the SDK default endpoint instead of the configured
// deployment. Single Run: urfave applies a flag's env sources once per
// process, so the global tree cannot be re-Run per subtest.
func TestBaseURLEnvRealTree(t *testing.T) {
	clearCredentialEnv(t)
	t.Setenv("ANTHROPIC_BASE_URL", "https://env.invalid")
	t.Setenv("ANTHROPIC_API_KEY", "test-fake-api-key-not-real")

	var captured *http.Request
	probe := &cli.Command{
		Name: "probe",
		Action: func(ctx context.Context, c *cli.Command) error {
			opts := append(getDefaultRequestOptions(c),
				option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					captured = req
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader("{}")),
						Request:    req,
					}, nil
				})}),
				option.WithMaxRetries(0),
			)
			client := anthropic.NewClient(opts...)
			return client.Get(ctx, "/v1/models", nil, nil)
		},
	}
	saved := Command.Commands
	Command.Commands = append(append([]*cli.Command{}, saved...), probe)
	t.Cleanup(func() { Command.Commands = saved })

	require.NoError(t, Command.Run(context.Background(), []string{"ant", "probe"}))
	require.NotNil(t, captured, "no request captured")
	assert.Equal(t, "env.invalid", captured.URL.Host, "request host")
	assert.Equal(t, "Bearer test-fake-api-key-not-real", captured.Header.Get("Authorization"))
}

// A command that uses ANTHROPIC_BASE_URL refuses a value without a scheme. Other
// commands, and those where --base-url replaces it, work.
func TestBaseURLEnvWithoutScheme(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[],"has_more":false,"access_token":"fake-new","expires_in":3600}`)
	}))
	defer srv.Close()
	bin := buildAnt(t)

	// The expired token makes the SDK refresh it at the profile's base URL, which
	// defaults to the variable.
	clearCredentialEnv(t)
	dir := os.Getenv("ANTHROPIC_CONFIG_DIR")
	require.NoError(t, config.SaveProfile(dir, "default", &config.Config{AuthenticationInfo: &config.AuthenticationInfo{
		Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{ClientID: "fake-client"},
	}}))
	expired := time.Unix(1, 0)
	require.NoError(t, config.WriteCredentials(config.ProfileCredentialsPath(dir, "default"), config.Credentials{
		AccessToken: "fake-old", RefreshToken: "fake-refresh", ExpiresAt: &expired,
	}))

	badURL := strings.TrimPrefix(srv.URL, "http://")
	workerRun := []string{"beta:worker", "run", "--session-id", "s", "--work-id", "w", "--environment-id", "e", "--environment-key", "k", "--workdir", t.TempDir()}
	workerPoll := []string{"beta:worker", "poll", "--environment-id", "e", "--environment-key", "k", "--on-work", "script"}
	for _, tc := range []struct {
		name    string
		args    []string
		refused bool
	}{
		{"help", []string{"--help"}, false},
		{"version", []string{"--version"}, false},
		{"help of a subcommand", []string{"models", "list", "--help"}, false},
		{"no request", []string{"profile", "list"}, false},
		{"flag before the command", []string{"--base-url", srv.URL, "models", "list"}, false},
		{"flag after the command", []string{"models", "list", "--base-url", srv.URL}, false},
		{"worker run with the flag", append(slices.Clip(workerRun), "--base-url", srv.URL), false},
		{"request", []string{"models", "list"}, true},
		{"apply", []string{"apply", "."}, true},
		{"login", []string{"auth", "login", "--no-browser"}, true},
		{"worker run", workerRun, true},
		{"a worker's script inherits the variable", append(workerPoll, "--base-url", srv.URL), true},
		{"print-credentials ignores the flag", []string{"--base-url", srv.URL, "auth", "print-credentials"}, true},
		{"logout ignores the flag", []string{"--base-url", srv.URL, "auth", "logout"}, true},
		{"profile set", []string{"profile", "set", "workspace_id", "wrkspc_x"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests.Store(0)
			cmd := exec.Command(bin, tc.args...)
			// A request to any other host fails at the proxy.
			cmd.Env = append(os.Environ(), "ANTHROPIC_BASE_URL="+badURL, "HTTPS_PROXY=http://127.0.0.1:9")
			out, err := cmd.CombinedOutput()
			if !tc.refused {
				require.NoError(t, err, "%s", out)
				return
			}
			require.Error(t, err)
			assert.Equal(t, fmt.Sprintf("ANTHROPIC_BASE_URL %q is missing a scheme (expected http:// or https://)\n", badURL), string(out))
			assert.Zero(t, requests.Load())
		})
	}
}

// runShadowedLeaf runs a fresh tree whose root mirrors the global credential /
// workspace flags and whose leaf declares local --workspace-id and
// --service-account-id (as generated admin subcommands do for path params),
// returning the request getDefaultRequestOptions produced from the leaf.
func runShadowedLeaf(t *testing.T, argv ...string) *http.Request {
	t.Helper()
	var captured *http.Request
	leaf := &cli.Command{
		Name: "leaf",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "workspace-id"},
			&cli.StringFlag{Name: "service-account-id"},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			opts := append(getDefaultRequestOptions(c),
				option.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					captured = req
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader("{}")),
						Request:    req,
					}, nil
				})}),
				option.WithMaxRetries(0),
			)
			client := anthropic.NewClient(opts...)
			return client.Get(ctx, "/v1/models", nil, nil)
		},
	}
	root := &cli.Command{
		Name: "ant",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "api-key-stdin"},
			&cli.BoolFlag{Name: "auth-token-stdin"},
			&cli.StringFlag{Name: "webhook-key"},
			&cli.StringFlag{Name: "base-url"},
			&cli.StringFlag{Name: "profile"},
			&cli.StringFlag{Name: "identity-token"},
			&cli.StringFlag{Name: "identity-token-file"},
			&cli.StringFlag{Name: "federation-rule"},
			&cli.StringFlag{Name: "organization-id"},
			&cli.StringFlag{Name: "service-account-id", Sources: cli.EnvVars("ANTHROPIC_SERVICE_ACCOUNT_ID")},
			&cli.StringFlag{Name: "workspace-id", Sources: cli.EnvVars("ANTHROPIC_WORKSPACE_ID")},
		},
		Commands: []*cli.Command{leaf},
	}
	require.NoError(t, root.Run(context.Background(), append([]string{"ant"}, argv...)))
	require.NotNil(t, captured, "no request captured")
	return captured
}

func clearCredentialEnv(t *testing.T) {
	t.Helper()
	t.Setenv("ANTHROPIC_CONFIG_DIR", t.TempDir())
	for _, k := range []string{
		"ANTHROPIC_BASE_URL", "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN",
		"ANTHROPIC_PROFILE", "ANTHROPIC_IDENTITY_TOKEN", "ANTHROPIC_IDENTITY_TOKEN_FILE",
		"ANTHROPIC_FEDERATION_RULE_ID", "ANTHROPIC_ORGANIZATION_ID",
		"ANTHROPIC_SERVICE_ACCOUNT_ID", "ANTHROPIC_WORKSPACE_ID", "ANTHROPIC_CUSTOM_HEADERS",
	} {
		clearEnv(t, k)
	}
}

// TestWorkspaceHeaderIgnoresLocalFlag: the anthropic-workspace-id header
// comes from the global --workspace-id / ANTHROPIC_WORKSPACE_ID only; a
// subcommand's same-named local flag (a path/body param) must neither be sent
// as the header nor hide the global value.
func TestWorkspaceHeaderIgnoresLocalFlag(t *testing.T) {
	t.Run("env reaches header past local flag", func(t *testing.T) {
		clearCredentialEnv(t)
		t.Setenv("ANTHROPIC_API_KEY", "k")
		t.Setenv("ANTHROPIC_WORKSPACE_ID", "wrkspc_env")
		req := runShadowedLeaf(t, "leaf", "--workspace-id", "wrkspc_path")
		assert.Equal(t, "wrkspc_env", req.Header.Get("anthropic-workspace-id"))
	})

	t.Run("global flag reaches header past local flag", func(t *testing.T) {
		clearCredentialEnv(t)
		t.Setenv("ANTHROPIC_API_KEY", "k")
		req := runShadowedLeaf(t, "--workspace-id", "wrkspc_global", "leaf", "--workspace-id", "wrkspc_path")
		assert.Equal(t, "wrkspc_global", req.Header.Get("anthropic-workspace-id"))
	})

	t.Run("local flag alone sends no header", func(t *testing.T) {
		clearCredentialEnv(t)
		t.Setenv("ANTHROPIC_API_KEY", "k")
		req := runShadowedLeaf(t, "leaf", "--workspace-id", "wrkspc_path")
		assert.Empty(t, req.Header.Get("anthropic-workspace-id"))
	})
}

func TestCustomHeadersEnv(t *testing.T) {
	setup := func(t *testing.T, headers string) {
		clearCredentialEnv(t)
		resetWarnOnce(t)
		t.Setenv("ANTHROPIC_CUSTOM_HEADERS", headers)
	}

	t.Run("each line with a colon is a header", func(t *testing.T) {
		setup(t, "X-Custom: one\nnot a header\n  X-Time :  12:30  ")
		t.Setenv("ANTHROPIC_API_KEY", "k")
		req := runShadowedLeaf(t, "leaf")
		assert.Equal(t, "one", req.Header.Get("X-Custom"))
		assert.Equal(t, "12:30", req.Header.Get("X-Time"))
		assert.Equal(t, "Bearer k", req.Header.Get("Authorization"))
	})

	t.Run("a line replaces a default header", func(t *testing.T) {
		setup(t, "User-Agent: custom-agent")
		t.Setenv("ANTHROPIC_API_KEY", "k")
		assert.Equal(t, "custom-agent", runShadowedLeaf(t, "leaf").Header.Get("User-Agent"))
	})

	t.Run("an Authorization line beats ANTHROPIC_API_KEY", func(t *testing.T) {
		setup(t, "Authorization: Bearer from-headers")
		t.Setenv("ANTHROPIC_API_KEY", "k")
		assert.Equal(t, "Bearer from-headers", runShadowedLeaf(t, "leaf").Header.Get("Authorization"))
	})

	t.Run("an Authorization line beats a profile", func(t *testing.T) {
		setup(t, "Authorization: Bearer from-headers")
		dir := os.Getenv("ANTHROPIC_CONFIG_DIR")
		require.NoError(t, config.SaveProfile(dir, "p", &config.Config{
			AuthenticationInfo: &config.AuthenticationInfo{
				Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{ClientID: "c"},
			},
		}))
		require.NoError(t, config.WriteCredentials(config.ProfileCredentialsPath(dir, "p"),
			config.Credentials{AccessToken: "tok", RefreshToken: "rt"}))
		require.NoError(t, config.SetActiveProfile(dir, "p"))
		assert.Equal(t, "Bearer from-headers", runShadowedLeaf(t, "leaf").Header.Get("Authorization"))
	})

	t.Run("a credential line does not beat --profile", func(t *testing.T) {
		setup(t, "authorization: Bearer from-headers\nX-Api-Key: from-headers\nX-Custom: one")
		savedProfileWork(t, os.Getenv("ANTHROPIC_CONFIG_DIR"))
		req := runShadowedLeaf(t, "--profile", "work", "leaf")
		assert.Equal(t, "Bearer tok-profile", req.Header.Get("Authorization"))
		assert.Empty(t, req.Header.Get("X-Api-Key"))
		assert.Equal(t, "one", req.Header.Get("X-Custom"))
	})

	t.Run("--workspace-id beats a line", func(t *testing.T) {
		setup(t, "anthropic-workspace-id: wrkspc_headers")
		t.Setenv("ANTHROPIC_API_KEY", "k")
		req := runShadowedLeaf(t, "--workspace-id", "wrkspc_flag", "leaf")
		assert.Equal(t, "wrkspc_flag", req.Header.Get("anthropic-workspace-id"))
	})
}

// TestLocalServiceAccountFlagDoesNotSelectFederation: with only an implicit
// active_config profile configured, a subcommand's local --service-account-id
// must not make the credential chain take the federation tier — the profile's
// token is used and no federation source is reported.
func TestLocalServiceAccountFlagDoesNotSelectFederation(t *testing.T) {
	clearCredentialEnv(t)
	resetWarnOnce(t)
	dir := os.Getenv("ANTHROPIC_CONFIG_DIR")
	require.NoError(t, config.SaveProfile(dir, "p", &config.Config{
		AuthenticationInfo: &config.AuthenticationInfo{
			Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{ClientID: "c"},
		},
	}))
	require.NoError(t, config.WriteCredentials(config.ProfileCredentialsPath(dir, "p"),
		config.Credentials{AccessToken: "tok", RefreshToken: "rt"}))
	require.NoError(t, config.SetActiveProfile(dir, "p"))

	var req *http.Request
	stderr := captureStderr(t, func() {
		req = runShadowedLeaf(t, "leaf", "--service-account-id", "svac_x")
	})
	assert.Equal(t, "Bearer tok", req.Header.Get("Authorization"), "implicit profile must win; a local --service-account-id is not federation config")
	assert.NotContains(t, stderr, "federation")
}

// TestProfileFlagHasNoEnvSource: with an env source, IsSet could not tell
// --profile, which beats ANTHROPIC_API_KEY, from ANTHROPIC_PROFILE, which
// does not.
func TestProfileFlagHasNoEnvSource(t *testing.T) {
	for _, f := range Command.Flags {
		if sf, ok := f.(*cli.StringFlag); ok && sf.Name == "profile" {
			assert.Empty(t, sf.Sources.EnvKeys())
			return
		}
	}
	t.Fatal("no --profile flag")
}

// A profile's token goes to ANTHROPIC_BASE_URL unless --profile names the
// profile. The proxy stands in for every host that isn't a test server.
func TestProfileFlagBaseURL(t *testing.T) {
	requests := make(chan string, 20)
	serve := func(name string) *httptest.Server {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodConnect {
				requests <- "proxy " + r.Host
				w.WriteHeader(http.StatusForbidden)
				return
			}
			requests <- strings.TrimSpace(name + " " + r.URL.Path + " " + r.Header.Get("Authorization"))
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"data":[],"has_more":false,"access_token":"fake-new","expires_in":3600}`)
		}))
		t.Cleanup(srv.Close)
		return srv
	}
	env, saved, proxy := serve("env"), serve("saved"), serve("proxy")
	bin := buildAnt(t)

	for _, tc := range []struct {
		name    string
		args    []string
		profile string
		want    string
	}{
		{"saved URL", []string{"--profile", "saved", "models", "list"}, "", "saved /v1/models Bearer tok-saved"},
		{"flag after the command", []string{"models", "list", "--profile", "saved"}, "", "saved /v1/models Bearer tok-saved"},
		{"no saved URL", []string{"--profile", "plain", "models", "list", "--format", "json"}, "", "proxy api.anthropic.com:443"},
		{"--base-url equal to the variable", []string{"--profile", "saved", "--base-url", env.URL, "models", "list"}, "", "env /v1/models Bearer tok-saved"},
		{"--api-key-stdin", []string{"--profile", "saved", "--api-key-stdin", "models", "list"}, "", "env /v1/models Bearer sk-stdin"},
		{"ANTHROPIC_PROFILE", []string{"models", "list"}, "saved", "env /v1/models Bearer tok-saved"},
		{"an empty --profile", []string{"--profile", "", "models", "list"}, "", "env /v1/models"},
		{"refresh", []string{"--profile", "expired", "auth", "print-credentials", "--access-token"}, "", "proxy api.anthropic.com:443"},
		{"revoke", []string{"--profile", "plain", "auth", "logout"}, "", "proxy api.anthropic.com:443"},
		{"revoke with --api-key-stdin", []string{"--profile", "plain", "--api-key-stdin", "auth", "logout"}, "", "proxy api.anthropic.com:443"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearCredentialEnv(t)
			dir := os.Getenv("ANTHROPIC_CONFIG_DIR")
			for name, baseURL := range map[string]string{"saved": saved.URL, "plain": "", "expired": ""} {
				require.NoError(t, config.SaveProfile(dir, name, &config.Config{BaseURL: baseURL, AuthenticationInfo: &config.AuthenticationInfo{
					Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{ClientID: "fake-client"},
				}}))
				expires := time.Now().Add(time.Hour)
				if name == "expired" {
					expires = time.Unix(1, 0)
				}
				require.NoError(t, config.WriteCredentials(config.ProfileCredentialsPath(dir, name), config.Credentials{
					AccessToken: "tok-" + name, RefreshToken: "fake-refresh", ExpiresAt: &expires,
				}))
			}
			cmd := exec.Command(bin, tc.args...)
			cmd.Env = append(os.Environ(), "ANTHROPIC_BASE_URL="+env.URL, "HTTPS_PROXY="+proxy.URL, "NO_PROXY=", "no_proxy=")
			if tc.profile != "" {
				cmd.Env = append(cmd.Env, "ANTHROPIC_PROFILE="+tc.profile)
			}
			cmd.Stdin = strings.NewReader("sk-stdin\n")

			out, _ := cmd.CombinedOutput()

			require.NotEmpty(t, requests, "%s", out)
			for len(requests) > 0 {
				assert.Equal(t, tc.want, <-requests)
			}
		})
	}
}
