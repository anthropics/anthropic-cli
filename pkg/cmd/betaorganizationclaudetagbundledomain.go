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

var betaOrganizationClaudeTagBundlesDomainsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Allow or block requests in the sessions that can use a Bundle. In an\nAnthropic-hosted environment, this does not apply to Claude's fetch tool or to\nAPI requests and Git operations on GitHub. A Bundle attached closer to the\nchannel can override a block. Allowing a named host covers only `GET`, `HEAD`,\nand `OPTIONS` by default and stops other methods that only the environment\nallowed. The request can be sent again after a timeout or a 5xx: it returns 409\nif the Bundle Domain was stored.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bundle-id",
			Usage:     "The Bundle's identifier, starting with `capp_`.",
			Required:  true,
			PathParam: "bundle_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "action",
			Usage:    "What happens to those requests.",
			Required: true,
			BodyPath: "action",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "match",
			Usage:    "The requests to cover.",
			Required: true,
			BodyPath: "match",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesDomainsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"action": {
		&requestflag.InnerFlag[string]{
			Name:       "action.type",
			Usage:      `Allowed values: "allow", "block".`,
			InnerField: "type",
		},
	},
	"match": {
		&requestflag.InnerFlag[[]string]{
			Name:       "match.hosts",
			Usage:      "The hosts. An entry is a hostname, or `*.` followed by a domain. `*.example.com` does not cover `example.com` itself. To allow every host, send `[\"*\"]`. You cannot use `*` in a block or with other hosts.",
			InnerField: "hosts",
		},
		&requestflag.InnerFlag[any]{
			Name:       "match.methods",
			Usage:      "The HTTP methods. Null covers every method, including `POST` and `DELETE`. Defaults to `GET`, `HEAD`, and `OPTIONS` for an allow and to every method for a block.",
			InnerField: "methods",
		},
		&requestflag.InnerFlag[any]{
			Name:       "match.path-patterns",
			Usage:      "RE2 regular expressions for the paths. A pattern can match anywhere in the path. Null, the default, covers every path.",
			InnerField: "path_patterns",
		},
		&requestflag.InnerFlag[any]{
			Name:       "match.ports",
			Usage:      "The port numbers. Defaults to `[443]` for an allow, and to null, which covers every port, for a block. It cannot be null for an allow.",
			InnerField: "ports",
		},
	},
})

var betaOrganizationClaudeTagBundlesDomainsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get one Bundle Domain.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bundle-id",
			Usage:     "The Bundle's identifier, starting with `capp_`.",
			Required:  true,
			PathParam: "bundle_id",
		},
		&requestflag.Flag[string]{
			Name:        "domain-id",
			Usage:       "The Bundle Domain's identifier, starting with `apr_`.",
			Required:    true,
			PathParam:   "domain_id",
			DataAliases: []string{"id"},
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesDomainsRetrieve,
	HideHelpCommand: true,
}

var betaOrganizationClaudeTagBundlesDomainsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:    "update",
	Usage:   "Change a Bundle Domain. It keeps its identifier. A field left out is unchanged,\nalso inside `match`. A change of `action` must also send `ports`, `methods`, and\n`path_patterns`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bundle-id",
			Usage:     "The Bundle's identifier, starting with `capp_`.",
			Required:  true,
			PathParam: "bundle_id",
		},
		&requestflag.Flag[string]{
			Name:        "domain-id",
			Usage:       "The Bundle Domain's identifier, starting with `apr_`.",
			Required:    true,
			PathParam:   "domain_id",
			DataAliases: []string{"id"},
		},
		&requestflag.Flag[map[string]any]{
			Name:     "action",
			Usage:    "What happens to those requests.",
			BodyPath: "action",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "match",
			Usage:    "The requests to cover.",
			BodyPath: "match",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesDomainsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"action": {
		&requestflag.InnerFlag[string]{
			Name:       "action.type",
			Usage:      `Allowed values: "allow", "block".`,
			InnerField: "type",
		},
	},
	"match": {
		&requestflag.InnerFlag[[]string]{
			Name:       "match.hosts",
			Usage:      "The hosts, as the whole list. An entry is a hostname, or `*.` followed by a domain. `*.example.com` does not cover `example.com` itself. To allow every host, send `[\"*\"]`. You cannot use `*` in a block or with other hosts.",
			InnerField: "hosts",
		},
		&requestflag.InnerFlag[any]{
			Name:       "match.methods",
			Usage:      "The HTTP methods, as the whole list. Null covers every method, including `POST` and `DELETE`.",
			InnerField: "methods",
		},
		&requestflag.InnerFlag[any]{
			Name:       "match.path-patterns",
			Usage:      "RE2 regular expressions for the paths, as the whole list. A pattern can match anywhere in the path. Null covers every path.",
			InnerField: "path_patterns",
		},
		&requestflag.InnerFlag[any]{
			Name:       "match.ports",
			Usage:      "The port numbers, as the whole list. Null covers every port. It cannot be null for an allow.",
			InnerField: "ports",
		},
	},
})

