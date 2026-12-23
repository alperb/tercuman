# 0016. No bundled model; setup wizard helps connect a local or proprietary one

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Because the AI layer is provider-agnostic ([0004](./0004-provider-agnostic-ai-layer.md)), a fresh self-hosted install has no model. AI translation is the core feature, so a new user needs a fast path to a working model. Some users first want to try import, editing and export without one.

## Decision

- **Nothing is bundled.** The install ships with no model and no default connection.
- **Setup can finish without a model.** The admin may skip the AI step. Until a connection exists, AI features are disabled and a persistent banner says "AI translation is off — connect a model". Import, editing, review and export work normally.
- **The setup wizard (and the same screen later under Settings → AI) helps connect a model:**
  1. **Local detection.** The server probes well-known local endpoints (Ollama `localhost:11434`, LM Studio `localhost:1234`, vLLM / generic OpenAI-compatible `localhost:8000`). For Docker installs it also probes `host.docker.internal`. Each probe is a short-timeout read-only call that lists models (e.g. `GET /api/tags`, `GET /v1/models`). Endpoints that respond are offered with their installed models, so connecting is one click.
  2. **Proprietary providers.** Presets for Anthropic, OpenAI, Google, Mistral, Azure OpenAI and Bedrock: pick a provider, paste a key, choose a model from the provider's model list.
  3. **Custom.** Any OpenAI-compatible base URL, or the custom HTTP contract ([0004](./0004-provider-agnostic-ai-layer.md)).
- **Health check before saving.** The wizard sends a tiny structured translation request and reports latency, whether JSON output came back, and which capabilities were detected. A failing connection can't be saved as active.
- **One connection covers every task to start.** It is assigned to all text task types ([0005](./0005-role-based-model-routing.md)): translating, repair and judging. Embeddings and vision are assigned only if the model supports them; otherwise translation memory uses trigram matching ([0021](./0021-embedding-portability.md)) and screenshots go without captions. Admins can split task types later.
- **Quality hint.** After connecting, the wizard offers to run the quick eval ([0014](./0014-versioned-prompts-gated-by-evals.md)), so users see how the model performs before relying on it, which matters for small local models.
- **SaaS** ([0010](./0010-open-source-and-hosted-saas.md)) skips this step: the operator supplies a managed connection, and tenants may still add their own.

## Alternatives considered

- **Bundle a small local model:** adds several GB to the image, needs a GPU or is slow, and poor output would be blamed on Tercüman.
- **Require a connection to finish setup:** blocks users who first want to try the non-AI features.
- **Auto-connect a detected local model silently:** surprising, and the user may not want that model used. Detection only suggests; the user confirms.

## Consequences

- The `ai` package needs a `Discover` step for local endpoint types and a `HealthCheck` used by both the wizard and the API.
- Local probing runs only from the server, only against loopback / Docker host addresses, and only when an admin opens the wizard. It is not a general network scan.
- "AI off" is a supported product state, so every AI entry point needs a disabled state with a link to the wizard.
- Supersedes the earlier proposed version of this record ("Self-hosted installs require an AI connection at setup"), which was never accepted.
