package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
)

func TestBetaBedrockMemoryStoresMemoryVersionsRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores:memory-versions", "retrieve",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--memory-version-id", "memver_011CZkZBJq5dWxk9fVLNcPht",
			"--view", "basic",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockMemoryStoresMemoryVersionsList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores:memory-versions", "list",
			"--max-items", "10",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--created-at-gte", "'2019-12-27T18:11:19.117Z'",
			"--created-at-lte", "'2019-12-27T18:11:19.117Z'",
			"--created-by-me=true",
			"--limit", "0",
			"--memory-id", "memory_id",
			"--operation", "created",
			"--page", "page",
			"--session-id", "session_id",
			"--session-thread-id", "session_thread_id",
			"--tool-use-id", "tool_use_id",
			"--view", "basic",
			"--beta", "computer-use-2024-10-22",
		)
	})
}

func TestBetaBedrockMemoryStoresMemoryVersionsRedact(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true&bedrock=true"),
			"beta:bedrock:memory-stores:memory-versions", "redact",
			"--memory-store-id", "memstore_01Wf3kQ8tZxB2mVr7HcJ4aNd",
			"--memory-version-id", "memver_011CZkZBJq5dWxk9fVLNcPht",
			"--beta", "computer-use-2024-10-22",
		)
	})
}
