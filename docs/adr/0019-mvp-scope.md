# 0019. MVP scope and phasing

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

The full product is large. A first release has to show the AI-first value without the long tail.

## Decision

Phase 1 (MVP): orgs, projects, locales, keys, translations and revisions ([0018](./0018-data-model-and-revisions.md)); i18next JSON and ICU import/export; the AI layer with Anthropic and OpenAI-compatible adapters ([0004](./0004-provider-agnostic-ai-layer.md)); the pipeline with QA, repair, quality estimation and the review queue ([0017](./0017-translation-pipeline.md)); the web editor; CLI push/pull and API tokens; the eval harness and model scorecard ([0014](./0014-versioned-prompts-gated-by-evals.md)); the setup wizard with local model detection and health check ([0016](./0016-setup-wizard-ai-connection.md)).

Phase 2: GitHub App, embedding-based translation memory, screenshot context, MCP server, more adapters and formats.

Phase 3: OTA delivery, Figma plugin, SSO, SaaS billing and metering.

## Alternatives considered

- Start with OTA/SDKs: developers need to get strings in and out first.
- Start with the GitHub App: needs the core pipeline to exist first.

## Consequences

- Scope changes amend this ADR.
