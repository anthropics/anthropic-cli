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

var betaBedrockAgentsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Create Agent",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:     "execution-identity",
			Usage:    "The IAM role, in your account, that a session of this agent can take when its create-session request names no role (see the text of `execution_identity` on create session), as an object: `{\"type\": \"aws_role\", \"role_arn\": \"<role ARN>\"}`. This field is required: if a create-agent request names no role, or an empty one, Amazon Bedrock refuses it with a 400 error. The role cannot be set, changed or removed after the agent is created: a different role needs a new agent. This field does not limit the roles of the agent's sessions: a create-session request can name another role. It is not the execution role of the session's sandbox. Only a caller that signs in as an IAM role can send a role, so only such a caller can create an agent.",
			Required: true,
			BodyPath: "execution_identity",
		},
		&requestflag.Flag[any]{
			Name:     "model",
			Usage:    "Model identifier. Amazon Bedrock takes an inference profile ID, such as `us.anthropic.claude-sonnet-5-5`. The prefix of the ID, such as `us.`, `eu.` or `global.`, decides where the model runs. Amazon Bedrock refuses these with a 400 error: a Claude model name (`claude-sonnet-5-5`), an ID with no geography prefix (`anthropic.claude-sonnet-5-5`) and an inference profile ARN. Send the inference profile ID as a string, or as `id` in an object.",
			Required: true,
			BodyPath: "model",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Human-readable name for the agent.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[*string]{
			Name:     "description",
			Usage:    "Description of what the agent does.",
			BodyPath: "description",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "mcp-server",
			Usage:    "MCP servers this agent connects to. Maximum 20. Names must be unique within the array. Every server must be referenced by an `mcp_toolset` in `tools`; unreferenced servers are rejected. Null is treated as an empty array.",
			BodyPath: "mcp_servers",
			Nullable: true,
		},
		&requestflag.Flag[map[string]any]{
			Name:     "metadata",
			Usage:    "Arbitrary key-value metadata. Maximum 16 pairs, keys up to 64 chars, values up to 512 chars.",
			BodyPath: "metadata",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "multiagent",
			Usage:    "Multiagent orchestration configuration. Amazon Bedrock supports only the `coordinator` type: a request with any other type fails with a 400 error.",
			BodyPath: "multiagent",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "skill",
			Usage:    "Folders of skills available to the agent. Maximum 20. Null is treated as an empty array.",
			BodyPath: "skills",
			Nullable: true,
		},
		&requestflag.Flag[*string]{
			Name:     "system",
			Usage:    "System prompt for the agent.",
			BodyPath: "system",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "tool",
			Usage:    "Tool configurations available to the agent. Maximum 128. Null is treated as an empty array. `web_fetch` and `web_search` are not supported on Amazon Bedrock: a `configs` entry that names either fails with a 400 error.",
			BodyPath: "tools",
			Nullable: true,
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `managed-agents-2026-04-01` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaBedrockAgentsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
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
	"model": {
		&requestflag.InnerFlag[string]{
			Name:       "model.id",
			Usage:      "The inference profile ID of the model, such as `us.anthropic.claude-sonnet-5-5`.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[any]{
			Name:       "model.effort",
			Usage:      "How hard Claude works on each inference call. Accepts a bare level string (`\"high\"`) or `{\"type\": \"high\"}`. When omitted, the model's default level applies, if the model has one. An agent update that omits it and sends the stored model ID keeps the stored level, if the model still accepts that level.",
			InnerField: "effort",
		},
	},
	"mcp-server": {
		&requestflag.InnerFlag[string]{
			Name:       "mcp-server.gateway-arn",
			Usage:      "ARN of the gateway. Each server of an agent names a different gateway.",
			InnerField: "gateway_arn",
		},
		&requestflag.InnerFlag[string]{
			Name:       "mcp-server.name",
			Usage:      "Unique name for this server, referenced by mcp_toolset configurations. 1-255 characters.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "mcp-server.type",
			Usage:      `Allowed values: "aws_agentcore_gateway".`,
			InnerField: "type",
		},
	},
	"multiagent": {
		&requestflag.InnerFlag[[]any]{
			Name:       "multiagent.agents",
			Usage:      "Agents the coordinator may spawn as session threads. 1–20 entries. Each entry is an agent ID string, a versioned `{\"type\":\"agent\",\"id\",\"version\"}` reference, or `{\"type\":\"self\"}` to allow recursive self-invocation. Entries must reference distinct agents (after resolving `self` and string forms); at most one `self`. No two entries can name agents with the same name, in any letter case. Referenced agents must exist, must not be archived, and must not themselves have `multiagent` set (depth limit 1).",
			InnerField: "agents",
		},
		&requestflag.InnerFlag[string]{
			Name:       "multiagent.type",
			Usage:      `Allowed values: "coordinator".`,
			InnerField: "type",
		},
	},
	"skill": {
		&requestflag.InnerFlag[string]{
			Name:       "skill.type",
			Usage:      `Allowed values: "sandbox_path", "s3_mount".`,
			InnerField: "type",
		},
		&requestflag.InnerFlag[string]{
			Name:       "skill.mount-path",
			Usage:      "Where the folder is mounted in the sandbox: a path under `/mnt/` of letters, digits, `.`, `_`, `-` and `/`, with no empty, \".\" or \"..\" segment and no trailing `/`. Up to 1024 characters, and up to 255 characters in each segment. A segment is the text between two `/`, or the text after the last `/`. Not `/mnt/workspace`, `/mnt/memory`, or anything under either.",
			InnerField: "mount_path",
		},
		&requestflag.InnerFlag[string]{
			Name:       "skill.path",
			Usage:      "Absolute path of the folder. Up to 1024 printable ASCII characters, with no \"..\" segment and no template variable. Not `/mnt/memory` or anything under it, because sessions write there.",
			InnerField: "path",
		},
		&requestflag.InnerFlag[string]{
			Name:       "skill.region",
			Usage:      "AWS Region of the bucket, such as `us-east-1`.",
			InnerField: "region",
		},
		&requestflag.InnerFlag[string]{
			Name:       "skill.s3-uri",
			Usage:      "The S3 folder, as `s3://bucket/folder/` with one or more folder names. Up to 1024 characters, with any `{session_id}` filled in. The bucket must be a general purpose bucket. Use the bucket's name, not an access point alias. A folder name can be the template variable `{session_id}`. Send those characters as written: the service replaces them with each session's own ID when that session is created.",
			InnerField: "s3_uri",
		},
	},
	"tool": {
		&requestflag.InnerFlag[string]{
			Name:       "tool.type",
			Usage:      `Allowed values: "agent_toolset_20260401", "mcp_toolset", "custom", "memory_toolset_20261030".`,
			InnerField: "type",
		},
		&requestflag.InnerFlag[any]{
			Name:       "tool.configs",
			InnerField: "configs",
		},
		&requestflag.InnerFlag[any]{
			Name:       "tool.default-config",
			InnerField: "default_config",
		},
		&requestflag.InnerFlag[string]{
			Name:       "tool.description",
			Usage:      "Description of what the tool does, shown to the agent to help it decide when to use the tool.",
			InnerField: "description",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "tool.input-schema",
			Usage:      "JSON Schema defining the expected input parameters for the tool.",
			InnerField: "input_schema",
		},
		&requestflag.InnerFlag[string]{
			Name:       "tool.mcp-server-name",
			Usage:      "Name of the MCP server. Must match a server name from the mcp_servers array. 1-255 characters.",
			InnerField: "mcp_server_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "tool.name",
			Usage:      "Unique name for the tool. 1-128 characters; letters, digits, underscores, and hyphens.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "tool.permission-policy",
			Usage:      "Permission policy for this tool, evaluated by the server for each call. The decision is in `evaluated_permission` on the call's `agent.custom_tool_use` event. On allow the client runs the tool and sends `user.custom_tool_result`. On ask the client first answers with `user.tool_confirmation` naming the event id and, if it allowed the call, runs the tool and sends `user.custom_tool_result` for the same id. On deny the client does not run the tool: the server closes the call with an error result itself, any result the client sends for that id has no effect, and the agent continues. Defaults to always_allow.",
			InnerField: "permission_policy",
		},
	},
})

var betaBedrockAgentsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get Agent",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "agent-id",
			Usage:     "Unique identifier of the agent to retrieve.",
			Required:  true,
			PathParam: "agent_id",
		},
		&requestflag.Flag[int64]{
			Name:      "version",
			Usage:     "Agent version. Omit for the most recent version. Must be at least 1 if specified.",
			QueryPath: "version",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `managed-agents-2026-04-01` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaBedrockAgentsRetrieve,
	HideHelpCommand: true,
}

var betaBedrockAgentsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:    "update",
	Usage:   "Update Agent",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:        "agent-id",
			Usage:       "Unique identifier of the agent to update.",
			Required:    true,
			PathParam:   "agent_id",
			DataAliases: []string{"id"},
		},
		&requestflag.Flag[*string]{
			Name:     "description",
			Usage:    "Description. Omit to preserve; send null to clear.",
			BodyPath: "description",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "mcp-server",
			Usage:    "MCP servers. Full replacement. Omit to preserve; send empty array or `null` to clear. Names must be unique. Maximum 20. Every server must be referenced by an `mcp_toolset` in the agent's resulting `tools`; unreferenced servers are rejected.",
			BodyPath: "mcp_servers",
			Nullable: true,
		},
		&requestflag.Flag[map[string]any]{
			Name:     "metadata",
			Usage:    "Changes to the metadata. Set a key to a string to add or replace it, or to null to delete it. Omit this field to keep the metadata as it is. Do not set the whole field to null. It does not clear the metadata: the service either ignores the null or fails the request with a 400 error and saves nothing. To clear the metadata, set each key to null. The stored metadata is limited to 16 keys (up to 64 characters each) with values up to 512 characters.",
			BodyPath: "metadata",
		},
		&requestflag.Flag[any]{
			Name:     "model",
			Usage:    "Model identifier. Amazon Bedrock takes an inference profile ID, such as `us.anthropic.claude-sonnet-5-5`. The prefix of the ID, such as `us.`, `eu.` or `global.`, decides where the model runs. Amazon Bedrock refuses these with a 400 error: a Claude model name (`claude-sonnet-5-5`), an ID with no geography prefix (`anthropic.claude-sonnet-5-5`) and an inference profile ARN. Send the inference profile ID as a string, or as `id` in an object. Full replacement. Omit to preserve. Cannot be cleared.",
			BodyPath: "model",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "multiagent",
			Usage:    "Multiagent orchestration configuration. Amazon Bedrock supports only the `coordinator` type: a request with any other type fails with a 400 error. Full replacement. Omit to preserve; send null to clear.",
			BodyPath: "multiagent",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Human-readable name. Must be non-empty. Omit to preserve. Cannot be cleared.",
			BodyPath: "name",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "skill",
			Usage:    "Folders of skills. Full replacement. Omit to preserve; send empty array or null to clear. Maximum 20.",
			BodyPath: "skills",
			Nullable: true,
		},
		&requestflag.Flag[*string]{
			Name:     "system",
			Usage:    "System prompt. Omit to preserve; send null to clear.",
			BodyPath: "system",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "tool",
			Usage:    "Tool configurations available to the agent. Full replacement. Omit to preserve; send empty array or null to clear. Maximum 128. `web_fetch` and `web_search` are not supported on Amazon Bedrock: a `configs` entry that names either fails with a 400 error.",
			BodyPath: "tools",
			Nullable: true,
		},
		&requestflag.Flag[*int64]{
			Name:     "version",
			Usage:    "The agent's current version, used to prevent concurrent overwrites. Obtain this value from a create or retrieve response. Must be at least 1 if specified. When supplied, the request fails if it does not match the server's current version; omit, or send null, to apply the update unconditionally.",
			BodyPath: "version",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `managed-agents-2026-04-01` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaBedrockAgentsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"mcp-server": {
		&requestflag.InnerFlag[string]{
			Name:       "mcp-server.gateway-arn",
			Usage:      "ARN of the gateway. Each server of an agent names a different gateway.",
			InnerField: "gateway_arn",
		},
		&requestflag.InnerFlag[string]{
			Name:       "mcp-server.name",
			Usage:      "Unique name for this server, referenced by mcp_toolset configurations. 1-255 characters.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "mcp-server.type",
			Usage:      `Allowed values: "aws_agentcore_gateway".`,
			InnerField: "type",
		},
	},
	"model": {
		&requestflag.InnerFlag[string]{
			Name:       "model.id",
			Usage:      "The inference profile ID of the model, such as `us.anthropic.claude-sonnet-5-5`.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[any]{
			Name:       "model.effort",
			Usage:      "How hard Claude works on each inference call. Accepts a bare level string (`\"high\"`) or `{\"type\": \"high\"}`. When omitted, the model's default level applies, if the model has one. An agent update that omits it and sends the stored model ID keeps the stored level, if the model still accepts that level.",
			InnerField: "effort",
		},
	},
	"multiagent": {
		&requestflag.InnerFlag[[]any]{
			Name:       "multiagent.agents",
			Usage:      "Agents the coordinator may spawn as session threads. 1–20 entries. Each entry is an agent ID string, a versioned `{\"type\":\"agent\",\"id\",\"version\"}` reference, or `{\"type\":\"self\"}` to allow recursive self-invocation. Entries must reference distinct agents (after resolving `self` and string forms); at most one `self`. No two entries can name agents with the same name, in any letter case. Referenced agents must exist, must not be archived, and must not themselves have `multiagent` set (depth limit 1).",
			InnerField: "agents",
		},
		&requestflag.InnerFlag[string]{
			Name:       "multiagent.type",
			Usage:      `Allowed values: "coordinator".`,
			InnerField: "type",
		},
	},
	"skill": {
		&requestflag.InnerFlag[string]{
			Name:       "skill.type",
			Usage:      `Allowed values: "sandbox_path", "s3_mount".`,
			InnerField: "type",
		},
		&requestflag.InnerFlag[string]{
			Name:       "skill.mount-path",
			Usage:      "Where the folder is mounted in the sandbox: a path under `/mnt/` of letters, digits, `.`, `_`, `-` and `/`, with no empty, \".\" or \"..\" segment and no trailing `/`. Up to 1024 characters, and up to 255 characters in each segment. A segment is the text between two `/`, or the text after the last `/`. Not `/mnt/workspace`, `/mnt/memory`, or anything under either.",
			InnerField: "mount_path",
		},
		&requestflag.InnerFlag[string]{
			Name:       "skill.path",
			Usage:      "Absolute path of the folder. Up to 1024 printable ASCII characters, with no \"..\" segment and no template variable. Not `/mnt/memory` or anything under it, because sessions write there.",
			InnerField: "path",
		},
		&requestflag.InnerFlag[string]{
			Name:       "skill.region",
			Usage:      "AWS Region of the bucket, such as `us-east-1`.",
			InnerField: "region",
		},
		&requestflag.InnerFlag[string]{
			Name:       "skill.s3-uri",
			Usage:      "The S3 folder, as `s3://bucket/folder/` with one or more folder names. Up to 1024 characters, with any `{session_id}` filled in. The bucket must be a general purpose bucket. Use the bucket's name, not an access point alias. A folder name can be the template variable `{session_id}`. Send those characters as written: the service replaces them with each session's own ID when that session is created.",
			InnerField: "s3_uri",
		},
	},
	"tool": {
		&requestflag.InnerFlag[string]{
			Name:       "tool.type",
			Usage:      `Allowed values: "agent_toolset_20260401", "mcp_toolset", "custom", "memory_toolset_20261030".`,
			InnerField: "type",
		},
		&requestflag.InnerFlag[any]{
			Name:       "tool.configs",
			InnerField: "configs",
		},
		&requestflag.InnerFlag[any]{
			Name:       "tool.default-config",
			InnerField: "default_config",
		},
		&requestflag.InnerFlag[string]{
			Name:       "tool.description",
			Usage:      "Description of what the tool does, shown to the agent to help it decide when to use the tool.",
			InnerField: "description",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "tool.input-schema",
			Usage:      "JSON Schema defining the expected input parameters for the tool.",
			InnerField: "input_schema",
		},
		&requestflag.InnerFlag[string]{
			Name:       "tool.mcp-server-name",
			Usage:      "Name of the MCP server. Must match a server name from the mcp_servers array. 1-255 characters.",
			InnerField: "mcp_server_name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "tool.name",
			Usage:      "Unique name for the tool. 1-128 characters; letters, digits, underscores, and hyphens.",
			InnerField: "name",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "tool.permission-policy",
			Usage:      "Permission policy for this tool, evaluated by the server for each call. The decision is in `evaluated_permission` on the call's `agent.custom_tool_use` event. On allow the client runs the tool and sends `user.custom_tool_result`. On ask the client first answers with `user.tool_confirmation` naming the event id and, if it allowed the call, runs the tool and sends `user.custom_tool_result` for the same id. On deny the client does not run the tool: the server closes the call with an error result itself, any result the client sends for that id has no effect, and the agent continues. Defaults to always_allow.",
			InnerField: "permission_policy",
		},
	},
})

