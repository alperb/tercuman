# 0004. AI layer is provider-agnostic; customers bring their own LLM

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Customers differ in which model vendors they can use (data residency, contracts, on-prem requirements, cost), and model quality and pricing change fast. Tying the product to one vendor would rule out many customers and self-hosters.

## Decision

All model calls go through an internal `ai.Provider` interface with declared capabilities and optional interfaces. Domain code never imports a vendor SDK. We ship adapters for Anthropic, any OpenAI-compatible API (also covering Azure OpenAI, OpenRouter, Together, Groq, Ollama, vLLM and LM Studio), Google, Bedrock, Mistral, and classic MT (DeepL, Google Translate). There is also a small, versioned custom HTTP contract (`POST /generate`, optional `POST /embed`) for in-house models, so customers don't need us to write an adapter. When a model lacks a capability, the pipeline works around it instead of failing.

Interface sketch:

```go
type Capabilities struct {
    JSONSchema, Vision, Batch, PromptCache, Embeddings bool
    MaxContext, MaxOutput int
}

type Provider interface {
    ID() string
    Capabilities(model string) Capabilities
    Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error)
}

// Optional, detected with type assertions.
type Batcher    interface { SubmitBatch(...); PollBatch(...) }
type Embedder   interface { Embed(ctx context.Context, model string, texts []string) ([][]float32, error) }
type Translator interface { Translate(ctx context.Context, req MTRequest) (MTResponse, error) } // classic MT

type GenerateRequest struct {
    Model     string
    System    []Block            // stable prefix first; blocks may carry a CacheHint
    Messages  []Message          // text + image parts
    Schema    *jsonschema.Schema // desired output shape
    MaxTokens int
    Effort    string             // neutral hint low|medium|high, mapped per adapter
    Options   map[string]any     // adapter-specific knobs
}

type GenerateResponse struct {
    Text       string
    JSON       json.RawMessage // set when Schema was given and output validated
    Usage      Usage           // input / output / cached tokens as reported
    StopReason StopReason      // normalized: end, max_tokens, refusal, error
}
```

How the pipeline works around a missing capability:

| Missing capability | Fallback |
|---|---|
| Native JSON schema | Schema in prompt, tolerant parse, validate, retry with errors |
| Vision | Caption screenshots via the `vision` role on another connection; else skip |
| Batch API | Our own job queue with per-connection concurrency limits |
| Prompt caching | Send as-is; cost ledger reflects it |
| Embeddings | `pg_trgm` trigram matching for translation memory |
| Small context | Smaller key batches; trim context by priority |

## Alternatives considered

- Single vendor (e.g. Claude only): simplest, but excludes customers with other contracts or on-prem needs.
- Third-party abstraction library: large dependency, lowest-common-denominator API, and its changes are outside our control.
- OpenAI-compatible API only: covers a lot, but loses native features (prompt caching, batch discounts, structured outputs) and doesn't cover classic MT.
- Out-of-process plugins (go-plugin): more flexible for self-hosters, but the custom HTTP contract covers the same need more simply.

## Consequences

- Each adapter must pass a shared conformance test suite.
- Quality varies by model; model-independent QA ([0007](./0007-deterministic-qa-is-model-independent.md)) and evals ([0014](./0014-versioned-prompts-gated-by-evals.md)) make up for that.
- Credential storage: [0013](./0013-envelope-encryption-for-ai-credentials.md). Embeddings: [0021](./0021-embedding-portability.md). Cost and limits: [0022](./0022-ai-cost-ledger-limits-observability.md).
