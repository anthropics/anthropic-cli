package cmd

import (
	"bytes"
	"os"
	"syscall"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

// macOS takes one end of a pseudo-terminal for a terminal only while the other end is open.
func init() {
	openOtherEnd = func(t *testing.T, pty *os.File) {
		require.NoError(t, unix.IoctlSetInt(int(pty.Fd()), unix.TIOCPTYGRANT, 0))
		require.NoError(t, unix.IoctlSetInt(int(pty.Fd()), unix.TIOCPTYUNLK, 0))
		name := make([]byte, 128)
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, pty.Fd(), unix.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0])))
		require.Zero(t, errno)

		other, err := os.OpenFile(string(name[:bytes.IndexByte(name, 0)]), os.O_RDWR|syscall.O_NOCTTY, 0)
		require.NoError(t, err)
		t.Cleanup(func() { other.Close() })
	}
}
