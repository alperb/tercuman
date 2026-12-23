# 0022. AI cost ledger, rate limits and tracing

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

With bring-your-own models, customers pay their providers directly and need to see and control what Tercüman spends. The SaaS also needs metering.

## Decision

Each connection has a rate limiter (requests and tokens per minute) and a circuit breaker. A cost ledger records provider-reported usage multiplied by a configurable price table (customers can override prices), rolled up per org, project and job. Each AI call emits an OpenTelemetry span with role, connection, model, tokens, latency and outcome.

## Alternatives considered

- Estimate cost from string length: inaccurate, especially with caching and batch discounts.

## Consequences

- Projects can set budgets; jobs pause when a budget is hit.
- The SaaS billing integration reads from the ledger ([0010](./0010-open-source-and-hosted-saas.md)).
