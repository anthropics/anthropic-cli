package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
)

func TestBetaBedrockMemoryStoresCreate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores", "create",
			"--name", "User Preferences",
			"--backend", "{type: managed}",
			"--description", "Per-user preferences and project context.",
			"--metadata", "{foo: string}",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaBedrockMemoryStoresCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores", "create",
			"--name", "User Preferences",
			"--backend.type", "managed",
			"--description", "Per-user preferences and project context.",
			"--metadata", "{foo: string}",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: User Preferences\n" +
			"backend:\n" +
			"  type: managed\n" +
			"description: Per-user preferences and project context.\n" +
			"metadata:\n" +
			"  foo: string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores", "create",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockMemoryStoresRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores", "retrieve",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockMemoryStoresUpdate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores", "update",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--description", "description",
			"--metadata", "{foo: string}",
			"--name", "x",
			"--beta", "computer-use-2024-10-22",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"description: description\n" +
			"metadata:\n" +
			"  foo: string\n" +
			"name: x\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores", "update",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockMemoryStoresList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores", "list",
			"--max-items", "10",
			"--created-at-gte", "'2019-12-27T18:11:19.117Z'",
			"--created-at-lte", "'2019-12-27T18:11:19.117Z'",
			"--created-by-me=true",
			"--include-archived=true",
			"--limit", "0",
			"--page", "page",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockMemoryStoresDelete(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores", "delete",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockMemoryStoresArchive(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores", "archive",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
