package cmd

import (
	"os"

	"github.com/anthropics/anthropic-cli/v2/internal/secureprocess"
)

// ownVariables configure this program. Some are credentials, and a pager has no use for any of them.
var ownVariables = []string{"ANTHROPIC_*"}

func streamToPager(label string, generateOutput func(w *os.File) error) error {
	input, wait, err := secureprocess.StartPager(label, secureprocess.HostWithout(ownVariables, nil))
	if err != nil {
		return streamToStdout(os.Stdout, generateOutput)
	}
	return feedPager(input, generateOutput, wait)
}
