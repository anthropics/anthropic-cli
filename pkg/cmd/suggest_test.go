package cmd

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestSuggestCommand(t *testing.T) {
	tests := []struct {
		name     string
		provided string
		want     string
	}{
		{"subcommand of one command", "login", "No help topic for 'login'. Did you mean 'app auth login'?"},
		{"subcommand of several commands", "list", "No help topic for 'list'. Did you mean 'app organization'?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &cli.Command{
				Name:    "app",
				Suggest: true,
				Commands: []*cli.Command{
					{Name: "auth", Commands: []*cli.Command{{Name: "login"}}},
					{Name: "files", Commands: []*cli.Command{{Name: "list"}}},
					{Name: "organization", Commands: []*cli.Command{{Name: "list"}}},
				},
				ExitErrHandler: func(context.Context, *cli.Command, error) {},
			}
			assert.EqualError(t, app.Run(context.Background(), []string{"app", tt.provided}), tt.want)
		})
	}
}
