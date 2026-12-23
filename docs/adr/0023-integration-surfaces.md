# 0023. Integration surfaces and API parity

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Continuous localization means meeting developers where they work.

## Decision

Integration surfaces: the CLI (`tercuman push/pull/sync/lint`) and REST API with webhooks (phase 1); a GitHub App that finds new keys in a PR, translates them and commits back, plus an MCP server so coding agents can add keys with descriptions (phase 2); OTA delivery through CDN bundles with JS, iOS and Android SDKs, and a Figma plugin (phase 3). All of them use the public REST API.

## Alternatives considered

- Private APIs for first-party integrations: they drift from the public API, and third parties can't build the same things.

## Consequences

- API design is versioned from day one (`/v1`).
