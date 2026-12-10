package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestBetaOrganizationAppsProjectTagKeysValuesCreate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:apps:project-tag-keys:values", "create",
			"--project-tag-key-id", "project_tag_key_id",
			"--value", "x",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("value: x")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:apps:project-tag-keys:values", "create",
			"--project-tag-key-id", "project_tag_key_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationAppsProjectTagKeysValuesList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:apps:project-tag-keys:values", "list",
			"--max-items", "10",
			"--project-tag-key-id", "project_tag_key_id",
			"--include-archived=true",
			"--limit", "1",
			"--page", "page",
			"--prefix", "x",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
