# Implementation Plan: TUI Secret Explorer

**Branch**: `003-tui-secret-explorer` | **Date**: 2025-12-21 | **Spec**: `specs/003-tui-secret-explorer/spec.md`
**Input**: Feature specification from `specs/003-tui-secret-explorer/spec.md` + user note: multi-mode TUI (local config search/preview + remote key exploration by vault) with fast mode switching.

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Implement a real terminal UI for exploring secrets and configurations in multiple modes:
- Remote mode: browse vaults and search available keys, showing which vault a key is in.
- Local mode: discover configuration files in the current directory tree, search keys, and preview files safely.

The TUI must support quick switching between modes without losing context, remain keyboard-only, and reuse the same core/provider logic as the CLI to preserve parity.

## Technical Context

**Language/Version**: Go 1.24 (`go.mod`)  
**Primary Dependencies**: Cobra (CLI), stdlib; providers: Azure SDK + HashiCorp Vault client (`go.mod`)  
**Storage**: Local filesystem (config files + mapping metadata store); remote providers via `src/core/provider`  
**Testing**: `go test ./...` (unit in `tests/unit`, integration in `tests/integration`, E2E in `tests/e2e`)  
**Target Platform**: Linux/macOS terminals (interactive TUI), headless CI for tests  
**Project Type**: Single project (`src/` + `tests/`)  
**Performance Goals**: Responsive navigation/search for ~1,000 keys; deterministic ordering across runs (FR-008, Constitution IV)  
**Constraints**: Must never print secret values; default remote ops read-only; interactive mode switching without reloading everything when possible  
**Scale/Scope**: Multi-vault setups; multiple config files under repo root; support “all vaults” aggregation view with vault attribution

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- CLI-first interface required; TUI optional but must reuse CLI commands/flags.
  - Plan: TUI calls `src/core/*` and/or Cobra handlers; no separate behavior.
- Tests MUST cover unit, integration, and E2E for new behavior.
  - Plan: headless tests for Bubble Tea model transitions + integration tests for local discovery and provider-backed search.
- Default dry-run for any write path; require confirmations and backups for writes.
  - Plan: TUI is read-only for P1/P2 scopes; management actions (P3) will reuse existing writer safety.
- Secret-safety: redact by default, never print secrets; hash-only comparisons.
  - Plan: local previews are structural (keys + value states) and remote metadata is safe; no secret values.
- Default Azure auth via Azure CLI login; API key auth is opt-in fallback.
  - Plan: reuse `authConfig` / provider selection flows.
- Provider abstraction required for secrets/config to avoid Azure coupling.
  - Plan: remote mode only uses `provider.SecretProvider`.
- Performance and determinism expectations must be stated for large-repo impacts.
  - Plan: deterministic sorting for lists/search; responsiveness target ~1,000 keys.

## Project Structure

### Documentation (this feature)

```text
specs/003-tui-secret-explorer/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
└── tasks.md             # Phase 2 output (NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
src/
├── cli/
│   ├── commands/        # Cobra commands; provides CLI-first parity
│   └── tui/             # TUI entry points (currently CLI shims)
├── core/
│   ├── provider/        # Secret provider abstraction (Azure, Vault, Mock)
│   ├── scanner/         # Local config scanning for .example pairs
│   └── parser/          # Config parsing/normalization for local files
└── models/              # Shared data models

tests/
├── unit/
├── integration/
└── e2e/
```

**Structure Decision**: Single-project layout; implement multi-mode TUI under `src/cli/tui` while calling into `src/core/*` and/or invoking Cobra subcommands to ensure CLI parity.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |
