//go:build windows

package cmd

import (
	"os"

	"golang.org/x/sys/windows"
)

const errFileLocked = windows.ERROR_LOCK_VIOLATION

// tryLockFile locks f until unlockFile, or fails with errFileLocked.
func tryLockFile(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
}

// unlockFile is needed because Windows can release a closed file's lock late.
func unlockFile(f *os.File) {
	_ = windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, &windows.Overlapped{})
}
