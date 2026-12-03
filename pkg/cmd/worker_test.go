package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

// clearWorkerEnv unsets every variable the `beta:worker run` flags read, so
// ambient credentials can't leak into a test; call it before any t.Setenv.
func clearWorkerEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"ANTHROPIC_SESSION_ID", "ANTHROPIC_ENVIRONMENT_KEY", "ANTHROPIC_WORK_ID",
		"ANTHROPIC_ENVIRONMENT_ID", "ANTHROPIC_BASE_URL",
		"ANTHROPIC_WORK_SECRET", "ANTHROPIC_WORK_SECRET_FILE",
	} {
		clearEnv(t, key)
	}
}

// runWorkerRun parses argv against a fresh `beta:worker run` definition and
// resolves the credentials, without touching the network. envKey/workSecret
// are only meaningful when err is nil.
func runWorkerRun(t *testing.T, argv ...string) (envKey, workSecret string, err error) {
	t.Helper()
	def := workerRunCommandDef()
	def.Action = func(_ context.Context, cmd *cli.Command) error {
		envKey, workSecret, err = workerRunCredentials(cmd)
		return err
	}
	runErr := run(t, def, append([]string{"run"}, argv...)...)
	if err == nil {
		err = runErr
	}
	return envKey, workSecret, err
}

func workSecretFile(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "work-secret")
	require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))
	return path
}

var workerRunRequiredArgs = []string{"--session-id", "ses_1", "--work-id", "work_1", "--environment-id", "env_1"}

func TestWorkerRunWorkSecretFile(t *testing.T) {
	clearWorkerEnv(t)
	path := workSecretFile(t, "  wksec_TOKEN\n")
	envKey, workSecret, err := runWorkerRun(t, append(workerRunRequiredArgs, "--work-secret-file", path)...)
	require.NoError(t, err)
	assert.Equal(t, "wksec_TOKEN", workSecret, "file contents are whitespace-trimmed")
	assert.Empty(t, envKey)
}

func TestWorkerRunWorkSecretFileWorldReadable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the permission check is disabled on Windows")
	}
	clearWorkerEnv(t)
	path := workSecretFile(t, "wksec_TOKEN\n")
	require.NoError(t, os.Chmod(path, 0o644))
	_, _, err := runWorkerRun(t, append(workerRunRequiredArgs, "--work-secret-file", path)...)
	require.Error(t, err)
	assert.Contains(t, err.Error(), path)
	assert.Contains(t, err.Error(), "chmod o-rw")
	assert.NotContains(t, err.Error(), "wksec_TOKEN", "the error never carries the secret")
}

func TestWorkerRunWorkSecretFileGroupReadable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the permission check is disabled on Windows")
	}
	clearWorkerEnv(t)
	path := workSecretFile(t, "wksec_TOKEN\n")
	require.NoError(t, os.Chmod(path, 0o640))
	envKey, workSecret, err := runWorkerRun(t, append(workerRunRequiredArgs, "--work-secret-file", path)...)
	require.NoError(t, err)
	assert.Equal(t, "wksec_TOKEN", workSecret, "group read stays allowed — Kubernetes writes the token 0440 for a group-member worker")
	assert.Empty(t, envKey)
}

func TestWorkerRunWorkSecretFileUnreadable(t *testing.T) {
	clearWorkerEnv(t)
	path := filepath.Join(t.TempDir(), "missing")
	_, _, err := runWorkerRun(t, append(workerRunRequiredArgs, "--work-secret-file", path)...)
	require.Error(t, err)
	assert.Contains(t, err.Error(), path, "error names the file the operator pointed at")
}

func TestWorkerRunWorkSecretFileEmpty(t *testing.T) {
	clearWorkerEnv(t)
	path := workSecretFile(t, " \n\t")
	_, _, err := runWorkerRun(t, append(workerRunRequiredArgs, "--work-secret-file", path)...)
	require.Error(t, err)
	assert.Contains(t, err.Error(), path)
	assert.Contains(t, err.Error(), "empty")
}

