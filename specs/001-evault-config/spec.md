# Feature Specification: evault config hygiene tool

**Feature Branch**: `001-evault-config`  
**Created**: 2025-12-20  
**Status**: Final  
**Input**: User description: "Build “evault”: a CLI-first terminal tool with an optional interactive TUI that keeps repository configuration correct and up to date using adjacent example config files as the source of truth.

Core behavior:
- Scan a repository for example configuration files (e.g., env/yaml/json examples).
- For each example file, find its corresponding real configuration file located in the same directory at the same level (no searching elsewhere).
- Produce a report that categorizes issues (treat them as overlapping categories when applicable):
  1) Missing real configuration file for an example file.
  2) Missing keys: keys present in the example but absent in the real config.
  3) Empty/unset values: required keys that exist but have no value.
  4) Placeholder/unchanged values: real config values that still match the example’s placeholder values (determined without exposing secrets; comparisons must be safe to display).
- Allow users to create a real configuration file from its example file in a non-destructive way (dry-run, confirmations, backups) and with clear guidance about what must be filled.

Secrets integration (Azure Key Vault):
- Default authentication uses Azure CLI login and should encourage users to have Azure CLI installed and logged in.
- Provide a non-default API key authentication option.
- List accessible Key Vaults, search secret names, and suggest matches between missing config keys and secret names via fuzzy matching with a configurable threshold.
- Allow users to confirm and persist mappings from config keys to vault secret references (store only metadata, never secret values).
- Sync secret values into local configuration targets while ensuring secret values are never printed and are redacted in any logs/output; if comparisons are needed, use hashes.

Why: reduce onboarding time, prevent configuration drift and misconfiguration incidents, standardize configuration hygiene across teams, and streamline secure secret propagation into local developer configs while minimizing secret exposure risk. The design must keep secret-provider integration modular so additional providers can be added later without changing core scanning/diff logic."

## Clarifications
### Session 2025-12-20
- Q: Where should secret mapping metadata be persisted?	 A: Store in a repo-local tracked file so teams share approved mappings.
- Q: How should write errors be handled during remediation flows?	 A: Fail fast on first write error and roll back partial changes.
- Q: How should placeholder detection remain safe?	 A: Use hashes or redacted comparisons; never print example or real secret values.
- Q: What if Azure CLI is not installed or logged in?	 A: Surface a clear prerequisite error with guidance and allow opt-in API key authentication.


## Scope and Boundaries

- In scope: detecting config drift across example/real pairs in the same directory, reporting categorized issues, guiding safe creation of missing real configs, and mapping/syncing secrets without exposing values.
- Out of scope: prescribing implementation languages/frameworks, non-Azure secret providers in v1, and automated changes outside the directories containing example/real pairs.
- Success is defined by measurable outcomes in this spec; any additional functionality must not weaken safety or determinism requirements.

## Dependencies & Assumptions

- Repositories supply example configuration files located alongside intended real counterparts.
- Developers can access the relevant Azure Key Vaults (or equivalent secrets provider) with an existing authenticated session or provided key.
- Local file system permissions allow creating backups and writing real config files when users confirm.
- No secrets are printed or persisted outside intended config destinations; comparisons use safe representations.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Generate config health report (Priority: P1)

A developer runs the CLI to scan the repository and receives a categorized report highlighting missing real config files, missing keys, empty values, and unchanged placeholders for each example-real pair without making any modifications.

**Why this priority**: Delivers immediate visibility and prevents misconfiguration before any changes are made.

**Independent Test**: Run the CLI on a repository with seeded example and real configs and verify the report lists each category accurately without modifying files or revealing secrets.

**Acceptance Scenarios**:

1. **Given** a repo with example files and corresponding real files, **When** the developer runs the CLI scan, **Then** the report lists missing files, missing keys, empty values, and placeholder matches per config without editing files.
2. **Given** a repo where a real file is absent for an example, **When** the scan runs, **Then** the report flags the missing real file without errors or changes.

---

### User Story 2 - Guided creation of real configs (Priority: P2)

A developer elects to create missing real config files from examples via CLI/TUI, with dry-run, confirmation, and optional backups, receiving guidance on which fields require values while preserving examples and avoiding secret exposure.

**Why this priority**: Enables safe remediation of gaps found in the report while preventing accidental overwrites.

**Independent Test**: Execute the create flow on a repo with missing real files and verify dry-run output, confirmation prompts, and optional backup creation before writing.

**Acceptance Scenarios**:

