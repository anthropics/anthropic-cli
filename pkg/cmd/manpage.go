package cmd

// Nothing here uses text/template, because it stops the linker from dropping unused methods.

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/cpuguy83/go-md2man/v2/md2man"
	"github.com/urfave/cli/v3"
)

func renderManpage(root *cli.Command) string {
	var page strings.Builder
	fmt.Fprintf(&page, "%% %[1]s 1\n\n# NAME\n\n%[1]s - %[2]s\n\n", root.Name, root.Usage)
	fmt.Fprintf(&page, "# SYNOPSIS\n\n%s\n\n```\n%s```\n\n", root.Name, manpageFlags(root, manpageFlagSynopsis))
	fmt.Fprintf(&page, "**Usage**:\n\n```\n%s [GLOBAL OPTIONS] [command [COMMAND OPTIONS]] [ARGUMENTS...]\n```\n\n", root.Name)
	fmt.Fprintf(&page, "# GLOBAL OPTIONS\n\n%s# COMMANDS\n\n", manpageFlags(root, manpageFlagEntry))
	writeManpageCommands(&page, root, "##")
	page.WriteString("# ENVIRONMENT\n\n")
	for _, name := range slices.Sorted(maps.Keys(environmentVariables)) {
		fmt.Fprintf(&page, "**%s**: %s\n\n", name, environmentVariables[name])
	}
	page.WriteString("You can set some flags with environment variables. Use --help to see each variable next to its flag.\n")
	return string(md2man.Render([]byte(page.String())))
}

func writeManpageCommands(page io.Writer, parent *cli.Command, heading string) {
	for _, cmd := range parent.Commands {
		if cmd.Hidden {
			continue
		}
		fmt.Fprintf(page, "%s %s\n\n%s\n\n", heading, strings.Join(cmd.Names(), ", "), cmd.Usage)
		if cmd.UsageText != "" {
			fmt.Fprintf(page, "```\n%s\n```\n\n", cmd.UsageText)
		}
		fmt.Fprint(page, manpageFlags(cmd, manpageFlagEntry))
		writeManpageCommands(page, cmd, heading+"#")
	}
}

type documentedFlag interface {
	cli.Flag
	cli.DocGenerationFlag
}

func manpageFlags(cmd *cli.Command, format func(documentedFlag) string) string {
	var entries []string
	for _, flag := range cmd.VisibleFlags() {
		if documented, ok := flag.(documentedFlag); ok {
			entries = append(entries, format(documented))
		}
	}
	slices.Sort(entries)
	return strings.Join(entries, "")
}

func manpageFlagSynopsis(flag documentedFlag) string {
	if flag.TakesValue() {
		return fmt.Sprintf("[%s]=[value]\n", dashedNames(flag, "|"))
	}
	return fmt.Sprintf("[%s]\n", dashedNames(flag, "|"))
}

func manpageFlagEntry(flag documentedFlag) string {
	names, usage := dashedNames(flag, ", "), flag.GetUsage()
	if !flag.TakesValue() {
		return fmt.Sprintf("**%s**: %s\n\n", names, usage)
	}
	// A flag that is set can hold a secret from the environment in place of its default.
	if !flag.IsSet() && flag.GetValue() != "" {
		usage += fmt.Sprintf(" (default: %s)", flag.GetValue())
	}
	return fmt.Sprintf("**%s**=\"\": %s\n\n", names, usage)
}

func dashedNames(flag cli.Flag, separator string) string {
	var names []string
	for _, name := range flag.Names() {
		if len(name) > 1 {
			name = "-" + name
		}
		names = append(names, "-"+name)
	}
	return strings.Join(names, separator)
}
