# Architecture Decision Records

Tercüman is an AI-first, open-source translation management platform. Its architecture
is documented only as these records; there is no separate design document.

Every decision that is expensive to reverse gets a short record here. Accepted records
are not rewritten; a later record supersedes or amends an earlier one, and both link to
each other.

| # | Title | Status |
|---|---|---|
| [0001](./0001-record-architecture-decisions.md) | Record architecture decisions in ADRs | Accepted |
| [0002](./0002-go-modular-monolith.md) | Backend is a Go modular monolith | Accepted |
| [0003](./0003-postgres-only-stateful-dependency.md) | Postgres is the only stateful dependency | Accepted |
| [0004](./0004-provider-agnostic-ai-layer.md) | AI layer is provider-agnostic; customers bring their own LLM | Accepted |
| [0005](./0005-role-based-model-routing.md) | Models are routed per task role, with fallback chains | Accepted |
| [0006](./0006-icu-ast-canonical-representation.md) | ICU MessageFormat AST is the canonical string representation | Accepted |
| [0007](./0007-deterministic-qa-is-model-independent.md) | Deterministic QA runs on every translation, independent of the model | Accepted |
| [0008](./0008-quality-estimation-routes-review.md) | AI quality estimation decides what needs human review | Accepted |
| [0009](./0009-human-review-and-edit-no-marketplace.md) | Humans review and edit; there is no translator marketplace | Accepted |
| [0010](./0010-open-source-and-hosted-saas.md) | Open source with a maintainer-operated SaaS from one codebase | Accepted |
| [0011](./0011-react-typescript-frontend.md) | Frontend is a React + TypeScript SPA | Accepted |
| [0012](./0012-multi-tenancy-with-rls.md) | Multi-tenancy with org_id and Postgres row-level security | Accepted |
| [0013](./0013-envelope-encryption-for-ai-credentials.md) | Customer AI credentials use envelope encryption | Accepted |
| [0014](./0014-versioned-prompts-gated-by-evals.md) | Prompts are versioned and changes are gated by evals | Accepted |
| [0015](./0015-license-agpl.md) | License is AGPL-3.0 | Accepted |
| [0016](./0016-setup-wizard-ai-connection.md) | No bundled model; setup wizard helps connect a local or proprietary one | Accepted |
| [0017](./0017-translation-pipeline.md) | Translation runs as a staged, queued pipeline | Accepted |
| [0018](./0018-data-model-and-revisions.md) | Core data model, status lifecycle and append-only revisions | Accepted |
| [0019](./0019-mvp-scope.md) | MVP scope and phasing | Accepted (amended by 0029) |
| [0020](./0020-file-formats.md) | Supported file formats and their priority | Accepted |
| [0021](./0021-embedding-portability.md) | Embeddings are tagged by model and rebuilt on change | Accepted |
| [0022](./0022-ai-cost-ledger-limits-observability.md) | AI cost ledger, rate limits and tracing | Accepted |
| [0023](./0023-integration-surfaces.md) | Integration surfaces and API parity | Accepted |
| [0024](./0024-branch-naming-convention.md) | Branch names are `feature#<issue_id>_branch_name` | Accepted |
| [0025](./0025-no-ai-co-author-attribution.md) | No AI co-author attribution in commits or PRs | Accepted |
| [0026](./0026-code-style-naming-and-comments.md) | Self-explanatory code: comments only when needed, no abbreviations, big-to-small names | Accepted |
| [0027](./0027-generic-daemon-supervisor.md) | Every background process is a supervised daemon | Accepted |
| [0028](./0028-gorm-data-access-sql-migrations.md) | Data access through GORM; schema through versioned SQL migrations | Accepted |
| [0029](./0029-defer-cli.md) | The CLI is deferred until after the API and workers | Accepted |
| [0030](./0030-http-api-conventions.md) | HTTP API conventions | Accepted |
| [0031](./0031-continuous-integration.md) | CI runs every test against a real Postgres | Accepted |
| [0032](./0032-small-reviewable-pull-requests.md) | Every change ships as a small, independently reviewable pull request | Accepted |
| [0033](./0033-validation-in-code.md) | Value rules are asserted in code, not in the database | Accepted |

## Template

```markdown
# NNNN. Title

- **Status:** Proposed | Accepted | Superseded by NNNN
- **Date:** YYYY-MM-DD

## Context

## Decision

## Alternatives considered

## Consequences
```
