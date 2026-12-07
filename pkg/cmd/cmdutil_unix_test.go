//go:build !windows

package cmd

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

var pagerStreamers = map[string]func(string, func(*os.File) error) error{
	"socket pair": streamOutputOSSpecific,
	"pipe":        streamToPagerWithPipe,
}

func TestPagerHasExitedWhenFailedOutputReturns(t *testing.T) {
	for name, stream := range pagerStreamers {
		t.Run(name, func(t *testing.T) {
			// Like a pager that waits for q, this one outlives the end of its input.
			script := "#!/bin/sh\ncat >/dev/null\nsleep 0.1\ntouch \"$0.exited\"\n"
			pager := filepath.Join(t.TempDir(), "pager")
			require.NoError(t, os.WriteFile(pager, []byte(script), 0o755))
			t.Setenv("PAGER", pager)
			errOutput := errors.New("the stream failed")

			err := stream("label", func(*os.File) error { return errOutput })

			require.ErrorIs(t, err, errOutput)
			require.FileExists(t, pager+".exited")
		})
	}
}

func TestQuittingThePagerEarlyIsNoError(t *testing.T) {
	outputs := map[string]func(*os.File) error{
		"more to write": func(w *os.File) error {
			for {
				if _, err := w.WriteString("a line of output\n"); err != nil {
					return err
				}
			}
		},
		"waiting for the server": func(w *os.File) error {
			w.WriteString("a line of output\n")
			select {}
		},
	}

	for name, stream := range pagerStreamers {
		for outputName, output := range outputs {
			t.Run(name+"/"+outputName, func(t *testing.T) {
				pager := filepath.Join(t.TempDir(), "pager")
				require.NoError(t, os.WriteFile(pager, []byte("#!/bin/sh\nhead -c 1 >/dev/null\n"), 0o755))
				t.Setenv("PAGER", pager)

				require.NoError(t, stream("label", output))
			})
		}
	}
}

func TestInterruptWaitsForThePager(t *testing.T) {
	if name := os.Getenv("TEST_INTERRUPTED_STREAMER"); name != "" {
		pagerStreamers[name]("label", func(w *os.File) error {
			w.WriteString("a line of output\n")
			select {}
		})
		return
	}

	for name := range pagerStreamers {
		t.Run(name, func(t *testing.T) {
			// Like less, this one outlives a Ctrl-C.
			script := "#!/bin/sh\nread line\nkill -INT $PPID\nsleep 0.1\ntouch \"$0.exited\"\n"
			pager := filepath.Join(t.TempDir(), "pager")
			require.NoError(t, os.WriteFile(pager, []byte(script), 0o755))
			command := exec.Command(os.Args[0], "-test.run=^TestInterruptWaitsForThePager$")
			command.Env = append(os.Environ(), "PAGER="+pager, "TEST_INTERRUPTED_STREAMER="+name)

			command.Run()

			require.Equal(t, syscall.SIGINT, command.ProcessState.Sys().(syscall.WaitStatus).Signal())
			require.FileExists(t, pager+".exited")
		})
	}
}
