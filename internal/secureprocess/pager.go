package secureprocess

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-cli/v2/internal/securefs"
)

// StartPager starts $PAGER, a program without arguments, on the terminal of this process. Default: less.
// Close stdin when all is written, and then wait returns once the pager has exited.
func StartPager(label string, env Env) (stdin *os.File, wait func() error, err error) {
	pager := os.Getenv("PAGER")
	if pager == "" {
		pager = "less"
	}
	if strings.ContainsAny(pager, "/\\") && !filepath.IsAbs(pager) { // the working directory may be a checkout
		return nil, nil, invalid("PAGER is a relative path", "")
	}
	program, err := programOf(pager)
	if err != nil {
		return nil, nil, err
	}
	vars, err := sessionEnv(env)
	if err != nil {
		return nil, nil, err
	}
	vars = withLessOptions(vars, "LESS=", label)
	if moreIsLess := runtime.GOOS == "darwin"; moreIsLess {
		vars = withLessOptions(vars, "MORE=", label)
	}
	read, stdin, err := pagerPipe(program.name)
	if err != nil {
		return nil, nil, err
	}
	defer read.Close()
	// The pager stays in the group of this process, because it has to read the terminal.
	child, err := startChild(program, Args{}, childOptions{env: vars, dir: ".", stdio: stdio{read, os.Stdout, os.Stderr}})
	if err != nil {
		stdin.Close()
		return nil, nil, err
	}
	return stdin, func() error {
		<-child.exited
		_, err := child.ending(program.name, "", map[int]string{0: ""})
		return err
	}, nil
}

// -R: less shows colors and no other escape sequence. -Ps: the label is the prompt.
// Without the s, less takes a first letter s, m, M, h, w or = of the label for the kind of prompt.
func withLessOptions(vars []string, prefix, label string) []string {
	i := slices.IndexFunc(vars, func(entry string) bool { return strings.HasPrefix(entry, prefix) })
	if i < 0 {
		return append(vars, prefix+"-R -Ps"+promptSpecial.ReplaceAllString(label, `\$0`))
	}
	vars[i] = prefix + "-R " + vars[i][len(prefix):]
	return vars
}

// InterruptSelf sends this process the signal of a Ctrl-C.
func InterruptSelf() error {
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		return err
	}
	return self.Signal(os.Interrupt)
}

// programOf takes the word of whoever runs this program: a bare name is looked up on PATH, and anything else is a path,
// which may be relative. No directory is ruled out.
func programOf(word string) (Program, error) {
	if !strings.ContainsAny(word, "/\\") {
		program, found, err := ProgramsNotInside(nil).find(word)
		if err == nil && !found {
			err = cannotStart(word, nil, "")
		}
		return program, err
	}
	path, _ := securefs.Trust(word) // a refused path is the zero path, which at refuses
	return ProgramsNotInside(nil).at(path.Value())
}

// To less these characters are commands inside a prompt.
var promptSpecial = regexp.MustCompile(`[\\?:.%]`)
