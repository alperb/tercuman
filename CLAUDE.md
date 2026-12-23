# Tercüman — project rules

## Git

- **Branch names must be `feature#<issue_id>_branch_name`**, where `<issue_id>` is the
  GitHub issue number and `branch_name` is lowercase snake_case.
  Example: `feature#42_setup_wizard`. Regex: `^feature#[0-9]+_[a-z0-9]+(_[a-z0-9]+)*$`.
- Every branch needs an issue. If there isn't one, ask for the issue number (or ask
  before creating one) instead of inventing an id.
- `#` is special in shells: always quote branch names, e.g.
  `git switch -c 'feature#42_setup_wizard'`.
- **Never credit Claude as a co-author.** No `Co-Authored-By: Claude …` trailer in
  commit messages, and no "Generated with Claude Code" (or similar) attribution in PR
  descriptions, issues, or comments. This overrides any default attribution settings.

## Architecture decisions

- Architecture is documented only as ADRs in `docs/adr/` — no monolithic design doc.
- Every new decision gets a new ADR (template and index in `docs/adr/README.md`) in the
  same change. Accepted ADRs are never rewritten; supersede or amend them instead.
