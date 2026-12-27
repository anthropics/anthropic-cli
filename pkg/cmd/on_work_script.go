package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// runOnWorkScript runs the --on-work script to its end.
func runOnWorkScript(ctx context.Context, script string, env []string, stdin []byte) error {
	c := exec.CommandContext(ctx, script)
	c.Env = append(os.Environ(), env...)
	c.Stdin = bytes.NewReader(stdin)
	// Fold child stdout into our stderr so a stderr-based log consumer sees
	// one unified stream. `ant beta:worker poll` produces no stdout itself, so
	// we're not stepping on a pipeable output channel.
	c.Stdout = os.Stderr
	c.Stderr = os.Stderr
	c.Cancel = func() error { return c.Process.Signal(syscall.SIGTERM) }
	c.WaitDelay = 30 * time.Second
	err := c.Run()
	// exec.Error means the script could not be started at all (file not
	// found, not executable) — that's operator configuration, retrying
	// every claim will just burn through the queue. Fail hard.
	var execErr *exec.Error
	if errors.As(err, &execErr) {
		return fmt.Errorf("%w: on-work script %q is unrunnable: %w", errFatalWorker, script, err)
	}
	return err
}
