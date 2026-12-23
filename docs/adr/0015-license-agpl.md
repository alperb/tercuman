# 0015. License is AGPL-3.0

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

The repository is GPL-3.0, and the maintainer runs a hosted SaaS ([0010](./0010-open-source-and-hosted-saas.md)). Under GPL-3.0, running modified software as a network service isn't distribution, so a third party could run a modified Tercüman as a competing service without publishing their changes.

## Decision

Switch to AGPL-3.0 now, before accepting outside contributions, while relicensing still only needs the maintainer's consent. `LICENSE` is replaced with the official AGPL-3.0 text, and SaaS users of a modified version must be offered its source (AGPL section 13).

## Alternatives considered

- Keep GPL-3.0: allows closed hosted forks.
- MIT/Apache-2.0: maximizes adoption, but offers no protection for the SaaS.
- BSL/ELv2: not OSI open source.

## Consequences

- Some companies avoid AGPL dependencies; this mostly affects people embedding Tercüman.
- A CLA would keep future relicensing possible.
