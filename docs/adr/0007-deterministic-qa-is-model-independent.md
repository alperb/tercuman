# 0007. Deterministic QA runs on every translation, independent of the model

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Customers can plug in any model ([0004](./0004-provider-agnostic-ai-layer.md)), including weak ones. Broken placeholders or missing plural forms crash apps.

## Decision

Every translation, whatever its provenance, goes through deterministic checks written in Go: the ICU message parses, placeholders and tags match the source, CLDR plural categories are complete, length limits are respected, glossary rules are followed, and the source text hasn't leaked through untranslated. For AI output, failures trigger a bounded number of repair attempts with the errors fed back. For human edits, failures are shown as warnings, and only a hard parse error blocks saving.

## Alternatives considered

- Rely on the model judge alone: not reliable, and too expensive for checks that code can do exactly.
- Block human edits on any warning: humans sometimes know better.

## Consequences

- QA is a public package also used by the CLI (`tercuman lint` in CI).
- Model quality affects how often review is needed, but never whether output is well-formed.
