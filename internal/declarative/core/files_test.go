package core

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPathBelowAFileIsNotMissing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("there it is missing")
	}
	root := writeTree(t, map[string]string{"file": ""})
	_, err := LoadLockfile(testRegistry(), filepath.Join(root, "file", testLockfileName))
	assert.Error(t, err)
	assert.Error(t, NewLoader(testRegistry(), root, nil).AddKeys(t.Context(), []string{"./file/widget.yml"}))
}

func TestGlobMatchesWhatFilepathGlobMatches(t *testing.T) {
	root := writeTree(t, map[string]string{
		"a/x.yml": "", "a/y.json": "", "b/x.yml": "", ".c/x.yml": "", "file": "",
	})
	if err := os.Symlink(filepath.Join(root, "a"), filepath.Join(root, "link")); err != nil {
		t.Skip("no symlinks here")
	}
	for _, pattern := range []string{"*", "*/x.yml", "a/*.yml", "[ab]/?.*", "link/*", "nope/*", "file/*", "a/["} {
		want, wantErr := filepath.Glob(filepath.Join(root, pattern))
		got, err := glob(filepath.Join(root, pattern))
		require.Equal(t, wantErr, err, pattern)
		assert.ElementsMatch(t, want, got, pattern)
	}
}
