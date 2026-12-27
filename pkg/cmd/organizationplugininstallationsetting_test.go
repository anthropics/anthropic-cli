package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestOrganizationPluginsInstallationSettingsUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"organization:plugins:installation-settings", "update",
			"--plugin-id", "plugin_id",
			"--target", "target",
			"--installation-preference", "required",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("installation_preference: required")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"organization:plugins:installation-settings", "update",
			"--plugin-id", "plugin_id",
			"--target", "target",
		)
	})
}

func TestOrganizationPluginsInstallationSettingsList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"organization:plugins:installation-settings", "list",
			"--max-items", "10",
			"--plugin-id", "plugin_id",
			"--limit", "1",
			"--organization-id", "organization_id",
			"--page", "page",
			"--target-type", "organization",
		)
	})
}

func TestOrganizationPluginsInstallationSettingsRemove(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"organization:plugins:installation-settings", "remove",
			"--plugin-id", "plugin_id",
			"--target", "target",
		)
	})
}
