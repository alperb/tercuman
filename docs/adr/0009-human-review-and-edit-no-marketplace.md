# 0009. Humans review and edit; there is no translator marketplace

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Incumbent tools put a lot of effort into vendor marketplaces and assigning work. In Tercüman, the human job is reviewing and correcting, done by the customer's own team.

## Decision

There is no vendor marketplace and no assignment workflow. Reviewers can approve, reject or directly edit any translation. An edit creates a revision with `provenance=human`, runs QA ([0007](./0007-deterministic-qa-is-model-independent.md)) and is written to translation memory. AI never overwrites a human-edited translation unless the source changes (`stale`) or a user explicitly asks it to.

## Alternatives considered

- Marketplace: large scope (payments, vetting, SLAs) that isn't core to the product.
- Review-only without edits: reject-and-retranslate loops for small fixes.

## Consequences

- The editor is built around reviewing and quick inline editing.
- Human edits are the main signal for improving glossaries and style guides.
