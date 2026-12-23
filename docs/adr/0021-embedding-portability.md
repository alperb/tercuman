# 0021. Embeddings are tagged by model and rebuilt on change

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

The `embedder` role is pluggable ([0005](./0005-role-based-model-routing.md)). Vectors from different models are incompatible and have different dimensions.

## Decision

Each vector is stored with `embedder_ref` and its dimension, in a separate table or column per embedder. Changing the embedder starts a background re-index. Until it finishes, and whenever no embedder is configured, translation memory search falls back to `pg_trgm` trigram matching.

## Alternatives considered

- Fix one embedding model: conflicts with [0004](./0004-provider-agnostic-ai-layer.md).
- Mix vectors from different models: search results are meaningless.

## Consequences

- Re-indexing cost is shown before a customer switches embedders.
