package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestBetaOrganizationClaudeTagBundlesCredentialsCreate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:credentials", "create",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--allowed-host", "api.example.com",
			"--auth", "{headers: [{name: Authorization, value: Bearer YOUR_TOKEN}], type: bearer}",
			"--display-name", "Internal billing API",
			"--path-prefix", "string",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"allowed_hosts:\n" +
			"  - api.example.com\n" +
			"auth:\n" +
			"  headers:\n" +
			"    - name: Authorization\n" +
			"      value: Bearer YOUR_TOKEN\n" +
			"  type: bearer\n" +
			"display_name: Internal billing API\n" +
			"path_prefixes:\n" +
			"  - string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:credentials", "create",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationClaudeTagBundlesCredentialsRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:credentials", "retrieve",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--credential-id", "apc_01SvpyRQK3nN6eH9uhRA7n1q",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationClaudeTagBundlesCredentialsUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:credentials", "update",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--credential-id", "apc_01SvpyRQK3nN6eH9uhRA7n1q",
			"--allowed-host", "string",
			"--auth", "{headers: [{name: name, value: value}], type: bearer}",
			"--display-name", "Internal billing API",
			"--path-prefix", "string",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"allowed_hosts:\n" +
			"  - string\n" +
			"auth:\n" +
			"  headers:\n" +
			"    - name: name\n" +
			"      value: value\n" +
			"  type: bearer\n" +
			"display_name: Internal billing API\n" +
			"path_prefixes:\n" +
			"  - string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:credentials", "update",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--credential-id", "apc_01SvpyRQK3nN6eH9uhRA7n1q",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationClaudeTagBundlesCredentialsList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:credentials", "list",
			"--max-items", "10",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--limit", "0",
			"--page", "page",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationClaudeTagBundlesCredentialsDelete(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:credentials", "delete",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--credential-id", "apc_01SvpyRQK3nN6eH9uhRA7n1q",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
