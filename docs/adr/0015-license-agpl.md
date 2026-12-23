# 0015. Relicense from GPL-3.0 to AGPL-3.0

- **Status:** Proposed
- **Date:** 2026-12-23

## Context

The repository is GPL-3.0, and the maintainer runs a hosted SaaS ([0010](./0010-open-source-and-hosted-saas.md)). Under GPL-3.0, running modified software as a network service isn't distribution, so a third party could run a modified Tercüman as a competing service without publishing their changes.

## Decision

Proposed: switch to AGPL-3.0 before accepting outside contributions, while relicensing still only needs the maintainer's consent.

## Alternatives considered

- Keep GPL-3.0: allows closed hosted forks.
- MIT/Apache-2.0: maximizes adoption, but offers no protection for the SaaS.
- BSL/ELv2: not OSI open source.

## Consequences

- Some companies avoid AGPL dependencies; this mostly affects people embedding Tercüman.
- A CLA would keep future relicensing possible.
