# 0029. The CLI is deferred until after the API and workers

- **Status:** Accepted
- **Date:** 2026-12-24
- **Amends:** [0019](./0019-mvp-scope.md)

## Context

[0019](./0019-mvp-scope.md) put CLI push/pull in phase 1, and [0002](./0002-go-modular-monolith.md) listed a `tercuman` CLI binary. The first implementation work is the foundation everything else stands on: the API, the storage layer and the background workers.

## Decision

The first milestone builds only the `api` and `worker` binaries. The `tercuman` CLI comes after the API it calls is in place; it stays in the MVP but isn't part of the skeleton.

## Alternatives considered

- **Build the CLI alongside the API:** the API surface is still moving, so the CLI would chase it.

## Consequences

- Early testing uses the REST API directly.
- The CLI will be a thin client of the public API ([0023](./0023-integration-surfaces.md)).
