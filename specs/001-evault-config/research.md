# Research

## CLI/TUI Framework
- Decision: Use Cobra for CLI with Bubble Tea TUI wrapping the same command handlers.
- Rationale: Cobra is mature, cross-platform, and composable with shared command trees; Bubble Tea integrates cleanly without duplicating business logic.
- Alternatives considered: urfave/cli (less opinionated but weaker command tree reuse), custom flag parsing (higher maintenance), Charm Gum-only (less control for CLI-first parity).

## Config Parsing & Normalization
- Decision: Implement parsers for env, YAML, JSON into a shared normalized model (keys, presence, value state) with deterministic ordering.
- Rationale: Directly satisfies required formats and enables consistent diff/classification; deterministic maps simplify golden tests.
- Alternatives considered: Generic interface with plugins (overkill initially), TOML/INI support (out of scope for spec).

## Repository Scanning & Pairing
- Decision: Walk repo with ignore rules, detect example patterns (e.g., *.env.example, *.example.*, .example.*), and pair only with same-directory real files via naming rules.
- Rationale: Matches spec constraints (no cross-directory lookups) and keeps performance bounded.
- Alternatives considered: Global matching by basename across repo (violates spec), VCS-aware traversal only (adds complexity, less portable).

## Diff & Classification
- Decision: Classify overlapping categories (missing file, missing keys, empty values, unchanged/placeholder) with stable ordering; support dry-run outputs for apply.
- Rationale: Aligns with reporting and apply requirements; deterministic for tests and CI.
- Alternatives considered: Single-category exclusive classification (loses multi-issue visibility), unordered map iteration (non-deterministic output).

## Writer/Apply Safety
- Decision: Default dry-run; confirmations for writes; create backups before mutations; support restore on failure; never overwrite silently.
- Rationale: Satisfies non-destructive, backup, and constitution requirements.
- Alternatives considered: Implicit writes without backup (unsafe), always-on backups to remote store (overkill, raises secret risk).

## Secrets Provider Abstraction
- Decision: Define provider interface (list vaults, list/search secrets, fetch value, auth description) with deterministic responses and hash-only comparisons; Azure Key Vault as default implementation.
- Rationale: Decouples core diff logic from provider; enables future providers without core changes.
- Alternatives considered: Direct Azure SDK calls in core (tight coupling), provider registry via reflection (unnecessary complexity).

## Azure Authentication Modes
- Decision: Prefer Azure CLI credential chain; support opt-in API key flag/config with warnings; expose auth status in outputs without secrets.
- Rationale: Aligns with spec and constitution; API key as fallback only.
- Alternatives considered: Managed Identity only (not cross-platform developer-friendly), device code flow first (adds prompts, less CI-aligned).

## Matching Engine
- Decision: Fuzzy matching with configurable threshold, deterministic scoring/tie-break (score, then lexical order); allow per-repo overrides.
- Rationale: Ensures repeatable suggestions and local customization.
- Alternatives considered: Pure exact match (misses helpful suggestions), non-deterministic random tie-breakers (bad for CI).

## Local State Store
- Decision: Repo-tracked metadata file (e.g., .evault/state.yaml) storing only mappings (config key ↔ provider/secret/vault, hash prefixes, timestamps); never store secret values.
- Rationale: Satisfies shared mappings requirement and secret-safety; easy to diff in VCS.
- Alternatives considered: Local user cache (not shareable), embedded DB (overkill), storing hashes of secrets at rest (still sensitive, avoid storing values entirely).

## Redaction & Hashing
- Decision: Never print secret values; use in-memory hash comparisons (e.g., SHA-256 with prefix display) to detect unchanged/placeholder without exposing values; redact outputs by default.
- Rationale: Meets secret-safety requirements and supports placeholder detection.
- Alternatives considered: Plaintext comparisons/logging (unacceptable), storing hashes on disk (still risk, avoid persisting).

## Performance & Concurrency
- Decision: Bounded concurrency for parsing and provider calls; cache secret-name listings per session (no secret values) to reduce API calls; deterministic ordering in outputs.
- Rationale: Keeps scans performant and repeatable on large repos; avoids noisy API usage.
- Alternatives considered: Unbounded concurrency (risk throttling), persistent secret caches (risk and unnecessary storage).

## Testing Strategy
- Decision: Go test suites: unit (parsers, pairing, classification, matching, redaction), integration (fixtures for repo scanning, writer dry-run/apply with backups, provider mocks), provider contract tests (mocked Azure), E2E flows (scan→report, create→apply, map→sync) asserting redaction and determinism.
- Rationale: Aligns with constitution (unit/integration/E2E) and spec acceptance criteria.
- Alternatives considered: Unit-only (insufficient coverage), manual testing (non-repeatable).
