package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestBetaOrganizationConnectorRequestBlocksRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:connector-request-blocks", "retrieve",
			"--directory-connector-id", "directory_connector_id",
			"--organization-id", "organization_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationConnectorRequestBlocksList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:connector-request-blocks", "list",
			"--max-items", "10",
			"--limit", "1",
			"--organization-id", "organization_id",
			"--page", "page",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationConnectorRequestBlocksDelete(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:connector-request-blocks", "delete",
			"--directory-connector-id", "directory_connector_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationConnectorRequestBlocksSet(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:connector-request-blocks", "set",
			"--directory-connector-id", "directory_connector_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
