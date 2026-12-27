package cmd

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/declarative/core"
	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

const (
	fakeBedrockModel  = "us.anthropic.claude-sonnet-5-5"
	fakeBedrockAPIKey = "fake-bedrock-api-key"
)

func clearBedrockEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"ANTHROPIC_BEDROCK_REGION", "ANTHROPIC_BEDROCK_BASE_URL", "AWS_BEARER_TOKEN_BEDROCK"} {
		clearEnv(t, k)
	}
}

func setupBedrockTest(t *testing.T) {
	t.Helper()
	setupFoundryTest(t)
	clearBedrockEnv(t)
	useFakeAWSCredentials(t, "")
}

func useNoAWSCredentials(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY",
		"AWS_CONTAINER_CREDENTIALS_RELATIVE_URI", "AWS_CONTAINER_CREDENTIALS_FULL_URI", "AWS_WEB_IDENTITY_TOKEN_FILE",
	} {
		clearEnv(t, k)
	}
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(t.TempDir(), "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(t.TempDir(), "credentials"))
}

// bedrockTestRoot is foundryTestRoot plus the Bedrock flags. `leaf` creates a
// message and `beta:bedrock:agents list` lists agents as the generated command
// does, both through getDefaultRequestOptions and the given transport.
func bedrockTestRoot(transport roundTripFunc) *cli.Command {
	send := func(request func(context.Context, anthropic.Client) error) cli.ActionFunc {
		return func(ctx context.Context, c *cli.Command) error {
			opts := append([]option.RequestOption{
				option.WithHTTPClient(&http.Client{Transport: transport}),
				option.WithMaxRetries(0),
			}, getDefaultRequestOptions(c)...)
			return request(ctx, anthropic.NewClient(opts...))
		}
	}
	root := foundryTestRoot(send(func(ctx context.Context, client anthropic.Client) error {
		_, err := client.Messages.New(ctx, anthropic.MessageNewParams{
			MaxTokens: 1,
			Model:     fakeBedrockModel,
			Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock("hi"))},
		})
		return err
	}))
	root.Flags = append(root.Flags,
		&cli.StringFlag{Name: "bedrock-region", Sources: cli.EnvVars("ANTHROPIC_BEDROCK_REGION")},
		&cli.StringFlag{Name: "bedrock-base-url", Sources: cli.EnvVars("ANTHROPIC_BEDROCK_BASE_URL")},
	)
	root.Commands = append(root.Commands, &cli.Command{
		Name: "beta:bedrock:agents",
		Commands: []*cli.Command{{
			Name: "list",
			Action: send(func(ctx context.Context, client anthropic.Client) error {
				_, err := client.Beta.Bedrock.Agents.List(ctx, anthropic.BetaBedrockAgentListParams{})
				return err
			}),
		}},
	})
	return root
}

func runRoot(root *cli.Command, args string) error {
	return root.Run(context.Background(), append([]string{"ant"}, strings.Fields(args)...))
}

// runBedrock runs `ant <args>` on bedrockTestRoot and returns the last request
// it sends, captured at the transport, after signing. The transport answers
// with a token, so federation's exchange stays here too.
func runBedrock(t *testing.T, args string) *http.Request {
	t.Helper()
	var captured *http.Request
	root := bedrockTestRoot(func(req *http.Request) (*http.Response, error) {
		captured = req
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"access_token":"fake-federation-token","token_type":"Bearer","expires_in":3600}`)),
			Request:    req,
		}, nil
	})
	require.NoError(t, runRoot(root, args))
	require.NotNil(t, captured, "no request captured")
	return captured
}

// inBedrockLeaf calls fn with the command that `ant <globalArgs> leaf` runs.
func inBedrockLeaf(t *testing.T, globalArgs string, fn func(*cli.Command)) {
	t.Helper()
	root := bedrockTestRoot(nil)
	root.Command("leaf").Action = func(_ context.Context, c *cli.Command) error {
		fn(c)
		return nil
	}
	require.NoError(t, runRoot(root, globalArgs+" leaf"))
}

func TestBedrockTier(t *testing.T) {
	for _, tc := range []struct{ name, args, want string }{
		{
			"a beta:bedrock:* command goes to the regional endpoint",
			"--bedrock-region us-east-1 beta:bedrock:agents list",
			"GET https://bedrock.us-east-1.amazonaws.com/anthropic/v1/agents",
		},
		{
			"messages create goes to the runtime endpoint's invoke path",
			"--bedrock-region us-east-1 leaf",
			"POST https://bedrock-runtime.us-east-1.amazonaws.com/model/" + fakeBedrockModel + "/invoke",
		},
		{
			"--bedrock-base-url is used as given for a beta:bedrock:* command",
			"--bedrock-region us-east-1 --bedrock-base-url https://gateway.invalid beta:bedrock:agents list",
			"GET https://gateway.invalid/v1/agents",
		},
		{
			"--bedrock-base-url is used as given for messages create",
			"--bedrock-region us-east-1 --bedrock-base-url https://gateway.invalid leaf",
			"POST https://gateway.invalid/model/" + fakeBedrockModel + "/invoke",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupBedrockTest(t)

			req := runBedrock(t, tc.args)

			assert.Equal(t, tc.want, req.Method+" "+req.URL.String())
			assertSigV4(t, req, "us-east-1", "bedrock")
		})
	}

	t.Run("ANTHROPIC_BEDROCK_REGION names the region", func(t *testing.T) {
		setupBedrockTest(t)
		t.Setenv("ANTHROPIC_BEDROCK_REGION", "eu-west-1")
		t.Setenv("AWS_REGION", "us-east-1")

		req := runBedrock(t, "beta:bedrock:agents list")

		assert.Equal(t, "bedrock.eu-west-1.amazonaws.com", req.URL.Host)
		assertSigV4(t, req, "eu-west-1", "bedrock")
	})

	for _, tc := range []struct {
		name           string
		awsCredentials func(*testing.T)
		command        string
	}{
		{"beside AWS credentials, by a beta:bedrock:* command", func(*testing.T) {}, "beta:bedrock:agents list"},
		{"beside AWS credentials, by messages create", func(*testing.T) {}, "leaf"},
		{"with no AWS credentials, by a beta:bedrock:* command", useNoAWSCredentials, "beta:bedrock:agents list"},
		{"with no AWS credentials, by messages create", useNoAWSCredentials, "leaf"},
	} {
		t.Run("AWS_BEARER_TOKEN_BEDROCK is sent as a bearer token instead of a signature "+tc.name, func(t *testing.T) {
			setupBedrockTest(t)
			tc.awsCredentials(t)
			t.Setenv("AWS_BEARER_TOKEN_BEDROCK", fakeBedrockAPIKey)

			req := runBedrock(t, "--bedrock-region us-east-1 "+tc.command)

			assert.Equal(t, []string{"Bearer " + fakeBedrockAPIKey}, req.Header.Values("Authorization"))
		})
	}

	t.Run("ANTHROPIC_CUSTOM_HEADERS is not sent", func(t *testing.T) {
		setupBedrockTest(t)
		t.Setenv("ANTHROPIC_CUSTOM_HEADERS", "X-Custom: one\nAuthorization: Bearer from-headers")

		req := runBedrock(t, "--bedrock-region us-east-1 beta:bedrock:agents list")

		assertSigV4(t, req, "us-east-1", "bedrock")
		assert.Empty(t, req.Header.Get("X-Custom"))
	})

	t.Run("--base-url never receives AWS credentials", func(t *testing.T) {
		setupBedrockTest(t)
		t.Setenv("ANTHROPIC_BASE_URL", "https://anthropic-proxy.invalid")

		var req *http.Request
		stderr := captureStderr(t, func() { req = runBedrock(t, "--bedrock-region us-east-1 beta:bedrock:agents list") })

		assert.Equal(t, "bedrock.us-east-1.amazonaws.com", req.URL.Host)
		assert.Contains(t, stderr, "--base-url / ANTHROPIC_BASE_URL is not used with Bedrock credentials; requests go to Amazon Bedrock in us-east-1.")
	})
}

func TestBedrockCommandAllowedWithBaseURLFlag(t *testing.T) {
	setupBedrockTest(t)
	t.Setenv("ANTHROPIC_API_KEY", "fake-first-party-key")

	req := runBedrock(t, "--base-url https://mock.invalid beta:bedrock:agents list")

	assert.Equal(t, "https://mock.invalid/v1/agents", req.URL.String())
	assert.Equal(t, []string{"Bearer fake-first-party-key"}, req.Header.Values("Authorization"))
}

// TestBedrockCommandRefused pins that a beta:bedrock:* command another tier
// would send exits before any request, naming that tier and the fix. The refusal
// exits the process, so each case re-runs this test on bedrockTestRoot.
func TestBedrockCommandRefused(t *testing.T) {
	const argsEnv = "ANT_TEST_BEDROCK_ARGS"
	if args, ok := os.LookupEnv(argsEnv); ok {
		root := bedrockTestRoot(func(req *http.Request) (*http.Response, error) {
			return nil, fmt.Errorf("request sent to %s", req.URL)
		})
		fmt.Println(runRoot(root, args+" beta:bedrock:agents list"))
		return
	}

	for _, tc := range []struct {
		name      string
		setup     func(*testing.T)
		args      string
		wantInUse string
	}{
		{
			name:      "ANTHROPIC_API_KEY, which outranks --bedrock-region",
			setup:     func(t *testing.T) { t.Setenv("ANTHROPIC_API_KEY", "fake-first-party-key") },
			args:      "--bedrock-region us-east-1",
			wantInUse: "this run signs in with ANTHROPIC_API_KEY.",
		},
		{
			name: "ANTHROPIC_API_KEY and ANTHROPIC_BASE_URL",
			setup: func(t *testing.T) {
				t.Setenv("ANTHROPIC_API_KEY", "fake-first-party-key")
				t.Setenv("ANTHROPIC_BASE_URL", "https://anthropic-proxy.invalid")
			},
			wantInUse: "this run signs in with ANTHROPIC_API_KEY.",
		},
		{
			name:      "Claude Platform on AWS, which ignores --base-url",
			setup:     func(*testing.T) {},
			args:      "--aws-region us-east-1 --aws-workspace-id wrkspc_01 --base-url https://mock.invalid",
			wantInUse: "this run signs in with AWS (--aws-* / ANTHROPIC_AWS_*).",
		},
		{
			name:      "the implicit profile",
			setup:     writeAWSTestProfile,
			wantInUse: "this run signs in with active profile (active_config).",
		},
		{
			name:      "no credentials",
			setup:     func(*testing.T) {},
			wantInUse: "no credentials are configured.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupBedrockTest(t)
			tc.setup(t)
			t.Setenv(argsEnv, tc.args)

			out, err := exec.Command(os.Args[0], "-test.run=^TestBedrockCommandRefused$").CombinedOutput()

			var exit *exec.ExitError
			require.ErrorAs(t, err, &exit, "%s", out)
			assert.Equal(t, 1, exit.ExitCode(), "%s", out)
			assert.Contains(t, string(out), "ant beta:bedrock:agents list runs only on Amazon Bedrock, and "+tc.wantInUse)
			assert.Contains(t, string(out), "--bedrock-region / ANTHROPIC_BEDROCK_REGION")
			assert.NotContains(t, string(out), "request sent")
			assert.NotContains(t, string(out), "fake-first-party-key")
		})
	}
}

// TestGeneratedBedrockCommandsAreHeldToBedrock is a tripwire: requireBedrock
// knows the generated Bedrock commands by their group's name.
func TestGeneratedBedrockCommandsAreHeldToBedrock(t *testing.T) {
	for _, group := range Command.Commands {
		for _, c := range group.Commands {
			handler := runtime.FuncForPC(reflect.ValueOf(c.Action).Pointer()).Name()
			if strings.Contains(handler, ".handleBetaBedrock") {
				assert.True(t, isBedrockCommand(group), "isBedrockCommand in bedrock.go misses %s %s", group.Name, c.Name)
			}
		}
	}
}

// TestBedrockEndToEnd runs the real binary, so it covers the real flags'
// environment variables, what --debug prints, and the errors that exit the
// process. Subprocess for the same reason as TestWorkspaceIDHeader.
func TestBedrockEndToEnd(t *testing.T) {
	setupBedrockTest(t)
	useFakeAWSCredentials(t, fakeAWSSessionToken)
	bin := buildAnt(t)
	messagesCreate := func(env ...string) (string, error) {
		cmd := exec.Command(bin, "--debug", "messages", "create", "--max-tokens", "1", "--model", fakeBedrockModel, "--message", "{role: user, content: hi}")
		cmd.Env = append(append(cmd.Environ(), "ANTHROPIC_BEDROCK_REGION=us-east-1"), env...)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	t.Run("a signed request reaches ANTHROPIC_BEDROCK_BASE_URL and --debug redacts it", func(t *testing.T) {
		var got *http.Request
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got = r
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{}`)
		}))
		defer srv.Close()

		out, err := messagesCreate("ANTHROPIC_BEDROCK_BASE_URL="+srv.URL, "ANTHROPIC_WORKSPACE_ID=wrkspc_01")

		require.NoError(t, err, out)
		require.NotNil(t, got, "no request received")
		assert.Equal(t, "/model/"+fakeBedrockModel+"/invoke", got.URL.Path)
		assert.Contains(t, assertSigV4(t, got, "us-east-1", "bedrock"), "anthropic-workspace-id")
		assert.Equal(t, "wrkspc_01", got.Header.Get("anthropic-workspace-id"))
		assert.Equal(t, fakeAWSSessionToken, got.Header.Get("X-Amz-Security-Token"))
		assert.Contains(t, out, "Authorization: AWS4-HMAC-SHA256 <REDACTED>")
		assert.Contains(t, out, "X-Amz-Security-Token: <REDACTED>")
		assert.NotContains(t, out, fakeAWSSessionToken)
	})

	for _, tc := range []struct {
		name             string
		env              []string
		wantReason, hint string
	}{
		{"a base URL without a scheme", []string{"ANTHROPIC_BEDROCK_BASE_URL=gateway.invalid"}, "missing a scheme", "--bedrock-base-url / ANTHROPIC_BEDROCK_BASE_URL"},
		{
			"an AWS profile that doesn't exist",
			[]string{"AWS_PROFILE=missing", "AWS_CONFIG_FILE=" + filepath.Join(t.TempDir(), "config"), "AWS_SHARED_CREDENTIALS_FILE=" + filepath.Join(t.TempDir(), "credentials")},
			"failed to get shared config profile, missing", "AWS default credential chain",
		},
	} {
		t.Run(tc.name+" is an error that names what to set", func(t *testing.T) {
			out, err := messagesCreate(tc.env...)

			require.Error(t, err, out)
			assert.Contains(t, out, tc.wantReason)
			assert.Contains(t, out, tc.hint)
		})
	}
}

