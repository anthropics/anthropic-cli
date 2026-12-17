package claude

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/declarative/core"
	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentAndDeploymentRequestsSendTheMCPSkillsBeta(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(t, strings.Split(r.Header.Get("anthropic-beta"), ","), "managed-agents-mcp-skills-2026-12-18", "%s %s", r.Method, r.URL.Path)
	}))
	defer server.Close()
	client := NewClient(anthropic.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("test")))
	req := core.Request{Body: map[string]any{"name": "support"}}

	_, err := client.Create(t.Context(), KindAgent, req)
	require.NoError(t, err)
	_, err = client.Get(t.Context(), KindAgent, "agent_1")
	require.NoError(t, err)
	_, err = client.Update(t.Context(), KindAgent, "agent_1", req)
	require.NoError(t, err)
	_, err = client.Create(t.Context(), KindDeployment, req)
	require.NoError(t, err)
	_, err = client.Update(t.Context(), KindDeployment, "depl_1", req)
	require.NoError(t, err)
}