var betaBedrockAgentsList = cli.Command{
	Name:    "list",
	Usage:   "List Agents",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[any]{
			Name:      "created-at-gte",
			Usage:     "Return agents created at or after this time (inclusive).",
			QueryPath: "created_at[gte]",
		},
		&requestflag.Flag[any]{
			Name:      "created-at-lte",
			Usage:     "Return agents created at or before this time (inclusive).",
			QueryPath: "created_at[lte]",
		},
		&requestflag.Flag[bool]{
			Name:      "include-archived",
			Usage:     "Include archived agents in results. Defaults to false.",
			QueryPath: "include_archived",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum results per page. Default 20, maximum 100.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "page",
			Usage:     "Opaque pagination cursor from a previous response.",
			QueryPath: "page",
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
	Action:          handleBetaBedrockAgentsList,
	HideHelpCommand: true,
}

var betaBedrockAgentsArchive = cli.Command{
	Name:    "archive",
	Usage:   "Archive Agent",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "agent-id",
			Usage:     "Unique identifier of the agent to archive.",
			Required:  true,
			PathParam: "agent_id",
		},
		&requestflag.Flag[[]string]{
			Name:       "beta",
			Usage:      "This endpoint is in beta: requests must send `managed-agents-2026-04-01` in this header.",
			HeaderPath: "anthropic-beta",
		},
	},
	Action:          handleBetaBedrockAgentsArchive,
	HideHelpCommand: true,
}

func handleBetaBedrockAgentsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaBedrockAgentNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Bedrock.Agents.New(ctx, params, options...)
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
		Title:          "beta:bedrock:agents create",
		Transform:      transform,
	})
}

func handleBetaBedrockAgentsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("agent-id") && len(unusedArgs) > 0 {
		cmd.Set("agent-id", unusedArgs[0])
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

	params := anthropic.BetaBedrockAgentGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Bedrock.Agents.Get(
		ctx,
		cmd.Value("agent-id").(string),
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
		Title:          "beta:bedrock:agents retrieve",
		Transform:      transform,
	})
}

func handleBetaBedrockAgentsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("agent-id") && len(unusedArgs) > 0 {
		cmd.Set("agent-id", unusedArgs[0])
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

	params := anthropic.BetaBedrockAgentUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Bedrock.Agents.Update(
		ctx,
		cmd.Value("agent-id").(string),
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
		Title:          "beta:bedrock:agents update",
		Transform:      transform,
	})
}

func handleBetaBedrockAgentsList(ctx context.Context, cmd *cli.Command) error {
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

	params := anthropic.BetaBedrockAgentListParams{}

	format := "explore"
	explicitFormat := cmd.Root().IsSet("format")
	if explicitFormat {
		format = cmd.Root().String("format")
	}
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Beta.Bedrock.Agents.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "beta:bedrock:agents list",
			Transform:      transform,
		})
	} else {
		iter := client.Beta.Bedrock.Agents.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "beta:bedrock:agents list",
			Transform:      transform,
		})
	}
}

func handleBetaBedrockAgentsArchive(ctx context.Context, cmd *cli.Command) error {
	client := anthropic.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("agent-id") && len(unusedArgs) > 0 {
		cmd.Set("agent-id", unusedArgs[0])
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

	params := anthropic.BetaBedrockAgentArchiveParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Beta.Bedrock.Agents.Archive(
		ctx,
		cmd.Value("agent-id").(string),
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
		Title:          "beta:bedrock:agents archive",
		Transform:      transform,
	})
}
