//go:build windows

package secureprocess

import "os"

func pagerPipe(program string) (read, write *os.File, err error) { return pipe(program) }
