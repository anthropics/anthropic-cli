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

var betaBedrockSessionsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Creates a session. In a session that has an `s3_mount` or `s3_object` resource,\na request with `initial_events` tries to start the sandbox and does not wait for\nit: if the sandbox does not start, the session is still created. In such a\nsession, `session.error` events report a failed mount or copy, or a\n`working_directory` that cannot be created, and can report other causes.\nMessages the session accepted in `initial_events` are kept if the sandbox does\nnot start, so do not send them again. In a session with no S3 resource and no S3\nskills folder, a request with `initial_events` can wait for the sandbox and fail\nif it does not start.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[any]{
			Name:     "agent",
			Usage:    "Agent identifier. Accepts the `agent` ID string, which pins the latest version for the session, or an `agent` object with both id and version specified.",
			Required: true,
			BodyPath: "agent",
		},
		&requestflag.Flag[string]{
			Name:     "environment-id",
			Usage:    "ARN of the sandbox where the session's built-in tools run. Up to 2048 printable ASCII characters, with no space and no `#`.",
			Required: true,
			BodyPath: "environment_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "budget",
			Usage:    "Enforced spend ceiling for the session. Omit to create an uncapped session. Every model the session can run (the agent's model and the model of each agent in its `multiagent` roster) must have a list price, or the request fails with a 400 error. If the service does not support this field, the request fails with a 400 error that names `budget`, and the session is not created. A retry does not help. A session created without this field has no spend ceiling, so send the request again without it only if you accept that.",
			BodyPath: "budget",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "execution-identity",
			Usage:    "The IAM role that the session runs as, in your account, as an object: `{\"type\": \"aws_role\", \"role_arn\": \"<role ARN>\"}`. It is not the execution role of the sandbox that `environment_id` names. `role_arn` is the older name for this field. New code uses this field. A request with both fails with a 400 error. If the agent has a list of allowed roles, which no response shows, the role must be in that list, also when the session takes the agent's role, or the request fails with a 400 error. If that happens, use a new agent, which has no list.\n\nIf you sign in as an IAM role, name the role here. If you leave out this field and `role_arn`, Amazon Bedrock can add a role, the session can take the agent's `execution_identity`, or the request can fail with a 400 error. To be sure of the role, name it.\n\nIf you signed in through an identity provider (`person_actor`), you cannot name a role: a request that holds this field or `role_arn` fails. Amazon Bedrock can also refuse every agent operation, such as create agent and list agents. Leave out this field and `role_arn`, and send in `agent` only the ID of an agent that has an `execution_identity`. Only a caller that signs in as an IAM role can create that agent and give you its ID. The session runs as the agent's role. A create-session request on an agent with no role fails with a 400 error.",
			BodyPath: "execution_identity",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "initial-event",
			Usage:    "Initial events to send to the `session` at creation, processed in order. Supports only `user.message` events. Maximum 50 events. Null is treated as absent.",
			BodyPath: "initial_events",
			Nullable: true,
		},
		&requestflag.Flag[map[string]any]{
			Name:     "metadata",
			Usage:    "Arbitrary key-value metadata attached to the session. Maximum 16 pairs, keys up to 64 chars, values up to 512 chars.",
			BodyPath: "metadata",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "resource",
			Usage:    "Resources for the session's sandbox. Maximum 8 `memory_store` entries, and 20 of the other types together. Null is treated as absent.",
			BodyPath: "resources",
			Nullable: true,
		},
		&requestflag.Flag[string]{
			Name:     "role-arn",
			Usage:    "IAM role the session runs as, in your account. Up to 2048 characters. This is the older name for `execution_identity`, and every rule in that field's text applies to it. A request with both fields fails with a 400 error. An empty string does not leave this field out: the request fails with a 400 error.",
			BodyPath: "role_arn",
		},
		&requestflag.Flag[*string]{
			Name:     "title",
			Usage:    "Human-readable session title.",
			BodyPath: "title",
		},
		&requestflag.Flag[*string]{
			Name:     "working-directory",
			Usage:    "Absolute path in the sandbox where the session's built-in tools start. Up to 1024 printable ASCII characters, with no \"..\" segment. Defaults to `/mnt/workspace`, which null and an empty string also select.",
			BodyPath: "working_directory",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `managed-agents-2026-04-01` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaBedrockSessionsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"agent": {
		&requestflag.InnerFlag[string]{
			Name:       "agent.id",
			Usage:      "The `agent` ID.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "agent.type",
			Usage:      `Allowed values: "agent", "agent_with_overrides".`,
			InnerField: "type",
		},
		&requestflag.InnerFlag[any]{
			Name:       "agent.mcp-servers",
			Usage:      "Replacement MCP server list. Full replacement: the provided array becomes the MCP servers. Send an empty array or null to clear; omit to preserve the agent's servers. Maximum 20.",
			InnerField: "mcp_servers",
		},
		&requestflag.InnerFlag[any]{
			Name:       "agent.model",
			Usage:      "Replacement model. Amazon Bedrock takes an inference profile ID, such as `us.anthropic.claude-sonnet-5-5`. The prefix of the ID, such as `us.`, `eu.` or `global.`, decides where the model runs. Amazon Bedrock refuses these with a 400 error: a Claude model name (`claude-sonnet-5-5`), an ID with no geography prefix (`anthropic.claude-sonnet-5-5`) and an inference profile ARN. Send the inference profile ID as a string, or as `id` in an object. Omit to use the agent's model.",
			InnerField: "model",
		},
		&requestflag.InnerFlag[any]{
			Name:       "agent.skills",
			Usage:      "Replacement list of skills folders. Full replacement: the provided array becomes the skills. Send an empty array or null to clear; omit to preserve the agent's skills. Maximum 20.",
			InnerField: "skills",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "agent.system",
			Usage:      "Replacement system prompt. Up to 100,000 characters. Set to null to clear the agent's system prompt; omit to preserve it.",
			InnerField: "system",
		},
		&requestflag.InnerFlag[any]{
			Name:       "agent.tools",
			Usage:      "Replacement tool list. Full replacement: the provided array becomes the tool configuration. Send an empty array or null to clear; omit to preserve the agent's tools. Maximum 256. `web_fetch` and `web_search` are not supported on Amazon Bedrock: a `configs` entry that names either fails with a 400 error.",
			InnerField: "tools",
		},
		&requestflag.InnerFlag[*int64]{
			Name:       "agent.version",
			Usage:      "The specific `agent` version to use. Omit to use the latest version. Must be at least 1 if specified.",
			InnerField: "version",
		},
	},
	"budget": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "budget.max-list-cost",
			Usage:      "Maximum list cost the session may accrue. List price is used regardless of any negotiated discount, so the cap fires at or before the actual charge.",
			InnerField: "max_list_cost",
		},
		&requestflag.InnerFlag[string]{
			Name:       "budget.type",
			Usage:      `Allowed values: "limit".`,
			InnerField: "type",
		},
	},
	"execution-identity": {
		&requestflag.InnerFlag[string]{
			Name:       "execution-identity.role-arn",
			Usage:      `The IAM role's ARN, e.g. "arn:aws:iam::123456789012:role/my-agent-runner". Maximum 2048 characters.`,
			InnerField: "role_arn",
		},
		&requestflag.InnerFlag[string]{
			Name:       "execution-identity.type",
			Usage:      `Allowed values: "aws_role".`,
			InnerField: "type",
		},
	},
	"initial-event": {
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "initial-event.content",
			Usage:      "Array of content blocks for the user message.",
			InnerField: "content",
		},
		&requestflag.InnerFlag[string]{
			Name:       "initial-event.type",
			Usage:      `Allowed values: "user.message".`,
			InnerField: "type",
		},
	},
	"resource": {
		&requestflag.InnerFlag[string]{
			Name:       "resource.type",
			Usage:      `Allowed values: "memory_store", "s3_mount", "s3_object", "sandbox_path".`,
			InnerField: "type",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "resource.access",
			Usage:      "Access mode for the mounted store. Defaults to read_write. read_only mounts the store as a read-only filesystem.\n\nAllowed values: \"read_write\", \"read_only\".",
			InnerField: "access",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "resource.description",
			Usage:      "What the folder holds. Given to the model as context. Up to 1024 characters.",
			InnerField: "description",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "resource.instructions",
			Usage:      "Per-attachment guidance for the agent on how to use this store. Rendered into the memory section of the system prompt. Max 4096 chars.",
			InnerField: "instructions",
		},
		&requestflag.InnerFlag[*bool]{
			Name:       "resource.is-output",
			Usage:      "Whether the agent writes finished work here. If true, the model is told to put finished work there. Defaults to false, which null also selects. Needs `mount_as` to be `read_write`.",
			InnerField: "is_output",
		},
		&requestflag.InnerFlag[string]{
			Name:       "resource.memory-store-id",
			Usage:      "The memory store ID (memstore_...). Must belong to the caller's organization and workspace.",
			InnerField: "memory_store_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "resource.mount-as",
			Usage:      "The mode the folder is mounted in each time the sandbox starts. Required, so no folder starts writable unless you ask for it. In a `read_write` folder a tool can create, replace and delete files, but cannot append to or rename them. A save that appends, renames or changes a file in place fails and can leave the file empty, so a tool should build the file elsewhere and copy it in.\n\nThis is only the starting mode. Code in the sandbox may be able to mount the folder again in the other mode, and can call S3 directly as the execution role of the sandbox that `environment_id` names. That role is not the one in `execution_identity`. To keep a folder read-only, give the sandbox's execution role no write access to it.\n\nIn either mode, the sandbox's execution role must be able to list and read the folder. A folder that it can write but not read can mount while it is empty, and then fail at every start with `s3_access_denied_error` once it holds a file.\n\nAllowed values: \"read_write\", \"read_only\".",
			InnerField: "mount_as",
		},
		&requestflag.InnerFlag[string]{
			Name:       "resource.mount-path",
			Usage:      "Where the folder is mounted in the sandbox: a path under `/mnt/` of letters, digits, `.`, `_`, `-` and `/`, with no empty, \".\" or \"..\" segment and no trailing `/`. Up to 1024 characters, and up to 255 characters in each segment. A segment is the text between two `/`, or the text after the last `/`. Not `/mnt/workspace` or anything under it.",
			InnerField: "mount_path",
		},
		&requestflag.InnerFlag[string]{
			Name:       "resource.path",
			Usage:      `Absolute path of the folder or file. Up to 1024 printable ASCII characters, with no ".." segment and no template variable.`,
			InnerField: "path",
		},
		&requestflag.InnerFlag[string]{
			Name:       "resource.region",
			Usage:      "AWS Region of the bucket, such as `us-east-1`.",
			InnerField: "region",
		},
		&requestflag.InnerFlag[string]{
			Name:       "resource.s3-uri",
			Usage:      "The S3 folder, as `s3://bucket/folder/` with one or more folder names. Up to 1024 characters, with any `{session_id}` filled in. The bucket must be a general purpose bucket. Use the bucket's name, not an access point alias. A folder name can be the template variable `{session_id}`. Send those characters as written: the service replaces them with the session's ID when the session is created.",
			InnerField: "s3_uri",
		},
	},
})

var betaBedrockSessionsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get Session",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "session-id",
			Usage:     "Unique identifier of the session to retrieve.",
			Required:  true,
			PathParam: "session_id",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `managed-agents-2026-04-01` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaBedrockSessionsRetrieve,
	HideHelpCommand: true,
}

var betaBedrockSessionsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:    "update",
	Usage:   "Update Session",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:        "session-id",
			Usage:       "Unique identifier of the session to update.",
			Required:    true,
			PathParam:   "session_id",
			DataAliases: []string{"id"},
		},
		&requestflag.Flag[map[string]any]{
			Name:     "agent",
			Usage:    "Agent configuration update. Only `tools` and `mcp_servers` are updatable mid-session. The session must not be running. Null is treated as absent.",
			BodyPath: "agent",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "budget",
			Usage:    "Enforced spend ceiling for the session. Set an object to replace the budget of a session that was created with one, or `null` to remove it; omit this field to keep the budget. A budget cannot be added to a session created without one, and a removed budget cannot be re-added. You can change the budget until the session is terminated. An object fails with a 400 error if its `max_list_cost` is at or below the session's consumed list cost, or if the session has used a model that has no list price. `null` skips those two checks, and changes nothing on a session that has no budget. A change restarts the work that the budget stopped, with no new event from the client. In a session that has an `s3_mount` or `s3_object` resource, restarting the work also starts the sandbox if none is running. If the sandbox does not start, the update still succeeds. In such a session, `session.error` events report a failed mount or copy, or a `working_directory` that cannot be created, and can report other causes. If the service does not support this field, the request fails with a 400 error that names `budget`, even with `null`, and nothing is saved. A retry does not help. To make the other changes, send the request again without this field. The session's budget then stays as it was.",
			BodyPath: "budget",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "metadata",
			Usage:    "Changes to the metadata. Set a key to a string to add or replace it, or to null to delete it. Omit this field to keep the metadata as it is. Do not set the whole field to null. It does not clear the metadata: the service either ignores the null or fails the request with a 400 error and saves nothing. To clear the metadata, set each key to null.",
			BodyPath: "metadata",
		},
		&requestflag.Flag[*string]{
			Name:     "title",
			Usage:    "Human-readable session title. Null leaves the title unchanged.",
			BodyPath: "title",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `managed-agents-2026-04-01` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaBedrockSessionsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"agent": {
		&requestflag.InnerFlag[any]{
			Name:       "agent.mcp-servers",
			Usage:      "Replacement MCP server list. Full replacement: the provided array becomes the new value. Send an empty array or null to clear; omit to preserve.",
			InnerField: "mcp_servers",
		},
		&requestflag.InnerFlag[any]{
			Name:       "agent.tools",
			Usage:      "Replacement tool list. Full replacement: the provided array becomes the new value. Send an empty array or null to clear; omit to preserve. `web_fetch` and `web_search` are not supported on Amazon Bedrock: a `configs` entry that names either fails with a 400 error.",
			InnerField: "tools",
		},
	},
	"budget": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "budget.max-list-cost",
			Usage:      "Maximum list cost the session may accrue. List price is used regardless of any negotiated discount, so the cap fires at or before the actual charge.",
			InnerField: "max_list_cost",
		},
		&requestflag.InnerFlag[string]{
			Name:       "budget.type",
			Usage:      `Allowed values: "limit".`,
			InnerField: "type",
		},
	},
})

