# 0032. Every change ships as a small, independently reviewable pull request

- **Status:** Accepted
- **Date:** 2026-12-24

## Context

The maintainer reviews every change. A large PR that mixes concerns, or only makes sense together with other unmerged work, can't be reviewed carefully, and mistakes slip through. This matters even more when much of the code is written by agents.

## Decision

- Each PR addresses one concern and can be reviewed by one person in one sitting, aiming for under ~400 changed lines of non-generated code.
- Each PR builds and passes CI on its own.
- Work that depends on earlier unmerged work is **stacked**: each branch is based on the previous one, and each PR targets the previous branch, so its diff shows only its own change. Once the lower PR merges, the next one is retargeted to `main`.
- The PR description states what the change does and why, what it deliberately leaves out, and how to verify it.
- The ADRs and rule changes a PR depends on ship in that same PR.

The rule is recorded in `CLAUDE.md`.

## Alternatives considered

- **One PR per feature:** easier to produce, but too big to review well.
- **Commit-by-commit review of a big PR:** GitHub's review flow is per PR, and CI runs on the whole branch.

## Consequences

- Features arrive as a sequence of PRs, and merging is done in order.
- Branch names still follow [0024](./0024-branch-naming-convention.md); a stack shares its issue number.