func TestBedrockIsNotSelectedWithoutItsRegion(t *testing.T) {
	setupBedrockTest(t)
	t.Setenv("AWS_REGION", "us-east-1")
	t.Setenv("AWS_PROFILE", "default")
	t.Setenv("AWS_BEARER_TOKEN_BEDROCK", fakeBedrockAPIKey)

	out, err := runStatus(t, "--bedrock-base-url", "https://gateway.invalid")

	require.NoError(t, err)
	assert.NotContains(t, out, "* Bedrock")
}

// TestBedrockPrecedence pins where the Bedrock tier sits: below an API key, an
// auth token, a named profile, federation, Google Cloud, AWS and Foundry; above
// the implicit profile. Each credential goes only to its own host.
func TestBedrockPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name                             string
		other                            func(*testing.T)
		args                             string
		wantHost, wantActive, wantWinner string
		wantAuthorization                string
		wantBedrock                      bool
	}{
		{
			name:              "an API key",
			other:             func(t *testing.T) { t.Setenv("ANTHROPIC_API_KEY", "fake-first-party-key") },
			wantHost:          "api.anthropic.com",
			wantActive:        "ANTHROPIC_API_KEY",
			wantWinner:        "ANTHROPIC_API_KEY",
			wantAuthorization: "Bearer fake-first-party-key",
		},
		{
			name:              "an auth token",
			other:             func(t *testing.T) { t.Setenv("ANTHROPIC_AUTH_TOKEN", "fake-first-party-token") },
			wantHost:          "api.anthropic.com",
			wantActive:        "ANTHROPIC_AUTH_TOKEN",
			wantWinner:        "ANTHROPIC_AUTH_TOKEN",
			wantAuthorization: "Bearer fake-first-party-token",
		},
		{
			name:              "a named profile",
			other:             writeAWSTestProfile,
			args:              "--profile p",
			wantHost:          "profile.invalid",
			wantActive:        "Profile (user_oauth) [via --profile/ANTHROPIC_PROFILE]",
			wantWinner:        "profile from --profile / ANTHROPIC_PROFILE",
			wantAuthorization: "Bearer profile-token",
		},
		{
			name:              "federation",
			other:             func(*testing.T) {},
			args:              "--identity-token fake-identity-token --federation-rule fdrl_01 --organization-id org_01",
			wantHost:          "api.anthropic.com",
			wantActive:        "Federation (jwt-bearer)",
			wantWinner:        "federation env",
			wantAuthorization: "Bearer fake-federation-token",
		},
		{
			name:              "Google Cloud",
			other:             useFakeGoogleCredentials,
			args:              "--google-cloud-project my-project --google-cloud-workspace-id wrkspc_gc",
			wantHost:          "claude.googleapis.com",
			wantActive:        "Google Cloud",
			wantWinner:        "Google Cloud (--google-cloud-* / ANTHROPIC_GOOGLE_CLOUD_*)",
			wantAuthorization: "Bearer " + fakeGoogleToken,
		},
		{
			name:              "AWS",
			other:             func(*testing.T) {},
			args:              "--aws-region us-east-1 --aws-workspace-id wrkspc_01",
			wantHost:          "aws-external-anthropic.us-east-1.api.aws",
			wantActive:        "AWS",
			wantWinner:        "AWS (--aws-* / ANTHROPIC_AWS_*)",
			wantAuthorization: "AWS4-HMAC-SHA256 .*/aws-external-anthropic/aws4_request, .*",
		},
		{
			name:              "Foundry",
			other:             func(t *testing.T) { t.Setenv("ANTHROPIC_FOUNDRY_AUTH_TOKEN", fakeFoundryAuthToken) },
			args:              "--foundry-resource my-resource",
			wantHost:          "my-resource.services.ai.azure.com",
			wantActive:        "Foundry (Entra ID token, ANTHROPIC_FOUNDRY_AUTH_TOKEN)",
			wantWinner:        "Foundry (--foundry-* / ANTHROPIC_FOUNDRY_*)",
			wantAuthorization: "Bearer " + fakeFoundryAuthToken,
		},
		{
			name:              "the implicit profile",
			other:             writeAWSTestProfile,
			wantHost:          "bedrock-runtime.us-east-1.amazonaws.com",
			wantActive:        "Bedrock",
			wantWinner:        "Bedrock (--bedrock-* / ANTHROPIC_BEDROCK_*)",
			wantAuthorization: "AWS4-HMAC-SHA256 .*/bedrock/aws4_request, .*",
			wantBedrock:       true,
		},
	} {
		t.Run("Bedrock and "+tc.name, func(t *testing.T) {
			setupBedrockTest(t)
			tc.other(t)
			args := "--bedrock-region us-east-1 " + tc.args

			var req *http.Request
			stderr := captureStderr(t, func() { req = runBedrock(t, args+" leaf") })
			status, err := runStatusKeepingCredentialEnv(t, strings.Fields(args)...)

			require.NoError(t, err)
			assert.Equal(t, tc.wantHost, req.URL.Host)
			require.Len(t, req.Header.Values("Authorization"), 1)
			assert.Regexp(t, "^"+tc.wantAuthorization+"$", req.Header.Get("Authorization"))
			assert.Contains(t, stderr, "Bedrock (--bedrock-* / ANTHROPIC_BEDROCK_*)")
			assert.Contains(t, stderr, "using "+tc.wantWinner+" per precedence")
			assert.Contains(t, status, fmt.Sprintf("(active) * %-46s ", tc.wantActive))
			assert.Regexp(t, `\* Bedrock\s+AWS credential chain`, status)
			inBedrockLeaf(t, args, func(c *cli.Command) {
				assert.Equal(t, tc.wantBedrock, bedrockInUse(c))
			})
		})
	}
}

