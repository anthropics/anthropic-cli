//go:build !windows

package cmd

import (
	"os"

	"golang.org/x/sys/unix"
)

const errFileLocked = unix.EWOULDBLOCK

// tryLockFile locks f until unlockFile, or fails with errFileLocked.
func tryLockFile(f *os.File) error {
	return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
}

func unlockFile(f *os.File) {
	_ = unix.Flock(int(f.Fd()), unix.LOCK_UN)
}
