package cmd

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestSessionsConnectRegistered(t *testing.T) {
	for _, name := range []string{"beta:sessions", "beta:bedrock:sessions"} {
		group := Command.Command(name)
		require.NotNil(t, group, "%s group missing from the generated tree", name)
		require.NotNil(t, group.Command("connect"))
	}
}

// connectTestRoot is bedrockTestRoot plus both sessions groups, each with its
// connect.
func connectTestRoot() *cli.Command {
	root := bedrockTestRoot(nil)
	for _, group := range []string{"beta:sessions", "beta:bedrock:sessions"} {
		root.Commands = append(root.Commands, &cli.Command{Name: group, Commands: []*cli.Command{newSessionsConnect()}})
	}
	return root
}

func TestSessionsConnectWeb(t *testing.T) {
	for _, tc := range []struct {
		name, args     string
		signIn         func(*testing.T)
		assertSignedIn func(*testing.T, *http.Request)
		assertConsole  assert.ComparisonAssertionFunc
	}{
		{
			name:   "first-party",
			args:   "--base-url %s beta:sessions",
			signIn: func(t *testing.T) { t.Setenv("ANTHROPIC_API_KEY", "fake-first-party-key") },
			assertSignedIn: func(t *testing.T, req *http.Request) {
				assert.Equal(t, "Bearer fake-first-party-key", req.Header.Get("Authorization"))
			},
			assertConsole: assert.Contains,
		},
		{
			name:           "Bedrock",
			args:           "--bedrock-region us-east-1 --bedrock-base-url %s beta:bedrock:sessions",
			signIn:         func(*testing.T) {},
			assertSignedIn: func(t *testing.T, req *http.Request) { assertSigV4(t, req, "us-east-1", "bedrock") },
			assertConsole:  assert.NotContains,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupBedrockTest(t)
			tc.signIn(t)
			requests := make(chan *http.Request, 3)
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests <- r
				if strings.HasSuffix(r.URL.Path, "/stream") {
					w.Header().Set("Content-Type", "text/event-stream")
					w.(http.Flusher).Flush()
					<-r.Context().Done()
					return
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"id":"sesn_1","data":[]}`)
			}))
			defer api.Close()
			stderr, w, err := os.Pipe()
			require.NoError(t, err)
			realStderr := os.Stderr
			os.Stderr = w
			defer func() { os.Stderr = realStderr }()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan error, 1)

			go func() {
				args := strings.Fields("ant " + fmt.Sprintf(tc.args, api.URL) + " connect sesn_1 --web --no-browser")
				done <- connectTestRoot().Run(ctx, args)
			}()
			line, err := bufio.NewReader(stderr).ReadString('\n')
			require.NoError(t, err)
			viewer, found := strings.CutPrefix(strings.TrimSpace(line), "Session viewer: ")
			require.True(t, found, line)
			res, err := http.Get(viewer)
			require.NoError(t, err)
			page, err := io.ReadAll(res.Body)
			require.NoError(t, err)

			tc.assertConsole(t, string(page), `"consoleURL"`)
			var paths []string
			for range cap(requests) {
				req := <-requests
				paths = append(paths, req.URL.Path)
				tc.assertSignedIn(t, req)
				assert.NotEmpty(t, req.Header.Get("anthropic-version"), "%s: on Bedrock only a client.Beta.Bedrock request keeps it", req.URL)
			}
			assert.ElementsMatch(t, []string{"/v1/sessions/sesn_1", "/v1/sessions/sesn_1/events/stream", "/v1/sessions/sesn_1/events"}, paths)
			cancel()
			require.NoError(t, <-done)
		})
	}
}

func TestSessionsConnectNamesItsOwnGroup(t *testing.T) {
	for _, group := range []string{"beta:sessions", "beta:bedrock:sessions"} {
		for args, want := range map[string]string{
			"connect":        "missing session id\nUsage: ant " + group + " connect <session-id>",
			"connect sesn_1": "connect needs an interactive terminal (or --web); for scripts use `ant " + group + ":events stream` and `ant " + group + ":events send`",
		} {
			assert.EqualError(t, runRoot(connectTestRoot(), group+" "+args), want)
		}
	}
}

// TestBedrockSessionsConnectRefused re-runs itself for the same reason as
// TestBedrockCommandRefused.
func TestBedrockSessionsConnectRefused(t *testing.T) {
	const inChild = "ANT_TEST_BEDROCK_CONNECT"
	if os.Getenv(inChild) != "" {
		fmt.Println(runRoot(connectTestRoot(), "beta:bedrock:sessions connect sesn_1 --web --no-browser"))
		return
	}
	setupBedrockTest(t)
	t.Setenv("ANTHROPIC_API_KEY", "fake-first-party-key")
	t.Setenv("ANTHROPIC_BASE_URL", "https://anthropic-proxy.invalid")
	t.Setenv(inChild, "1")

	out, err := exec.Command(os.Args[0], "-test.run=^TestBedrockSessionsConnectRefused$").CombinedOutput()

	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit, "%s", out)
	assert.Equal(t, 1, exit.ExitCode(), "%s", out)
	assert.Contains(t, string(out), "ant beta:bedrock:sessions connect runs only on Amazon Bedrock, and this run signs in with ANTHROPIC_API_KEY.")
}
