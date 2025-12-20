# Research: HashiCorp Vault provider support

**Date**: 2025-12-20  
**Feature**: `specs/002-vault-provider-selection/spec.md`

## Decisions

- **Go client library**: Use the official HashiCorp Go client `github.com/hashicorp/vault/api`.
- **Initial authentication support**:
  - Default: token-based authentication (prefer `VAULT_TOKEN`; fall back to token helper / `~/.vault-token`).
  - Automation-friendly option: AppRole authentication (driven by environment configuration).
- **How to represent "vaults"**: Treat a "vault" as a KV secrets engine mount (for example `secret/`, `team-kv/`). Enterprise namespaces (if used) are treated as provider configuration rather than as separate "vaults".
- **Search strategy**: Implement name-based suggestions by listing keys (where permitted) from KV v2 metadata paths and doing client-side matching, with safeguards to avoid traversing large trees by default.
- **Availability checks for auto-detection**: Detect Vault when a server address is configured and a low-cost health check succeeds; optionally validate token presence using token metadata endpoints without reading secrets.
- **Error handling UX**: Normalize common failure modes (unreachable, TLS errors, sealed, invalid/expired token, missing permissions, wrong mount/version) into clear action-oriented messages without printing response bodies or secrets.

## Rationale

- The official Vault client is widely used and matches Vault HTTP semantics (including listing and namespace headers), reducing compatibility risk.
- Token auth supports both interactive developer workflows and automation, while AppRole covers common CI/server deployments without introducing cluster-specific complexity.
- Modeling a "vault" as a KV mount aligns with how Vault organizes secrets and gives a stable unit for listing and fetching.
- Vault does not provide server-side search across secret names; listing and matching locally is the most practical approach when list permissions exist.
- Availability detection must remain safe and fast. Health/token metadata endpoints are low-risk and do not expose secret values.

## Alternatives considered

- **Non-official Go clients**: rejected due to higher long-term maintenance risk and narrower feature coverage.
- **Direct HTTP calls**: rejected because it duplicates complex behaviors already handled by the official client (TLS/env conventions, auth flows).
- **Treating namespaces as "vaults"**: rejected because namespaces are not universal, and do not correspond cleanly to the secret organization unit expected by the interface.
- **Recursive full-tree listing for best search**: rejected as the default due to performance risks and lack of pagination; can be introduced later behind explicit user intent.

## Practical notes / risks

- **KV v1 vs KV v2**: KV v2 is the preferred first target; KV v1 compatibility requires additional path/version handling.
- **Permission constraints**: Many Vault policies intentionally disallow listing. The provider must gracefully degrade when listing is denied, while still allowing direct fetch by known secret name/path.
- **Enterprise namespaces**: If supported, namespace must be applied consistently across all requests and treated as part of provider identity.
- **Performance**: Enforce timeouts and limits during list-based search to avoid turning suggestions into a full crawl.
- **Secret safety**: Continue to avoid printing secret values and avoid emitting raw HTTP response bodies in errors.
