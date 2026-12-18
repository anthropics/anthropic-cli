package cmd

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

// openApplyLock opens the file that stands for the lockfile at path. Locking the
// lockfile itself would not last, because every save replaces it.
func openApplyLock(path string) (*os.File, error) {
	if dir, err := filepath.EvalSymlinks(filepath.Dir(path)); err == nil {
		path = filepath.Join(dir, filepath.Base(path))
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, "anthropic", "apply-locks")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return os.OpenFile(filepath.Join(dir, fmt.Sprintf("%x", sha256.Sum256([]byte(path)))), os.O_CREATE|os.O_RDWR, 0o600)
}

// remoteCacheDir is where URL-sourced skills are unpacked: an owner-only
// directory in the user cache, kept between runs, or failing that a new one in
// the temp directory, which the returned function removes.
func remoteCacheDir() (string, func(), error) {
	if base, err := os.UserCacheDir(); err == nil {
		dir := filepath.Join(base, "anthropic", "apply-remote")
		// MkdirAll keeps the mode of a directory that already exists.
		if os.MkdirAll(dir, 0o700) == nil && os.Chmod(dir, 0o700) == nil {
			return dir, func() {}, nil
		}
	}
	// A directory walk skips names that start with a dot.
	dir, err := os.MkdirTemp("", ".anthropic-apply-remote-")
	if err != nil {
		return "", nil, err
	}
	return dir, func() { os.RemoveAll(dir) }, nil
}
