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

var betaOrganizationClaudeTagBundlesCredentialsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Add a credential to a Bundle. Sessions that use the Bundle can then reach the\ncredential's hosts and paths with any HTTP method. Claude Tag adds the\ncredential to those requests. In an Anthropic-hosted environment, this does not\napply to Claude's fetch tool or to API requests and Git operations on GitHub.\nThe secret is not tried against the service, and no response returns it. The\nrequest can be sent again after a timeout or a 5xx: it returns 409 if the\ncredential was stored.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bundle-id",
			Usage:     "The Bundle's identifier, starting with `capp_`.",
			Required:  true,
			PathParam: "bundle_id",
		},
		&requestflag.Flag[[]string]{
			Name:     "allowed-host",
			Usage:    "The hosts to send the credential to. 1 to 100 entries. An entry is a hostname, or `*.` followed by a domain.",
			Required: true,
			BodyPath: "allowed_hosts",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "auth",
			Usage:    "How the credential authenticates.",
			Required: true,
			BodyPath: "auth",
		},
		&requestflag.Flag[string]{
			Name:     "display-name",
			Usage:    "A single-line name, up to 255 characters.",
			Required: true,
			BodyPath: "display_name",
		},
		&requestflag.Flag[[]string]{
			Name:     "path-prefix",
			Usage:    "The starts of the paths to send the credential to. Up to 8 entries of up to 128 bytes, each starting with `/`. Null or an empty list allows every path.",
			BodyPath: "path_prefixes",
			Nullable: true,
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesCredentialsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"auth": {
		&requestflag.InnerFlag[string]{
			Name:       "auth.type",
			Usage:      `Allowed values: "bearer", "basic", "gcp_service_account_key", "oauth2_jwt_bearer".`,
			InnerField: "type",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.audience",
			Usage:      "The JWT's `aud` claim.",
			InnerField: "audience",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "auth.headers",
			Usage:      "The headers to send, 1 to 16.",
			InnerField: "headers",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.issuer",
			Usage:      "The JWT's `iss` claim.",
			InnerField: "issuer",
		},
		&requestflag.InnerFlag[*int64]{
			Name:       "auth.jwt-lifetime-seconds",
			Usage:      "How many seconds each JWT is valid, 1 to 3,600. Defaults to 300.",
			InnerField: "jwt_lifetime_seconds",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.key",
			Usage:      "The JSON key file of a Google Cloud service account. Never returned.",
			InnerField: "key",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.password",
			Usage:      "The password, up to 8,192 bytes. It can be empty. Never returned.",
			InnerField: "password",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.private-key",
			Usage:      "An unencrypted RSA private key in PEM format. Never returned.",
			InnerField: "private_key",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "auth.scope",
			Usage:      "One or more OAuth scopes, separated by spaces.",
			InnerField: "scope",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "auth.subject",
			Usage:      "The email address of the Google Workspace user to act as. Null acts as the service account.",
			InnerField: "subject",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.token-endpoint",
			Usage:      "The HTTPS URL that exchanges the JWT for an access token.",
			InnerField: "token_endpoint",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.username",
			Usage:      "The username, 1 to 512 bytes. Never returned.",
			InnerField: "username",
		},
	},
})

var betaOrganizationClaudeTagBundlesCredentialsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get one credential of a Bundle. No secret is returned.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bundle-id",
			Usage:     "The Bundle's identifier, starting with `capp_`.",
			Required:  true,
			PathParam: "bundle_id",
		},
		&requestflag.Flag[string]{
			Name:        "credential-id",
			Usage:       "The credential's identifier, starting with `apc_`.",
			Required:    true,
			PathParam:   "credential_id",
			DataAliases: []string{"id"},
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesCredentialsRetrieve,
	HideHelpCommand: true,
}

