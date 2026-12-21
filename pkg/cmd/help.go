package cmd

// Nothing here uses text/template, because it stops the linker from dropping unused methods.

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/urfave/cli/v3"
)

func printHelp(w io.Writer, template string, data any) {
	switch {
	case template == cli.RootCommandHelpTemplate:
		cli.DefaultPrintHelp(w, template, data)
		printEnvironmentVariables(w)
	case template == cli.CommandHelpTemplate && !data.(*cli.Command).HideHelpCommand:
		// A hidden flag would also hide the global flag of the same name.
		cmd := *data.(*cli.Command)
		cmd.Flags, cmd.MutuallyExclusiveFlags = cmd.VisibleFlags(), nil
		cli.DefaultPrintHelp(w, template, &cmd)
	default:
		// In a resource's or an API command's help, the global flags would push the rest off the screen.
		var help strings.Builder
		cli.DefaultPrintHelp(&help, template, data)
		ownHelp, _, _ := strings.Cut(help.String(), "\nGLOBAL OPTIONS:")
		fmt.Fprint(w, ownHelp)
	}
}

func printEnvironmentVariables(w io.Writer) {
	table := tabwriter.NewWriter(w, 1, 8, 2, ' ', 0)
	fmt.Fprint(table, "\nENVIRONMENT VARIABLES:\n")
	for _, name := range slices.Sorted(maps.Keys(environmentVariables)) {
		fmt.Fprintf(table, "   %s\t%s\n", name, environmentVariables[name])
	}
	fmt.Fprint(table, "\n   A variable that sets a flag is shown beside that flag.\n")
	table.Flush()
}

// showSubcommandHelp keeps stdout empty after a bad flag, since a script may be reading it.
func showSubcommandHelp(cmd *cli.Command) error {
	if CommandErrorBuffer.Len() > 0 {
		return nil
	}
	return cli.DefaultShowSubcommandHelp(cmd)
}
