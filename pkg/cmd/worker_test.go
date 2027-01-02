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

func TestWorkerRunWorkSecretFileIsAPipe(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no /dev/fd")
	}
	clearWorkerEnv(t)
	read, write, err := os.Pipe()
	require.NoError(t, err)
	defer read.Close()
	fmt.Fprintln(write, "wksec_TOKEN")
	write.Close()
	_, workSecret, err := runWorkerRun(t, append(workerRunRequiredArgs, "--work-secret-file", fmt.Sprintf("/dev/fd/%d", read.Fd()))...)
	require.NoError(t, err)
	assert.Equal(t, "wksec_TOKEN", workSecret)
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

// oneWorkItem hands out one work item, then refuses the next poll so that
// `poll` returns. The session handler serves every other request.
type oneWorkItem struct {
	session http.Handler
	polled  atomic.Bool
}

func (s *oneWorkItem) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const work = `{"id":"work_1","type":"work","environment_id":"env_1","state":"queued","data":{"type":"session","id":"ses_1"}}`
	w.Header().Set("Content-Type", "application/json")
	switch {
	case strings.HasSuffix(r.URL.Path, "/work/poll") && s.polled.Swap(true):
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"type":"error","error":{"type":"permission_error","message":"no more work"}}`)
	case strings.HasSuffix(r.URL.Path, "/work/poll"), strings.HasSuffix(r.URL.Path, "/ack"):
		_, _ = io.WriteString(w, work)
	default:
		s.session.ServeHTTP(w, r)
	}
}

func TestWorkerPollStopsOnMissingScriptPath(t *testing.T) {
	clearWorkerEnv(t)
	item := &oneWorkItem{session: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent) // stop
	})}
	var polls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/work/poll") {
			polls.Add(1)
		}
		item.ServeHTTP(w, r)
	}))
	defer server.Close()

	script := filepath.Join(t.TempDir(), "missing.exe")
	err := run(t, workerPollCommandDef(), "poll", "--environment-id", "env_1",
		"--environment-key", "envkey_1", "--base-url", server.URL, "--on-work", script)
	assert.Equal(t, int32(1), polls.Load())
	require.ErrorIs(t, err, errFatalWorker)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestOnWorkScriptWithoutExecutePermission(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not use the executable bit")
	}
	script := filepath.Join(t.TempDir(), "on-work")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0o600))

	err := runOnWorkScript(context.Background(), script, nil, nil)
	require.ErrorIs(t, err, errFatalWorker)
	require.ErrorIs(t, err, os.ErrPermission)
}

func TestOnWorkCancellationIsNotAConfigurationError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := runOnWorkScript(ctx, filepath.Join(t.TempDir(), "missing.exe"), nil, nil)
	require.ErrorIs(t, err, context.Canceled)
	require.NotErrorIs(t, err, errFatalWorker)
}

// workerCommands are the two ways to serve a session's tool calls in process.
var workerCommands = []struct {
	def     func() *cli.Command
	args    []string
	wantErr string
}{
	{def: workerRunCommandDef, args: append([]string{"run"}, workerRunRequiredArgs...)},
	{def: workerPollCommandDef, args: []string{"poll", "--environment-id", "env_1"}, wantErr: "no more work"},
}

func serveWorkerSession(t *testing.T, session http.Handler, def *cli.Command, args []string, wantErr string) {
	t.Helper()
	server := httptest.NewServer(&oneWorkItem{session: session})
	defer server.Close()

	done := make(chan error, 1)
	go func() {
		done <- run(t, def, slices.Concat(args, []string{"--environment-key", "envkey_1", "--base-url", server.URL})...)
	}()
	select {
	case err := <-done:
		if wantErr == "" {
			require.NoError(t, err)
		} else {
			require.ErrorContains(t, err, wantErr)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the worker did not finish")
	}
}

// twoThreadSession sends all its calls at once, each from a thread of its own,
// and terminates the session once they all have a result.
type twoThreadSession struct {
	*workerRunSession
}

func (s *twoThreadSession) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/events/stream") {
		s.stream(w, r)
		return
	}
	s.workerRunSession.ServeHTTP(w, r)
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
	for _, command := range workerCommands {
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
				args := slices.Concat(command.args, limit.args, []string{"--workdir", t.TempDir()})
				serveWorkerSession(t, session, command.def(), args, command.wantErr)

				first, _ := session.result("first")
				assert.Equal(t, want, strings.TrimSpace(first.text))
			})
		}
	}
}

// allowedRootFixture has a workdir, two directories to allow, and files around
// them. Both halves of out are absolute paths when it is split at its comma.
type allowedRootFixture struct {
	base, work, in, out string
}

func newAllowedRootFixture(t *testing.T) allowedRootFixture {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("creating a symlink needs a privilege")
	}
	base := t.TempDir()
	f := allowedRootFixture{base: base, work: base + "/work", in: base + "/in", out: base + "/left," + base + "/right"}
	for _, dir := range []string{base, f.work, f.in, f.out, base + "/left", base + "/right", base + "/in-other"} {
		require.NoError(t, os.MkdirAll(dir, 0o700))
		require.NoError(t, os.WriteFile(dir+"/a.txt", []byte("text in "+dir), 0o600))
	}
	require.NoError(t, os.Symlink(base+"/a.txt", f.in+"/file-link"))
	require.NoError(t, os.Symlink(base+"/in-other", f.in+"/dir-link"))
	require.NoError(t, os.Symlink(base+"/missing.txt", f.in+"/dangling-link"))
	return f
}

func (f allowedRootFixture) callsInside() []toolCall {
	return []toolCall{
		{id: "read", name: "read", input: map[string]any{"file_path": f.in + "/a.txt"}},
		{id: "write", name: "write", input: map[string]any{"file_path": f.out + "/new/b.txt", "content": "written"}},
		{id: "edit", name: "edit", input: map[string]any{"file_path": f.out + "/a.txt", "old_string": "text in", "new_string": "edit in"}},
		{id: "glob", name: "glob", input: map[string]any{"pattern": "*.txt", "path": f.in}},
		{id: "grep", name: "grep", input: map[string]any{"pattern": "text in", "path": f.in}},
	}
}

func (f allowedRootFixture) callsOutside() []toolCall {
	return []toolCall{
		{id: "parent", name: "read", input: map[string]any{"file_path": f.base + "/a.txt"}},
		{id: "dot_dot", name: "read", input: map[string]any{"file_path": f.in + "/../a.txt"}},
		{id: "same_prefix", name: "read", input: map[string]any{"file_path": f.base + "/in-other/a.txt"}},
		{id: "left_of_comma", name: "read", input: map[string]any{"file_path": f.base + "/left/a.txt"}},
		{id: "right_of_comma", name: "read", input: map[string]any{"file_path": f.base + "/right/a.txt"}},
		{id: "file_link", name: "read", input: map[string]any{"file_path": f.in + "/file-link"}},
		{id: "dir_link", name: "grep", input: map[string]any{"pattern": "text in", "path": f.in + "/dir-link"}},
		{id: "dangling_link", name: "write", input: map[string]any{"file_path": f.in + "/dangling-link", "content": "written"}},
	}
}

func assertRefused(t *testing.T, session *workerRunSession, calls []toolCall) {
	t.Helper()
	for _, call := range calls {
		got, _ := session.result(call.id)
		assert.True(t, got.isError, call.id)
		assert.Contains(t, got.text, "outside the ", call.id)
	}
}

func TestWorkerAllowedRoot(t *testing.T) {
	for _, command := range workerCommands {
		t.Run(command.args[0], func(t *testing.T) {
			clearWorkerEnv(t)
			f := newAllowedRootFixture(t)
			session := &workerRunSession{t: t, results: map[string]toolResult{}, calls: slices.Concat(f.callsInside(), f.callsOutside())}

			args := slices.Concat(command.args, []string{"--workdir", f.work, "--allowed-root", f.in, "--allowed-root", f.out})
			serveWorkerSession(t, session, command.def(), args, command.wantErr)

			read, _ := session.result("read")
			assert.Contains(t, read.text, "text in "+f.in)
			glob, _ := session.result("glob")
			assert.Contains(t, glob.text, "a.txt")
			grep, _ := session.result("grep")
			assert.Contains(t, grep.text, "text in "+f.in)
			assert.Equal(t, 1, strings.Count(grep.text, "text in"), grep.text)
			written, err := os.ReadFile(f.out + "/new/b.txt")
			require.NoError(t, err)
			assert.Equal(t, "written", string(written))
			edited, err := os.ReadFile(f.out + "/a.txt")
			require.NoError(t, err)
			assert.Equal(t, "edit in "+f.out, string(edited))

			assertRefused(t, session, f.callsOutside())
			assert.NoFileExists(t, f.base+"/missing.txt")
		})
	}
}

func TestWorkerWithoutAllowedRootStaysInWorkdir(t *testing.T) {
	for _, command := range workerCommands {
		t.Run(command.args[0], func(t *testing.T) {
			clearWorkerEnv(t)
			f := newAllowedRootFixture(t)
			session := &workerRunSession{t: t, results: map[string]toolResult{}, calls: f.callsInside()}

			serveWorkerSession(t, session, command.def(), slices.Concat(command.args, []string{"--workdir", f.work}), command.wantErr)

			assertRefused(t, session, session.calls)
		})
	}
}

func TestWorkerAllowedRootMustBeAbsolute(t *testing.T) {
	clearWorkerEnv(t)
	t.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:1")

	for _, command := range workerCommands {
		for _, root := range []string{"", ".", "uploads", "~/uploads"} {
			args := slices.Concat(command.args, []string{"--environment-key", "envkey_1", "--allowed-root", t.TempDir(), "--allowed-root", root})
			require.ErrorContains(t, run(t, command.def(), args...), "the path must be absolute", "%s %q", command.args[0], root)
		}
	}
}
