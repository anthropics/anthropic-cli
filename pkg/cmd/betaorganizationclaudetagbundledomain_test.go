package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
)

func TestBetaOrganizationClaudeTagBundlesDomainsCreate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:domains", "create",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--action", "{type: allow}",
			"--match", "{hosts: [example.com], methods: [GET], path_patterns: [string], ports: [0]}",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaOrganizationClaudeTagBundlesDomainsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:domains", "create",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--action", "{type: allow}",
			"--match.hosts", "[example.com]",
			"--match.methods", "[GET]",
			"--match.path-patterns", "[string]",
			"--match.ports", "[0]",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"action:\n" +
			"  type: allow\n" +
			"match:\n" +
			"  hosts:\n" +
			"    - example.com\n" +
			"  methods:\n" +
			"    - GET\n" +
			"  path_patterns:\n" +
			"    - string\n" +
			"  ports:\n" +
			"    - 0\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:domains", "create",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationClaudeTagBundlesDomainsRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:domains", "retrieve",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--domain-id", "apr_01SvpyRQK3nN6eH9uhRA7n1q",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationClaudeTagBundlesDomainsUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:domains", "update",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--domain-id", "apr_01SvpyRQK3nN6eH9uhRA7n1q",
			"--action", "{type: allow}",
			"--match", "{hosts: [example.com, '*.example.com'], methods: [GET], path_patterns: [string], ports: [0]}",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaOrganizationClaudeTagBundlesDomainsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:domains", "update",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--domain-id", "apr_01SvpyRQK3nN6eH9uhRA7n1q",
			"--action", "{type: allow}",
			"--match.hosts", "[example.com, '*.example.com']",
			"--match.methods", "[GET]",
			"--match.path-patterns", "[string]",
			"--match.ports", "[0]",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"action:\n" +
			"  type: allow\n" +
			"match:\n" +
			"  hosts:\n" +
			"    - example.com\n" +
			"    - '*.example.com'\n" +
			"  methods:\n" +
			"    - GET\n" +
			"  path_patterns:\n" +
			"    - string\n" +
			"  ports:\n" +
			"    - 0\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:domains", "update",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--domain-id", "apr_01SvpyRQK3nN6eH9uhRA7n1q",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationClaudeTagBundlesDomainsList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:domains", "list",
			"--max-items", "10",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--limit", "0",
			"--page", "page",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaOrganizationClaudeTagBundlesDomainsDelete(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:organization:claude-tag:bundles:domains", "delete",
			"--bundle-id", "capp_011CZkZjLP1cWxj5EtMmdgbq",
			"--domain-id", "apr_01SvpyRQK3nN6eH9uhRA7n1q",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
