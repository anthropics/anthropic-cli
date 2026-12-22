package cmd

import (
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/mocktest"
	"github.com/anthropics/anthropic-cli/v2/internal/requestflag"
)

func TestBetaMessagesBatchesCreate(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:messages:batches", "create",
			"--request", "{custom_id: my-custom-id-1, params: {max_tokens: 1024, messages: [{content: [{text: x, type: text, cache_control: {type: ephemeral, ttl: 5m}, citations: [{cited_text: The grass is green. The sky is blue., document_index: 0, document_title: x, end_char_index: 0, start_char_index: 0, type: char_location}]}], role: user}], model: claude-opus-5-5, billing_policy: {type: billing_policy, bill_to: self}, cache_control: {type: ephemeral, ttl: 5m}, compaction: {type: summarize, instructions: instructions}, container: {id: id, skills: [{skill_id: pdf, type: anthropic, version: latest}]}, context_management: {edits: [{type: clear_tool_uses_20250919, clear_at_least: {type: input_tokens, value: 0}, clear_tool_inputs: true, exclude_tools: [string], keep: {type: tool_uses, value: 0}, trigger: {type: input_tokens, value: 1}}]}, diagnostics: {previous_message_id: previous_message_id}, fallback_credit_token: x, fallbacks: default, inference_geo: inference_geo, mcp_servers: [{name: name, type: url, url: url, authorization_token: authorization_token, tool_configuration: {allowed_tools: [string], enabled: true}}], metadata: {user_id: 13803d75-b4b5-4c3e-b2a2-6f21399b021b}, output_config: {effort: low, format: {schema: {foo: bar}, type: json_schema}, task_budget: {total: 1024, type: tokens, remaining: 0}}, output_format: {schema: {foo: bar}, type: json_schema}, resumption: {type: enabled, token: token}, server_timeout_minutes: 15, service_tier: auto, speed: standard, stop_sequences: [string], stream: false, system: [{text: Today's date is 2024-06-01., type: text, cache_control: {type: ephemeral, ttl: 5m}, citations: [{cited_text: The grass is green. The sky is blue., document_index: 0, document_title: x, end_char_index: 0, start_char_index: 0, type: char_location}]}], thinking: {type: adaptive, block_binding: {prefix_mismatch_behavior: error}, display: summarized}, thread: {type: create}, tool_choice: {type: auto, disable_parallel_tool_use: true}, tools: [{input_schema: {type: object, properties: {location: {description: 'The city and state, e.g. San Francisco, CA', type: string}, unit: {description: 'Unit for the output - one of (celsius, fahrenheit)', type: string}}, required: [location]}, name: name, allowed_callers: [direct], cache_control: {type: ephemeral, ttl: 5m}, defer_loading: true, description: Get the current weather in a given location, eager_input_streaming: true, input_examples: [{foo: bar}], strict: true, type: custom}]}}",
			"--beta", "computer-use-2024-10-22",
			"--user-profile-id", "anthropic-user-profile-id",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaMessagesBatchesCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:messages:batches", "create",
			"--request.custom-id", "my-custom-id-1",
			"--request.params", "{max_tokens: 1024, messages: [{content: [{text: x, type: text, cache_control: {type: ephemeral, ttl: 5m}, citations: [{cited_text: The grass is green. The sky is blue., document_index: 0, document_title: x, end_char_index: 0, start_char_index: 0, type: char_location}]}], role: user}], model: claude-opus-5-5, billing_policy: {type: billing_policy, bill_to: self}, cache_control: {type: ephemeral, ttl: 5m}, compaction: {type: summarize, instructions: instructions}, container: {id: id, skills: [{skill_id: pdf, type: anthropic, version: latest}]}, context_management: {edits: [{type: clear_tool_uses_20250919, clear_at_least: {type: input_tokens, value: 0}, clear_tool_inputs: true, exclude_tools: [string], keep: {type: tool_uses, value: 0}, trigger: {type: input_tokens, value: 1}}]}, diagnostics: {previous_message_id: previous_message_id}, fallback_credit_token: x, fallbacks: default, inference_geo: inference_geo, mcp_servers: [{name: name, type: url, url: url, authorization_token: authorization_token, tool_configuration: {allowed_tools: [string], enabled: true}}], metadata: {user_id: 13803d75-b4b5-4c3e-b2a2-6f21399b021b}, output_config: {effort: low, format: {schema: {foo: bar}, type: json_schema}, task_budget: {total: 1024, type: tokens, remaining: 0}}, output_format: {schema: {foo: bar}, type: json_schema}, resumption: {type: enabled, token: token}, server_timeout_minutes: 15, service_tier: auto, speed: standard, stop_sequences: [string], stream: false, system: [{text: Today's date is 2024-06-01., type: text, cache_control: {type: ephemeral, ttl: 5m}, citations: [{cited_text: The grass is green. The sky is blue., document_index: 0, document_title: x, end_char_index: 0, start_char_index: 0, type: char_location}]}], thinking: {type: adaptive, block_binding: {prefix_mismatch_behavior: error}, display: summarized}, thread: {type: create}, tool_choice: {type: auto, disable_parallel_tool_use: true}, tools: [{input_schema: {type: object, properties: {location: {description: 'The city and state, e.g. San Francisco, CA', type: string}, unit: {description: 'Unit for the output - one of (celsius, fahrenheit)', type: string}}, required: [location]}, name: name, allowed_callers: [direct], cache_control: {type: ephemeral, ttl: 5m}, defer_loading: true, description: Get the current weather in a given location, eager_input_streaming: true, input_examples: [{foo: bar}], strict: true, type: custom}]}",
			"--beta", "computer-use-2024-10-22",
			"--user-profile-id", "anthropic-user-profile-id",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"requests:\n" +
			"  - custom_id: my-custom-id-1\n" +
			"    params:\n" +
			"      max_tokens: 1024\n" +
			"      messages:\n" +
			"        - content:\n" +
			"            - text: x\n" +
			"              type: text\n" +
			"              cache_control:\n" +
			"                type: ephemeral\n" +
			"                ttl: 5m\n" +
			"              citations:\n" +
			"                - cited_text: The grass is green. The sky is blue.\n" +
			"                  document_index: 0\n" +
			"                  document_title: x\n" +
			"                  end_char_index: 0\n" +
			"                  start_char_index: 0\n" +
			"                  type: char_location\n" +
			"          role: user\n" +
			"      model: claude-opus-5-5\n" +
			"      billing_policy:\n" +
			"        type: billing_policy\n" +
			"        bill_to: self\n" +
			"      cache_control:\n" +
			"        type: ephemeral\n" +
			"        ttl: 5m\n" +
			"      compaction:\n" +
			"        type: summarize\n" +
			"        instructions: instructions\n" +
			"      container:\n" +
			"        id: id\n" +
			"        skills:\n" +
			"          - skill_id: pdf\n" +
			"            type: anthropic\n" +
			"            version: latest\n" +
			"      context_management:\n" +
			"        edits:\n" +
			"          - type: clear_tool_uses_20250919\n" +
			"            clear_at_least:\n" +
			"              type: input_tokens\n" +
			"              value: 0\n" +
			"            clear_tool_inputs: true\n" +
			"            exclude_tools:\n" +
			"              - string\n" +
			"            keep:\n" +
			"              type: tool_uses\n" +
			"              value: 0\n" +
			"            trigger:\n" +
			"              type: input_tokens\n" +
			"              value: 1\n" +
			"      diagnostics:\n" +
			"        previous_message_id: previous_message_id\n" +
			"      fallback_credit_token: x\n" +
			"      fallbacks: default\n" +
			"      inference_geo: inference_geo\n" +
			"      mcp_servers:\n" +
			"        - name: name\n" +
			"          type: url\n" +
			"          url: url\n" +
			"          authorization_token: authorization_token\n" +
			"          tool_configuration:\n" +
			"            allowed_tools:\n" +
			"              - string\n" +
			"            enabled: true\n" +
			"      metadata:\n" +
			"        user_id: 13803d75-b4b5-4c3e-b2a2-6f21399b021b\n" +
			"      output_config:\n" +
			"        effort: low\n" +
			"        format:\n" +
			"          schema:\n" +
			"            foo: bar\n" +
			"          type: json_schema\n" +
			"        task_budget:\n" +
			"          total: 1024\n" +
			"          type: tokens\n" +
			"          remaining: 0\n" +
			"      output_format:\n" +
			"        schema:\n" +
			"          foo: bar\n" +
			"        type: json_schema\n" +
			"      resumption:\n" +
			"        type: enabled\n" +
			"        token: token\n" +
			"      server_timeout_minutes: 15\n" +
			"      service_tier: auto\n" +
			"      speed: standard\n" +
			"      stop_sequences:\n" +
			"        - string\n" +
			"      stream: false\n" +
			"      system:\n" +
			"        - text: Today's date is 2024-06-01.\n" +
			"          type: text\n" +
			"          cache_control:\n" +
			"            type: ephemeral\n" +
			"            ttl: 5m\n" +
			"          citations:\n" +
			"            - cited_text: The grass is green. The sky is blue.\n" +
			"              document_index: 0\n" +
			"              document_title: x\n" +
			"              end_char_index: 0\n" +
			"              start_char_index: 0\n" +
			"              type: char_location\n" +
			"      thinking:\n" +
			"        type: adaptive\n" +
			"        block_binding:\n" +
			"          prefix_mismatch_behavior: error\n" +
			"        display: summarized\n" +
			"      thread:\n" +
			"        type: create\n" +
			"      tool_choice:\n" +
			"        type: auto\n" +
			"        disable_parallel_tool_use: true\n" +
			"      tools:\n" +
			"        - input_schema:\n" +
			"            type: object\n" +
			"            properties:\n" +
			"              location:\n" +
			"                description: The city and state, e.g. San Francisco, CA\n" +
			"                type: string\n" +
			"              unit:\n" +
			"                description: Unit for the output - one of (celsius, fahrenheit)\n" +
			"                type: string\n" +
			"            required:\n" +
			"              - location\n" +
			"          name: name\n" +
			"          allowed_callers:\n" +
			"            - direct\n" +
			"          cache_control:\n" +
			"            type: ephemeral\n" +
			"            ttl: 5m\n" +
			"          defer_loading: true\n" +
			"          description: Get the current weather in a given location\n" +
			"          eager_input_streaming: true\n" +
			"          input_examples:\n" +
			"            - foo: bar\n" +
			"          strict: true\n" +
			"          type: custom\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:messages:batches", "create",
			"--beta", "computer-use-2024-10-22",
			"--user-profile-id", "anthropic-user-profile-id",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaMessagesBatchesRetrieve(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:messages:batches", "retrieve",
			"--message-batch-id", "message_batch_id",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaMessagesBatchesList(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:messages:batches", "list",
			"--max-items", "10",
			"--after-id", "after_id",
			"--before-id", "before_id",
			"--limit", "1",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaMessagesBatchesDelete(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:messages:batches", "delete",
			"--message-batch-id", "message_batch_id",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaMessagesBatchesCancel(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:messages:batches", "cancel",
			"--message-batch-id", "message_batch_id",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}

func TestBetaMessagesBatchesResults(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "string")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--base-url", mocktest.ServerWithQuery(t, "beta=true"),
			"beta:messages:batches", "results",
			"--max-items", "10",
			"--message-batch-id", "message_batch_id",
			"--beta", "computer-use-2024-10-22",
			"--workspace-id", "wrkspc_011CZkZaBF1tNoB5wlCeusgy",
		)
	})
}
