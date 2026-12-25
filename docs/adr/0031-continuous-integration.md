# 0031. CI runs every test against a real Postgres

- **Status:** Accepted
- **Date:** 2026-12-24

## Context

Most of the platform's guarantees live in the database: row-level security, composite tenant foreign keys and transactional job enqueueing. Mocked databases can't verify any of them.

## Decision

A GitHub Actions workflow (`.github/workflows/test.yml`) runs on every pull request and every push to `main`. It:

1. Starts `pgvector/pgvector:pg17` as a service.
2. Runs `deploy/postgres-initialize.sql`, the same script local development uses, to create the non-superuser `tercuman` role. Superusers bypass row-level security, so tests must not run as one.
3. Checks `gofmt`, runs `go vet`, and runs `go test -race ./...` with `TERCUMAN_TEST_DATABASE_URL` set.

Database tests skip when `TERCUMAN_TEST_DATABASE_URL` is unset, so `go test ./...` still works without Postgres.

## Alternatives considered

- **testcontainers-go:** self-contained, but needs Docker inside tests and is slower in CI.
- **Mocks or SQLite:** can't test row-level security or Postgres-specific constraints.

## Consequences

- A pull request can't merge with failing tests once branch protection requires this check (a repository setting).
