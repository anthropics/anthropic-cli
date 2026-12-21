package cmd

import (
	"context"
	"fmt"
	"io"
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

type parsedDelete struct {
	args, id, key string
	dryRun        bool
}

func TestNormalizeArgs(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want parsedDelete
	}{
		{"skips an empty argument", []string{"a", "", "--dry-run"}, parsedDelete{args: "[a]", dryRun: true}},
		{"keeps an empty flag value", []string{"--id", "", "a"}, parsedDelete{args: "[a]"}},
		{"trims arguments", []string{" a\r", "--id=b "}, parsedDelete{args: "[a]", id: "b"}},
		{"keeps spaces in a separate flag value", []string{"--id", " b "}, parsedDelete{args: "[]", id: " b "}},
		{"gives the next argument to a flag that ends in =", []string{"--id=", "b"}, parsedDelete{args: "[]", id: "b"}},
		{"keeps what follows --", []string{"--", " a", "--dry-run"}, parsedDelete{args: "[ a --dry-run]"}},
		{"keeps what follows a negative number", []string{"-1", " a"}, parsedDelete{args: "[-1  a]"}},
		{"stops at -", []string{"-", "a"}, parsedDelete{args: "[-]"}},
		{"ignores --version", []string{"--version", "a"}, parsedDelete{args: "[a]"}},
		{"takes a global flag after the command", []string{"--key", " k"}, parsedDelete{args: "[]", key: " k"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDelete(t, tt.args...)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNormalizeArgsBeforeTheCommand(t *testing.T) {
	root := &cli.Command{Commands: []*cli.Command{{Name: "delete"}}}

	assert.Equal(t, []string{"cli", "--version"}, NormalizeArgs(root, []string{"cli", "--version"}))
	assert.Equal(t, []string{"cli", "--", "delete", "a"}, NormalizeArgs(root, []string{"cli", "--", "delete", " a"}))
}

func TestNormalizeArgsKeepsUsageErrors(t *testing.T) {
	for _, arg := range []string{"--id=", "--version=latest", "--unknown"} {
		t.Run(arg, func(t *testing.T) {
			_, err := parseDelete(t, arg)

			assert.Error(t, err)
		})
	}
}

func parseDelete(t *testing.T, args ...string) (parsed parsedDelete, err error) {
	t.Helper()

	root := &cli.Command{
		Version:   "1.0.0",
		Writer:    io.Discard,
		ErrWriter: io.Discard,
		Flags:     []cli.Flag{&requestflag.Flag[string]{Name: "key"}},
		Commands: []*cli.Command{{
			Name:  "delete",
			Flags: []cli.Flag{&requestflag.Flag[string]{Name: "id"}, &cli.BoolFlag{Name: "dry-run"}},
			Action: func(_ context.Context, cmd *cli.Command) error {
				parsed = parsedDelete{fmt.Sprint(cmd.Args().Slice()), cmd.String("id"), cmd.String("key"), cmd.Bool("dry-run")}
				return nil
			},
		}},
	}
	err = root.Run(t.Context(), NormalizeArgs(root, append([]string{"cli", "delete"}, args...)))
	return parsed, err
}
