# 0013. Customer AI credentials use envelope encryption

- **Status:** Accepted
- **Date:** 2026-12-23

## Context

Customers store API keys for their own LLM providers ([0004](./0004-provider-agnostic-ai-layer.md)).

## Decision

Credentials are encrypted with a per-org data key, which is encrypted by a key-encryption key from a KMS (SaaS) or a configured master key (self-hosted). Credentials are never logged and are removed from stored provider payloads. Self-hosted installs can also supply connections through config or environment variables. Each connection has data-sharing flags (`allow_screenshots`, `allow_code_snippets`, `pii_redaction`), and a connection to an on-prem endpoint keeps all content inside the customer's network.

## Alternatives considered

- Plaintext: unacceptable.
- One application-wide key: a single compromise exposes every tenant.

## Consequences

- Key rotation is a supported operation.
- The SaaS deployment needs a KMS.
