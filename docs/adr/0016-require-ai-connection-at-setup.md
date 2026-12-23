# 0016. Self-hosted installs require an AI connection at setup

- **Status:** Proposed
- **Date:** 2026-12-23

## Context

Because the AI layer is provider-agnostic ([0004](./0004-provider-agnostic-ai-layer.md)), a fresh self-hosted install has no model.

## Decision

Proposed: setup requires configuring at least the `translator` role. The setup wizard offers presets for hosted providers and for a local OpenAI-compatible endpoint (Ollama). Translation features stay disabled until a connection passes a health check.

## Alternatives considered

- Bundle a small local model: large images, and poor quality would reflect on the product.
- Allow no model: the core value is missing with no clear explanation.

## Consequences

- The setup wizard and a connection health check are in the MVP.
