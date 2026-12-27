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

var betaOrganizationWorkspacesCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Create Workspace",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Name of the Workspace.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "data-residency",
			Usage:    "Data residency configuration for the workspace. If omitted, defaults to `workspace_geo: \"us\"`, `allowed_inference_geos: \"unrestricted\"`, and `default_inference_geo: \"global\"`.",
			BodyPath: "data_residency",
		},
		&requestflag.Flag[*string]{
			Name:     "display-color",
			Usage:    "Hex color code representing the Workspace in the Anthropic Console.",
			BodyPath: "display_color",
		},
		&requestflag.Flag[*string]{
			Name:     "external-key-id",
			Usage:    "ID of the customer-managed encryption key (CMEK) configuration to use for this\nWorkspace. Setting this field requires CMEK to be enabled for your\norganization. When set, data stored for this Workspace is encrypted with the\nreferenced key. Create key configurations with the External Keys API. On\nClaude Platform on AWS the value for an AWS KMS key is the key's ARN, and your\norganization's own key must be a single-Region key in the same Region as the\nWorkspace. If that key is outside the Workspace's AWS account, it can be attached\nonly by updating an active Workspace. On that platform the key is validated\nagainst this Workspace when it is attached, so a key-policy problem is reported\nas an error on this request. This field is write-once: once a key is attached to\na Workspace it cannot be detached or replaced. To rotate key material, rotate\nthe underlying key on your cloud KMS; the `external_key_id` stays the same.",
			BodyPath: "external_key_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "inference-data-privacy",
			Usage:    "Where the Workspace's retained inference data and transcript copies go, and whether Anthropic's human review applies. Requires `efs-2026-10-01` in the `anthropic-beta` header. The field can't be null. If you omit it, `human_review` defaults to `enabled`, and both `safeguards_storage` and `transcripts_storage` default to `internal`. With zero data retention, `safeguards_storage` defaults to `none` instead. To set this field, use an OAuth token or an API key that belongs to a user or a service account. An Admin API key can only set `safeguards_storage` to `none`, and only if the organization is on zero data retention and the change doesn't detach storage.",
			BodyPath: "inference_data_privacy",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "tags",
			Usage:    "User-defined tags as string key-value pairs. Keys may not begin with `anthropic`.",
			BodyPath: "tags",
		},
		&requestflag.Flag[*string]{
			Name:     "user-profile-id",
			Usage:    "ID of a user profile to attach to the Workspace. Every inference request through the Workspace must then name this user profile; the API rejects a request that names none or a different one. The user profile can't be replaced or removed later, and it can't be deleted until every Workspace that has it is archived.",
			BodyPath: "user_profile_id",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "Optional header to specify the beta version(s) you want to use.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationWorkspacesCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"data-residency": {
		&requestflag.InnerFlag[any]{
			Name:       "data-residency.allowed-inference-geos",
			Usage:      "Permitted inference geo values. Defaults to 'unrestricted' if omitted, which allows all geos. Use the string 'unrestricted' to allow all geos, or a list of specific geos.",
			InnerField: "allowed_inference_geos",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "data-residency.default-inference-geo",
			Usage:      "Default inference geo applied when requests omit the parameter. Defaults to 'global' if omitted. Must be a member of `allowed_inference_geos` unless `allowed_inference_geos` is `\"unrestricted\"`.\n\nAllowed values: \"global\", \"us\".",
			InnerField: "default_inference_geo",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "data-residency.workspace-geo",
			Usage:      "Geographic region for workspace data storage. Immutable after creation. Defaults to 'us' if omitted.\n\nAllowed values: \"us\".",
			InnerField: "workspace_geo",
		},
	},
	"inference-data-privacy": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "inference-data-privacy.human-review",
			Usage:      "Whether Anthropic's human review applies to the Workspace. `disabled` needs Anthropic's approval. When omitted, `enabled`. Cannot be null.",
			InnerField: "human_review",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "inference-data-privacy.safeguards-storage",
			Usage:      "Where the data Anthropic's safeguards systems retain for the Workspace goes. `external` sends it, once the attach takes effect, to the External Storage that `external_storage_id` names. `internal` means no External Storage: it goes to Anthropic's storage or, on a cloud provider's platform, to that provider's storage. Organizations with zero data retention must use the Console to change to `internal`. For these organizations, `none` turns retention off and detaches this field's External Storage, while changing to `external` turns retention on. If an existing Workspace can't change to `external`, create a new one with that storage. When omitted, `internal`, or `none` with zero data retention. Cannot be null.",
			InnerField: "safeguards_storage",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "inference-data-privacy.transcripts-storage",
			Usage:      "Where copies of the Workspace's transcripts and its cases (Anthropic's safety findings about those transcripts) go. `external` sends them, once the attach takes effect, to the External Storage that `external_storage_id` names. `internal` means no External Storage, so no copies are made. When omitted, `internal`. Cannot be null.",
			InnerField: "transcripts_storage",
		},
	},
})

var betaOrganizationWorkspacesRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get Workspace",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "workspace-id",
			Usage:     "ID of the Workspace.",
			Required:  true,
			PathParam: "workspace_id",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "Optional. Send `efs-2026-10-01` in this header to use this endpoint's beta features: additional parameters, accepted values and response fields.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationWorkspacesRetrieve,
	HideHelpCommand: true,
}

var betaOrganizationWorkspacesUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:    "update",
	Usage:   "Update Workspace",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "workspace-id",
			Required:  true,
			PathParam: "workspace_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "data-residency",
			Usage:    "Data residency configuration for the workspace.",
			BodyPath: "data_residency",
		},
		&requestflag.Flag[string]{
			Name:     "display-color",
			Usage:    "Hex color code representing the Workspace in the Anthropic Console.",
			BodyPath: "display_color",
		},
		&requestflag.Flag[string]{
			Name:     "external-key-id",
			Usage:    "ID of the customer-managed encryption key (CMEK) configuration to use for this\nWorkspace. Setting this field requires CMEK to be enabled for your\norganization. When set, data stored for this Workspace is encrypted with the\nreferenced key. Create key configurations with the External Keys API. On\nClaude Platform on AWS the value for an AWS KMS key is the key's ARN, and your\norganization's own key must be a single-Region key in the same Region as the\nWorkspace. If that key is outside the Workspace's AWS account, it can be attached\nonly by updating an active Workspace. On that platform the key is validated\nagainst this Workspace when it is attached, so a key-policy problem is reported\nas an error on this request. This field is write-once: once a key is attached to\na Workspace it cannot be detached or replaced. To rotate key material, rotate\nthe underlying key on your cloud KMS; the `external_key_id` stays the same.",
			BodyPath: "external_key_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "inference-data-privacy",
			Usage:    "Changes to where the Workspace's retained inference data and transcript copies go, and to whether Anthropic's human review applies. Requires the `efs-2026-10-01` `anthropic-beta` value. An omitted member is unchanged. Cannot be null. To set this field, use an OAuth token or an API key that belongs to a user or a service account. An Admin API key can only set `safeguards_storage` to `none`, and only if the organization is on zero data retention and the change doesn't detach storage.",
			BodyPath: "inference_data_privacy",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Name of the Workspace.",
			BodyPath: "name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "tags",
			Usage:    "User-defined tags as string key-value pairs. Keys may not begin with `anthropic`.",
			BodyPath: "tags",
		},
		&requestflag.Flag[string]{
			Name:     "user-profile-id",
			Usage:    "ID of a user profile to attach to the Workspace. Every inference request through the Workspace must then name this user profile; the API rejects a request that names none or a different one. Once set, it can't be replaced or removed (sending the same ID again changes nothing), and the user profile can't be deleted until every Workspace that has it is archived. It can't be set on a Workspace whose External Key isn't bound to this user profile. The default Workspace can't have a user profile.",
			BodyPath: "user_profile_id",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "Optional. Send `efs-2026-10-01` in this header to use this endpoint's beta features: additional parameters, accepted values and response fields.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationWorkspacesUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"data-residency": {
		&requestflag.InnerFlag[any]{
			Name:       "data-residency.allowed-inference-geos",
			Usage:      "Permitted inference geo values. Use 'unrestricted' to allow all geos, or a list of specific geos.",
			InnerField: "allowed_inference_geos",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "data-residency.default-inference-geo",
			Usage:      "Default inference geo applied when requests omit the parameter. Must be a member of `allowed_inference_geos` unless `allowed_inference_geos` is `\"unrestricted\"`.\n\nAllowed values: \"global\", \"us\".",
			InnerField: "default_inference_geo",
		},
	},
	"inference-data-privacy": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "inference-data-privacy.human-review",
			Usage:      "Whether Anthropic's human review applies to the Workspace from now on. `disabled` needs Anthropic's approval. When omitted, unchanged. Cannot be null.",
			InnerField: "human_review",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "inference-data-privacy.safeguards-storage",
			Usage:      "Where the data Anthropic's safeguards systems retain for the Workspace goes once the change takes effect. `external` sends it to the External Storage that `external_storage_id` names. `internal` means no External Storage: it goes to Anthropic's storage or, on a cloud provider's platform, to that provider's storage. Organizations with zero data retention must use the Console to change to `internal`. For these organizations, `none` turns retention off and detaches this field's External Storage, while changing to `external` turns retention on. If an existing Workspace can't change to `external`, create a new one with that storage. When omitted, unchanged. Cannot be null.",
			InnerField: "safeguards_storage",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "inference-data-privacy.transcripts-storage",
			Usage:      "Where copies of the Workspace's transcripts and its cases (Anthropic's safety findings about those transcripts) go once the change takes effect. `external` sends them to the External Storage that `external_storage_id` names. `internal` means no External Storage, so no more copies are made. When omitted, unchanged. Cannot be null.",
			InnerField: "transcripts_storage",
		},
	},
})

