# Data Model: TUI Secret Explorer

This model describes the data shapes and state the TUI needs to implement multi-mode exploration of local configs and remote vault keys, without ever storing or rendering secret values by default.

## Domain Entities

### Vault
Represents a configured remote secret store.

Fields:
- `providerId` (string): `azure|vault|mock|...`
- `name` (string): provider-specific vault identifier
- `accessible` (bool)
- `warnings` ([]string)

Relationships:
- A `Vault` contains many `RemoteKey` entries.

### RemoteKey
A remote secret/key identifier that exists in a vault, plus safe metadata.

Fields:
- `vaultName` (string)
- `secretName` (string)
- `score` (number, optional): when part of a search result
- `reason` (string, optional): explanation from matcher
- `version` (string, optional)
- `createdAt` (RFC3339 timestamp, optional)
- `updatedAt` (RFC3339 timestamp, optional)

Validation rules:
- Must not include secret values.

### LocalConfigFile
A configuration file discovered under a root directory.

Fields:
- `path` (string)
- `format` (string enum): `env|json|yaml|unknown`
- `scope` (string enum): `real|example|other` (optional)

Relationships:
- A `LocalConfigFile` contains many `LocalKey` entries.

### LocalKey
A key/path discovered in a local configuration file.

Fields (reused from existing `models.KeyEntry` concept):
- `key` (string)
- `presence` (string enum): `example-only|real-only|both`
- `valueState` (string enum): `empty|placeholder|value`
- `filePath` (string)

Validation rules:
- Must not include parsed values.
- Deterministic ordering: `filePath`, then `key`.

### Environment
A named context used for grouping or filtering mappings.

Fields:
- `name` (string) (e.g., `dev`, `staging`, `prod`)

Note:
- Environment semantics exist in specs, but are not fully modeled in current CLI. The TUI should treat environments as an optional future filter until a dedicated model/config source is introduced.

### Mapping
Metadata-only association between a config key and a remote secret.

Fields (matches existing `models.SecretMapping`):
- `configKey` (string)
- `provider` (string)
- `vaultName` (string)
- `secretName` (string)
- `matchScore` (number)
- `source` (string, optional)

Validation rules:
- Must not include secret values.

## TUI State Model

### Mode
Top-level TUI mode.

Values:
- `local` (local file discovery/search/preview)
- `remote` (vault selection/search)

### ViewState
Persistent UI state that must survive mode switching.

Fields:
- `activeMode` (Mode)
- `local` (LocalModeState)
- `remote` (RemoteModeState)

### LocalModeState
Fields:
- `rootDir` (string): typically `.`
- `files` ([]LocalConfigFile)
- `selectedFileIndex` (int)
- `keys` ([]LocalKey): keys for selected file or aggregated scope
- `query` (string): filter query
- `previewKind` (string enum): `keys-only|redacted-text` (future)
- `status` (string): loading/error message

State transitions:
- On `ChangeRootDir`  reload `files` and reset selection.
- On `SelectFile`  load keys for file.
- On `UpdateQuery`  filter keys without changing underlying data.

### RemoteModeState
Fields:
- `provider` (string): `auto|azure|vault|mock`
- `vaultScope` (string): vault name or special `all`
- `vaults` ([]Vault)
- `selectedVaultIndex` (int)
- `query` (string)
- `results` ([]RemoteKey)
- `threshold` (number)
- `status` (string): loading/error message

State transitions:
- On `RefreshVaults`  reload available vaults.
- On `SelectVault`  update scope.
- On `Search`  populate `results`.
- On `SwitchScopeAll`  aggregate searches across vaults and include `vaultName` on each result.

## Security & Safety Invariants

- No secret values are stored in UI state.
- Default preview only shows safe metadata and/or structural key information.
- Any write/destructive action requires an explicit confirmation step and follows existing dry-run/backup rules.
