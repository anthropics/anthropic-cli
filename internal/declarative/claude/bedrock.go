package claude

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-cli/v2/internal/declarative/core"
	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// BedrockRegistry is Registry on Amazon Bedrock.
func BedrockRegistry() *core.Registry {
	return core.NewRegistry(bedrockSchema{},
		core.KindSpec{
			Kind:     KindMemoryStore,
			IDPrefix: "memstore",
			Stamp:    updatedAt,
			Destroy:  byArchiving,
			Build:    build(prose{field: "description"}),
			Fields: fromAPI("beta.bedrock.memory_stores", with(named, archivable, metadata, core.Fields{
				// An update refuses null, so only `description: ""` clears it.
				"description": {Summary: true},
				"backend":     {Immutable: true},
			})),
		},
		core.KindSpec{
			Kind:                 KindAgent,
			IDPrefix:             "agent",
			VersionField:         "version",
			VersionIsInt:         true,
			UpdateNeedsVersion:   true,
			Stamp:                agentVersion,
			StampMovesOnlyOnEdit: true,
			StampName:            "version",
			Destroy:              byArchiving,
			Build:                build(prose{field: "system"}),
			Fields: fromAPI("beta.bedrock.agents", with(named, archivable, metadata, agentFields, core.Fields{
				"mcp_servers":        {Clearable: true, MatchBy: []string{"name", "gateway_arn"}, Include: true},
				"skills":             {Clearable: true, MatchBy: []string{"path", "mount_path"}},
				"execution_identity": {Immutable: true},
			})),
		},
	)
}

// bedrockSchema is schema, refusing the kinds Amazon Bedrock doesn't have.
type bedrockSchema struct{ schema }

func (s bedrockSchema) Classify(c *core.Candidate, walked bool) (core.Kind, error) {
	kind, err := s.schema.Classify(c, walked)
	if err != nil || kind == "" || kind == KindMemoryStore || kind == KindAgent {
		return kind, err
	}
	return "", notOnBedrock(c.Path, kind)
}

func (bedrockSchema) LoadDir(dir string) (core.Kind, map[string]any, core.Payload, error) {
	return "", nil, nil, notOnBedrock(dir, KindSkill)
}

func notOnBedrock(path string, kind core.Kind) error {
	return fmt.Errorf("%s: this is a %s, which Amazon Bedrock doesn't have; there `ant apply` manages agents and memory stores", path, kind)
}

// bedrockClient is sdkClient on Amazon Bedrock. Only the SDK methods under
// Beta.Bedrock send their requests to Bedrock's endpoint for these resources.
type bedrockClient struct{ sdkClient }

// NewBedrockClient is NewClient on Amazon Bedrock.
func NewBedrockClient(client anthropic.Client, opts ...option.RequestOption) core.Client {
	return &bedrockClient{sdkClient{sdk: client, opts: opts}}
}

func (c *bedrockClient) Get(ctx context.Context, kind core.Kind, id string) (map[string]any, error) {
	switch kind {
	case KindMemoryStore:
		return c.call(nil, func(o []option.RequestOption) error {
			return discard(c.sdk.Beta.Bedrock.MemoryStores.Get(ctx, id, anthropic.BetaBedrockMemoryStoreGetParams{}, o...))
		})
	case KindAgent:
		return c.call(nil, func(o []option.RequestOption) error {
			return discard(c.sdk.Beta.Bedrock.Agents.Get(ctx, id, anthropic.BetaBedrockAgentGetParams{}, o...))
		})
	}
	return nil, fmt.Errorf("get: unsupported kind %q", kind)
}

func (c *bedrockClient) Create(ctx context.Context, kind core.Kind, req core.Request) (map[string]any, error) {
	switch kind {
	case KindMemoryStore:
		return c.call(req.Body, func(o []option.RequestOption) error {
			return discard(c.sdk.Beta.Bedrock.MemoryStores.New(ctx, anthropic.BetaBedrockMemoryStoreNewParams{}, o...))
		})
	case KindAgent:
		return c.call(req.Body, func(o []option.RequestOption) error {
			return discard(c.sdk.Beta.Bedrock.Agents.New(ctx, anthropic.BetaBedrockAgentNewParams{}, o...))
		})
	}
	return nil, fmt.Errorf("create: unsupported kind %q", kind)
}

func (c *bedrockClient) Update(ctx context.Context, kind core.Kind, id string, req core.Request) (map[string]any, error) {
	switch kind {
	case KindMemoryStore:
		return c.call(req.Body, func(o []option.RequestOption) error {
			return discard(c.sdk.Beta.Bedrock.MemoryStores.Update(ctx, id, anthropic.BetaBedrockMemoryStoreUpdateParams{}, o...))
		})
	case KindAgent:
		return c.call(req.Body, func(o []option.RequestOption) error {
			return discard(c.sdk.Beta.Bedrock.Agents.Update(ctx, id, anthropic.BetaBedrockAgentUpdateParams{}, o...))
		})
	}
	return nil, fmt.Errorf("update: unsupported kind %q", kind)
}

func (c *bedrockClient) Destroy(ctx context.Context, kind core.Kind, id string) error {
	switch kind {
	case KindMemoryStore:
		return discard(c.call(nil, func(o []option.RequestOption) error {
			return discard(c.sdk.Beta.Bedrock.MemoryStores.Archive(ctx, id, anthropic.BetaBedrockMemoryStoreArchiveParams{}, o...))
		}))
	case KindAgent:
		return discard(c.call(nil, func(o []option.RequestOption) error {
			return discard(c.sdk.Beta.Bedrock.Agents.Archive(ctx, id, anthropic.BetaBedrockAgentArchiveParams{}, o...))
		}))
	}
	return fmt.Errorf("destroy: unsupported kind %q", kind)
}
