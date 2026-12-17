package live

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/anthropics/anthropic-cli/v2/internal/sessions/sessiontest"
)

const skillReadFields = `"mcp_server_name":"orders","skill_uri":"skill://refunds/SKILL.md","path":"policy.md","skill_version":"v1","skill_description":"Refund an order","evaluated_permission":"ask"`

func TestSkillEventsReadAsAToolCall(t *testing.T) {
	api := newFakeAPI(t, sessiontest.Ev(t, "agent.mcp_skill_read", 1, skillReadFields))
	s := newStream()
	api.streams <- s
	c := openConn(t, api)

	use := nextUpdate(t, c).Event
	assert.Equal(t, "agent.mcp_tool_use", use.Type)
	assert.Equal(t, "orders", use.MCPServerName)
	assert.Equal(t, "read_skill", use.Name)
	assert.EqualValues(t, "ask", use.EvaluatedPermission)
	assert.JSONEq(t, `{
		"uri":"skill://refunds/SKILL.md","path":"policy.md","version":"v1","description":"Refund an order",
		"approval_covers":"every file of this skill version, for the rest of the session"
	}`, use.JSON.Input.Raw())
	nextUpdate(t, c) // conn

	s.ch <- sessiontest.Ev(t, "user.mcp_skill_confirmation", 2, `"mcp_skill_read_id":"e1","decision":{"type":"deny","message":"nope"}`).RawJSON()
	confirmation := nextUpdate(t, c).Event
	assert.Equal(t, "user.tool_confirmation", confirmation.Type)
	assert.Equal(t, "e1", confirmation.ToolUseID)
	assert.EqualValues(t, "deny", confirmation.AsUserToolConfirmation().Result)
	assert.Equal(t, "nope", confirmation.DenyMessage)

	s.ch <- sessiontest.Ev(t, "agent.mcp_skill_read_result", 3, `"mcp_skill_read_id":"e1"`).RawJSON()
	result := nextUpdate(t, c).Event
	assert.Equal(t, "agent.mcp_tool_result", result.Type)
	assert.Equal(t, "e1", result.MCPToolUseID)

	s.ch <- sessiontest.Ev(t, "agent.mcp_skill_read", 4, `"skill_uri":"skill://refunds/SKILL.md","path":"faq.md","evaluated_permission":"allow"`).RawJSON()
	assert.JSONEq(t, `{"uri":"skill://refunds/SKILL.md","path":"faq.md"}`, nextUpdate(t, c).Event.JSON.Input.Raw())

	// An approval with no version covers no other read.
	s.ch <- sessiontest.Ev(t, "agent.mcp_skill_read", 5, `"skill_uri":"skill://unlisted/SKILL.md","path":"SKILL.md","skill_version":null,"evaluated_permission":"ask"`).RawJSON()
	assert.JSONEq(t, `{"uri":"skill://unlisted/SKILL.md","path":"SKILL.md"}`, nextUpdate(t, c).Event.JSON.Input.Raw())
}

func TestOnlyASkillReadGetsASkillConfirmation(t *testing.T) {
	api := newFakeAPI(t,
		sessiontest.Ev(t, "agent.mcp_skill_read", 1, skillReadFields),
		sessiontest.Ev(t, "agent.mcp_skill_read", 2, skillReadFields),
		sessiontest.Ev(t, "agent.mcp_tool_use", 3, sessiontest.Tool("read_skill", `{}`, "")),
	)
	api.streams <- newStream()
	c := openConn(t, api)
	for range 3 {
		nextUpdate(t, c)
	}

	ctx := context.Background()
	require.NoError(t, c.Confirm(ctx, "e1", true, "ignored"))
	require.NoError(t, c.Confirm(ctx, "e2", false, "nope"))
	require.NoError(t, c.Confirm(ctx, "e3", true, ""))

	api.mu.Lock()
	sent, err := json.Marshal(api.sent)
	api.mu.Unlock()
	require.NoError(t, err)
	assert.JSONEq(t, `[
		{"type":"user.mcp_skill_confirmation","mcp_skill_read_id":"e1","decision":{"type":"allow"}},
		{"type":"user.mcp_skill_confirmation","mcp_skill_read_id":"e2","decision":{"type":"deny","message":"nope"}},
		{"type":"user.tool_confirmation","tool_use_id":"e3","result":"allow"}
	]`, string(sent))
}
