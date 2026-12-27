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

var betaOrganizationAppsProjectsTagsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Retrieve a project's tags.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "claude-project-id",
			Usage:     "ID of the project. Treat it as an opaque string. These endpoints don't list projects. To get the ID, see [Find a project's ID](/docs/en/manage-claude/project-tags#find-a-projects-id).",
			Required:  true,
			PathParam: "claude_project_id",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `ce-project-tags-2026-10-09` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationAppsProjectsTagsRetrieve,
	HideHelpCommand: true,
}

var betaOrganizationAppsProjectsTagsUpdate = cli.Command{
	Name:    "update",
	Usage:   "Set or remove a project's tags, merging the changes into the tags it has. Values\nfor keys you don't name are kept.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "claude-project-id",
			Usage:     "ID of the project. Treat it as an opaque string. These endpoints don't list projects. To get the ID, see [Find a project's ID](/docs/en/manage-claude/project-tags#find-a-projects-id).",
			Required:  true,
			PathParam: "claude_project_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "tags",
			Usage:    "Changes to merge into the project's tags, at most 64 tag keys. Each name must match a tag key's `key` exactly, including letter case. A string of 1 to 256 characters sets or replaces the tag key's value, and `null` removes it. Tag keys that you don't name keep their values, and `{}` changes nothing.",
			Required: true,
			BodyPath: "tags",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `ce-project-tags-2026-10-09` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationAppsProjectsTagsUpdate,
	HideHelpCommand: true,
}

func handleBetaOrganizationAppsProjectsTagsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("claude-project-id") && len(unusedArgs) > 0 {
		cmd.Set("claude-project-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationAppProjectTagGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.Apps.Projects.Tags.Get(
		ctx,
		cmd.Value("claude-project-id").(string),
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
		Title:          "beta:organization:apps:projects:tags retrieve",
		Transform:      transform,
	})
}

func handleBetaOrganizationAppsProjectsTagsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("claude-project-id") && len(unusedArgs) > 0 {
		cmd.Set("claude-project-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationAppProjectTagUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.Apps.Projects.Tags.Update(
		ctx,
		cmd.Value("claude-project-id").(string),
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
		Title:          "beta:organization:apps:projects:tags update",
		Transform:      transform,
	})
}