// TestAuthStatusBedrock pins how `auth status` says requests are authenticated
// and where it says they go. TestBedrockPrecedence covers which credentials it
// marks active.
func TestAuthStatusBedrock(t *testing.T) {
	for _, tc := range []struct{ name, apiKey, wantRow string }{
		{"request signing without an API key", "", `Bedrock\s+AWS credential chain \(request signing\)`},
		{"an API key in AWS_BEARER_TOKEN_BEDROCK, redacted", fakeBedrockAPIKey, `Bedrock \(API key, AWS_BEARER_TOKEN_BEDROCK\)\s+\(set, 20 chars\)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupBedrockTest(t)
			t.Setenv("AWS_BEARER_TOKEN_BEDROCK", tc.apiKey)

			out, err := runStatus(t, "--bedrock-region", "us-east-1")

			require.NoError(t, err)
			assert.Regexp(t, `\(active\) \* `+tc.wantRow+`\n`, out)
			assert.NotContains(t, out, fakeBedrockAPIKey)
		})
	}

	t.Run("the region and both endpoints, over --base-url and the implicit profile", func(t *testing.T) {
		setupBedrockTest(t)
		writeAWSTestProfile(t)

		out, err := runStatus(t, "--base-url", "https://anthropic-proxy.invalid", "--bedrock-region", "us-east-1")

		require.NoError(t, err)
		assert.Regexp(t, `region:\s+us-east-1`, out)
		assert.Regexp(t, `\(active\) \* Bedrock \(beta:bedrock:\* commands\)\s+https://bedrock\.us-east-1\.amazonaws\.com/anthropic\n`, out)
		assert.Regexp(t, `\(active\) \* Bedrock \(other commands\)\s+https://bedrock-runtime\.us-east-1\.amazonaws\.com\n`, out)
		assert.Regexp(t, `\n\s+\* --base-url flag\s+https://anthropic-proxy.invalid`, out)
		assert.Regexp(t, `\n\s+\* Profile \(user_oauth\) \[via active_config\]`, out)
	})

	t.Run("the Bedrock base URL is the only active one when set", func(t *testing.T) {
		setupBedrockTest(t)

		out, err := runStatus(t, "--bedrock-region", "us-east-1", "--bedrock-base-url", "https://gateway.invalid/anthropic")

		require.NoError(t, err)
		assert.Regexp(t, `\(active\) \* --bedrock-base-url / ANTHROPIC_BEDROCK_BASE_URL\s+https://gateway.invalid/anthropic`, out)
		assert.NotContains(t, out, "amazonaws.com")
	})
}

