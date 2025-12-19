# Data Model

## Entities

### ConfigurationPair
- Fields: examplePath, realPath, format (env|yaml|json), status (missing_real, missing_keys, empty_values, unchanged_placeholder), keys: []KeyEntry, issues: []Issue
- Relationships: References multiple KeyEntry and Issue entries.
- Validation: examplePath and format required; realPath optional (missing allowed).

### KeyEntry
- Fields: key, presence (example-only|real-only|both), exampleValueState (placeholder|empty|value|absent), realValueState (empty|value|hash_match|hash_mismatch|absent), hashPrefix (optional, non-secret), required (bool), annotations (e.g., guidance from example comments).
- Relationships: Belongs to ConfigurationPair.
- Validation: key required; states must be consistent with presence.

### Issue
- Fields: category (missing_file|missing_keys|empty_values|unchanged_placeholder), keyRefs: []string, message, severity (info|warn|error), deterministicOrderIndex.
- Relationships: Linked to ConfigurationPair.
- Validation: category required; deterministicOrderIndex stable for sorting.

### SecretMapping
- Fields: configKey, provider (e.g., azure), vaultName, secretName, matchScore, source (suggested|manual), createdAt, updatedAt, hashPrefix (optional for safe comparison), notes.
- Relationships: Linked to ConfigurationPair by key.
- Validation: configKey, provider, vaultName, secretName required; matchScore within [0,1].

### VaultDescriptor
- Fields: name, subscriptionId, resourceGroup, location, authState (cli|api_key|unauthenticated), accessible (bool), warnings.
- Validation: name required.

### SecretSuggestion
- Fields: configKey, candidates: []Candidate
- Candidate: secretName, vaultName, score, reason, deterministicRank.
- Validation: scores deterministic with tie-break by lexical name.

### ApplyPlan
- Fields: targetPath, actions: []Action, dryRun (bool), backupPath (optional), warnings.
- Action: type (create_file|update_file|write_value|restore_backup), key (optional), fromState, toState, hashedComparison (optional), requiresConfirmation (bool).
- Validation: targetPath required; actions ordered deterministically.

### SessionCache (in-memory)
- Fields: secretNameListings: map[vaultName][]string, timestamp, ttl; does NOT store secret values.
- Validation: ttl enforced; cache entries cleared on session end.

### LocalStateStore (on-disk metadata)
- Fields: mappings: map[key]SecretMapping, vaults: []VaultDescriptor, updatedAt, schemaVersion.
- Validation: secret values must never be stored; file is tracked in VCS.
