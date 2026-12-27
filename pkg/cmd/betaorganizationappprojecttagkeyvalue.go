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

var betaOrganizationAppsProjectTagKeysValuesCreate = cli.Command{
	Name:    "create",
	Usage:   "Add a value to a tag key's list. A value that's already on the list is returned\nunchanged. If it's archived, it stays archived, so check `archived_at` in the\nresponse.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "project-tag-key-id",
			Usage:     "ID of the tag key (prefixed `tkey_`).",
			Required:  true,
			PathParam: "project_tag_key_id",
		},
		&requestflag.Flag[string]{
			Name:     "value",
			Usage:    "The value to add, 1 to 256 characters. A value that's already on the list, compared exactly and case-sensitively, is returned unchanged. If it's archived, it stays archived, so check `archived_at` in the response.",
			Required: true,
			BodyPath: "value",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `ce-project-tags-2026-10-09` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationAppsProjectTagKeysValuesCreate,
	HideHelpCommand: true,
}

var betaOrganizationAppsProjectTagKeysValuesList = cli.Command{
	Name:    "list",
	Usage:   "List the values on a tag key's list, ordered by their lower-case form.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "project-tag-key-id",
			Usage:     "ID of the tag key (prefixed `tkey_`).",
			Required:  true,
			PathParam: "project_tag_key_id",
		},
		&requestflag.Flag[bool]{
			Name:      "include-archived",
			Usage:     "Whether to include archived values. Defaults to `false`.",
			Default:   false,
			QueryPath: "include_archived",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Number of items to return per page.\n\nDefaults to `20`. Ranges from `1` to `100`.",
			Default:   20,
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "page",
			Usage:     "Cursor from the previous response's `next_page`. Send it with the same `include_archived` and `prefix` as that request. Otherwise, the request returns `400`.",
			QueryPath: "page",
		},
		&requestflag.Flag[string]{
			Name:      "prefix",
			Usage:     "Only return values that begin with this text, ignoring letter case. Must be 1 to 256 characters.",
			QueryPath: "prefix",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `ce-project-tags-2026-10-09` in this header.",
			HeaderPath: "anthropic-beta",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleBetaOrganizationAppsProjectTagKeysValuesList,
	HideHelpCommand: true,
}

func handleBetaOrganizationAppsProjectTagKeysValuesCreate(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("project-tag-key-id") && len(unusedArgs) > 0 {
		cmd.Set("project-tag-key-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationAppProjectTagKeyValueNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.Apps.ProjectTagKeys.Values.New(
		ctx,
		cmd.Value("project-tag-key-id").(string),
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
		Title:          "beta:organization:apps:project-tag-keys:values create",
		Transform:      transform,
	})
}

func handleBetaOrganizationAppsProjectTagKeysValuesList(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("project-tag-key-id") && len(unusedArgs) > 0 {
		cmd.Set("project-tag-key-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationAppProjectTagKeyValueListParams{}

	format := "explore"
	explicitFormat := cmd.Root().IsSet("format")
	if explicitFormat {
		format = cmd.Root().String("format")
	}
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Beta.Organization.Apps.ProjectTagKeys.Values.List(
			ctx,
			cmd.Value("project-tag-key-id").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "beta:organization:apps:project-tag-keys:values list",
			Transform:      transform,
		})
	} else {
		iter := client.Beta.Organization.Apps.ProjectTagKeys.Values.ListAutoPaging(
			ctx,
			cmd.Value("project-tag-key-id").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "beta:organization:apps:project-tag-keys:values list",
			Transform:      transform,
		})
	}
}
