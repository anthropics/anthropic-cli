package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestBetaOrganizationAcademyEnrollmentsList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:academy:enrollments", "list",
			"--max-items", "10",
			"--limit", "1",
			"--order", "asc",
			"--order-by", "created_at",
			"--page", "x",
			"--updated-at-gt", "'2019-12-27T18:11:19.117Z'",
			"--updated-at-gte", "'2019-12-27T18:11:19.117Z'",
			"--updated-at-lt", "'2019-12-27T18:11:19.117Z'",
			"--updated-at-lte", "'2019-12-27T18:11:19.117Z'",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
