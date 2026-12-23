# 0005. Models are routed per task role, with fallback chains

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Different pipeline steps need different strengths and have different cost profiles. Customers may want a cheap or local model for one step and a stronger one for another.

## Decision

Each AI call names a role: `translator`, `repairer` (defaults to `translator`), `judge`, `embedder`, `vision` or `mt`. A route maps a role to a connection and model and is resolved most-specific first: project+locale+role, then project+role, then org default, then instance default. Each route may list fallback connections, which are tried on rate limits, outages or refusals.

## Alternatives considered

- One model per project: forces one model to do every task.
- Automatic heuristic routing: opaque; it can be added later as an option on top of explicit routes.

## Consequences

- Settings UI and API expose routing per role.
- Every AI output records its role, connection and model.
