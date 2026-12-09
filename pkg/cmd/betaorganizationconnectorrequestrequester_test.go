package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestBetaOrganizationConnectorRequestsRequestersList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:connector-requests:requesters", "list",
			"--max-items", "10",
			"--directory-connector-id", "directory_connector_id",
			"--actor-id", "string",
			"--limit", "1",
			"--organization-id", "organization_id",
			"--page", "page",
			"--resolution-id", "string",
			"--status", "approved",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
