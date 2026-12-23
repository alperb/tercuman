# 0006. ICU MessageFormat AST is the canonical string representation

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Tercüman imports and exports many formats ([0020](./0020-file-formats.md)) that each encode placeholders and plurals differently. Validating translations and converting between formats losslessly need one internal model.

## Decision

Every format parser converts strings into an ICU MessageFormat AST (literals, arguments, plurals, selects, tags). Translations are stored as text plus the parsed AST, and validation and export work from the AST. Format details that ICU can't express are kept as per-key format metadata.

## Alternatives considered

- Raw strings per format: no reliable validation, and conversion loses information.
- Our own intermediate format: something new to design and document, while ICU is standard.

## Consequences

- Each format needs a two-way converter with round-trip tests.
- Plural validation uses CLDR plural rules for each target locale.
