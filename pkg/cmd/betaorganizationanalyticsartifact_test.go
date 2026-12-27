package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestBetaOrganizationAnalyticsArtifactsList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:analytics:artifacts", "list",
			"--max-items", "10",
			"--date", "'2026-09-01'",
			"--filter", "string",
			"--group-by", "product",
			"--limit", "1",
			"--page", "page",
		)
	})
}
