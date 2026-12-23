# 0025. No AI co-author attribution in commits or PRs

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Coding agents add attribution by default: a `Co-Authored-By: Claude …` trailer on commits and a "Generated with Claude Code" line in PR descriptions. The maintainer wants commit history and PRs to credit only the people responsible for the change.

## Decision

Commits, PR descriptions, issues and review comments in this repository never credit Claude (or any other AI tool) as a co-author or generator. The rule is recorded in `CLAUDE.md`, so it takes precedence over agents' default attribution settings.

## Alternatives considered

- **Keep the default attribution:** shows where AI helped, but the maintainer doesn't want it in project history.

## Consequences

- Agents working in this repo must leave out attribution trailers and footers.
- A commit-msg hook or CI check can reject `Co-Authored-By:` trailers that name an AI.
- Commits made before this ADR, on branch `feature#1_setup_project_foundations`, still carry the trailer; removing it would mean rewriting that branch's history.