var betaBedrockSessionsList = cli.Command{
	Name:    "list",
	Usage:   "List Sessions",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "agent-id",
			Usage:     "Filter sessions created with this agent ID.",
			QueryPath: "agent_id",
		},
		&requestflag.Flag[int64]{
			Name:      "agent-version",
			Usage:     "Filter by agent version. Only applies when `agent_id` is also set.",
			QueryPath: "agent_version",
		},
		&requestflag.Flag[any]{
			Name:      "created-at-gt",
			Usage:     "Return sessions created after this time (exclusive).",
			QueryPath: "created_at[gt]",
		},
		&requestflag.Flag[any]{
			Name:      "created-at-gte",
			Usage:     "Return sessions created at or after this time (inclusive).",
			QueryPath: "created_at[gte]",
		},
		&requestflag.Flag[any]{
			Name:      "created-at-lt",
			Usage:     "Return sessions created before this time (exclusive).",
			QueryPath: "created_at[lt]",
		},
		&requestflag.Flag[any]{
			Name:      "created-at-lte",
			Usage:     "Return sessions created at or before this time (inclusive).",
			QueryPath: "created_at[lte]",
		},
		&requestflag.Flag[bool]{
			Name:      "created-by-me",
			Usage:     "When true, returns only sessions that the caller created. Default: false.",
			QueryPath: "created_by_me",
		},
		&requestflag.Flag[bool]{
			Name:      "include-archived",
			Usage:     "When true, includes archived sessions. Default: false (exclude archived).",
			QueryPath: "include_archived",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum results per page. Default 100, maximum 100.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "memory-store-id",
			Usage:     "Filter sessions whose resources contain a `memory_store` with this memory store ID.",
			QueryPath: "memory_store_id",
		},
		&requestflag.Flag[string]{
			Name:      "order",
			Usage:     "Sort direction for results, ordered by `created_at`. Defaults to `desc` (newest first).\n\nAllowed values: \"asc\", \"desc\".",
			QueryPath: "order",
		},
		&requestflag.Flag[string]{
			Name:      "page",
			Usage:     "Opaque pagination cursor from a previous response.",
			QueryPath: "page",
		},
		&requestflag.Flag[[]string]{
			Name:      "status",
			Usage:     "Filter by session status. Repeat the parameter to match any of multiple statuses.\n\n- `rescheduling` - Transient error occurred, retrying automatically.\n- `running` - Agent is actively executing.\n- `idle` - Agent is waiting for input, including user messages or tool confirmations. Sessions start in idle.\n- `terminated` - Session has ended, either due to an error or completion.",
			QueryPath: "statuses",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `managed-agents-2026-04-01` in this header.",
			HeaderPath: "anthropic-beta",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleBetaBedrockSessionsList,
	HideHelpCommand: true,
}