var betaOrganizationWorkspacesList = cli.Command{
	Name:    "list",
	Usage:   "List Workspaces",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "after-id",
			Usage:     "ID of the object to use as a cursor for pagination. When provided, returns the page of results immediately after this object.",
			QueryPath: "after_id",
		},
		&requestflag.Flag[string]{
			Name:      "before-id",
			Usage:     "ID of the object to use as a cursor for pagination. When provided, returns the page of results immediately before this object.",
			QueryPath: "before_id",
		},
		&requestflag.Flag[[]string]{
			Name:      "id",
			Usage:     "Only the Workspaces with these IDs, at most 100. `include_archived` and `include_default` still apply, and IDs of Workspaces the caller can't list are left out.",
			QueryPath: "ids",
		},
		&requestflag.Flag[bool]{
			Name:      "include-archived",
			Usage:     "Whether to include Workspaces that have been archived in the response",
			Default:   false,
			QueryPath: "include_archived",
		},
		&requestflag.Flag[bool]{
			Name:      "include-default",
			Usage:     "Whether to include the organization's default Workspace in the response",
			Default:   false,
			QueryPath: "include_default",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Number of items to return per page.\n\nDefaults to `20`. Ranges from `1` to `1000`.",
			Default:   20,
			QueryPath: "limit",
		},
		&requestflag.Flag[[]string]{
			Name:      "user-profile-id",
			Usage:     "Only the Workspaces with one of these user profiles (`uprof_...`) attached. At most 10 IDs. `before_id` isn't accepted with this filter; page forward with `after_id`.",
			QueryPath: "user_profile_ids",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "Optional. Send `efs-2026-10-01` in this header to use this endpoint's beta features: additional parameters, accepted values and response fields.",
			HeaderPath: "anthropic-beta",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleBetaOrganizationWorkspacesList,
	HideHelpCommand: true,
}

var betaOrganizationWorkspacesArchive = cli.Command{
	Name:    "archive",
	Usage:   "Archive Workspace",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "workspace-id",
			Required:  true,
			PathParam: "workspace_id",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "Optional. Send `efs-2026-10-01` in this header to use this endpoint's beta features: additional parameters, accepted values and response fields.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaOrganizationWorkspacesArchive,
	HideHelpCommand: true,
}

func handleBetaOrganizationWorkspacesCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaOrganizationWorkspaceNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.Workspaces.New(ctx, params, options...)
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
		Title:          "beta:organization:workspaces create",
		Transform:      transform,
	})
}

func handleBetaOrganizationWorkspacesRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("workspace-id") && len(unusedArgs) > 0 {
		cmd.Set("workspace-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationWorkspaceGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.Workspaces.Get(
		ctx,
		cmd.Value("workspace-id").(string),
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
		Title:          "beta:organization:workspaces retrieve",
		Transform:      transform,
	})
}

func handleBetaOrganizationWorkspacesUpdate(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("workspace-id") && len(unusedArgs) > 0 {
		cmd.Set("workspace-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationWorkspaceUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.Workspaces.Update(
		ctx,
		cmd.Value("workspace-id").(string),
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
		Title:          "beta:organization:workspaces update",
		Transform:      transform,
	})
}

func handleBetaOrganizationWorkspacesList(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaOrganizationWorkspaceListParams{}

	format := "explore"
	explicitFormat := cmd.Root().IsSet("format")
	if explicitFormat {
		format = cmd.Root().String("format")
	}
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Beta.Organization.Workspaces.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "beta:organization:workspaces list",
			Transform:      transform,
		})
	} else {
		iter := client.Beta.Organization.Workspaces.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		} else if cmd.IsSet("limit") {
			// notably, `limit` is still sent, so results are truncated server side, but this will stop further auto-iteration
			maxItems = cmd.Value("limit").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "beta:organization:workspaces list",
			Transform:      transform,
		})
	}
}

func handleBetaOrganizationWorkspacesArchive(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("workspace-id") && len(unusedArgs) > 0 {
		cmd.Set("workspace-id", unusedArgs[0])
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

	params := anthropic.BetaOrganizationWorkspaceArchiveParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Organization.Workspaces.Archive(
		ctx,
		cmd.Value("workspace-id").(string),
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
		Title:          "beta:organization:workspaces archive",
		Transform:      transform,
	})
}
