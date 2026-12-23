# 0011. Frontend is a React + TypeScript SPA

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

The translation editor is the most complex UI: a large virtualized grid, an ICU-aware input, screenshot overlays and keyboard-first review.

## Decision

The web app is a React + TypeScript single-page app that uses the same public REST API as the CLI and integrations. There is no private UI-only API. It is embedded into the `api` binary for self-hosting.

## Alternatives considered

- Go templates + htmx: a poor fit for a highly interactive editor.
- Vue/Svelte: workable, but React has the largest ecosystem for grids and editors.

## Consequences

- Anything the UI can do, the API can do.
