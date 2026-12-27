package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
)

func TestBetaBedrockMemoryStoresMemoriesCreate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores:memories", "create",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--content", "content",
			"--path", "/P",
			"--view", "basic",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"content: content\n" +
			"path: /P\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores:memories", "create",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--view", "basic",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockMemoryStoresMemoriesRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores:memories", "retrieve",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--memory-id", "mem_011CZkZ9X2dpNyB6YbtxvB6e",
			"--view", "basic",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockMemoryStoresMemoriesUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores:memories", "update",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--memory-id", "mem_011CZkZ9X2dpNyB6YbtxvB6e",
			"--view", "basic",
			"--content", "content",
			"--path", "/P",
			"--precondition", "{type: content_sha256, content_sha256: 210b9798eb53baa4e69d31c1071cf03d212b8ad0ca30cf321e0ea82e120aac26}",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaBedrockMemoryStoresMemoriesUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores:memories", "update",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--memory-id", "mem_011CZkZ9X2dpNyB6YbtxvB6e",
			"--view", "basic",
			"--content", "content",
			"--path", "/P",
			"--precondition.type", "content_sha256",
			"--precondition.content-sha256", "210b9798eb53baa4e69d31c1071cf03d212b8ad0ca30cf321e0ea82e120aac26",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"content: content\n" +
			"path: /P\n" +
			"precondition:\n" +
			"  type: content_sha256\n" +
			"  content_sha256: 210b9798eb53baa4e69d31c1071cf03d212b8ad0ca30cf321e0ea82e120aac26\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores:memories", "update",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--memory-id", "mem_011CZkZ9X2dpNyB6YbtxvB6e",
			"--view", "basic",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockMemoryStoresMemoriesList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores:memories", "list",
			"--max-items", "10",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--depth", "0",
			"--limit", "0",
			"--page", "page",
			"--path-prefix", "path_prefix",
			"--view", "basic",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockMemoryStoresMemoriesDelete(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores:memories", "delete",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--memory-id", "mem_011CZkZ9X2dpNyB6YbtxvB6e",
			"--expected-content-sha256", "expected_content_sha256",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
