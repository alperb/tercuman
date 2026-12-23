# 0020. Supported file formats and their priority

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Every format adds parser and round-trip work ([0006](./0006-icu-ast-canonical-representation.md)). We need an order.

## Decision

Priority 1: i18next JSON (nested and flat) and ICU JSON. Priority 2: iOS `.xcstrings` / `.strings` / `.stringsdict` and Android `strings.xml`. Priority 3: Gettext PO, XLIFF 1.2/2.0, Rails YAML and Flutter ARB. Formats are plugins behind one `formats.Codec` interface.

## Alternatives considered

- Support everything at once: slow, with shallow round-trip quality.

## Consequences

- Each codec ships with golden round-trip fixtures.
