package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestBetaOrganizationConnectorRequestsRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:connector-requests", "retrieve",
			"--directory-connector-id", "directory_connector_id",
			"--organization-id", "organization_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationConnectorRequestsList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:connector-requests", "list",
			"--max-items", "10",
			"--actor-id", "string",
			"--directory-connector-id", "string",
			"--limit", "1",
			"--organization-id", "organization_id",
			"--page", "page",
			"--status", "approved",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationConnectorRequestsApprove(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:connector-requests", "approve",
			"--directory-connector-id", "directory_connector_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationConnectorRequestsDeny(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:connector-requests", "deny",
			"--directory-connector-id", "directory_connector_id",
			"--block=true",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("block: true")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:connector-requests", "deny",
			"--directory-connector-id", "directory_connector_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
