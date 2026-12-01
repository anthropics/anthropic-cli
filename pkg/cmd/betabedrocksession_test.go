package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
)

func TestBetaBedrockSessionsCreate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:sessions", "create",
			"--agent", "agent_011CZkYpogX7uDKUyvBTophP",
			"--environment-id", "arn:aws:bedrock-agentcore:us-east-1:111122223333:runtime/example-sandbox-a1b2c3d4e5",
			"--budget", "{max_list_cost: {amount: '2500', currency: USD}, type: limit}",
			"--execution-identity", "{role_arn: arn:aws:iam::111122223333:role/ExampleRole, type: aws_role}",
			"--initial-event", "{content: [{text: Summarize claim 2291., type: text}], type: user.message}",
			"--metadata", "{foo: string}",
			"--resource", "{mount_as: read_write, mount_path: /mnt/outputs, region: us-east-1, s3_uri: 's3://acme-agents/outputs/{session_id}/', type: s3_mount, description: The finished claim report, instructions: Cite the file and page for every fact you take from these., is_output: true}",
			"--role-arn", "arn:y:iam::i:role/y",
			"--title", "Claim 2291",
			"--working-directory", "/",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaBedrockSessionsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:sessions", "create",
			"--agent", "agent_011CZkYpogX7uDKUyvBTophP",
			"--environment-id", "arn:aws:bedrock-agentcore:us-east-1:111122223333:runtime/example-sandbox-a1b2c3d4e5",
			"--budget.max-list-cost", "{amount: '2500', currency: USD}",
			"--budget.type", "limit",
			"--execution-identity.role-arn", "arn:aws:iam::111122223333:role/ExampleRole",
			"--execution-identity.type", "aws_role",
			"--initial-event.content", "[{text: Summarize claim 2291., type: text}]",
			"--initial-event.type", "user.message",
			"--metadata", "{foo: string}",
			"--resource", "{mount_as: read_write, mount_path: /mnt/outputs, region: us-east-1, s3_uri: 's3://acme-agents/outputs/{session_id}/', type: s3_mount, description: The finished claim report, instructions: Cite the file and page for every fact you take from these., is_output: true}",
			"--role-arn", "arn:y:iam::i:role/y",
			"--title", "Claim 2291",
			"--working-directory", "/",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"agent: agent_011CZkYpogX7uDKUyvBTophP\n" +
			"environment_id: >-\n" +
			"  arn:aws:bedrock-agentcore:us-east-1:111122223333:runtime/example-sandbox-a1b2c3d4e5\n" +
			"budget:\n" +
			"  max_list_cost:\n" +
			"    amount: '2500'\n" +
			"    currency: USD\n" +
			"  type: limit\n" +
			"execution_identity:\n" +
			"  role_arn: arn:aws:iam::111122223333:role/ExampleRole\n" +
			"  type: aws_role\n" +
			"initial_events:\n" +
			"  - content:\n" +
			"      - text: Summarize claim 2291.\n" +
			"        type: text\n" +
			"    type: user.message\n" +
			"metadata:\n" +
			"  foo: string\n" +
			"resources:\n" +
			"  - mount_as: read_write\n" +
			"    mount_path: /mnt/outputs\n" +
			"    region: us-east-1\n" +
			"    s3_uri: s3://acme-agents/outputs/{session_id}/\n" +
			"    type: s3_mount\n" +
			"    description: The finished claim report\n" +
			"    instructions: Cite the file and page for every fact you take from these.\n" +
			"    is_output: true\n" +
			"role_arn: arn:y:iam::i:role/y\n" +
			"title: Claim 2291\n" +
			"working_directory: /\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:sessions", "create",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockSessionsRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:sessions", "retrieve",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockSessionsUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:sessions", "update",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--agent", "{mcp_servers: [{gateway_arn: arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5, name: example-mcp, type: aws_agentcore_gateway}], tools: [{type: agent_toolset_20260401, configs: [{name: bash, enabled: true, permission_policy: {type: always_allow}, type: bash}], default_config: {enabled: true, permission_policy: {type: always_allow}}}]}",
			"--budget", "{max_list_cost: {amount: '2500', currency: USD}, type: limit}",
			"--metadata", "{foo: string}",
			"--title", "Claim 2291",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaBedrockSessionsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:sessions", "update",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--agent.mcp-servers", "[{gateway_arn: arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5, name: example-mcp, type: aws_agentcore_gateway}]",
			"--agent.tools", "[{type: agent_toolset_20260401, configs: [{name: bash, enabled: true, permission_policy: {type: always_allow}, type: bash}], default_config: {enabled: true, permission_policy: {type: always_allow}}}]",
			"--budget.max-list-cost", "{amount: '2500', currency: USD}",
			"--budget.type", "limit",
			"--metadata", "{foo: string}",
			"--title", "Claim 2291",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"agent:\n" +
			"  mcp_servers:\n" +
			"    - gateway_arn: >-\n" +
			"        arn:aws:bedrock-agentcore:us-east-1:111122223333:gateway/example-gateway-a1b2c3d4e5\n" +
			"      name: example-mcp\n" +
			"      type: aws_agentcore_gateway\n" +
			"  tools:\n" +
			"    - type: agent_toolset_20260401\n" +
			"      configs:\n" +
			"        - name: bash\n" +
			"          enabled: true\n" +
			"          permission_policy:\n" +
			"            type: always_allow\n" +
			"          type: bash\n" +
			"      default_config:\n" +
			"        enabled: true\n" +
			"        permission_policy:\n" +
			"          type: always_allow\n" +
			"budget:\n" +
			"  max_list_cost:\n" +
			"    amount: '2500'\n" +
			"    currency: USD\n" +
			"  type: limit\n" +
			"metadata:\n" +
			"  foo: string\n" +
			"title: Claim 2291\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:sessions", "update",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockSessionsList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:sessions", "list",
			"--max-items", "10",
			"--agent-id", "agent_id",
			"--agent-version", "0",
			"--created-at-gt", "'2019-12-27T18:11:19.117Z'",
			"--created-at-gte", "'2019-12-27T18:11:19.117Z'",
			"--created-at-lt", "'2019-12-27T18:11:19.117Z'",
			"--created-at-lte", "'2019-12-27T18:11:19.117Z'",
			"--created-by-me=true",
			"--include-archived=true",
			"--limit", "0",
			"--memory-store-id", "memory_store_id",
			"--order", "asc",
			"--page", "page",
			"--status", "rescheduling",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockSessionsDelete(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:sessions", "delete",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockSessionsArchive(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:sessions", "archive",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
