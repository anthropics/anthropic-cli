//go:build !windows

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStreamToPager(t *testing.T) {
	// Streams two lines and returns what reached os.Stdout.
	streamLines := func(t *testing.T) string {
		t.Helper()

		file, err := os.CreateTemp(t.TempDir(), "stdout")
		require.NoError(t, err)
		defer file.Close()

		stdout := os.Stdout
		os.Stdout = file
		defer func() { os.Stdout = stdout }()

		require.NoError(t, streamToPager("stream test", func(w *os.File) error {
			_, err := w.WriteString("one\ntwo\n")
			return err
		}))

		shown, err := os.ReadFile(file.Name())
		require.NoError(t, err)
		return string(shown)
	}

	t.Run("Pager", func(t *testing.T) {
		pager := filepath.Join(t.TempDir(), "pager")
		// The names of the variables that it should not have got.
		script := "#!/bin/sh\necho \"[$(env | grep pager-test-canary | cut -d= -f1)]\"\ntr a-z A-Z\n"
		require.NoError(t, os.WriteFile(pager, []byte(script), 0o755))
		t.Setenv("PAGER", pager)
		t.Setenv("ANTHROPIC_API_KEY", "pager-test-canary")

		assert.Equal(t, "[]\nONE\nTWO\n", streamLines(t))
	})

	t.Run("PagerNotFound", func(t *testing.T) {
		t.Setenv("PAGER", "no-such-pager")

		assert.Equal(t, "one\ntwo\n", streamLines(t))
	})
}
