package cmd

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-cli/v2/internal/apiquery"
	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var betaOrganizationClaudeTagBundlesCreate = cli.Command{
	Name:    "create",
	Usage:   "Create a Bundle. The new Bundle grants nothing and is not attached to anything.\nTwo Bundles can have the same `display_name`, so sending the request again\ncreates a second Bundle. After a timeout or a 5xx error, wait briefly, then list\nthe Bundles before you send the request again. The request returns 400 if the\norganization already has 400 or more Bundles.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "display-name",
			Usage:    "The Bundle's name: a single line of up to 200 bytes (UTF-8) that is not blank. Another Bundle can have the same name.",
			Required: true,
			BodyPath: "display_name",
		},
		&requestflag.Flag[*string]{
			Name:     "description",
			Usage:    "What the Bundle is for, up to 2,000 bytes (UTF-8). Leading and trailing white space is removed. If null or blank, the Bundle has no description.",
			BodyPath: "description",
		},
		&requestflag.Flag[*string]{
			Name:     "instructions",
			Usage:    "Instructions for Claude, up to 10,000 bytes (UTF-8), added to the instructions of every session that can use the Bundle. If null or empty, the Bundle has no instructions.",
			BodyPath: "instructions",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesCreate,
	HideHelpCommand: true,
}

var betaOrganizationClaudeTagBundlesRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get one Bundle. What the Bundle grants is not returned. Get Bundle Plugins, Get\nBundle Repositories, List Bundle Credentials, and List Bundle Domains return its\nPlugins, repositories, credentials (without any secret), and domains.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:        "bundle-id",
			Usage:       "The Bundle's identifier, starting with `capp_`.",
			Required:    true,
			PathParam:   "bundle_id",
			DataAliases: []string{"id"},
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesRetrieve,
	HideHelpCommand: true,
}

var betaOrganizationClaudeTagBundlesUpdate = cli.Command{
	Name:    "update",
	Usage:   "Change a Bundle's name, description, or instructions. The update is partial: a\nfield left out is unchanged. To clear `description` or `instructions`, send null\nor an empty string. The later of two updates wins. Sessions that start after the\nchange use the new instructions; sessions already running keep the ones they\nstarted with. Some Bundles are managed in claude.ai, and an update of one\nreturns 400.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:        "bundle-id",
			Usage:       "The Bundle's identifier, starting with `capp_`.",
			Required:    true,
			PathParam:   "bundle_id",
			DataAliases: []string{"id"},
		},
		&requestflag.Flag[*string]{
			Name:     "description",
			Usage:    "What the Bundle is for, up to 2,000 bytes (UTF-8). Leading and trailing white space is removed. Null or blank clears it.",
			BodyPath: "description",
		},
		&requestflag.Flag[string]{
			Name:     "display-name",
			Usage:    "The Bundle's name: a single line of up to 200 bytes (UTF-8) that is not blank. Another Bundle can have the same name.",
			BodyPath: "display_name",
		},
		&requestflag.Flag[*string]{
			Name:     "instructions",
			Usage:    "Instructions for Claude, up to 10,000 bytes (UTF-8), added to the instructions of every session that can use the Bundle. Null or an empty string clears them.",
			BodyPath: "instructions",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesUpdate,
	HideHelpCommand: true,
}

var betaOrganizationClaudeTagBundlesList = cli.Command{
	Name:    "list",
	Usage:   "List the organization's Bundles, newest first by `created_at`. A Bundle that\nClaude Tag manages for itself is not listed.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Number of items to return per page, between 1 and 100. Defaults to 20.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "page",
			Usage:     "Opaque cursor from a previous response's `next_page`.",
			QueryPath: "page",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesList,
	HideHelpCommand: true,
}

func handleBetaOrganizationClaudeTagBundlesCreate(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatBrackets,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := anthropic.BetaOrganizationClaudeTagBundleNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.New(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "beta:organization:claude-tag:bundles create",
		Transform:      transform,
	})
}

func handleBetaOrganizationClaudeTagBundlesRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("bundle-id") && len(unusedArgs) > 0 {
		cmd.Set("bundle-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatBrackets,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := anthropic.BetaOrganizationClaudeTagBundleGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Get(
		ctx,
		cmd.Value("bundle-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := "explore"
	explicitFormat := cmd.Root().IsSet("format")
	if explicitFormat {
		format = cmd.Root().String("format")
	}
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "beta:organization:claude-tag:bundles retrieve",
		Transform:      transform,
	})
}

func handleBetaOrganizationClaudeTagBundlesUpdate(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("bundle-id") && len(unusedArgs) > 0 {
		cmd.Set("bundle-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatBrackets,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := anthropic.BetaOrganizationClaudeTagBundleUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Update(
		ctx,
		cmd.Value("bundle-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "beta:organization:claude-tag:bundles update",
		Transform:      transform,
	})
}

func handleBetaOrganizationClaudeTagBundlesList(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatBrackets,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := anthropic.BetaOrganizationClaudeTagBundleListParams{}

	format := "explore"
	explicitFormat := cmd.Root().IsSet("format")
	if explicitFormat {
		format = cmd.Root().String("format")
	}
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Beta.Organization.ClaudeTag.Bundles.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "beta:organization:claude-tag:bundles list",
			Transform:      transform,
		})
	} else {
		iter := client.Beta.Organization.ClaudeTag.Bundles.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "beta:organization:claude-tag:bundles list",
			Transform:      transform,
		})
	}
}
