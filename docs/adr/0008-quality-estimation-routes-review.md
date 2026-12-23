# 0008. AI quality estimation decides what needs human review

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

In an AI-first workflow, reviewing every translation by hand cancels out the benefit.

## Decision

After QA, the `judge` role scores each AI translation from 0 to 100 using MQM-style categories (accuracy, fluency, terminology, style, locale conventions) and lists its issues. Translations at or above a threshold set per project (optionally per locale) are auto-approved; the rest go to the review queue with the judge's explanation. Auto-approval can be turned off.

## Alternatives considered

- Review everything: doesn't scale.
- Auto-approve everything that passes QA: misses meaning errors.

## Consequences

- The judge's calibration is tracked against human review decisions.
- Judge cost is part of each translation's cost; a cheaper judge can be chosen through routing.
