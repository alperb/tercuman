# 0002. Backend is a Go modular monolith

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

The platform needs an HTTP API, background workers (translation, QA, import/export, git sync) and a CLI, and it must be easy to self-host. The repository was started with a Go `.gitignore`.

## Decision

The backend is written in Go as one module that builds the `api`, `worker` and `tercuman` CLI binaries. Internal packages are split by domain (projects, keys, translations, ai, qa, formats, sync), with dependencies pointing inward and no microservices.

## Alternatives considered

- Microservices: operational cost and network boundaries before we know where the real seams are.
- TypeScript/Node: shares a language with the frontend, but distributing a single static binary for the CLI and self-hosters is weaker.
- Python: strongest ML ecosystem, but we only call models over HTTP, and deployment and concurrency are weaker.

## Consequences

- Self-hosters run a few static binaries or one container image.
- The CLI reuses the format parsers and QA code directly.
- Services can be extracted later along package seams, each with its own ADR.
