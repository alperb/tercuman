# 0026. Self-explanatory code: comments only when needed, no abbreviations, big-to-small names

- **Status:** Accepted
- **Date:** 2026-12-24

## Context

Code is read far more often than it is written, by people and by coding agents. Comments that repeat the code add noise and drift out of date. Abbreviated names have to be decoded, and names whose words appear in inconsistent order are hard to scan and search.

## Decision

- **Comments are the exception.** Code should explain itself through naming and structure. Add a comment only when something can't be understood from the code: a non-obvious reason, an invariant, a protocol contract, or a workaround.
- **No abbreviations in names.** Spell words out: `database`, `transaction`, `configuration`, `organization`, `ErrorNotFound`, full-word receivers. Exceptions: `ctx` and `err` (universal in Go, and `context` would shadow the package), `t` and `b` in tests, initialisms that are the thing's proper name (ID, URL, HTTP, API, JSON, SQL, UUID), and third-party identifiers.
- **Names go from bigger to smaller** (general to specific): `RestartPolicyOnFailure`, `TranslationStatusApproved`, `projectSourceLocale`, `ErrorShutdownTimeout`. Related names then sort and autocomplete together.

- **Names are unambiguous.** Booleans and predicate functions start with `is`, `has` or `should` (`isSliceContain`, `isCritical`, `shouldRestart`, `IsHealthy()`). Other functions start with the action they perform (`calculateDelay`, `parsePathID`), never a bare noun.
- **Type names start with their kind**, then the subject, then the action: `RequestOrganizationCreate` is a Request, for an Organization, to Create. The same applies to `RepositoryOrganization`, `ArgumentsKeyCreated`, `WorkerKeyCreated`, `ClientInsert` and `OptionsPeriodic`. Types of one kind then sort and autocomplete together.
- **`By` names its arguments.** `XByY` is allowed only when Y is passed to the function: `GetByID(id)`, `ListByProjectID(projectID)`, `getUserByID(userID)`. A function that doesn't take Y can't be called `…ByY`, and a function whose argument is `projectID` is `ListByProjectID`, not `ListByProject`.

The rules apply to Go, SQL (tables, columns, functions, settings), configuration keys and environment variables. They are recorded in `CLAUDE.md`.

## Alternatives considered

- **Idiomatic Go short names (`db`, `tx`, `s`, `ErrX`):** familiar to Go developers, but they have to be decoded, and the meaning depends on context.
- **Comment everything exported:** better `go doc` output, but most of those comments would only restate the name.

## Consequences

- Names are longer, and some differ from common Go style (`ErrorNotFound` instead of `ErrNotFound`); linters that expect `Err` prefixes are configured accordingly.
- Reviews check comments and names against these rules.
