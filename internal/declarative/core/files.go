package core

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"slices"

	"github.com/anthropics/anthropic-cli/v2/internal/securefs"
)

// The user named the paths here, or wrote them in a file to apply. They may
// lead anywhere, through any link.

func readFile(path string) ([]byte, error) {
	trusted, err := securefs.Trust(path)
	if err != nil {
		return nil, err
	}
	file, err := securefs.OpenUploadFile(trusted)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

// isDir fails if nothing is at the path.
func isDir(path string) (bool, error) {
	trusted, err := securefs.Trust(path)
	if err != nil {
		return false, err
	}
	_, found, err := securefs.RootAt(trusted, securefs.OwnerOnly).Stat("")
	if errors.Is(err, securefs.NotADirectory) {
		return false, nil
	}
	if err == nil && !found {
		err = fs.ErrNotExist
	}
	if err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}
	return true, nil
}

func isLink(path string) bool {
	entries, _ := list(filepath.Dir(path))
	return slices.ContainsFunc(entries, func(entry securefs.Entry) bool {
		return entry.Path == filepath.Base(path) && entry.Kind == securefs.KindLink
	})
}

func list(dir string) (entries []securefs.Entry, err error) {
	trusted, err := securefs.Trust(dir)
	if err != nil {
		return nil, err
	}
	err = securefs.RootAt(trusted, securefs.OwnerOnly).Walk("", securefs.SkipUnlistableNames, securefs.NoLimit(), securefs.AtMost(1), func(entry securefs.Entry) error {
		entries = append(entries, entry)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	return entries, nil
}

// glob is filepath.Glob. Nothing matches in a directory that cannot be listed.
func glob(pattern string) ([]string, error) {
	if _, err := filepath.Match(pattern, ""); err != nil {
		return nil, err
	}
	dir := filepath.Dir(pattern)
	dirs := []string{dir}
	if isGlob(dir) && dir != pattern {
		dirs, _ = glob(dir)
	}
	var matches []string
	for _, dir := range dirs {
		entries, _ := list(dir)
		for _, entry := range entries {
			if ok, _ := filepath.Match(filepath.Base(pattern), entry.Path); ok {
				matches = append(matches, filepath.Join(dir, entry.Path))
			}
		}
	}
	return matches, nil
}
