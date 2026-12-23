# 0024. Branch names are `feature#<issue_id>_branch_name`

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Work happens across many branches, including ones opened by coding agents. Without a convention, it's hard to tell which issue a branch belongs to, and branches can't be linked to issues automatically.

## Decision

Every branch except `main` is named `feature#<issue_id>_branch_name`:

- `<issue_id>` is the number of the GitHub issue the work belongs to. Every branch needs an issue.
- `branch_name` is a short lowercase snake_case description.
- Pattern: `^feature#[0-9]+_[a-z0-9]+(_[a-z0-9]+)*$`. Example: `feature#42_setup_wizard`.

The rule is recorded in `CLAUDE.md`, so agents follow it too.

## Alternatives considered

- **Type prefixes (`fix/`, `chore/`, `feat/`):** common, but the type is already on the issue, and one fixed prefix keeps validation simple.
- **No convention:** branches can't be traced to issues.

## Consequences

- `#` starts a comment in shells, so branch names must be quoted in commands (`git switch -c 'feature#42_setup_wizard'`).
- Branch names can be enforced in CI or a pre-push hook with the pattern above.
- Existing branches that don't match are renamed when an issue exists for them.
