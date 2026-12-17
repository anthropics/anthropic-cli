package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
)

func TestBetaSessionsCreate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:sessions", "create",
			"--agent", "agent_011CZkYpogX7uDKUyvBTophP",
			"--environment-id", "env_011CZkZ9X2dpNyB7HsEFoRfW",
			"--async-tools", "{type: enabled}",
			"--budget", "{max_list_cost: {amount: '2500', currency: USD}, type: limit}",
			"--initial-event", "{content: [{text: 'Where is my order #1234?', type: text}], type: user.message}",
			"--metadata", "{foo: string}",
			"--resource", "{file_id: file_011CNha8iCJcU1wXNR6q4V8w, type: file, mount_path: /uploads/receipt.pdf}",
			"--title", "Order #1234 inquiry",
			"--vault-id", "string",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaSessionsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:sessions", "create",
			"--agent", "agent_011CZkYpogX7uDKUyvBTophP",
			"--environment-id", "env_011CZkZ9X2dpNyB7HsEFoRfW",
			"--async-tools", "{type: enabled}",
			"--budget.max-list-cost", "{amount: '2500', currency: USD}",
			"--budget.type", "limit",
			"--initial-event", "{content: [{text: 'Where is my order #1234?', type: text}], type: user.message}",
			"--metadata", "{foo: string}",
			"--resource", "{file_id: file_011CNha8iCJcU1wXNR6q4V8w, type: file, mount_path: /uploads/receipt.pdf}",
			"--title", "Order #1234 inquiry",
			"--vault-id", "string",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"agent: agent_011CZkYpogX7uDKUyvBTophP\n" +
			"environment_id: env_011CZkZ9X2dpNyB7HsEFoRfW\n" +
			"async_tools:\n" +
			"  type: enabled\n" +
			"budget:\n" +
			"  max_list_cost:\n" +
			"    amount: '2500'\n" +
			"    currency: USD\n" +
			"  type: limit\n" +
			"initial_events:\n" +
			"  - content:\n" +
			"      - text: 'Where is my order #1234?'\n" +
			"        type: text\n" +
			"    type: user.message\n" +
			"metadata:\n" +
			"  foo: string\n" +
			"resources:\n" +
			"  - file_id: file_011CNha8iCJcU1wXNR6q4V8w\n" +
			"    type: file\n" +
			"    mount_path: /uploads/receipt.pdf\n" +
			"title: 'Order #1234 inquiry'\n" +
			"vault_ids:\n" +
			"  - string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:sessions", "create",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaSessionsRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:sessions", "retrieve",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaSessionsUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:sessions", "update",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--agent", "{mcp_servers: [{name: example-mcp, type: url, url: https://example-server.modelcontextprotocol.io/sse, skills: {type: enabled, default_config: {permission_policy: {type: always_allow}}}}], tools: [{type: agent_toolset_20260401, configs: [{name: bash, enabled: true, permission_policy: {type: always_allow}, type: bash}], default_config: {enabled: true, permission_policy: {type: always_allow}}}]}",
			"--budget", "{max_list_cost: {amount: '2500', currency: USD}, type: limit}",
			"--metadata", "{foo: string}",
			"--title", "Order #1234 inquiry",
			"--vault-id", "string",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaSessionsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:sessions", "update",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--agent.mcp-servers", "[{name: example-mcp, type: url, url: https://example-server.modelcontextprotocol.io/sse, skills: {type: enabled, default_config: {permission_policy: {type: always_allow}}}}]",
			"--agent.tools", "[{type: agent_toolset_20260401, configs: [{name: bash, enabled: true, permission_policy: {type: always_allow}, type: bash}], default_config: {enabled: true, permission_policy: {type: always_allow}}}]",
			"--budget.max-list-cost", "{amount: '2500', currency: USD}",
			"--budget.type", "limit",
			"--metadata", "{foo: string}",
			"--title", "Order #1234 inquiry",
			"--vault-id", "string",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"agent:\n" +
			"  mcp_servers:\n" +
			"    - name: example-mcp\n" +
			"      type: url\n" +
			"      url: https://example-server.modelcontextprotocol.io/sse\n" +
			"      skills:\n" +
			"        type: enabled\n" +
			"        default_config:\n" +
			"          permission_policy:\n" +
			"            type: always_allow\n" +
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
			"title: 'Order #1234 inquiry'\n" +
			"vault_ids:\n" +
			"  - string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:sessions", "update",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaSessionsList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:sessions", "list",
			"--max-items", "10",
			"--agent-id", "agent_id",
			"--agent-version", "0",
			"--created-at-gt", "'2019-12-27T18:11:19.117Z'",
			"--created-at-gte", "'2019-12-27T18:11:19.117Z'",
			"--created-at-lt", "'2019-12-27T18:11:19.117Z'",
			"--created-at-lte", "'2019-12-27T18:11:19.117Z'",
			"--deployment-id", "deployment_id",
			"--include-archived=true",
			"--limit", "0",
			"--memory-store-id", "memory_store_id",
			"--order", "asc",
			"--page", "page",
			"--status", "rescheduling",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaSessionsDelete(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:sessions", "delete",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaSessionsArchive(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:sessions", "archive",
			"--session-id", "sesn_011CZkZAtmR3yMPDzynEDxu7",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}