func TestWorkerRunNeitherCredential(t *testing.T) {
	clearWorkerEnv(t)
	_, _, err := runWorkerRun(t, workerRunRequiredArgs...)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--environment-key")
	assert.Contains(t, err.Error(), "--work-secret-file")
	assert.Contains(t, err.Error(), "ANTHROPIC_WORK_SECRET")
}

func TestWorkerRunEnvironmentKeyOnly(t *testing.T) {
	clearWorkerEnv(t)
	envKey, workSecret, err := runWorkerRun(t, append(workerRunRequiredArgs, "--environment-key", "envkey_1")...)
	require.NoError(t, err)
	assert.Equal(t, "envkey_1", envKey)
	assert.Empty(t, workSecret)
}

func TestWorkerRunWorkSecretEnvVarAlone(t *testing.T) {
	clearWorkerEnv(t)
	t.Setenv("ANTHROPIC_WORK_SECRET", "wksec_ENV")
	envKey, workSecret, err := runWorkerRun(t, workerRunRequiredArgs...)
	require.NoError(t, err)
	assert.Empty(t, envKey)
	assert.Empty(t, workSecret, "the SDK reads ANTHROPIC_WORK_SECRET itself")
}

// TestWorkerRunEnvEntrypoint pins the env-var invocation: ids and
// base URL from env vars, the secret from ANTHROPIC_WORK_SECRET_FILE, and no
// environment key anywhere.
func TestWorkerRunEnvEntrypoint(t *testing.T) {
	clearWorkerEnv(t)
	t.Setenv("ANTHROPIC_SESSION_ID", "ses_1")
	t.Setenv("ANTHROPIC_WORK_ID", "work_1")
	t.Setenv("ANTHROPIC_ENVIRONMENT_ID", "env_1")
	t.Setenv("ANTHROPIC_BASE_URL", "https://api.example.com")
	t.Setenv("ANTHROPIC_WORK_SECRET_FILE", workSecretFile(t, "wksec_TOKEN\n"))

	var maxIdle time.Duration
	var envKey, workSecret string
	def := workerRunCommandDef()
	def.Action = func(_ context.Context, cmd *cli.Command) (err error) {
		maxIdle = cmd.Duration("max-idle")
		envKey, workSecret, err = workerRunCredentials(cmd)
		return err
	}
	require.NoError(t, run(t, def, "run", "--workdir", t.TempDir(), "--max-idle", "30m"))
	assert.Equal(t, 30*time.Minute, maxIdle)
	assert.Empty(t, envKey)
	assert.Equal(t, "wksec_TOKEN", workSecret)
}

// --unrestricted-paths must fail before any request is sent, and must not be
// advertised: the file tools cannot be unconfined any more.
func TestWorkerUnrestrictedPathsRejectedUpFront(t *testing.T) {
	clearWorkerEnv(t)
	t.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:1")

	err := run(t, workerRunCommandDef(), append([]string{"run", "--environment-key", "envkey_1", "--unrestricted-paths"}, workerRunRequiredArgs...)...)
	require.ErrorIs(t, err, errUnrestrictedPaths)

	err = run(t, workerPollCommandDef(), "poll", "--environment-id", "env_1", "--environment-key", "envkey_1", "--unrestricted-paths")
	require.ErrorIs(t, err, errUnrestrictedPaths)

	for _, def := range []*cli.Command{workerRunCommandDef(), workerPollCommandDef()} {
		for _, flag := range def.VisibleFlags() {
			assert.NotContains(t, flag.Names(), "unrestricted-paths", def.Name)
		}
	}
}

// twoThreadSession sends all its calls at once, each from a thread of its own,
// and terminates the session once they all have a result. It hands out one work
// item, then refuses the next poll so that `poll` returns.
type twoThreadSession struct {
	*workerRunSession
	polled atomic.Bool
}

