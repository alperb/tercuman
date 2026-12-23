# 0018. Core data model, status lifecycle and append-only revisions

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Every other decision needs a shared vocabulary for keys, translations and their state, and an audit trail of who or what changed a string.

## Decision

The core entities are:

```
Organization
  Members (owner, admin, developer, reviewer)
  AI connections (see 0004, 0013)
  Project
    Locales (one source, many targets; per-locale style guide)
    Model routes (see 0005)
    Branches (mirror git branches)
    Keys: namespace, name, description, max_length, tags, screenshots, code_refs
      Translations (one per locale): value + ICU AST, status, provenance,
        qa_score, qa_issues, model_ref, prompt_version, context_hash
        Revisions: append-only history (who / what / why)
    Glossary terms (per locale: required / forbidden / do-not-translate)
    Translation memory segments (+ embeddings)
    Jobs
```

Status lifecycle: `missing -> ai_draft -> needs_review -> approved`, plus `rejected`, and `stale` when the source string changes. Provenance is one of `ai`, `human`, `tm`, `import` or `mt`.

Revisions are append-only; the current translation is a pointer to its latest revision.

## Alternatives considered

- Overwrite in place with an audit log on the side: the log and the data can drift apart.
- Full event sourcing: more machinery than we need.

## Consequences

- Every write path (UI, API, CLI, AI, import) creates a revision.
- Branches let in-flight git branches carry their own keys without affecting main.
