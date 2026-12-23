# 0014. Prompts are versioned and changes are gated by evals

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Translation quality depends on prompts and models, which keep changing. Without measurement, regressions go unnoticed.

## Decision

Prompts are versioned templates that don't depend on a provider, with optional overrides per adapter. There is a golden eval set per language pair (source, reference, expected QA outcomes). A new prompt version is promoted only after passing the suite. Any connection and model can be run against the evals to produce a qualification scorecard (judge score, QA pass rate, placeholder errors, cost, latency). Every AI output records its `prompt_version`, model and context hash.

## Alternatives considered

- Ad-hoc prompt edits: regressions go unnoticed.
- Human evaluation only: slow; it's used to calibrate the automatic evals instead.

## Consequences

- The eval harness is in the MVP ([0019](./0019-mvp-scope.md)).
- Customers can compare models before switching.
