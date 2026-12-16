package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestOrganizationTelemetryDestinationsWorkspacesList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"organization:telemetry-destinations:workspaces", "list",
			"--max-items", "10",
			"--destination-id", "destination_id",
			"--limit", "0",
			"--page", "page",
		)
	})
}

func TestOrganizationTelemetryDestinationsWorkspacesAdd(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"organization:telemetry-destinations:workspaces", "add",
			"--destination-id", "destination_id",
			"--workspace-id", "workspace_id",
		)
	})
}

func TestOrganizationTelemetryDestinationsWorkspacesRemove(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"organization:telemetry-destinations:workspaces", "remove",
			"--destination-id", "destination_id",
			"--workspace-id", "workspace_id",
		)
	})
}
