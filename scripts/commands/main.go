// Command commands writes the commands and flags that this version of the CLI takes, as JSON. With the argument compare
// it reads what another version wrote, lists what that one took and this one doesn't, and exits with 1 if it finds any.
// scripts/detect-breaking-changes runs both.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-cli/v2/pkg/cmd"
	"github.com/urfave/cli/v3"
)

type flag struct {
	Hidden bool
	Takes  string
}

type command struct {
	Hidden bool
	// Each flag, by each of its names.
	Flags map[string]flag
	// The names of each flag that a call can't leave out.
	Required [][]string
}

// add puts a command and those under it in all, once under each of its names.
func add(all map[string]command, path string, c *cli.Command, hidden bool) {
	this := command{Hidden: hidden || c.Hidden, Flags: map[string]flag{}}
	for _, f := range c.Flags {
		visible, ok := f.(cli.VisibleFlag)
		for _, name := range f.Names() {
			this.Flags[name] = flag{Hidden: ok && !visible.IsVisible(), Takes: takes(f)}
		}
		required := false
		if f, ok := f.(cli.RequiredFlag); ok {
			required = f.IsRequired()
		}
		// An API parameter that can come on stdin too.
		if f, ok := f.(interface{ IsRequiredAsFlagOrStdin() bool }); ok {
			required = required || f.IsRequiredAsFlagOrStdin()
		}
		if required {
			this.Required = append(this.Required, f.Names())
		}
	}
	all[path] = this
	for _, child := range c.Commands {
		for _, name := range child.Names() {
			add(all, path+" "+name, child, this.Hidden)
		}
	}
}

const (
	nothing  = "no value"
	anything = "any value"
	listOf   = "a list of "
)

// takes says what value follows a flag.
func takes(f cli.Flag) string {
	documented, ok := f.(cli.DocGenerationFlag)
	switch {
	case !ok:
		return anything
	case !documented.TakesValue():
		return nothing
	case documented.TypeName() == "":
		return anything
	}
	if list, ok := f.(cli.DocGenerationMultiValueFlag); ok && list.IsMultiValueFlag() {
		return listOf + documented.TypeName()
	}
	return documented.TypeName()
}

// fits reports whether a flag that takes now works with every value that one that takes before worked with.
func fits(before, now string) bool {
	if before == now {
		return true
	}
	if before == nothing || now == nothing {
		return false
	}
	if before == anything || now == anything {
		return true
	}
	if strings.HasPrefix(before, listOf) && !strings.HasPrefix(now, listOf) {
		return false
	}
	before, now = strings.TrimPrefix(before, listOf), strings.TrimPrefix(now, listOf)
	return before == now || now == "any" || now == "string" || before == "int" && now == "float"
}

// find returns what a flag of a command takes. A command also takes the flags of those above it.
func find(all map[string]command, path, name string) (string, bool) {
	for {
		if f, ok := all[path].Flags[name]; ok {
			return f.Takes, true
		}
		last := strings.LastIndex(path, " ")
		if last < 0 {
			return "", false
		}
		path = path[:last]
	}
}

func dashed(name string) string {
	if len(name) == 1 {
		return "-" + name
	}
	return "--" + name
}

func changes(before, now map[string]command) []string {
	var found []string
	for _, path := range slices.Sorted(maps.Keys(before)) {
		old := before[path]
		parent := path[:max(strings.LastIndex(path, " "), 0)]
		if _, ok := now[parent]; old.Hidden || (parent != "" && !ok) {
			continue // a command that went with the one above it is listed there
		}
		current, ok := now[path]
		if !ok {
			found = append(found, path+" is gone")
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(old.Flags)) {
			before := old.Flags[name]
			takes, ok := find(now, path, name)
			switch {
			case before.Hidden:
			case !ok:
				found = append(found, fmt.Sprintf("%s no longer takes %s", path, dashed(name)))
			case !fits(before.Takes, takes):
				found = append(found, fmt.Sprintf("%s %s takes %s, not %s", path, dashed(name), takes, before.Takes))
			}
		}
		for _, names := range current.Required {
			if !slices.ContainsFunc(old.Required, func(was []string) bool {
				return slices.ContainsFunc(names, func(name string) bool { return slices.Contains(was, name) })
			}) {
				found = append(found, fmt.Sprintf("%s now needs %s", path, dashed(names[0])))
			}
		}
	}
	return found
}

func main() {
	now := map[string]command{}
	add(now, cmd.Command.Name, cmd.Command, false)
	if len(os.Args) < 2 {
		if err := json.NewEncoder(os.Stdout).Encode(now); err != nil {
			log.Fatal(err)
		}
		return
	}
	before := map[string]command{}
	if err := json.NewDecoder(os.Stdin).Decode(&before); err != nil {
		log.Fatal(err)
	}
	found := changes(before, now)
	if len(found) == 0 {
		return
	}
	fmt.Println("Some calls that worked with the earlier version would fail now:")
	for _, change := range found {
		fmt.Println("  " + change)
	}
	fmt.Println("Keep the old name or flag as an alias. If you meant the break, ask a maintainer to accept it.")
	os.Exit(1)
}