var betaOrganizationClaudeTagBundlesDomainsList = cli.Command{
	Name:    "list",
	Usage:   "List the hosts that a Bundle allows or blocks, newest first by `created_at`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bundle-id",
			Usage:     "The Bundle's identifier, starting with `capp_`.",
			Required:  true,
			PathParam: "bundle_id",
		},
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
	Action:          handleBetaOrganizationClaudeTagBundlesDomainsList,
	HideHelpCommand: true,
}

var betaOrganizationClaudeTagBundlesDomainsDelete = cli.Command{
	Name:    "delete",
	Usage:   "Delete a Bundle Domain. Requests that it allowed or blocked are then decided by\nwhat else covers them.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bundle-id",
			Usage:     "The Bundle's identifier, starting with `capp_`.",
			Required:  true,
			PathParam: "bundle_id",
		},
		&requestflag.Flag[string]{
			Name:        "domain-id",
			Usage:       "The Bundle Domain's identifier, starting with `apr_`.",
			Required:    true,
			PathParam:   "domain_id",
			DataAliases: []string{"id"},
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesDomainsDelete,
	HideHelpCommand: true,
}

func handleBetaOrganizationClaudeTagBundlesDomainsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaOrganizationClaudeTagBundleDomainNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Domains.New(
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
		Title:          "beta:organization:claude-tag:bundles:domains create",
		Transform:      transform,
	})
}

func handleBetaOrganizationClaudeTagBundlesDomainsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("domain-id") && len(unusedArgs) > 0 {
		cmd.Set("domain-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationClaudeTagBundleDomainGetParams{
		BundleID: cmd.Value("bundle-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Domains.Get(
		ctx,
		cmd.Value("domain-id").(string),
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
		Title:          "beta:organization:claude-tag:bundles:domains retrieve",
		Transform:      transform,
	})
}

func handleBetaOrganizationClaudeTagBundlesDomainsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("domain-id") && len(unusedArgs) > 0 {
		cmd.Set("domain-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationClaudeTagBundleDomainUpdateParams{
		BundleID: cmd.Value("bundle-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Domains.Update(
		ctx,
		cmd.Value("domain-id").(string),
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
		Title:          "beta:organization:claude-tag:bundles:domains update",
		Transform:      transform,
	})
}

func handleBetaOrganizationClaudeTagBundlesDomainsList(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaOrganizationClaudeTagBundleDomainListParams{}

	format := "explore"
	explicitFormat := cmd.Root().IsSet("format")
	if explicitFormat {
		format = cmd.Root().String("format")
	}
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Beta.Organization.ClaudeTag.Bundles.Domains.List(
			ctx,
			cmd.Value("bundle-id").(string),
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
			Title:          "beta:organization:claude-tag:bundles:domains list",
			Transform:      transform,
		})
	} else {
		iter := client.Beta.Organization.ClaudeTag.Bundles.Domains.ListAutoPaging(
			ctx,
			cmd.Value("bundle-id").(string),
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
			Title:          "beta:organization:claude-tag:bundles:domains list",
			Transform:      transform,
		})
	}
}

func handleBetaOrganizationClaudeTagBundlesDomainsDelete(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("domain-id") && len(unusedArgs) > 0 {
		cmd.Set("domain-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationClaudeTagBundleDomainDeleteParams{
		BundleID: cmd.Value("bundle-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Domains.Delete(
		ctx,
		cmd.Value("domain-id").(string),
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
		Title:          "beta:organization:claude-tag:bundles:domains delete",
		Transform:      transform,
	})
}