func (s *twoThreadSession) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const work = `{"id":"work_1","type":"work","environment_id":"env_1","state":"queued","data":{"type":"session","id":"ses_1"}}`
	w.Header().Set("Content-Type", "application/json")
	switch {
	case strings.HasSuffix(r.URL.Path, "/work/poll") && s.polled.Swap(true):
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"type":"error","error":{"type":"permission_error","message":"no more work"}}`)
	case strings.HasSuffix(r.URL.Path, "/work/poll"), strings.HasSuffix(r.URL.Path, "/ack"):
		_, _ = io.WriteString(w, work)
	case strings.HasSuffix(r.URL.Path, "/events/stream"):
		s.stream(w, r)
	default:
		s.workerRunSession.ServeHTTP(w, r)
	}
}

func (s *twoThreadSession) stream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	for _, call := range s.calls {
		data, _ := json.Marshal(map[string]any{
			"type": "agent.tool_use", "id": call.id, "name": call.name, "input": call.input,
			"session_thread_id": "sthr_" + call.id, "evaluated_permission": "allow", "processed_at": "2026-05-11T12:00:00Z",
		})
		fmt.Fprintf(w, "event: agent.tool_use\ndata: %s\n\n", data)
	}
	w.(http.Flusher).Flush()
	for slices.ContainsFunc(s.calls, func(call toolCall) bool { _, ok := s.result(call.id); return !ok }) {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(2 * time.Millisecond):
		}
	}
	_, _ = io.WriteString(w, "event: session.status_terminated\n"+
		`data: {"type":"session.status_terminated","id":"evt_term","processed_at":"2026-05-11T12:00:00Z"}`+"\n\n")
}

func TestWorkerMaxConcurrentCalls(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the calls are bash commands")
	}
	commands := []struct {
		def     func() *cli.Command
		args    []string
		wantErr string
	}{
		{def: workerRunCommandDef, args: append([]string{"run"}, workerRunRequiredArgs...)},
		{def: workerPollCommandDef, args: []string{"poll", "--environment-id", "env_1"}, wantErr: "no more work"},
	}
	limits := []struct {
		name     string
		args     []string
		parallel bool
	}{
		{name: "unset"},
		{name: "zero", args: []string{"--max-concurrent-calls", "0"}},
		{name: "one", args: []string{"--max-concurrent-calls", "1"}},
		{name: "two", args: []string{"--max-concurrent-calls", "2"}, parallel: true},
		{name: "negative", args: []string{"--max-concurrent-calls", "-1"}, parallel: true},
	}
	for _, command := range commands {
		for _, limit := range limits {
			t.Run(command.args[0]+"/"+limit.name, func(t *testing.T) {
				clearWorkerEnv(t)

				// A call that runs alone waits out every try, and one that has company must not give up early.
				tries, want := 25, "alone"
				if limit.parallel {
					tries, want = 500, "together"
				}
				session := &twoThreadSession{workerRunSession: &workerRunSession{
					t:       t,
					results: map[string]toolResult{},
					calls: []toolCall{
						{id: "first", name: "bash", input: map[string]any{"command": fmt.Sprintf(
							"for i in $(seq %d); do [ -e second ] && break; sleep 0.02; done; [ -e second ] && echo together || echo alone", tries)}},
						{id: "second", name: "bash", input: map[string]any{"command": "touch second"}},
					},
				}}
				server := httptest.NewServer(session)
				defer server.Close()

				args := slices.Concat(command.args, limit.args, []string{
					"--environment-key", "envkey_1", "--base-url", server.URL, "--workdir", t.TempDir(),
				})
				done := make(chan error, 1)
				go func() { done <- run(t, command.def(), args...) }()
				select {
				case err := <-done:
					if command.wantErr == "" {
						require.NoError(t, err)
					} else {
						require.ErrorContains(t, err, command.wantErr)
					}
				case <-time.After(30 * time.Second):
					t.Fatal("the worker did not finish")
				}

				first, _ := session.result("first")
				assert.Equal(t, want, strings.TrimSpace(first.text))
			})
		}
	}
}
