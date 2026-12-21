package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-cli/v2/internal/termsafe"
	"github.com/anthropics/anthropic-cli/v2/pkg/cmd"
	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

func main() {
	app := cmd.Command

	if slices.Contains(os.Args, "__complete") {
		prepareForAutocomplete(app)
	} else {
		os.Args = cmd.NormalizeArgs(app, os.Args)
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		// Elsewhere SIGPIPE has ended the program by now, but Windows has no such signal.
		if cmd.IsStdoutClosed(err) {
			return
		}

		exitCode := 1

		// Check if error has a custom exit code
		if exitErr, ok := err.(cli.ExitCoder); ok {
			exitCode = exitErr.ExitCode()
		}

		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			json := gjson.Parse(apierr.RawJSON())
			reason := fmt.Sprintf("%d %s", apierr.Response.StatusCode, http.StatusText(apierr.Response.StatusCode))
			// An error event in a stream comes with the response that started the stream.
			if apierr.Response.StatusCode < 400 {
				reason = fmt.Sprintf("%s: %s", json.Get("error.type"), json.Get("error.message"))
			}
			summary := fmt.Sprintf("%s %q: %s", apierr.Request.Method, apierr.Request.URL, reason)
			fmt.Fprintf(termsafe.Stderr, "%s\n", strings.Replace(err.Error(), apierr.Error(), summary, 1))
			transform := app.String("transform-error")
			if !json.Get(transform).Exists() {
				transform = "" // Show the whole error instead.
			}
			format := app.String("format-error")
			show_err := cmd.ShowJSON(json, cmd.ShowJSONOpts{
				ExplicitFormat: app.IsSet("format-error"),
				Format:         format,
				RawOutput:      app.Bool("raw-output"),
				Stdout:         os.Stderr,
				Title:          "Error",
				Transform:      transform,
			})
			if show_err != nil {
				// Just print the original error:
				fmt.Fprintf(termsafe.Stderr, "%s\n", err.Error())
			}
		} else {
			if cmd.CommandErrorBuffer.Len() > 0 {
				termsafe.Stderr.Write(cmd.CommandErrorBuffer.Bytes())
			} else {
				fmt.Fprintf(termsafe.Stderr, "%s\n", err.Error())
			}
		}
		os.Exit(exitCode)
	}
}

func prepareForAutocomplete(cmd *cli.Command) {
	// urfave/cli does not handle flag completions and will print an error if we inspect a command with invalid flags.
	// This skips that sort of validation
	cmd.SkipFlagParsing = true
	for _, child := range cmd.Commands {
		prepareForAutocomplete(child)
	}
}
