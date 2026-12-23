# 0030. HTTP API conventions

- **Status:** Accepted
- **Date:** 2026-12-24

## Context

The public REST API is the single interface for the UI, the CLI and integrations ([0011](./0011-react-typescript-frontend.md), [0023](./0023-integration-surfaces.md)), so its conventions should be set before it grows.

## Decision

- **Routing:** the standard library's `http.ServeMux` with method and path patterns; no web framework.
- **Versioning:** every resource lives under `/v1/`, nested by ownership, e.g. `/v1/organizations/{organization}/projects/{project}/keys`.
- **Identifiers:** paths use UUIDv7 ids (`domain.NewID()`). Slugs are for display and uniqueness, not addressing.
- **Bodies:** JSON with snake_case fields; unknown fields are rejected, and bodies are capped at 1 MiB.
- **Errors:** always `{"error": {"code": "...", "message": "..."}}`. `not_found` also covers another tenant's resources, so existence never leaks. Internal errors are logged with the request ID and returned as `internal`, without detail.
- **Middleware:** a request ID (`X-Request-ID`, accepted when well-formed, otherwise generated), access logging and panic recovery.
- **Health:** `/healthz` (process is alive) and `/readyz` (database is reachable).
- **Authentication is not implemented yet.** The API must not be exposed publicly until API tokens land.

## Alternatives considered

- **chi, echo or gin:** the standard router now covers method and path patterns, so a framework adds little.
- **Slugs in paths:** friendlier, but they change; ids are stable.

## Consequences

- Handlers follow one shape: parse ids, decode and validate the body, run in `InOrganization`, then write JSON or a mapped error.
