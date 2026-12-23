# 0003. Postgres is the only stateful dependency

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

We need relational data, a job queue, vector search for translation memory and fuzzy text matching. Each extra stateful service makes self-hosting harder.

## Decision

Postgres is the single required stateful service: relational data, the job queue (River), vectors (`pgvector`) and trigram matching (`pg_trgm`). Binary files (screenshots, export bundles) go to S3-compatible object storage (MinIO for self-hosting).

## Alternatives considered

- Redis plus a separate queue: more moving parts for throughput we don't need yet.
- Dedicated vector DB (Qdrant, Weaviate): better at very large scale; pgvector is enough for per-project translation memory.
- Elasticsearch: heavy to operate; `pg_trgm` and Postgres full-text search cover the editor's needs.

## Consequences

- Self-hosting is `docker compose up` with Postgres and MinIO.
- Enqueuing a job is transactional with the data change that triggers it.
- A workload that outgrows Postgres gets a new ADR.
