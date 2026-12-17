package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func listed(flags []cli.Flag, commands ...*cli.Command) map[string]command {
	all := map[string]command{}
	add(all, "app", &cli.Command{Flags: flags, Commands: commands}, false)
	return all
}

func TestChanges(t *testing.T) {
	owner := &cli.StringFlag{Name: "owner", Aliases: []string{"o"}}
	limit := &cli.IntFlag{Name: "limit"}
	tag := &cli.StringSliceFlag{Name: "tag"}
	old := &cli.StringFlag{Name: "old", Hidden: true}
	before := listed(nil,
		&cli.Command{
			Name:     "cards",
			Aliases:  []string{"card"},
			Flags:    []cli.Flag{owner, limit, tag, old},
			Commands: []*cli.Command{{Name: "create"}},
		},
		&cli.Command{Name: "debug", Hidden: true},
	)

	for name, test := range map[string]struct {
		rootFlags []cli.Flag
		now       *cli.Command
		want      []string
	}{
		"what fits the old calls": {
			rootFlags: []cli.Flag{owner},
			now: &cli.Command{
				Name:    "cards",
				Aliases: []string{"card", "c"},
				Flags: []cli.Flag{
					&cli.FloatFlag{Name: "limit", Hidden: true}, tag, &cli.BoolFlag{Name: "all"},
				},
				Commands: []*cli.Command{{Name: "create", Hidden: true}, {Name: "list"}},
			},
		},
		"a command that is gone, with what was under it": {
			now:  &cli.Command{Name: "charges"},
			want: []string{"app card is gone", "app cards is gone"},
		},
		"flags that changed": {
			now: &cli.Command{
				Name:    "cards",
				Aliases: []string{"card"},
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "owner", Required: true},
					&cli.BoolFlag{Name: "limit"},
					&cli.StringFlag{Name: "tag"},
					&cli.StringFlag{Name: "page", Required: true},
				},
				Commands: []*cli.Command{{Name: "create"}},
			},
			want: []string{
				"app card --limit takes no value, not int",
				"app card no longer takes -o",
				"app card --tag takes string, not a list of string",
				"app card now needs --owner",
				"app card now needs --page",
				"app cards --limit takes no value, not int",
				"app cards no longer takes -o",
				"app cards --tag takes string, not a list of string",
				"app cards now needs --owner",
				"app cards now needs --page",
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.want, changes(before, listed(test.rootFlags, test.now)))
		})
	}
}
