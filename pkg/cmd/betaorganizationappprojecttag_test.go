package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestBetaOrganizationAppsProjectsTagsRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:apps:projects:tags", "retrieve",
			"--claude-project-id", "claude_project_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationAppsProjectsTagsUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:apps:projects:tags", "update",
			"--claude-project-id", "claude_project_id",
			"--tags", "{foo: x}",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"tags:\n" +
			"  foo: x\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:apps:projects:tags", "update",
			"--claude-project-id", "claude_project_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
