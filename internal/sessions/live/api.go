package live

import (
	"context"
	"encoding/json"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/pagination"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
)

// SessionService is every Sessions API call a Conn or a Threads makes for its
// session, answered in the first-party SDK types whichever platform serves it.
type SessionService interface {
	session(ctx context.Context) (*anthropic.BetaManagedAgentsSession, error)
	events(ctx context.Context, newestFirst bool) pager[Event]
	stream(ctx context.Context) (subscription, error)
	// send returns the server's echo of the accepted events: ids assigned, not
	// yet processed.
	send(ctx context.Context, params anthropic.BetaSessionEventSendParams) ([]Event, error)
	threads(ctx context.Context) pager[Thread]
	// threadEvents pages oldest-first: the endpoint has no order parameter.
	threadEvents(ctx context.Context, id ThreadID) pager[Event]
	threadStream(ctx context.Context, id ThreadID) (subscription, error)
}

type pager[T any] interface {
	Next() bool
	Current() T
	Err() error
}

type firstParty struct {
	sessions  anthropic.BetaSessionService
	sessionID string
}

// FirstParty is sessionID on the Claude API.
func FirstParty(client anthropic.Client, sessionID string) SessionService {
	return firstParty{client.Beta.Sessions, sessionID}
}

// Asks the API for event deltas.
const deltasBeta anthropic.AnthropicBeta = "managed-agents-vnext"

var messageDeltas = []anthropic.BetaManagedAgentsDeltaType{anthropic.BetaManagedAgentsDeltaTypeAgentMessage}

func (a firstParty) session(ctx context.Context) (*anthropic.BetaManagedAgentsSession, error) {
	return a.sessions.Get(ctx, a.sessionID, anthropic.BetaSessionGetParams{})
}

func (a firstParty) events(ctx context.Context, newestFirst bool) pager[Event] {
	order := anthropic.BetaSessionEventListParamsOrderAsc
	if newestFirst {
		order = anthropic.BetaSessionEventListParamsOrderDesc
	}
	return a.sessions.Events.ListAutoPaging(ctx, a.sessionID, anthropic.BetaSessionEventListParams{Order: order})
}

func (a firstParty) stream(ctx context.Context) (subscription, error) {
	sse := a.sessions.Events.StreamEvents(ctx, a.sessionID, anthropic.BetaSessionEventStreamParams{
		EventDeltas: messageDeltas,
		Betas:       []anthropic.AnthropicBeta{deltasBeta},
	})
	return subscribe(ctx, sse, func(frame streamEvent) streamEvent { return frame })
}

func (a firstParty) send(ctx context.Context, params anthropic.BetaSessionEventSendParams) ([]Event, error) {
	res, err := a.sessions.Events.Send(ctx, a.sessionID, params)
	if err != nil {
		return nil, err
	}
	return recode[struct{ Data []Event }](*res).Data, nil
}

func (a firstParty) threads(ctx context.Context) pager[Thread] {
	return a.sessions.Threads.ListAutoPaging(ctx, a.sessionID, anthropic.BetaSessionThreadListParams{})
}

func (a firstParty) threadEvents(ctx context.Context, id ThreadID) pager[Event] {
	return a.sessions.Threads.Events.ListAutoPaging(ctx, id, anthropic.BetaSessionThreadEventListParams{SessionID: a.sessionID})
}

func (a firstParty) threadStream(ctx context.Context, id ThreadID) (subscription, error) {
	sse := a.sessions.Threads.Events.StreamEvents(ctx, id, anthropic.BetaSessionThreadEventStreamParams{
		SessionID:   a.sessionID,
		EventDeltas: messageDeltas,
		Betas:       []anthropic.AnthropicBeta{deltasBeta},
	})
	return subscribe(ctx, sse, recode[streamEvent])
}

type bedrock struct {
	sessions  anthropic.BetaBedrockSessionService
	sessionID string
}

// Bedrock is sessionID on Amazon Bedrock.
func Bedrock(client anthropic.Client, sessionID string) SessionService {
	return bedrock{client.Beta.Bedrock.Sessions, sessionID}
}

var bedrockMessageDeltas = []anthropic.BetaManagedAgentsBedrockDeltaType{anthropic.BetaManagedAgentsBedrockDeltaTypeAgentMessage}

func (a bedrock) session(ctx context.Context) (*anthropic.BetaManagedAgentsSession, error) {
	res, err := a.sessions.Get(ctx, a.sessionID, anthropic.BetaBedrockSessionGetParams{})
	if err != nil {
		return nil, err
	}
	return recode[*anthropic.BetaManagedAgentsSession](*res), nil
}

func (a bedrock) events(ctx context.Context, newestFirst bool) pager[Event] {
	order := anthropic.BetaBedrockSessionEventListParamsOrderAsc
	if newestFirst {
		order = anthropic.BetaBedrockSessionEventListParamsOrderDesc
	}
	return recodePages[Event](a.sessions.Events.ListAutoPaging(ctx, a.sessionID, anthropic.BetaBedrockSessionEventListParams{Order: order}))
}

func (a bedrock) stream(ctx context.Context) (subscription, error) {
	sse := a.sessions.Events.StreamEvents(ctx, a.sessionID, anthropic.BetaBedrockSessionEventStreamParams{EventDeltas: bedrockMessageDeltas})
	return subscribe(ctx, sse, recode[streamEvent])
}

func (a bedrock) send(ctx context.Context, params anthropic.BetaSessionEventSendParams) ([]Event, error) {
	// Both platforms take the same event params, under different union types.
	res, err := a.sessions.Events.Send(ctx, a.sessionID, param.Override[anthropic.BetaBedrockSessionEventSendParams](params))
	if err != nil {
		return nil, err
	}
	return recode[struct{ Data []Event }](*res).Data, nil
}

func (a bedrock) threads(ctx context.Context) pager[Thread] {
	return recodePages[Thread](a.sessions.Threads.ListAutoPaging(ctx, a.sessionID, anthropic.BetaBedrockSessionThreadListParams{}))
}

func (a bedrock) threadEvents(ctx context.Context, id ThreadID) pager[Event] {
	return recodePages[Event](a.sessions.Threads.Events.ListAutoPaging(ctx, id, anthropic.BetaBedrockSessionThreadEventListParams{SessionID: a.sessionID}))
}

func (a bedrock) threadStream(ctx context.Context, id ThreadID) (subscription, error) {
	sse := a.sessions.Threads.Events.StreamEvents(ctx, id, anthropic.BetaBedrockSessionThreadEventStreamParams{
		SessionID:   a.sessionID,
		EventDeltas: bedrockMessageDeltas,
	})
	return subscribe(ctx, sse, recode[streamEvent])
}

type hasRawJSON interface{ RawJSON() string }

// recode reads from's wire JSON as a To: the SDK has one Go type per endpoint
// and platform for what is one shape on the wire.
func recode[To any, From hasRawJSON](from From) (to To) {
	_ = json.Unmarshal([]byte(from.RawJSON()), &to)
	return to
}

type recodedPages[To any, From hasRawJSON] struct {
	*pagination.PageCursorAutoPager[From]
}

func recodePages[To any, From hasRawJSON](pages *pagination.PageCursorAutoPager[From]) pager[To] {
	return recodedPages[To, From]{pages}
}

func (p recodedPages[To, From]) Current() To { return recode[To](p.PageCursorAutoPager.Current()) }
