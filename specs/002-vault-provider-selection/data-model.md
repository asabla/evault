# Data Model: Vault Provider Selection + HashiCorp Vault

**Date**: 2025-12-20  
**Feature**: `specs/002-vault-provider-selection/spec.md`

This feature adds a new provider type (HashiCorp Vault) and clarifies how provider selection and provider availability are represented.

## Entities

### Vault Provider

Represents a secrets backend that can list "vaults" (logical secret groupings), suggest secret names, and fetch secret values.

**Fields**

- `providerId`: Stable identifier used for selection (for example: `azure`, `vault`, `mock`).
- `displayName`: Human-friendly name for prompts and output.
- `availability`: `available` | `unavailable`.
- `unavailableReason`: Optional short summary when unavailable.

**Validation rules**

- `providerId` is unique among supported providers.
- `displayName` is non-empty.

---

### Provider Availability

Represents whether a provider can be used in the current environment.

**Fields**

- `status`: `available` | `unavailable`.
- `checkedAt`: Time of last check.
- `messages`: Optional list of warnings or next steps.

**State transitions**

- `unavailable` -> `available` when prerequisite configuration becomes valid.
- `available` -> `unavailable` when configuration becomes invalid or access is revoked.

---

### Provider Selection

Represents the provider used for a single command invocation.

**Fields**

- `mode`: `auto` | `explicit`.
- `selectedProviderId`: Present only when `mode = explicit` (or after an interactive selection in `auto`).

**Validation rules**

- When `mode = explicit`, `selectedProviderId` must be one of the supported provider IDs.

---

### Vault Descriptor

Represents a logical grouping of secrets presented to the user.

**Fields**

- `name`: Display name of the vault grouping.
- `accessible`: Whether the current identity can access it.
- `warnings`: Optional list of warnings.

**Provider-specific meaning**

- Azure Key Vault: a Key Vault instance.
- HashiCorp Vault: a KV secrets engine mount (for example, `secret/`).

---

### Secret Suggestion

A suggestion linking a config key name with candidate secrets.

**Fields**

- `configKey`: The config key needing a secret value.
- `candidates`: List of `SuggestionCandidate`.

### Suggestion Candidate

**Fields**

- `secretName`: Secret identifier or path.
- `vaultName`: The vault grouping where the secret resides.
- `score`: Match score used for ranking.
- `reason`: Human-friendly reason (for example: "name similarity", "fallback when listing not permitted").

---

### Secret Mapping

Metadata linking a config key to an external secret reference.

**Fields**

- `configKey`
- `providerId`
- `vaultName`
- `secretName`
- `matchScore`
- `source`: How the mapping was created (for example: "user_confirmed", "imported").

**Validation rules**

- Must never contain secret values.
- `providerId` must reference a supported provider.
- `configKey` must be non-empty.
