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

## Pull requests

- **Every PR must be reviewable by one human in one sitting.** Keep it small, focused on
  one concern, and as independent of other work as possible. Aim for under ~400 changed
  lines of non-generated code; split anything bigger.
- **Each PR builds and passes tests on its own.** When work depends on earlier work,
  stack PRs: each branch is based on the previous one, and each PR targets the previous
  branch so its diff shows only its own change.
- **The description says what the PR does and why**, what is deliberately left out, and
  how to verify it. ADRs and rule changes ship in the PR that needs them.

## Code style

- **Code must explain itself.** Write a comment only when the reader can't understand
  something directly from the code: a non-obvious reason, an invariant, a protocol
  contract, a workaround. Never comment what the code already says.
- **No abbreviations in names.** `database` not `db`, `transaction` not `tx`,
  `configuration` not `cfg`, `organization` not `org`, `ErrorNotFound` not
  `ErrNotFound`, full-word receivers (`supervisor`, not `s`).
  Allowed exceptions: `ctx` and `err` (universal in Go; `context` would shadow the
  package), `t`/`b` in tests, and initialisms that are the thing's proper name
  (ID, URL, HTTP, API, JSON, SQL, UUID). Third-party names (`slog`, `pgx`) stay as is.
- **Names go from bigger to smaller** (general → specific):
  `RestartPolicyOnFailure`, `TranslationStatusApproved`, `projectSourceLocale`,
  `ErrorShutdownTimeout` — not `OnFailureRestartPolicy` or `approvedStatus`.
- **Names must be unambiguous.** Booleans and predicate functions start with `is`,
  `has` or `should` (`isSliceContain`, `isCritical`, `hasTargetLocales`,
  `shouldRestart`, `IsHealthy()`). Other functions start with the action they perform
  (`calculateDelay`, `parsePathID`, `readEnvironment`), never a bare noun like `delay`
  or `pathID`.
- **Type names start with their kind**, then the subject, then the action:
  `RequestOrganizationCreate` (a Request, for an Organization, to Create),
  `RepositoryOrganization`, `ArgumentsKeyCreated`, `WorkerKeyCreated`,
  `ClientInsert`, `OptionsPeriodic`. Not `OrganizationCreateRequest`.
- **`By` names its arguments.** `XByY` only when Y is a parameter of the function:
  `GetByID(id)`, `ListByProjectID(projectID)`, `getUserByID(userID)`. If the argument
  is `projectID`, the name is `ListByProjectID`, not `ListByProject`.

## Architecture decisions

- Architecture is documented only as ADRs in `docs/adr/` — no monolithic design doc.
- Every new decision gets a new ADR (template and index in `docs/adr/README.md`) in the
  same change. Accepted ADRs are never rewritten; supersede or amend them instead.
