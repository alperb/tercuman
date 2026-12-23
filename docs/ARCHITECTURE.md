# Tercüman — Architecture (v0 draft)

> Status: draft for discussion. Decisions marked **(open)** are not settled.
>
> Distribution: open source (self-hostable), plus a hosted SaaS operated by the
> maintainer. Humans review and edit; there is no translator marketplace.

## 1. Thesis: what "AI-first" means

Incumbent TMSs (Lokalise, Crowdin, Phrase) are built around human translators with
machine translation bolted on. Tercüman inverts that:

- **AI translates by default; humans review exceptions.**
- **Context is the product.** Quality comes from what we feed the model: key
  descriptions, screenshots, code usage, glossary, style guide, translation memory,
  and sibling-locale translations.
- **Quality estimation routes human attention.** Every translation is scored; a
  per-project threshold decides what is auto-approved.
- **Continuous localization.** New keys in a PR come back translated in the same PR.
- **Bring your own model.** The AI layer is provider-agnostic; customers can plug in
  their own LLM, keys, or self-hosted endpoint (see §4).

## 2. Domain model

```
Organization ─┬─ Members / Roles (owner, admin, developer, reviewer)
              ├─ AI Connections (provider, endpoint, encrypted credentials)
              └─ Project ─┬─ Locales (source + targets, per-locale style guide)
                          ├─ Model routing (task role → connection/model)
                          ├─ Branches (mirror git branches)
                          ├─ Keys ── namespace, name, description, max_length,
                          │          tags, screenshots[], code_refs[], format
                          │   └─ Translations (per locale)
                          │        value, status, provenance (ai|human|tm|import|mt),
                          │        qa_score, qa_issues[], model_ref, prompt_version
                          │        └─ Revisions (full history: who/what/why)
                          ├─ Glossary terms (per locale; required / forbidden / DNT)
                          ├─ Translation Memory (segments + embeddings)
                          └─ Jobs (translate, review, import, export, sync)
```

Translation status: `missing → ai_draft → needs_review → approved`, plus `rejected`
and `stale` (source changed).

**Human editing.** Reviewers can approve, reject, or directly edit any translation.
An edit creates a revision with `provenance=human`, runs the same deterministic QA
(§3 step 3; failures are shown as warnings, and only a hard ICU parse error blocks
saving), and writes the result back to translation memory. Human-edited translations
are never overwritten by AI re-translation unless the source string changes (→ `stale`)
or a user explicitly asks for it.

**Canonical representation.** All file formats parse into an ICU MessageFormat AST.
Placeholders, plurals, and selects are structured data, not strings — this is what
makes validation and lossless format conversion possible.

## 3. AI pipeline

```
new/changed keys
   │
   ▼
[1] Context assembly ── glossary hits, TM fuzzy matches, style guide, key
   │                    description, namespace neighbours, screenshot, code
   │                    snippet, other-locale translations
   ▼
[2] Translate ──────── batched per (project, locale); structured output keyed
   │                    by key_id; stable project context first (cacheable)
   ▼
[3] Deterministic QA ── ICU parses; placeholders preserved; CLDR plural
   │                    categories complete; length limits; tags balanced;
   │                    glossary enforced; no source leakage
   │        └─ failure → repair attempt with errors fed back (max N)
   ▼
[4] Quality estimation ─ MQM-style judge (accuracy, fluency, terminology,
   │                     style, locale conventions) → score 0–100 + issues
   ▼
[5] Routing ─────────── score ≥ threshold → approved; else → review queue
   ▼
[6] Learning loop ───── human edits → TM; recurring corrections → suggested
                        glossary/style rules (human accepts)
```

Every AI output records `model_ref`, `prompt_version`, and a context hash for
reproducibility and safe prompt rollouts.

Steps [3] and [5] are deterministic Go code and never depend on the model; this is
what keeps quality acceptable even with weaker customer-supplied models.

## 4. Provider-agnostic AI layer

### 4.1 Principles

1. Domain code never imports a vendor SDK. It talks to `ai.Provider` via task roles.
2. Capabilities are declared, not assumed. The pipeline adapts to what a model can do.
3. Customers own the choice: built-in adapters, any OpenAI-compatible endpoint, or a
   custom HTTP contract for in-house models.
4. Quality is measurable per model: customers can qualify a model against our eval
   set before switching to it.

### 4.2 Task roles

Routing is per **role**, not per project, because different jobs need different
strengths (e.g. a cheap local model for translation, a stronger model as judge).

