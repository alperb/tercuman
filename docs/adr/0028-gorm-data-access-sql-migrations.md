# 0028. Data access through GORM; schema through versioned SQL migrations

- **Status:** Accepted
- **Date:** 2026-12-24

## Context

The storage layer needs a query approach. Hand-written SQL gives full control but is verbose to maintain. The schema also relies on Postgres features that ORMs don't model: row-level security policies ([0012](./0012-multi-tenancy-with-rls.md)), composite `(organization_id, id)` foreign keys and a deferrable constraint.

## Decision

- **Queries go through GORM** (`gorm.io/gorm` with the pgx-based Postgres driver). Repositories in `internal/storage` (`RepositoryOrganization`, `RepositoryProject`, `RepositoryKey`, `RepositoryTranslation`) map unexported GORM models to `internal/domain` types. Nothing outside `internal/storage` touches GORM.
- **The schema is owned by versioned SQL migrations** embedded from `internal/storage/migrations/NNNN_description.sql`, not by GORM `AutoMigrate`. A small migrator applies each file in its own transaction under a Postgres advisory lock, so the api and worker can both migrate at startup. River's own migrations run under the same lock.
- **Tenant scope:** all tenant access goes through `Database.InOrganization`, which opens a transaction and sets `tercuman.organization_id` for row-level security. Repositories are reached from that transaction (`transaction.Projects().GetByID(...)`).
- **Job queue:** jobs are enqueued inside the same GORM transaction (`jobs.Enqueue`) using River's `database/sql` driver. The worker uses River's pgx driver, which working jobs requires.
- **Errors:** GORM's error translation maps database errors to `storage.ErrorNotFound`, `ErrorConflict` and `ErrorInvalid`.

## Alternatives considered

- **Hand-written SQL with pgx:** most control, but more code per query. This was the first draft, replaced at the maintainer's request.
- **sqlc:** type-safe generated code, but adds a code generation step and is still SQL-first.
- **GORM `AutoMigrate`:** can't create the policies, composite keys or deferred constraints, and gives no reviewable migration history.

## Consequences

- Watch GORM's implicit behavior. For example, `Take` adds the destination struct's primary key to the `WHERE` clause, so reads after an upsert use a fresh struct.
- Schema changes are a new SQL file, which reviewers read directly.
