//go:build unix

package secureprocess

import (
	"os"
	"syscall"
)

// pagerPipe is a socket pair with the smallest buffers there are, so that the caller does not produce much more than
// the user scrolls through. A pipe holds 64 KiB.
func pagerPipe(program string) (read, write *os.File, err error) {
	// The lock keeps a start on another goroutine from inheriting the pair before it is marked.
	// Not every Unix has SOCK_CLOEXEC.
	syscall.ForkLock.RLock()
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err == nil {
		syscall.CloseOnExec(pair[0])
		syscall.CloseOnExec(pair[1])
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return nil, nil, cannotStart(program, err, "")
	}
	syscall.SetsockoptInt(pair[0], syscall.SOL_SOCKET, syscall.SO_RCVBUF, 128) // if refused, the buffers are larger
	syscall.SetsockoptInt(pair[1], syscall.SOL_SOCKET, syscall.SO_SNDBUF, 128)
	return os.NewFile(uintptr(pair[0]), "pager-stdin"), os.NewFile(uintptr(pair[1]), "pager-input"), nil
}
