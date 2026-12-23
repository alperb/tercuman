# 0010. Open source with a maintainer-operated SaaS from one codebase

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Tercüman is open source and self-hostable, and the maintainer also runs a hosted SaaS.

## Decision

There is one codebase. SaaS-only concerns (billing, plan limits, exporting usage metering, managed AI connections) sit behind interfaces whose default open-source implementations do nothing, and the SaaS build supplies the real ones. Multi-tenancy ([0012](./0012-multi-tenancy-with-rls.md)) and the cost ledger ([0022](./0022-ai-cost-ledger-limits-observability.md)) are part of the core.

## Alternatives considered

- Open-core with paid features in a separate repo: creates pressure to hold features back from self-hosters.
- Separate SaaS fork: drift.

## Consequences

- License choice: [0015](./0015-license-agpl.md).
- Self-hosters get the full product without billing.
