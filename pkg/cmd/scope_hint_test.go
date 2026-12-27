package cmd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

// TestOrgAdminScopeHint: a login without org:admin is refused on the
// organization routes with a bare 403 or a 404, neither of which names the
// scope, so the hint keys on the route and the login's scope. It fires once
// per process and never for a login that has the scope.
func TestOrgAdminScopeHint(t *testing.T) {
	call := func(t *testing.T, granted, path string, status int) string {
		t.Helper()
		orgAdminHintOnce = sync.Once{}
		var w strings.Builder
		mw := orgAdminScopeHint(&w, "work", granted)
		_, err := mw(&http.Request{URL: &url.URL{Path: path}}, func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: status, Body: http.NoBody}, nil
		})
		require.NoError(t, err)
		return w.String()
	}
	const want = "Run: ant auth login --admin --profile work"

	t.Run("403 on an organization route", func(t *testing.T) {
		assert.Contains(t, call(t, oauthScope, "/v1/organizations/users", http.StatusForbidden), want)
	})
	t.Run("404 on an organization route", func(t *testing.T) {
		assert.Contains(t, call(t, oauthScope, "/v1/organizations/service_accounts", http.StatusNotFound), want)
	})
	t.Run("base URL with a path prefix", func(t *testing.T) {
		assert.Contains(t, call(t, oauthScope, "/gateway/v1/organizations/me", http.StatusForbidden), want)
	})
	t.Run("login has org:admin: the refusal is about something else", func(t *testing.T) {
		assert.Empty(t, call(t, oauthScope+" org:admin", "/v1/organizations/users/user_missing", http.StatusNotFound))
	})
	t.Run("not an organization route", func(t *testing.T) {
		assert.Empty(t, call(t, oauthScope, "/v1/messages", http.StatusForbidden))
		assert.Empty(t, call(t, oauthScope, "/v1/models/nope", http.StatusNotFound))
	})
	t.Run("other statuses", func(t *testing.T) {
		assert.Empty(t, call(t, oauthScope, "/v1/organizations/rbac_groups", http.StatusUnauthorized))
		assert.Empty(t, call(t, oauthScope, "/v1/organizations/users", http.StatusOK))
	})
	t.Run("once per process", func(t *testing.T) {
		orgAdminHintOnce = sync.Once{}
		var w strings.Builder
		mw := orgAdminScopeHint(&w, "work", oauthScope)
		for range 2 {
			_, err := mw(&http.Request{URL: &url.URL{Path: "/v1/organizations/me"}}, func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
			})
			require.NoError(t, err)
		}
		assert.Equal(t, 1, strings.Count(w.String(), "Hint:"))
	})
}

func TestLoginHint(t *testing.T) {
	const hint = "You aren't logged in. Run: ant auth login\n"
	tests := []struct {
		name   string
		env    map[string]string
		status int
		want   string
	}{
		{"NoCredential", nil, http.StatusUnauthorized, hint},
		{"NamedProfileNotLoggedIn", map[string]string{"ANTHROPIC_PROFILE": "work"}, http.StatusUnauthorized, "You aren't logged in. Run: ant auth login --profile work\n"},
		{"EmptyProfileVariable", map[string]string{"ANTHROPIC_PROFILE": ""}, http.StatusUnauthorized, hint},
		{"CustomHeaderWithoutCredential", map[string]string{"ANTHROPIC_CUSTOM_HEADERS": "X-Trace: 1"}, http.StatusUnauthorized, hint},
		{"ServerNeedsNoCredential", nil, http.StatusOK, ""},
		{"RefusedAPIKey", map[string]string{"ANTHROPIC_API_KEY": "sk-ant-fake-000"}, http.StatusUnauthorized, ""},
		{"RefusedAuthorizationInCustomHeaders", map[string]string{"ANTHROPIC_CUSTOM_HEADERS": "Authorization: Bearer fake"}, http.StatusUnauthorized, ""},
		{"RefusedAPIKeyInCustomHeaders", map[string]string{"ANTHROPIC_CUSTOM_HEADERS": "X-Api-Key: fake"}, http.StatusUnauthorized, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clearCredentialEnv(t)
			require.NoError(t, config.SaveProfile(os.Getenv("ANTHROPIC_CONFIG_DIR"), "work", &config.Config{
				AuthenticationInfo: &config.AuthenticationInfo{
					Type: config.AuthenticationTypeUserOAuth, UserOAuth: &config.UserOAuth{},
				},
			}))
			for name, value := range test.env {
				t.Setenv(name, value)
			}
			loginHintOnce = sync.Once{}
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests++
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte("{}"))
			}))
			defer server.Close()
			root := &cli.Command{
				Name:  "ant",
				Flags: []cli.Flag{&cli.StringFlag{Name: "base-url"}},
				Action: func(ctx context.Context, c *cli.Command) error {
					client := anthropic.NewClient(getDefaultRequestOptions(c)...)
					for range 2 {
						_ = client.Get(ctx, "/v1/models", nil, nil)
					}
					return nil
				},
			}

			stderr := captureStderr(t, func() {
				require.NoError(t, root.Run(context.Background(), []string{"ant", "--base-url", server.URL}))
			})

			assert.Equal(t, 2, requests)
			assert.Equal(t, test.want, stderr)
		})
	}
}
