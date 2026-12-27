package cmd

import (
	"strings"
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestOrganizationPluginMarketplacesRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"organization:plugin-marketplaces", "retrieve",
			"--marketplace-id", "marketplace_id",
			"--organization-id", "organization_id",
		)
	})
}

func TestOrganizationPluginMarketplacesUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"organization:plugin-marketplaces", "update",
			"--marketplace-id", "marketplace_id",
			"--default-installation-preference", "available",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("default_installation_preference: available")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"organization:plugin-marketplaces", "update",
			"--marketplace-id", "marketplace_id",
		)
	})
}

func TestOrganizationPluginMarketplacesList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"organization:plugin-marketplaces", "list",
			"--max-items", "10",
			"--limit", "1",
			"--organization-id", "organization_id",
			"--owner-type", "organization",
			"--page", "page",
			"--source", "directory",
		)
	})
}

func TestOrganizationPluginMarketplacesValidateArchive(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"organization:plugin-marketplaces", "validate-archive",
			"--archive", mocktest.TestFile(t, "Example data"),
		)
	})

	t.Run("piping data", func(t *testing.T) {
		testFile := mocktest.TestFile(t, "Example data")
		// Test piping YAML data over stdin
		pipeDataStr := "archive: Example data"
		pipeDataStr = strings.ReplaceAll(pipeDataStr, "Example data", testFile)
		pipeData := []byte(pipeDataStr)
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"organization:plugin-marketplaces", "validate-archive",
		)
	})
}

func TestOrganizationPluginMarketplacesValidateRepository(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"organization:plugin-marketplaces", "validate-repository",
			"--repository-url", "https://github.com/example-org/example-marketplace",
			"--ref", "main",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"repository_url: https://github.com/example-org/example-marketplace\n" +
			"ref: main\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"organization:plugin-marketplaces", "validate-repository",
		)
	})
}