| Role | Used for | Required capabilities |
|---|---|---|
| `translator` | step [2] | text generation |
| `repairer` | step [3] repair | text generation (defaults to `translator`) |
| `judge` | step [4] quality estimation | text generation |
| `embedder` | TM similarity search | embeddings |
| `vision` | describe screenshots for context | image input |
| `mt` | optional classic MT engine (DeepL, Google) as translator or draft | translation-only |

Routing resolves in order: `project+locale+role` → `project+role` → `org default+role`
→ instance default. Each route may specify a **fallback chain** (e.g. on rate limit or
outage, try connection B).

### 4.3 Interface (sketch)

```go
package ai

type Capabilities struct {
    JSONSchema    bool // native structured output
    Vision        bool
    Batch         bool // async batch API with discount
    PromptCache   bool
    Embeddings    bool
    MaxContext    int
    MaxOutput     int
}

type Provider interface {
    ID() string
    Capabilities(model string) Capabilities
    Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error)
}

// Optional interfaces, detected with type assertions.
type Batcher  interface { SubmitBatch(ctx context.Context, reqs []GenerateRequest) (BatchID, error); PollBatch(ctx context.Context, id BatchID) (BatchResult, error) }
type Embedder interface { Embed(ctx context.Context, model string, texts []string) ([][]float32, error) }
type Translator interface { Translate(ctx context.Context, req MTRequest) (MTResponse, error) } // classic MT

type GenerateRequest struct {
    Model       string
    System      []Block       // stable prefix first; blocks may carry CacheHint
    Messages    []Message     // text + image parts
    Schema      *jsonschema.Schema // desired output shape
    MaxTokens   int
    Effort      string        // provider-neutral hint: low|medium|high, mapped per adapter
    Metadata    map[string]string
}

type GenerateResponse struct {
    Text      string
    JSON      json.RawMessage // populated when Schema was set and output validated
    Usage     Usage           // input/output/cached tokens as reported by provider
    StopReason StopReason     // normalized: end, max_tokens, refusal, error
    Raw       json.RawMessage // provider payload, for debugging only
}
```

Neutral request types are mapped by each adapter; provider-specific knobs go through
an adapter-scoped `Options` map rather than polluting the core types.

### 4.4 Adapters

Built-in (phase 1 → 2):

- **Anthropic** (Claude) — default when configured.
- **OpenAI-compatible** — covers OpenAI, Azure OpenAI, OpenRouter, Together, Groq,
  and self-hosted Ollama / vLLM / LM Studio / TGI. Highest-leverage adapter.
- **Google** (Gemini / Vertex), **AWS Bedrock**, **Mistral**.
- **Classic MT**: DeepL, Google Translate (role `mt` only).
- **Custom HTTP** — customer exposes an endpoint implementing a small, versioned JSON
  contract (`POST /generate`, optional `/embed`) — for in-house models behind their
  firewall without us writing an adapter.

**(open)** Out-of-process plugins (e.g. hashicorp/go-plugin) for self-hosters. The
custom HTTP contract likely makes this unnecessary.

### 4.5 Graceful degradation

| Missing capability | Fallback |
|---|---|
| Native JSON schema | Schema in prompt → tolerant parse → validate → retry with errors |
| Vision | Use the `vision` role from another connection to caption screenshots; else skip |
| Batch API | Our own job queue with per-connection concurrency limits |
| Prompt caching | Send as-is; cost ledger reflects it |
| Embeddings | `pg_trgm` trigram fuzzy matching for TM |
| Large context | Smaller key batches; trim TM/neighbour context by priority |

Deterministic QA (§3 step 3) is the safety net in all cases.

### 4.6 Credentials, privacy, residency

- Connections are org-scoped. Credentials encrypted with envelope encryption
  (per-org DEK, KEK from KMS or a self-hosted master key). Never logged; redacted from
  `Raw` payloads.
- Self-hosted installs can configure connections via config/env instead of the UI.
- Per-connection flags: `allow_screenshots`, `allow_code_snippets`, `pii_redaction`,
  so customers control what context leaves their network.
- A connection pointing at an on-prem endpoint keeps all content inside the customer's
  network.

### 4.7 Embedding portability

Vectors are stored with `embedder_ref` and dimension. Changing the embedder triggers
a background re-index job; TM search falls back to trigram matching until it finishes.
Dimension varies per model, so vectors live in a per-embedder table/column.

### 4.8 Cost, limits, observability