// TestBedrockInUse pins what `ant apply` records as the host, how it names the
// credentials, and that the active profile is not the one in use.
func TestBedrockInUse(t *testing.T) {
	for _, tc := range []struct{ name, args, apiKey, wantBaseURL, wantCredentials string }{
		{"regional endpoint", "--bedrock-region us-east-1", "", "https://bedrock.us-east-1.amazonaws.com/anthropic", "Bedrock (AWS credential chain)"},
		{"--bedrock-base-url", "--bedrock-region us-east-1 --bedrock-base-url https://gateway.invalid/anthropic", "", "https://gateway.invalid/anthropic", "Bedrock (AWS credential chain)"},
		{"API key", "--bedrock-region us-east-1", fakeBedrockAPIKey, "https://bedrock.us-east-1.amazonaws.com/anthropic", "Bedrock (API key)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupBedrockTest(t)
			writeAWSTestProfile(t)
			t.Setenv("ANTHROPIC_BASE_URL", "https://anthropic-proxy.invalid")
			t.Setenv("AWS_BEARER_TOKEN_BEDROCK", tc.apiKey)

			inBedrockLeaf(t, tc.args, func(c *cli.Command) {
				assert.Equal(t, tc.wantBaseURL, currentBaseURL(c))
				assert.Equal(t, tc.wantCredentials, describeOrigin(c, core.Origin{}).Credentials)
				assert.Nil(t, profileInUse(c))
			})
		})
	}
}
