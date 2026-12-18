package cmd

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/urfave/cli/v3"
)

// NormalizeArgs rewrites a command line so that it means what it did under urfave/cli 3.4, which scripts rely on.
// The exception is an empty argument, which is skipped, where 3.4 also dropped every argument after it.
func NormalizeArgs(root *cli.Command, args []string) []string {
	cmd, flags := root, root.Flags
	out := []string{args[0]}
	for i := 1; i < len(args); i++ {
		arg := strings.TrimSpace(args[i])
		hasNext := i+1 < len(args)
		switch {
		case arg == "":
		case arg == "-":
			return append(out, arg)
		case cmd.Command(arg) != nil:
			cmd = cmd.Command(arg)
			flags = slices.Concat(cmd.Flags, flags)
			out = append(out, args[i])
		case arg[0] != '-', arg == "--" && hasNext && cmd.Command(args[i+1]) != nil:
			out = append(out, arg)
		case arg == "--", arg[1] != '-' && !unicode.IsLetter(rune(arg[1])):
			// Flags end at "--", and at an argument such as "-1".
			return append(out, args[i:]...)
		default:
			dashedName, value, _ := strings.Cut(arg, "=")
			name := strings.TrimPrefix(dashedName[1:], "-")
			flag := flagNamed(flags, name)
			switch {
			case flag == nil && cmd != root && isVersionFlag(name, value):
				// --version does nothing after a command.
			case flag == nil || !flag.TakesValue() || value != "":
				out = append(out, arg)
			case hasNext:
				// "--flag=" takes the next argument, as "--flag" does.
				i++
				out = append(out, dashedName, args[i])
			default:
				out = append(out, dashedName)
			}
		}
	}
	return out
}

func flagNamed(flags []cli.Flag, name string) cli.DocGenerationFlag {
	for _, flag := range flags {
		if documented, ok := flag.(cli.DocGenerationFlag); ok && slices.Contains(flag.Names(), name) {
			return documented
		}
	}
	return nil
}

func isVersionFlag(name, value string) bool {
	_, err := strconv.ParseBool(cmp.Or(value, "true"))
	return err == nil && slices.Contains(cli.VersionFlag.Names(), name)
}
