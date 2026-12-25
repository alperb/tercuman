# 0033. Value rules are asserted in code, not in the database

- **Status:** Accepted
- **Date:** 2026-12-25

## Context

The first schema draft put value rules in the database as `CHECK` constraints: slug patterns, name lengths, `maximum_length > 0`, and the allowed values of the translation status and provenance enums. That spreads one rule over two places (Go validation for good error messages, SQL for enforcement). Every change to an enum or a limit then needs a migration, and a database rejection produces a generic constraint error instead of a clear validation message.

## Decision

- **Value rules live in Go.** Formats, lengths, ranges and enum membership are checked by the domain types (`Validate()` methods in `internal/domain`), and every repository calls them before it writes. No write path can skip them.
- **The database keeps structural integrity only:** column types, `NOT NULL`, primary, foreign and unique keys, and row-level security. These protect relationships and tenant isolation, which application code can't guarantee across concurrent writers.
- Enums are stored as plain `text`, with no `CHECK` constraints and no Postgres enum types.

## Alternatives considered

- **`CHECK` constraints as a second line of defense:** catches bugs that skip the repositories, but duplicates every rule and turns enum and limit changes into migrations.
- **Postgres enum types:** strongest typing, but adding or removing a value needs a migration, and removing one is awkward.

## Consequences

- Tightening or relaxing a rule is a code change only.
- Invalid values are rejected as `domain.ErrorValidation` with a clear message, which the API maps to 422.
- Rows written outside the application (manual SQL, scripts) aren't value-checked; data fixes should go through the repositories or be reviewed with care.