- Per-connection rate limiter (requests + tokens/min) and circuit breaker.
- Cost ledger from provider-reported usage × a configurable price table (customer can
  override prices for private deployments). Rolled up per org / project / job.
- OpenTelemetry spans per AI call: role, connection, model, tokens, latency, outcome.

### 4.9 Prompts

Prompts are versioned, provider-neutral templates (`prompts/translate/v3.tmpl`).
Optional per-adapter overrides exist for model families that need different phrasing.
A prompt version is promoted only after passing the eval suite.

### 4.10 Model qualification (evals)

A golden set per language pair (source, reference, expected QA outcomes). Any
connection+model can be run against it from the UI/CLI, producing a scorecard
(judge score, QA pass rate, placeholder errors, cost, latency). Customers use this
before switching models; we use it before changing prompts.

## 5. Integrations

| Surface | Purpose | Phase |
|---|---|---|
| CLI (`tercuman push/pull/sync`) | file import/export, CI | 1 |
| REST API + webhooks | full parity with UI | 1 |
| GitHub App | detect new keys in PR → translate → commit back | 2 |
| MCP server | coding agents add keys with descriptions as they code | 2 |
| OTA delivery (CDN bundles + JS/iOS/Android SDKs) | ship without app release | 3 |
| Figma plugin | design strings + screenshots as context | 3 |

Formats by priority: i18next/ICU JSON → iOS `.xcstrings`/`.strings`/`.stringsdict`,
Android `strings.xml` → Gettext PO, XLIFF 1.2/2.0, Rails YAML, Flutter ARB.

## 6. System architecture

```
 Web app (editor, review queue, settings)      CLI / GitHub App / SDKs
            │                                          │
            └──────────────► API (Go) ◄────────────────┘
                              │
        ┌──────────────┬──────┴───────┬──────────────────┐
   Postgres         Job queue      Object store       AI gateway (ai pkg)
  (+pgvector,     (River on PG)   (S3/MinIO)          adapters, routing,
   pg_trgm)                                           limits, cost ledger
                              │
                     Workers (Go): translate, QA, import/export, git sync
```

- Go modular monolith: `api` and `worker` binaries from one module.
- Postgres for data, queue (River), vectors (pgvector), and trigram search. Self-host
  is `docker compose up` — no Redis/Kafka required.
- Multi-tenant from day one: `org_id` on every row, enforced with Postgres RLS.
- Frontend: React + TypeScript SPA talking to the same public REST API.

### 6.1 Open source vs. SaaS

One codebase serves both. SaaS-only concerns (billing, plan limits, usage metering
export, managed AI connections) sit behind interfaces with no-op defaults in the OSS
build, so self-hosters get the full product without them. Multi-tenancy, RLS, and the
cost ledger are core, not SaaS-only.

## 7. MVP (phase 1)

1. Orgs, projects, locales, keys, translations, revision history
2. Import/export: i18next JSON + ICU
3. AI layer: interface, routing, Anthropic + OpenAI-compatible adapters
4. Translation with glossary + style guide; deterministic QA + repair
5. Quality estimation + review queue + auto-approve threshold
6. Web editor (grid, filters, review mode)
7. CLI push/pull + API tokens
8. Eval harness + model qualification scorecard

Phase 2: GitHub App, embeddings TM, screenshots, MCP server, more adapters/formats.
Phase 3: OTA, Figma, SSO, SaaS billing/metering.

## 8. Open questions

1. **License.** The repo is GPL-3.0. Since the SaaS will be run by the maintainer,
   AGPL-3.0 is worth considering: under GPL-3, a third party can run a modified
   Tercüman as a competing hosted service without publishing their changes; AGPL
   closes that gap. (Recommendation: switch to AGPL-3.0 before outside contributions
   arrive, while relicensing is still simple.)
2. Ship a default model for self-hosters with no AI connection configured, or require
   one at setup? (Recommendation: require one; setup wizard offers OpenAI-compatible /
   Ollama for fully local installs.)

## 9. Decisions log

| Date | Decision |
|---|---|
| 2026-12-23 | AI layer is provider-agnostic; customers bring their own LLM (§4) |
| 2026-12-23 | Open source + maintainer-operated SaaS from one codebase (§6.1) |
| 2026-12-23 | Frontend: React + TypeScript |
| 2026-12-23 | No translator marketplace; humans review and can edit translations (§2) |
| 2026-12-23 | Backend: Go modular monolith on Postgres |
