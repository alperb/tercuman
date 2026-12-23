# 0017. Translation runs as a staged, queued pipeline

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

AI translation needs context gathering, generation, validation, scoring and routing. Doing it as one call hides failures and makes retries expensive.

## Decision

Translation is a fixed sequence of steps, each a separate job:

```
new/changed keys
  -> [1] context assembly   glossary hits, TM matches, style guide, key description,
                            namespace neighbours, screenshot, code snippet,
                            sibling-locale translations
  -> [2] translate          batched per (project, locale), structured output by key_id,
                            stable project context first so it can be cached
  -> [3] deterministic QA   see 0007; failures trigger bounded repair attempts
  -> [4] quality estimation see 0008
  -> [5] routing            auto-approve or review queue
  -> [6] learning loop      human edits -> TM; recurring corrections -> suggested
                            glossary / style rules that a human accepts
```

Each step is a separate job type on the queue ([0003](./0003-postgres-only-stateful-dependency.md)), so steps can be retried on their own. Context assembly is ranked by priority so it can be trimmed for small-context models.

## Alternatives considered

- One prompt that translates and judges in a single call: cheaper, but a model is a poor judge of its own output, and steps can't be retried or routed separately.
- Synchronous translation in the request path: doesn't work for bulk jobs or slow models.

## Consequences

- Jobs are idempotent per (key, locale, source revision).
- The editor and PR flow wait on job results instead of HTTP calls.
