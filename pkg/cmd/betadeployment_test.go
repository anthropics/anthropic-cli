package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
)

func TestBetaDeploymentsCreate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "create",
			"--agent", "{id: agent_011CZkYpogX7uDKUyvBTophP, type: agent, version: 0}",
			"--environment-id", "env_011CZkZ9X2dpNyB7HsEFoRfW",
			"--initial-event", "{content: [{text: Compile yesterday's orders into report.md., type: text}], type: user.message}",
			"--name", "Daily order report",
			"--async-tools", "{type: enabled}",
			"--budget", "{max_list_cost: {amount: '2500', currency: USD}, type: limit}",
			"--description", "description",
			"--metadata", "{foo: string}",
			"--resource", "{file_id: file_011CNha8iCJcU1wXNR6q4V8w, type: file, mount_path: /uploads/receipt.pdf}",
			"--schedule", "{expression: 0 9 * * 1-5, timezone: America/Los_Angeles, type: cron}",
			"--vault-id", "string",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaDeploymentsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "create",
			"--agent", "{id: agent_011CZkYpogX7uDKUyvBTophP, type: agent, version: 0}",
			"--environment-id", "env_011CZkZ9X2dpNyB7HsEFoRfW",
			"--initial-event", "{content: [{text: Compile yesterday's orders into report.md., type: text}], type: user.message}",
			"--name", "Daily order report",
			"--async-tools", "{type: enabled}",
			"--budget.max-list-cost", "{amount: '2500', currency: USD}",
			"--budget.type", "limit",
			"--description", "description",
			"--metadata", "{foo: string}",
			"--resource", "{file_id: file_011CNha8iCJcU1wXNR6q4V8w, type: file, mount_path: /uploads/receipt.pdf}",
			"--schedule.expression", "0 9 * * 1-5",
			"--schedule.timezone", "America/Los_Angeles",
			"--schedule.type", "cron",
			"--vault-id", "string",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"agent:\n" +
			"  id: agent_011CZkYpogX7uDKUyvBTophP\n" +
			"  type: agent\n" +
			"  version: 0\n" +
			"environment_id: env_011CZkZ9X2dpNyB7HsEFoRfW\n" +
			"initial_events:\n" +
			"  - content:\n" +
			"      - text: Compile yesterday's orders into report.md.\n" +
			"        type: text\n" +
			"    type: user.message\n" +
			"name: Daily order report\n" +
			"async_tools:\n" +
			"  type: enabled\n" +
			"budget:\n" +
			"  max_list_cost:\n" +
			"    amount: '2500'\n" +
			"    currency: USD\n" +
			"  type: limit\n" +
			"description: description\n" +
			"metadata:\n" +
			"  foo: string\n" +
			"resources:\n" +
			"  - file_id: file_011CNha8iCJcU1wXNR6q4V8w\n" +
			"    type: file\n" +
			"    mount_path: /uploads/receipt.pdf\n" +
			"schedule:\n" +
			"  expression: 0 9 * * 1-5\n" +
			"  timezone: America/Los_Angeles\n" +
			"  type: cron\n" +
			"vault_ids:\n" +
			"  - string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "create",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaDeploymentsRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "retrieve",
			"--deployment-id", "depl_011CZkZcDH3vPqd7xnEfwTai",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaDeploymentsUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "update",
			"--deployment-id", "depl_011CZkZcDH3vPqd7xnEfwTai",
			"--agent", "string",
			"--async-tools", "{type: enabled}",
			"--budget", "{max_list_cost: {amount: '2500', currency: USD}, type: limit}",
			"--description", "description",
			"--environment-id", "environment_id",
			"--initial-event", "{content: [{text: 'Where is my order #1234?', type: text}], type: user.message}",
			"--metadata", "{foo: string}",
			"--name", "name",
			"--resource", "{file_id: file_011CNha8iCJcU1wXNR6q4V8w, type: file, mount_path: /uploads/receipt.pdf}",
			"--schedule", "{expression: 0 9 * * 1-5, timezone: America/Los_Angeles, type: cron}",
			"--vault-id", "string",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaDeploymentsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "update",
			"--deployment-id", "depl_011CZkZcDH3vPqd7xnEfwTai",
			"--agent", "string",
			"--async-tools", "{type: enabled}",
			"--budget.max-list-cost", "{amount: '2500', currency: USD}",
			"--budget.type", "limit",
			"--description", "description",
			"--environment-id", "environment_id",
			"--initial-event", "{content: [{text: 'Where is my order #1234?', type: text}], type: user.message}",
			"--metadata", "{foo: string}",
			"--name", "name",
			"--resource", "{file_id: file_011CNha8iCJcU1wXNR6q4V8w, type: file, mount_path: /uploads/receipt.pdf}",
			"--schedule.expression", "0 9 * * 1-5",
			"--schedule.timezone", "America/Los_Angeles",
			"--schedule.type", "cron",
			"--vault-id", "string",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"agent: string\n" +
			"async_tools:\n" +
			"  type: enabled\n" +
			"budget:\n" +
			"  max_list_cost:\n" +
			"    amount: '2500'\n" +
			"    currency: USD\n" +
			"  type: limit\n" +
			"description: description\n" +
			"environment_id: environment_id\n" +
			"initial_events:\n" +
			"  - content:\n" +
			"      - text: 'Where is my order #1234?'\n" +
			"        type: text\n" +
			"    type: user.message\n" +
			"metadata:\n" +
			"  foo: string\n" +
			"name: name\n" +
			"resources:\n" +
			"  - file_id: file_011CNha8iCJcU1wXNR6q4V8w\n" +
			"    type: file\n" +
			"    mount_path: /uploads/receipt.pdf\n" +
			"schedule:\n" +
			"  expression: 0 9 * * 1-5\n" +
			"  timezone: America/Los_Angeles\n" +
			"  type: cron\n" +
			"vault_ids:\n" +
			"  - string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "update",
			"--deployment-id", "depl_011CZkZcDH3vPqd7xnEfwTai",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaDeploymentsList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "list",
			"--max-items", "10",
			"--agent-id", "agent_id",
			"--created-at-gte", "'2019-12-27T18:11:19.117Z'",
			"--created-at-lte", "'2019-12-27T18:11:19.117Z'",
			"--include-archived=true",
			"--limit", "0",
			"--page", "page",
			"--status", "active",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaDeploymentsArchive(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "archive",
			"--deployment-id", "depl_011CZkZcDH3vPqd7xnEfwTai",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaDeploymentsPause(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "pause",
			"--deployment-id", "depl_011CZkZcDH3vPqd7xnEfwTai",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaDeploymentsRun(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "run",
			"--deployment-id", "depl_011CZkZcDH3vPqd7xnEfwTai",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaDeploymentsUnpause(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:deployments", "unpause",
			"--deployment-id", "depl_011CZkZcDH3vPqd7xnEfwTai",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}
