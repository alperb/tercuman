# 0001. Record architecture decisions in ADRs

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Tercüman is starting from an empty repository, and design choices are being made quickly in conversation. One large design document goes stale and loses the reasoning behind each choice.

## Decision

Architecture is documented as Architecture Decision Records in `docs/adr/`, with no separate design document. Every decision that is expensive to reverse gets a short record, numbered sequentially (`NNNN-kebab-title.md`) and listed in the index. Accepted records are not rewritten; a later record supersedes or amends an earlier one, and both link to each other. The index is the entry point to the architecture.

## Alternatives considered

- One design document (`ARCHITECTURE.md`): easy to read once, but it goes stale, mixes settled and open points, and loses the alternatives.
- Decisions in issues and PR threads: hard to find, and tied to the tracker.

## Consequences

- An architectural change comes with a new ADR in the same PR.
- Readers start at the index; the ADRs link to each other.
