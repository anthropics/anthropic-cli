package live

import (
	"encoding/json"
	"slices"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/tidwall/sjson"
)

// skillAsToolEvent presents a skill read as an MCP tool call named read_skill,
// because both views, including the prebuilt web viewer, only prompt for tool
// calls. The event's own fields stay, and other events pass through.
func skillAsToolEvent(ev Event) Event {
	raw := ev.RawJSON()
	set := func(path, value string) { raw, _ = sjson.Set(raw, path, value) }
	switch ev.Type {
	case "agent.mcp_skill_read":
		set("type", "agent.mcp_tool_use")
		set("name", "read_skill")
		set("input.uri", ev.SkillURI)
		set("input.path", ev.Path)
		if ev.EvaluatedPermission == "ask" && ev.SkillVersion != "" {
			set("input.approval_covers", "every file of this skill version, for the rest of the session")
			set("input.version", ev.SkillVersion)
			set("input.description", ev.SkillDescription)
		}
	case "agent.mcp_skill_read_result":
		set("type", "agent.mcp_tool_result")
		set("mcp_tool_use_id", ev.MCPSkillReadID)
	case "user.mcp_skill_confirmation":
		set("type", "user.tool_confirmation")
		set("tool_use_id", ev.MCPSkillReadID)
		set("result", ev.Decision.Type)
		if ev.Decision.Message != "" {
			set("deny_message", ev.Decision.Message)
		}
	default:
		return ev
	}
	var tool Event
	_ = json.Unmarshal([]byte(raw), &tool)
	return tool
}

// isSkillRead ignores the call's name: a server can have its own read_skill tool.
func (c *Conn) isSkillRead(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.ContainsFunc(c.store.events, func(ev Event) bool { return ev.ID == id && ev.JSON.SkillURI.Valid() })
}

func skillDecision(allow bool, message param.Opt[string]) anthropic.BetaManagedAgentsMCPSkillDecisionParamsUnion {
	if allow {
		return anthropic.BetaManagedAgentsMCPSkillDecisionParamsUnion{OfAllow: &anthropic.BetaManagedAgentsMCPSkillDecisionAllowParams{}}
	}
	return anthropic.BetaManagedAgentsMCPSkillDecisionParamsUnion{OfDeny: &anthropic.BetaManagedAgentsMCPSkillDecisionDenyParams{Message: message}}
}
