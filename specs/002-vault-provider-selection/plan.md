# Implementation Plan: HashiCorp Vault provider support

**Branch**: `002-vault-provider-selection` | **Date**: 2025-12-20 | **Spec**: `specs/002-vault-provider-selection/spec.md`
**Input**: Feature specification from `specs/002-vault-provider-selection/spec.md`

## Summary

Add HashiCorp Vault as an additional secrets provider alongside the existing Azure Key Vault provider. Users can run commands in "auto" mode (default) where the tool detects available providers and prompts when multiple are usable, or explicitly select HashiCorp Vault to enable deterministic automation.

## Technical Context

**Language/Version**: Go 1.24  
**Primary Dependencies**: Cobra (CLI), existing Azure SDK dependencies, HashiCorp Vault Go API client (for Vault integration)  
**Storage**: Repo-local mapping metadata store (no secret values); local filesystem for config files and backups  
**Testing**: `go test` with unit/integration/e2e suites under `tests/`  
**Target Platform**: macOS/Linux/Windows terminals  
**Project Type**: Single CLI with optional TUI wrapper  
**Performance Goals**: Provider auto-detection completes in under 5 seconds in 95% of runs; added provider logic does not meaningfully impact repository scan performance  
**Constraints**: Secret-safe outputs (no secret values printed); deterministic ordering; default non-destructive write behavior preserved; provider integration remains behind a provider interface  
**Scale/Scope**: Multiple providers per environment; support at least Azure Key Vault and HashiCorp Vault, plus a test-friendly provider for automated testing

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- CLI-first interface required; TUI optional but must reuse CLI commands/flags.
- Tests MUST cover unit, integration, and E2E for new behavior.
- Default dry-run for any write path; require confirmations and backups for writes.
- Secret-safety: redact by default, never print secrets; hash-only comparisons.
- Default Azure auth via Azure CLI login; API key auth is opt-in fallback.
- Provider abstraction required for secrets/config to avoid Azure coupling.
- Performance and determinism expectations must be stated for large-repo impacts.

**Post-Design Gate Status**: PASS — design preserves provider abstraction, CLI-first behavior, secret-safety guarantees, and test coverage expectations.

**Gate Status**: PASS (no violations noted; proceed)

## Project Structure

### Documentation (this feature)

```text
specs/002-vault-provider-selection/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
└── tasks.md
```

### Source Code (repository root)

```text
src/
├── cli/
│   ├── commands/              # Cobra commands (flags for provider selection live here)
│   └── tui/                   # Optional TUI wrappers (must reuse commands)
├── core/
│   ├── provider/              # Provider interface + implementations
│   ├── state/                 # Mapping store (metadata only)
│   └── writer/                # Apply/sync execution safety (dry-run/backups)
└── models/                    # Shared configuration + domain models

tests/
├── unit/
├── integration/
└── e2e/
```

**Structure Decision**: Single Go CLI project rooted at `src/` with providers under `src/core/provider/` and tests under `tests/`.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| (none) | (n/a) | (n/a) |
