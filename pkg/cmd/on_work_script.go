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
	// A failed PATH lookup gives an exec.Error. An explicit path can fail
	// later, at process start. Neither is fixed by claiming the next item.
	var execErr *exec.Error
	if errors.As(err, &execErr) || (c.Process == nil && (errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission))) {
		return fmt.Errorf("%w: on-work script %q is unrunnable: %w", errFatalWorker, script, err)
	}
	return err
}
