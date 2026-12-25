# 0030. HTTP API conventions

- **Status:** Accepted
- **Date:** 2026-12-24

## Context

The public REST API is the single interface for the UI, the CLI and integrations ([0011](./0011-react-typescript-frontend.md), [0023](./0023-integration-surfaces.md)), so its conventions should be set before it grows.

## Decision

- **Framework:** [Fiber v3](https://github.com/gofiber/fiber) (built on fasthttp). Each resource file registers its own routes on the application. The `api` binary runs the application directly with Fiber's graceful shutdown; it is not a supervised daemon ([0027](./0027-generic-daemon-supervisor.md)).
- **Versioning:** every resource lives under `/v1/`, nested by ownership, e.g. `/v1/organizations/:organization/projects/:project/keys`.
- **Identifiers:** paths use UUIDv7 ids (`domain.NewID()`). Slugs are for display and uniqueness, not addressing.
- **Bodies:** JSON with snake_case fields; unknown fields are rejected, and bodies are capped at 1 MiB.
- **Errors:** handlers return errors, and Fiber's `ErrorHandler` is the single place they become responses: always `{"error": {"code": "...", "message": "..."}}`. `not_found` also covers another tenant's resources, so existence never leaks. Fiber's own errors (unknown route, wrong method, body too large) use the same shape. Internal errors are logged with the request ID and returned as `internal`, without detail.
- **Middleware:** Fiber's `requestid` (`X-Request-ID`, kept when valid, otherwise generated), an `slog` access log, and Fiber's `recover`.
- **Health:** `/healthz` (process is alive) and `/readyz` (database is reachable).
- **Authentication is not implemented yet.** The API must not be exposed publicly until API tokens land.

## Alternatives considered

- **Standard library `net/http`:** covers routing, but every piece (error mapping, request IDs, recovery, binding) would be hand-written. The maintainer chose Fiber.
- **chi, echo or gin:** stay on `net/http`; Fiber is the maintainer's choice.
- **Slugs in paths:** friendlier, but they change; ids are stable.

## Consequences

- Handlers follow one shape: parse ids, bind and validate the body, run in `InOrganization`, then return JSON or an error.
- Fiber is built on fasthttp, not `net/http`, so `net/http` middleware doesn't plug in directly. Tests drive the application in-process with `app.Test`.