var betaOrganizationClaudeTagBundlesCredentialsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:    "update",
	Usage:   "Change a credential of a Bundle. It keeps its identifier. If any field is\nrefused, no field is stored. A field left out is unchanged. You must include the\nsecret if the update lets the credential match requests that it did not match\nbefore or changes a setting in `auth`. A credential whose `read_only` is true is\nchanged in claude.ai.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bundle-id",
			Usage:     "The Bundle's identifier, starting with `capp_`.",
			Required:  true,
			PathParam: "bundle_id",
		},
		&requestflag.Flag[string]{
			Name:        "credential-id",
			Usage:       "The credential's identifier, starting with `apc_`.",
			Required:    true,
			PathParam:   "credential_id",
			DataAliases: []string{"id"},
		},
		&requestflag.Flag[[]string]{
			Name:     "allowed-host",
			Usage:    "The hosts to send the credential to, as the whole list. 1 to 100 entries. An entry is a hostname, or `*.` followed by a domain.",
			BodyPath: "allowed_hosts",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "auth",
			Usage:    "How the credential authenticates. Its `type` must match the credential's. For `bearer` and `basic`, it replaces the whole object. For `gcp_service_account_key` and `oauth2_jwt_bearer`, a field left out is unchanged.",
			BodyPath: "auth",
		},
		&requestflag.Flag[string]{
			Name:     "display-name",
			Usage:    "A single-line name, up to 255 characters.",
			BodyPath: "display_name",
		},
		&requestflag.Flag[[]string]{
			Name:     "path-prefix",
			Usage:    "The starts of the paths to send the credential to, as the whole list. Up to 8 entries of up to 128 bytes, each starting with `/`. Null or an empty list allows every path.",
			BodyPath: "path_prefixes",
			Nullable: true,
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesCredentialsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"auth": {
		&requestflag.InnerFlag[string]{
			Name:       "auth.type",
			Usage:      `Allowed values: "bearer", "basic", "gcp_service_account_key", "oauth2_jwt_bearer".`,
			InnerField: "type",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.audience",
			Usage:      "The JWT's `aud` claim.",
			InnerField: "audience",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "auth.headers",
			Usage:      "The headers to send, 1 to 16.",
			InnerField: "headers",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.issuer",
			Usage:      "The JWT's `iss` claim.",
			InnerField: "issuer",
		},
		&requestflag.InnerFlag[*int64]{
			Name:       "auth.jwt-lifetime-seconds",
			Usage:      "How many seconds each JWT is valid, 1 to 3,600. Null resets it to 300.",
			InnerField: "jwt_lifetime_seconds",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.key",
			Usage:      "The JSON key file of a Google Cloud service account. Required when the update changes another field of `auth` or lets the credential match requests that it did not match before. Never returned.",
			InnerField: "key",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.password",
			Usage:      "The password, up to 8,192 bytes. It can be empty. Never returned.",
			InnerField: "password",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.private-key",
			Usage:      "An unencrypted RSA private key in PEM format. Required when the update changes another field of `auth` or lets the credential match requests that it did not match before. A new key sent alone keeps the current `token_endpoint`, so check that URL first. Never returned.",
			InnerField: "private_key",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "auth.scope",
			Usage:      "One or more OAuth scopes, separated by spaces.",
			InnerField: "scope",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "auth.subject",
			Usage:      "The email address of the Google Workspace user to act as. Null acts as the service account.",
			InnerField: "subject",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.token-endpoint",
			Usage:      "The HTTPS URL that exchanges the JWT for an access token.",
			InnerField: "token_endpoint",
		},
		&requestflag.InnerFlag[string]{
			Name:       "auth.username",
			Usage:      "The username, 1 to 512 bytes. Never returned.",
			InnerField: "username",
		},
	},
})

var betaOrganizationClaudeTagBundlesCredentialsList = cli.Command{
	Name:    "list",
	Usage:   "List the credentials a Bundle holds, newest first by `created_at`. No secret is\nreturned.",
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
	Action:          handleBetaOrganizationClaudeTagBundlesCredentialsList,
	HideHelpCommand: true,
}

var betaOrganizationClaudeTagBundlesCredentialsDelete = cli.Command{
	Name:    "delete",
	Usage:   "Delete a credential and the access to hosts that it gave. Claude Tag stops\nsending it within about a minute. This does not revoke the secret at the\nservice. You cannot undo a deletion.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "bundle-id",
			Usage:     "The Bundle's identifier, starting with `capp_`.",
			Required:  true,
			PathParam: "bundle_id",
		},
		&requestflag.Flag[string]{
			Name:        "credential-id",
			Usage:       "The credential's identifier, starting with `apc_`.",
			Required:    true,
			PathParam:   "credential_id",
			DataAliases: []string{"id"},
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `experimental-claude-tag-2026-10-21` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationClaudeTagBundlesCredentialsDelete,
	HideHelpCommand: true,
}

func handleBetaOrganizationClaudeTagBundlesCredentialsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaOrganizationClaudeTagBundleCredentialNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Credentials.New(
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
		Title:          "beta:organization:claude-tag:bundles:credentials create",
		Transform:      transform,
	})
}

func handleBetaOrganizationClaudeTagBundlesCredentialsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("credential-id") && len(unusedArgs) > 0 {
		cmd.Set("credential-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationClaudeTagBundleCredentialGetParams{
		BundleID: cmd.Value("bundle-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Credentials.Get(
		ctx,
		cmd.Value("credential-id").(string),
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
		Title:          "beta:organization:claude-tag:bundles:credentials retrieve",
		Transform:      transform,
	})
}

func handleBetaOrganizationClaudeTagBundlesCredentialsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("credential-id") && len(unusedArgs) > 0 {
		cmd.Set("credential-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationClaudeTagBundleCredentialUpdateParams{
		BundleID: cmd.Value("bundle-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Credentials.Update(
		ctx,
		cmd.Value("credential-id").(string),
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
		Title:          "beta:organization:claude-tag:bundles:credentials update",
		Transform:      transform,
	})
}

func handleBetaOrganizationClaudeTagBundlesCredentialsList(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaOrganizationClaudeTagBundleCredentialListParams{}

	format := "explore"
	explicitFormat := cmd.Root().IsSet("format")
	if explicitFormat {
		format = cmd.Root().String("format")
	}
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Beta.Organization.ClaudeTag.Bundles.Credentials.List(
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
			Title:          "beta:organization:claude-tag:bundles:credentials list",
			Transform:      transform,
		})
	} else {
		iter := client.Beta.Organization.ClaudeTag.Bundles.Credentials.ListAutoPaging(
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
			Title:          "beta:organization:claude-tag:bundles:credentials list",
			Transform:      transform,
		})
	}
}

func handleBetaOrganizationClaudeTagBundlesCredentialsDelete(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("credential-id") && len(unusedArgs) > 0 {
		cmd.Set("credential-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationClaudeTagBundleCredentialDeleteParams{
		BundleID: cmd.Value("bundle-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.ClaudeTag.Bundles.Credentials.Delete(
		ctx,
		cmd.Value("credential-id").(string),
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
		Title:          "beta:organization:claude-tag:bundles:credentials delete",
		Transform:      transform,
	})
}
