package live

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/anthropics/anthropic-cli/v2/internal/sessions/sessiontest"
	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEveryCallOnEachPlatform follows a session with one child thread and
// sends to it, which takes all seven calls.
func TestEveryCallOnEachPlatform(t *testing.T) {
	const beta = "managed-agents-2026-04-01"
	for _, tc := range []struct {
		name       string
		platform   func(anthropic.Client, string) SessionService
		streamBeta string
	}{
		{"first-party", FirstParty, "managed-agents-vnext," + beta},
		{"Bedrock", Bedrock, beta},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := newFakeAPI(t, event("t1", "session.thread_created", 1))
			api.streams <- newStream()
			api.threads = []Thread{thread("sthr_p", "", "running", 1), thread("sthr_c", "sthr_p", "running", 2)}
			api.threadHistory = map[string][]Event{"sthr_c": {event("c1", "agent.message", 2)}}
			api.threadStreams = map[string]*stream{"sthr_c": newStream()}
			var mu sync.Mutex
			betaByRequest := map[string]string{}
			api.platform = tc.platform
			api.client = anthropic.NewClient(append(api.client.Options, option.WithMiddleware(func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
				mu.Lock()
				betaByRequest[r.Method+" "+r.URL.RequestURI()] = r.Header.Get("anthropic-beta")
				mu.Unlock()
				return next(r)
			}))...)

			ts := openThreads(t, api)
			require.NoError(t, ts.SendMessage(context.Background(), "hi"))
			for u := nextThreadUpdate(t, ts); u.ThreadID != "sthr_c" || !u.Backfilled; u = nextThreadUpdate(t, ts) {
			}

			mu.Lock()
			defer mu.Unlock()
			assert.Equal(t, map[string]string{
				"GET /v1/sessions/sesn_1":                                                        beta,
				"GET /v1/sessions/sesn_1/events?order=asc":                                       beta,
				"GET /v1/sessions/sesn_1/events/stream?event_deltas%5B%5D=agent.message":         tc.streamBeta,
				"POST /v1/sessions/sesn_1/events":                                                beta,
				"GET /v1/sessions/sesn_1/threads":                                                beta,
				"GET /v1/sessions/sesn_1/threads/sthr_c/events":                                  beta,
				"GET /v1/sessions/sesn_1/threads/sthr_c/stream?event_deltas%5B%5D=agent.message": tc.streamBeta,
			}, betaByRequest)
			require.Len(t, api.sent, 1)
			assert.JSONEq(t, `{"type":"user.message","content":[{"type":"text","text":"hi"}]}`, string(api.sent[0]))
			threads, logs := ts.Snapshot()
			assert.Equal(t, api.threads, threads)
			require.Equal(t, []string{"", "sthr_c"}, logIDs(logs))
			assert.Equal(t, []string{"t1", "sevt_1?"}, ids(logs[0].Events))
			assert.Equal(t, []string{"c1"}, ids(logs[1].Events))
		})
	}
}

const bedrockAgent = `{"type":"agent","id":"agent_1","version":2,"name":"coder","description":"","model":{"id":"us.anthropic.claude-sonnet-5-5"},"system":null,` +
	`"tools":[{"type":"memory_toolset_20261030"}],` +
	`"mcp_servers":[{"type":"aws_agentcore_gateway","name":"gateway","gateway_arn":"arn:aws:bedrock-agentcore:us-east-1:000000000000:gateway/fake"}],` +
	`"skills":[{"type":"sandbox_path","path":"/mnt/skills"}],"multiagent":null}`

const bedrockCaller = `{"type":"role_actor","role_id":"AROAFAKE","arn":"arn:aws:sts::000000000000:assumed-role/fake/me"}`

func TestBedrockSession(t *testing.T) {
	api := newFakeAPI(t)
	api.session = `{"type":"session","id":"sesn_1","status":"idle","created_at":"2026-08-06T12:00:00Z","updated_at":"2026-08-06T12:00:05Z",` +
		`"environment_id":"env_1","title":"Fix the test","metadata":{"team":"sdk"},"agent":` + bedrockAgent + `,"resources":[],"outcome_evaluations":[],` +
		`"usage":{},"stats":{},"archived_at":null,"resource_arn":null,"created_by":` + bedrockCaller + `,` +
		`"role_arn":"arn:aws:iam::000000000000:role/fake","working_directory":"/workspace"}`
	api.streams <- newStream()
	api.platform = Bedrock

	session := openConn(t, api).Session()

	assert.Equal(t, api.session, session.RawJSON())
	assert.Equal(t, "sesn_1", session.ID)
	assert.Equal(t, "Fix the test", session.Title)
	assert.Equal(t, "coder", session.Agent.Name)
	assert.Equal(t, anthropic.BetaManagedAgentsSessionStatusIdle, session.Status)
}

// TestBedrockEvents pins that what only Bedrock sends, and what neither SDK
// type knows, reaches the views whole.
func TestBedrockEvents(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		check     func(*testing.T, *Conn, Event)
	}{
		{
			"session.error with an error only Bedrock has",
			`{"type":"session.error","id":"e1","processed_at":"2026-08-06T12:00:01Z","error":{"type":"s3_access_denied_error","message":"no access","retry_status":{"type":"terminal"},"path":"/mnt/data"}}`,
			func(t *testing.T, _ *Conn, ev Event) {
				assert.Equal(t, "s3_access_denied_error", ev.Error.Type)
				assert.Equal(t, "no access", ev.Error.Message)
				assert.Equal(t, "terminal", ev.Error.RetryStatus.Type)
			},
		},
		{
			"session.updated with a Bedrock agent and sent_by",
			`{"type":"session.updated","id":"e1","processed_at":"2026-08-06T12:00:01Z","metadata":{"team":"sdk"},"agent":` + bedrockAgent + `,"sent_by":` + bedrockCaller + `}`,
			func(t *testing.T, c *Conn, _ Event) {
				assert.Equal(t, KindSession, nextUpdate(t, c).Kind)
				assert.Equal(t, "coder", c.Session().Agent.Name)
				assert.Equal(t, map[string]string{"team": "sdk"}, c.Session().Metadata)
			},
		},
		{
			"session.usage, which the SDK's Bedrock events lack",
			`{"type":"session.usage","id":"e1","processed_at":"2026-08-06T12:00:01Z","usage":{"input_tokens":12,"output_tokens":3}}`,
			func(t *testing.T, _ *Conn, ev Event) { assert.EqualValues(t, 12, ev.Usage.InputTokens) },
		},
		{
			"a type no SDK type knows",
			`{"type":"session.from_the_future","id":"e1","processed_at":"2026-08-06T12:00:01Z","error":"not an object","detail":{"a":1}}`,
			func(*testing.T, *Conn, Event) {},
		},
	} {
		for _, from := range []string{"list", "stream"} {
			t.Run(tc.name+" from the "+from, func(t *testing.T) {
				api := newFakeAPI(t)
				api.platform = Bedrock
				s := newStream()
				api.streams <- s
				if from == "list" {
					api.history = []Event{sessiontest.Parse(t, tc.raw)}
				} else {
					s.ch <- tc.raw
				}
				c := openConn(t, api)

				u := nextUpdate(t, c)
				for u.Kind != KindEvent {
					u = nextUpdate(t, c)
				}

				assert.Equal(t, tc.raw, u.Event.RawJSON())
				assert.Equal(t, []string{"e1"}, ids(c.Snapshot()))
				tc.check(t, c, u.Event)
			})
		}
	}
}
