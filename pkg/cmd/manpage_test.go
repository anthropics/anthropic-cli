package cmd

import (
	"context"
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestManpageShowsDefaultsButNotTheEnvironment(t *testing.T) {
	t.Setenv("TEST_GLOBAL_FLAG", "fake-secret")
	root := &cli.Command{
		Name:  "cli",
		Flags: []cli.Flag{&requestflag.Flag[string]{Name: "global-flag", Sources: cli.EnvVars("TEST_GLOBAL_FLAG")}},
		Commands: []*cli.Command{{
			Name:   "logout",
			Flags:  []cli.Flag{&cli.StringFlag{Name: "own-flag", Value: "own-default"}},
			Action: func(context.Context, *cli.Command) error { return nil },
		}},
	}
	require.NoError(t, root.Run(t.Context(), []string{"cli", "logout"}))

	manpage := renderManpage(root)

	assert.Contains(t, manpage, "--global-flag")
	assert.Contains(t, manpage, "own-default")
	assert.NotContains(t, manpage, "fake-secret")
}
