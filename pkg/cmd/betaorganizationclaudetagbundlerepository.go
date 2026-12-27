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

var betaOrganizationClaudeTagBundlesRepositoriesRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get the GitHub repositories a Bundle grants Claude write access or read-only\naccess to, by their current names. Access to a personal account's repositories\nand access that Claude's GitHub App cannot use now are not returned.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bundle-id",
			Usage:     "The Bundle's identifier, starting with `capp_`.",
			Required:  true,
			PathParam: "bundle_id",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesRepositoriesRetrieve,
	HideHelpCommand: true,
}

var betaOrganizationClaudeTagBundlesRepositoriesUpdate = cli.Command{
	Name:    "update",
	Usage:   "Replace the GitHub repositories a Bundle grants Claude write access or read-only\naccess to. A list left out is unchanged, and null or an empty list clears it. To\nmove a repository from one list to the other, send both lists. An entry the list\ndoes not hold must be available to the organization. Access that a read does not\nreturn is left as it is, except that adding `owner/*` removes access to a\nrepository that Claude's GitHub App no longer reaches in that GitHub\norganization. The later of two updates wins. Some Bundles are managed in\nclaude.ai, and an update of one returns 400.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bundle-id",
			Usage:     "The Bundle's identifier, starting with `capp_`.",
			Required:  true,
			PathParam: "bundle_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "read-only-repository",
			Usage:    "The whole list of repositories with read-only access. Each entry the update adds has the form `owner/repo`. Order and letter case are ignored. At most 1,000 distinct entries when the update adds one. Null or an empty list clears it.",
			BodyPath: "read_only_repositories",
			Nullable: true,
		},
		&requestflag.Flag[[]string]{
			Name:     "repository",
			Usage:    "The whole list, in the forms a read returns. Order and letter case are ignored. At most 1,000 distinct entries when the update adds one. Null or an empty list clears it.",
			BodyPath: "repositories",
			Nullable: true,
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesRepositoriesUpdate,
	HideHelpCommand: true,
}

func handleBetaOrganizationClaudeTagBundlesRepositoriesRetrieve(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaOrganizationClaudeTagBundleRepositoryGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Repositories.Get(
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
		Title:          "beta:organization:claude-tag:bundles:repositories retrieve",
		Transform:      transform,
	})
}

func handleBetaOrganizationClaudeTagBundlesRepositoriesUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaOrganizationClaudeTagBundleRepositoryUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Repositories.Update(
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
		Title:          "beta:organization:claude-tag:bundles:repositories update",
		Transform:      transform,
	})
}
