package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
)

func TestBetaBedrockAgentsCreate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:agents", "create",
			"--execution-identity", "{role_arn: arn:aws:iam::111122223333:role/ExampleAgentRole, type: aws_role}",
			"--model", "us.anthropic.claude-sonnet-5-5",
			"--name", "My First Agent",
			"--description", "A general-purpose starter agent.",
			"--mcp-server", "{gateway_arn: arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5, name: example-mcp, type: aws_agentcore_gateway}",
			"--metadata", "{foo: bar}",
			"--multiagent", "{agents: [agent_011CZkYqphY8vELVzwCUpqiQ, {type: self}], type: coordinator}",
			"--skill", "{path: /workspace/skills, type: sandbox_path}",
			"--system", "You are a general-purpose agent that can research, write code, run commands, and use connected tools to complete the user's task end to end.",
			"--tool", "{type: agent_toolset_20260401, configs: [{name: bash, enabled: true, permission_policy: {type: always_allow}, type: bash}], default_config: {enabled: true, permission_policy: {type: always_allow}}}",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaBedrockAgentsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:agents", "create",
			"--execution-identity.role-arn", "arn:aws:iam::111122223333:role/ExampleAgentRole",
			"--execution-identity.type", "aws_role",
			"--model", "us.anthropic.claude-sonnet-5-5",
			"--name", "My First Agent",
			"--description", "A general-purpose starter agent.",
			"--mcp-server.gateway-arn", "arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5",
			"--mcp-server.name", "example-mcp",
			"--mcp-server.type", "aws_agentcore_gateway",
			"--metadata", "{foo: bar}",
			"--multiagent.agents", "[agent_011CZkYqphY8vELVzwCUpqiQ, {type: self}]",
			"--multiagent.type", "coordinator",
			"--skill", "{path: /workspace/skills, type: sandbox_path}",
			"--system", "You are a general-purpose agent that can research, write code, run commands, and use connected tools to complete the user's task end to end.",
			"--tool", "{type: agent_toolset_20260401, configs: [{name: bash, enabled: true, permission_policy: {type: always_allow}, type: bash}], default_config: {enabled: true, permission_policy: {type: always_allow}}}",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"execution_identity:\n" +
			"  role_arn: arn:aws:iam::111122223333:role/ExampleAgentRole\n" +
			"  type: aws_role\n" +
			"model: us.anthropic.claude-sonnet-5-5\n" +
			"name: My First Agent\n" +
			"description: A general-purpose starter agent.\n" +
			"mcp_servers:\n" +
			"  - gateway_arn: >-\n" +
			"      arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5\n" +
			"    name: example-mcp\n" +
			"    type: aws_agentcore_gateway\n" +
			"metadata:\n" +
			"  foo: bar\n" +
			"multiagent:\n" +
			"  agents:\n" +
			"    - agent_011CZkYqphY8vELVzwCUpqiQ\n" +
			"    - type: self\n" +
			"  type: coordinator\n" +
			"skills:\n" +
			"  - path: /workspace/skills\n" +
			"    type: sandbox_path\n" +
			"system: >-\n" +
			"  You are a general-purpose agent that can research, write code, run commands,\n" +
			"  and use connected tools to complete the user's task end to end.\n" +
			"tools:\n" +
			"  - type: agent_toolset_20260401\n" +
			"    configs:\n" +
			"      - name: bash\n" +
			"        enabled: true\n" +
			"        permission_policy:\n" +
			"          type: always_allow\n" +
			"        type: bash\n" +
			"    default_config:\n" +
			"      enabled: true\n" +
			"      permission_policy:\n" +
			"        type: always_allow\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:agents", "create",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockAgentsRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:agents", "retrieve",
			"--agent-id", "agent_011CZkYpogX7uDKUyvBTophP",
			"--version", "0",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockAgentsUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:agents", "update",
			"--agent-id", "agent_011CZkYpogX7uDKUyvBTophP",
			"--description", "description",
			"--mcp-server", "{gateway_arn: arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5, name: example-mcp, type: aws_agentcore_gateway}",
			"--metadata", "{foo: string}",
			"--model", "{id: us.anthropic.claude-sonnet-5-5, effort: low}",
			"--multiagent", "{agents: [agent_011CZkYqphY8vELVzwCUpqiQ, {type: self}], type: coordinator}",
			"--name", "x",
			"--skill", "{path: /workspace/skills, type: sandbox_path}",
			"--system", "You are a general-purpose agent that can research, write code, run commands, and use connected tools to complete the user's task end to end.",
			"--tool", "{type: agent_toolset_20260401, configs: [{name: bash, enabled: true, permission_policy: {type: always_allow}, type: bash}], default_config: {enabled: true, permission_policy: {type: always_allow}}}",
			"--version", "1",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaBedrockAgentsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:agents", "update",
			"--agent-id", "agent_011CZkYpogX7uDKUyvBTophP",
			"--description", "description",
			"--mcp-server.gateway-arn", "arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5",
			"--mcp-server.name", "example-mcp",
			"--mcp-server.type", "aws_agentcore_gateway",
			"--metadata", "{foo: string}",
			"--model", "{id: us.anthropic.claude-sonnet-5-5, effort: low}",
			"--multiagent.agents", "[agent_011CZkYqphY8vELVzwCUpqiQ, {type: self}]",
			"--multiagent.type", "coordinator",
			"--name", "x",
			"--skill", "{path: /workspace/skills, type: sandbox_path}",
			"--system", "You are a general-purpose agent that can research, write code, run commands, and use connected tools to complete the user's task end to end.",
			"--tool", "{type: agent_toolset_20260401, configs: [{name: bash, enabled: true, permission_policy: {type: always_allow}, type: bash}], default_config: {enabled: true, permission_policy: {type: always_allow}}}",
			"--version", "1",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"description: description\n" +
			"mcp_servers:\n" +
			"  - gateway_arn: >-\n" +
			"      arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5\n" +
			"    name: example-mcp\n" +
			"    type: aws_agentcore_gateway\n" +
			"metadata:\n" +
			"  foo: string\n" +
			"model:\n" +
			"  id: us.anthropic.claude-sonnet-5-5\n" +
			"  effort: low\n" +
			"multiagent:\n" +
			"  agents:\n" +
			"    - agent_011CZkYqphY8vELVzwCUpqiQ\n" +
			"    - type: self\n" +
			"  type: coordinator\n" +
			"name: x\n" +
			"skills:\n" +
			"  - path: /workspace/skills\n" +
			"    type: sandbox_path\n" +
			"system: >-\n" +
			"  You are a general-purpose agent that can research, write code, run commands,\n" +
			"  and use connected tools to complete the user's task end to end.\n" +
			"tools:\n" +
			"  - type: agent_toolset_20260401\n" +
			"    configs:\n" +
			"      - name: bash\n" +
			"        enabled: true\n" +
			"        permission_policy:\n" +
			"          type: always_allow\n" +
			"        type: bash\n" +
			"    default_config:\n" +
			"      enabled: true\n" +
			"      permission_policy:\n" +
			"        type: always_allow\n" +
			"version: 1\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:agents", "update",
			"--agent-id", "agent_011CZkYpogX7uDKUyvBTophP",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockAgentsList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:agents", "list",
			"--max-items", "10",
			"--created-at-gte", "'2019-12-27T18:11:19.117Z'",
			"--created-at-lte", "'2019-12-27T18:11:19.117Z'",
			"--include-archived=true",
			"--limit", "0",
			"--page", "page",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockAgentsArchive(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:agents", "archive",
			"--agent-id", "agent_011CZkYpogX7uDKUyvBTophP",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