var betaBedrockSessionsDelete = cli.Command{
	Name:    "delete",
	Usage:   "Delete Session",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "session-id",
			Usage:     "Unique identifier of the session to delete.",
			Required:  true,
			PathParam: "session_id",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `managed-agents-2026-04-01` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaBedrockSessionsDelete,
	HideHelpCommand: true,
}

var betaBedrockSessionsArchive = cli.Command{
	Name:    "archive",
	Usage:   "Archive Session",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "session-id",
			Usage:     "Unique identifier of the session to archive.",
			Required:  true,
			PathParam: "session_id",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `managed-agents-2026-04-01` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaBedrockSessionsArchive,
	HideHelpCommand: true,
}

func handleBetaBedrockSessionsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaBedrockSessionNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Bedrock.Sessions.New(ctx, params, options...)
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
		Title:          "beta:bedrock:sessions create",
		Transform:      transform,
	})
}

func handleBetaBedrockSessionsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("session-id") && len(unusedArgs) > 0 {
		cmd.Set("session-id", unusedArgs[0])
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

	params := anthropic.BetaBedrockSessionGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Bedrock.Sessions.Get(
		ctx,
		cmd.Value("session-id").(string),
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
		Title:          "beta:bedrock:sessions retrieve",
		Transform:      transform,
	})
}

func handleBetaBedrockSessionsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("session-id") && len(unusedArgs) > 0 {
		cmd.Set("session-id", unusedArgs[0])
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

	params := anthropic.BetaBedrockSessionUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Bedrock.Sessions.Update(
		ctx,
		cmd.Value("session-id").(string),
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
		Title:          "beta:bedrock:sessions update",
		Transform:      transform,
	})
}

func handleBetaBedrockSessionsList(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaBedrockSessionListParams{}

	format := "explore"
	explicitFormat := cmd.Root().IsSet("format")
	if explicitFormat {
		format = cmd.Root().String("format")
	}
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Beta.Bedrock.Sessions.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "beta:bedrock:sessions list",
			Transform:      transform,
		})
	} else {
		iter := client.Beta.Bedrock.Sessions.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "beta:bedrock:sessions list",
			Transform:      transform,
		})
	}
}

func handleBetaBedrockSessionsDelete(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("session-id") && len(unusedArgs) > 0 {
		cmd.Set("session-id", unusedArgs[0])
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

	params := anthropic.BetaBedrockSessionDeleteParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Bedrock.Sessions.Delete(
		ctx,
		cmd.Value("session-id").(string),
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
		Title:          "beta:bedrock:sessions delete",
		Transform:      transform,
	})
}

func handleBetaBedrockSessionsArchive(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("session-id") && len(unusedArgs) > 0 {
		cmd.Set("session-id", unusedArgs[0])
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

	params := anthropic.BetaBedrockSessionArchiveParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Bedrock.Sessions.Archive(
		ctx,
		cmd.Value("session-id").(string),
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
		Title:          "beta:bedrock:sessions archive",
		Transform:      transform,
	})
}
