# 0012. Multi-tenancy with org_id and Postgres row-level security

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

The SaaS serves many organizations from one database. Leaking data between tenants is the worst possible failure.

## Decision

Every tenant-owned table has an `org_id`. Postgres row-level security restricts rows to the current org, which is set per transaction (`SET LOCAL app.org_id`). The application connects as a role that can't bypass RLS.

## Alternatives considered

- Database per tenant: heavy to operate for many small tenants.
- App-level filtering only: one missed `WHERE` clause leaks data.

## Consequences

- Background jobs set the org context explicitly.
- Cross-tenant admin tasks use a separate, audited role.
