package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/declarative/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlanComparesMCPServerSkillsWithTheirDefaults(t *testing.T) {
	const (
		ask      = `,"skills":{"type":"enabled","default_config":{"permission_policy":{"type":"ask_once"}}}`
		allow    = `,"skills":{"type":"enabled","default_config":{"permission_policy":{"type":"always_allow"}}}`
		enabled  = `,"skills":{"type":"enabled"}`
		disabled = `,"skills":{"type":"disabled"}`
		null     = `,"skills":null`
	)
	servers := func(skills string) string {
		return `[{"type":"url","name":"orders","url":"https://example.com"` + skills + `}]`
	}
	for name, tc := range map[string]struct {
		saved, declared string
		want            core.Action
	}{
		"turned on":        {disabled, enabled, core.ActionUpdate},
		"turned off":       {ask, disabled, core.ActionUpdate},
		"skills deleted":   {ask, "", core.ActionUpdate},
		"policy deleted":   {allow, enabled, core.ActionUpdate},
		"defaults omitted": {ask, enabled, core.ActionNoop},
		"same policy":      {allow, allow, core.ActionNoop},
		"still disabled":   {disabled, disabled, core.ActionNoop},
		"never set":        {disabled, "", core.ActionNoop},
		"set to null":      {disabled, null, core.ActionNoop},
		"not returned":     {"", "", core.ActionNoop},
	} {
		t.Run(name, func(t *testing.T) {
			const key, agent = "./agents/support.yml", "model: claude-sonnet-5\n"
			h := newHarness(t, map[string]string{key: agent})
			h.apply()
			var saved any
			require.NoError(t, json.Unmarshal([]byte(servers(tc.saved)), &saved))
			h.client.objects[h.lock.Resources[key].ID]["mcp_servers"] = saved

			require.NoError(t, os.WriteFile(filepath.Join(h.root, key), []byte(agent+"mcp_servers: "+servers(tc.declared)), 0o644))

			assert.Equal(t, tc.want, actionFor(h.plan(), key))
		})
	}
}
