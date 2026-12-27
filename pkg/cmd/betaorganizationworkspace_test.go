package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
)

func TestBetaOrganizationWorkspacesCreate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:workspaces", "create",
			"--name", "Workspace Name",
			"--data-residency", "{allowed_inference_geos: unrestricted, default_inference_geo: global, workspace_geo: us}",
			"--display-color", "#6C5BB9",
			"--external-key-id", "ekey_01SDCCSbTxrXDpWc1phhtcfK",
			"--inference-data-privacy", "{human_review: {type: disabled}, safeguards_storage: {type: internal}, transcripts_storage: {type: internal}}",
			"--tags", "{env: prod, team: platform}",
			"--user-profile-id", "uprof_01SDCCSbTxrXDpWc1phhtcfK",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaOrganizationWorkspacesCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:workspaces", "create",
			"--name", "Workspace Name",
			"--data-residency.allowed-inference-geos", "unrestricted",
			"--data-residency.default-inference-geo", "global",
			"--data-residency.workspace-geo", "us",
			"--display-color", "#6C5BB9",
			"--external-key-id", "ekey_01SDCCSbTxrXDpWc1phhtcfK",
			"--inference-data-privacy.human-review", "{type: disabled}",
			"--inference-data-privacy.safeguards-storage", "{type: internal}",
			"--inference-data-privacy.transcripts-storage", "{type: internal}",
			"--tags", "{env: prod, team: platform}",
			"--user-profile-id", "uprof_01SDCCSbTxrXDpWc1phhtcfK",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: Workspace Name\n" +
			"data_residency:\n" +
			"  allowed_inference_geos: unrestricted\n" +
			"  default_inference_geo: global\n" +
			"  workspace_geo: us\n" +
			"display_color: '#6C5BB9'\n" +
			"external_key_id: ekey_01SDCCSbTxrXDpWc1phhtcfK\n" +
			"inference_data_privacy:\n" +
			"  human_review:\n" +
			"    type: disabled\n" +
			"  safeguards_storage:\n" +
			"    type: internal\n" +
			"  transcripts_storage:\n" +
			"    type: internal\n" +
			"tags:\n" +
			"  env: prod\n" +
			"  team: platform\n" +
			"user_profile_id: uprof_01SDCCSbTxrXDpWc1phhtcfK\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:workspaces", "create",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationWorkspacesRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:workspaces", "retrieve",
			"--workspace-id", "workspace_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationWorkspacesUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:workspaces", "update",
			"--workspace-id", "workspace_id",
			"--data-residency", "{allowed_inference_geos: unrestricted, default_inference_geo: global}",
			"--display-color", "#6C5BB9",
			"--external-key-id", "ekey_01SDCCSbTxrXDpWc1phhtcfK",
			"--inference-data-privacy", "{human_review: {type: disabled}, safeguards_storage: {type: internal}, transcripts_storage: {type: internal}}",
			"--name", "Workspace Name",
			"--tags", "{env: prod, team: platform}",
			"--user-profile-id", "uprof_01SDCCSbTxrXDpWc1phhtcfK",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaOrganizationWorkspacesUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:workspaces", "update",
			"--workspace-id", "workspace_id",
			"--data-residency.allowed-inference-geos", "unrestricted",
			"--data-residency.default-inference-geo", "global",
			"--display-color", "#6C5BB9",
			"--external-key-id", "ekey_01SDCCSbTxrXDpWc1phhtcfK",
			"--inference-data-privacy.human-review", "{type: disabled}",
			"--inference-data-privacy.safeguards-storage", "{type: internal}",
			"--inference-data-privacy.transcripts-storage", "{type: internal}",
			"--name", "Workspace Name",
			"--tags", "{env: prod, team: platform}",
			"--user-profile-id", "uprof_01SDCCSbTxrXDpWc1phhtcfK",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"data_residency:\n" +
			"  allowed_inference_geos: unrestricted\n" +
			"  default_inference_geo: global\n" +
			"display_color: '#6C5BB9'\n" +
			"external_key_id: ekey_01SDCCSbTxrXDpWc1phhtcfK\n" +
			"inference_data_privacy:\n" +
			"  human_review:\n" +
			"    type: disabled\n" +
			"  safeguards_storage:\n" +
			"    type: internal\n" +
			"  transcripts_storage:\n" +
			"    type: internal\n" +
			"name: Workspace Name\n" +
			"tags:\n" +
			"  env: prod\n" +
			"  team: platform\n" +
			"user_profile_id: uprof_01SDCCSbTxrXDpWc1phhtcfK\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:workspaces", "update",
			"--workspace-id", "workspace_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationWorkspacesList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:workspaces", "list",
			"--max-items", "10",
			"--after-id", "after_id",
			"--before-id", "before_id",
			"--id", "string",
			"--include-archived=true",
			"--include-default=true",
			"--limit", "1",
			"--user-profile-id", "string",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationWorkspacesArchive(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:workspaces", "archive",
			"--workspace-id", "workspace_id",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