1. **Given** an example file without a real counterpart, **When** the developer runs the create command in dry-run mode, **Then** the tool shows the intended file path, required keys, and backup plan without writing.
2. **Given** user confirmation after dry-run, **When** the tool proceeds, **Then** it writes the real config, preserves examples, and emits a success summary without revealing sensitive values; if any write fails, it rolls back partial changes and reports the failure.

---

### User Story 3 - Secret mapping and sync (Priority: P3)

A developer connects to Azure Key Vault using the default CLI auth (or optional API key), lists accessible vaults, fuzzy-searches secrets, maps missing config keys to secret references, and syncs secrets locally with redaction and hash-based comparisons where needed.

**Why this priority**: Reduces manual secret handling and keeps configs aligned with managed secret sources.

**Independent Test**: With access to a test vault, run the mapping flow and verify suggested matches, confirmation prompts, persisted metadata (no secret values), and redacted sync output.

**Acceptance Scenarios**:

1. **Given** missing config keys, **When** the user requests secret suggestions, **Then** the tool proposes vault secret names above the configured match threshold and allows confirmation without revealing secret values.
2. **Given** confirmed mappings, **When** the user syncs, **Then** the tool writes values locally with redaction in logs, uses hashes for comparisons where needed, and does not print raw secrets; failures report context without leaking secret data.

---

### Edge Cases

- Repository contains multiple example-real pairs in nested directories; scanning must only pair files within the same directory level.
- Example and real files differ in format casing (e.g., `.env.example` vs `.env`); tool should handle common example naming patterns.
- Large repositories with hundreds of configs; reporting must remain performant and deterministic.
- Secrets fetch succeeds but local write path is read-only; tool should fail gracefully, roll back any partial writes, and report remediation guidance.
- Placeholder detection must account for common default markers (e.g., `CHANGEME`, `TODO`, `example`, empty strings) using safe comparisons without exposing values.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Provide CLI-first workflows; any optional TUI must wrap the same commands and flags.
- **FR-002**: Support scanning for example config files (env/yaml/json) and pair with real counterparts in the same directory level only.
- **FR-003**: Generate a categorized report covering missing real files, missing keys, empty/unset values, and unchanged placeholders.
- **FR-004**: Offer non-destructive creation of real configs from examples with dry-run, confirmation, and optional backups.
- **FR-005**: Detect placeholder/unchanged values via safe comparisons (e.g., hashes) without exposing secrets in output.
- **FR-006**: Default to Azure CLI authentication; allow opt-in API key authentication; provide helpful error handling if CLI/auth prerequisites are missing.
- **FR-007**: List accessible Key Vaults, search secrets with configurable fuzzy matching, and suggest mappings for missing config keys.
- **FR-008**: Allow users to confirm and persist mappings from config keys to secret references in a repo-local tracked file, storing only metadata (no secret values) and avoiding overwrite conflicts.
- **FR-009**: Sync secret values into local configs with redaction in logs/output; never print raw secrets.
- **FR-010**: Maintain a pluggable secret-provider interface so additional providers can be added without changing scanning/diff logic.
- **FR-011**: Provide deterministic outputs and clear guidance/errors for read-only paths or failed writes; include actionable remediation hints.
- **FR-012**: Include dry-run and backup options for any operation that writes to disk.
- **FR-013**: On write errors during remediation, fail fast, roll back any partial changes, and report the failure clearly.
- **FR-014**: Support configurable example-real naming patterns (e.g., `.env.example` -> `.env`, `config.example.yaml` -> `config.yaml`).
- **FR-015**: Support safe placeholder detection with configurable placeholder markers (e.g., `CHANGEME`, `TODO`, `example`) without exposing actual values.

### Key Entities

- **Configuration Pair**: Represents an example file and its real counterpart; tracks path, format, and comparison results.
- **Issue Category**: Captures detected problems (missing file, missing keys, empty values, unchanged placeholders) per configuration pair.
- **Secret Mapping**: Metadata linking config keys to external secret references with provider, vault, secret name, and match score; excludes secret values.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users generate a complete config health report for a typical repository in under 2 minutes for 95% of runs.
- **SC-002**: 90% of missing real configs can be created via guided flow without manual edits on first attempt.
- **SC-003**: At least 85% of missing/placeholder keys receive correct secret suggestions above the configured threshold during mapping tests.
- **SC-004**: Zero instances of secret values printed or logged during scans, reports, or sync operations across validation runs.
- **SC-005**: User-reported onboarding/configuration setup time decreases by 40% compared to current process after pilot.
- **SC-006**: At least 95% of remediation flows (create/sync) complete without manual rollback when prerequisites are satisfied.
