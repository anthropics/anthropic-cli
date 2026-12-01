package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/declarative/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestABedrockAgentRefersToAnotherByPath(t *testing.T) {
	h := newHarnessOn(t, BedrockRegistry(), map[string]string{
		"agents/worker.md": "---\nmodel: m\n---\nwork\n",
		"agents/lead.md":   "---\nmodel: m\nmultiagent: {type: coordinator, agents: [./worker.md]}\n---\nlead\n",
	})

	h.apply()

	worker := h.lock.Resources["./agents/worker.md"].ID
	lead := h.client.objects[h.lock.Resources["./agents/lead.md"].ID]
	assert.Equal(t, map[string]any{
		"type":   "coordinator",
		"agents": []any{map[string]any{"type": "agent", "id": worker, "version": int64(1)}},
	}, lead["multiagent"])
}

func TestWhatBedrockSetsOnAMemoryStoreIsNotDrift(t *testing.T) {
	h := newHarnessOn(t, BedrockRegistry(), map[string]string{"memory_stores/m.yml": "name: m\n"})
	h.apply()
	store := h.client.objects[h.lock.Resources["./memory_stores/m.yml"].ID]
	store["updated_at"] = "2026-01-01T00:00:00Z"
	store["resource_arn"] = "arn:aws:bedrock:us-east-1:000000000000:memory-store/example"

	plan := h.plan()

	assert.False(t, plan.HasWork())
}

const (
	agentWithRole = "---\nmodel: m\nexecution_identity: {type: aws_role, role_arn: 'arn:aws:iam::000000000000:role/a'}\n---\n"
	agentNoRole   = "---\nmodel: m\n---\n"
)

var roleShown = map[string]any{"type": "aws_role", "role_arn": "arn:aws:iam::000000000000:role/a"}

func TestABedrockAgentsRoleCannotChange(t *testing.T) {
	for name, tc := range map[string]struct {
		before string
		shown  any
		after  string
	}{
		"changed": {agentWithRole, roleShown, strings.Replace(agentWithRole, "role/a", "role/b", 1)},
		"added":   {agentNoRole, nil, agentWithRole},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarnessOn(t, BedrockRegistry(), map[string]string{"agents/a.md": tc.before + "a\n"})
			h.apply()
			h.client.objects[h.lock.Resources["./agents/a.md"].ID]["execution_identity"] = tc.shown
			require.NoError(t, os.WriteFile(filepath.Join(h.root, "agents/a.md"), []byte(tc.after+"a\n"), 0o644))

			blocked := h.plan(withForce).Blocked()

			require.Len(t, blocked, 1)
			assert.ErrorContains(t, blocked[0].Blocked, "execution_identity cannot be changed after the resource is created")
		})
	}
}

func TestABedrockAgentsRoleDoesNotBlockAnotherEdit(t *testing.T) {
	for name, shown := range map[string]any{
		"a role shown, none in the file": roleShown,
		"no role, shown as null":         nil,
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarnessOn(t, BedrockRegistry(), map[string]string{"agents/a.md": agentNoRole + "a\n"})
			h.apply()
			h.client.objects[h.lock.Resources["./agents/a.md"].ID]["execution_identity"] = shown
			require.NoError(t, os.WriteFile(filepath.Join(h.root, "agents/a.md"), []byte(agentNoRole+"b\n"), 0o644))

			plan := h.plan()

			assert.Equal(t, core.ActionUpdate, actionFor(plan, "./agents/a.md"))
			assert.Empty(t, plan.Blocked())
		})
	}
}

func TestABedrockAgentVersionMintedElsewhereIsDrift(t *testing.T) {
	h := newHarnessOn(t, BedrockRegistry(), map[string]string{"agents/a.md": agentNoRole + "a\n"})
	h.apply()
	h.client.objects[h.lock.Resources["./agents/a.md"].ID]["version"] = int64(2)

	blocked := h.plan().Blocked()

	require.Len(t, blocked, 1)
	assert.Contains(t, blocked[0].Reasons, "its version moved from 1 to 2 since the last apply")
}
