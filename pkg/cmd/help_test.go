package cmd

import (
	"context"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestCommandHelpListsGlobalFlags(t *testing.T) {
	root, stdout := newHelpTestCommand(t)

	require.NoError(t, root.Run(t.Context(), []string{"cli", "logout", "--help"}))

	assert.Contains(t, stdout.String(), "--global-flag")
}

func TestCommandHelpListsAGlobalFlagThatAHiddenFlagRedefines(t *testing.T) {
	root, stdout := newHelpTestCommand(t)
	root.Command("logout").Flags = []cli.Flag{&cli.StringFlag{Name: "global-flag", Hidden: true}}

	require.NoError(t, root.Run(t.Context(), []string{"cli", "logout", "--help"}))

	assert.Contains(t, stdout.String(), "--global-flag")
}

func TestHideHelpCommandAlsoHidesGlobalFlags(t *testing.T) {
	root, stdout := newHelpTestCommand(t)
	root.Command("logout").HideHelpCommand = true

	require.NoError(t, root.Run(t.Context(), []string{"cli", "logout", "--help"}))

	assert.Contains(t, stdout.String(), "--own-flag")
	assert.NotContains(t, stdout.String(), "--global-flag")
}

func TestHelpArgumentShowsHelpInsteadOfRunningTheCommand(t *testing.T) {
	root, stdout := newHelpTestCommand(t)

	require.NoError(t, root.Run(t.Context(), []string{"cli", "logout", "help"}))

	assert.Contains(t, stdout.String(), "--own-flag")
}

func TestUsageErrorLeavesStdoutEmpty(t *testing.T) {
	root, stdout := newHelpTestCommand(t)

	require.Error(t, root.Run(t.Context(), []string{"cli", "logout", "--unknown"}))

	assert.Empty(t, stdout.String())
}

func newHelpTestCommand(t *testing.T) (*cli.Command, *strings.Builder) {
	CommandErrorBuffer.Reset()
	t.Cleanup(CommandErrorBuffer.Reset)
	var stdout strings.Builder
	return &cli.Command{
		Name:            "cli",
		Writer:          &stdout,
		ErrWriter:       &CommandErrorBuffer,
		HideHelpCommand: Command.HideHelpCommand,
		Flags:           []cli.Flag{&requestflag.Flag[string]{Name: "global-flag"}},
		Commands: []*cli.Command{{
			Name:   "logout",
			Flags:  []cli.Flag{&cli.StringFlag{Name: "own-flag", Value: "own-default"}},
			Action: func(context.Context, *cli.Command) error { return nil },
		}},
	}, &stdout
}
