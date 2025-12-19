# Implementation Plan: evault config hygiene tool

**Branch**: `001-evault-config` | **Date**: 2025-12-20 | **Spec**: /specs/001-evault-config/spec.md
**Input**: Feature specification from `/specs/001-evault-config/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Implement evault as a cross-platform single-binary Go CLI with an optional TUI layer that reuses the same commands/flags; scan repos for example configs, normalize env/yaml/json, diff for missing/mismatched states, and integrate a pluggable secrets provider with Azure Key Vault as default (CLI auth preferred, API key opt-in) while enforcing dry-run, backups, and redaction.

## Technical Context

<!--
  ACTION REQUIRED: Replace the content in this section with the technical details
  for the project. The structure here is presented in advisory capacity to guide
  the iteration process.
-->

**Language/Version**: Go 1.22 (cross-platform single binary)  
**Primary Dependencies**: Cobra (CLI), Bubble Tea (TUI wrapper), Viper or custom config loader, Azure SDK for Go (Key Vault), go-fuzzyfinder or custom matcher  
**Storage**: Repo-local tracked metadata file for mappings; local filesystem for configs; no secret storage  
**Testing**: Go test with unit/integration/E2E suites; testify/gomega for assertions; gomock for providers; golden files for reports  
**Target Platform**: macOS/Linux/Windows terminals; CI runners  
**Project Type**: Single CLI/TUI tool  
**Performance Goals**: Scan and report typical repo (<5k files) under 2 minutes; deterministic ordering and bounded concurrency for provider calls  
**Constraints**: Default dry-run for write paths; backups/confirmations; redaction and hash-only comparisons; offline-friendly scan/report; no network for scan unless provider used  
**Scale/Scope**: Large repos (hundreds of config pairs); multi-provider future extension; Azure Key Vault primary for secrets

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- CLI-first interface required; TUI optional but must reuse CLI commands/flags.
- Tests MUST cover unit, integration, and E2E for new behavior.
- Default dry-run for any write path; require confirmations and backups for writes.
- Secret-safety: redact by default, never print secrets; hash-only comparisons.
- Default Azure auth via Azure CLI login; API key auth is opt-in fallback.
- Provider abstraction required for secrets/config to avoid Azure coupling.
- Performance and determinism expectations must be stated for large-repo impacts.

**Post-Design Gate Status**: PASS — research and Phase 1 design complete; tests planned for unit/integration/E2E with redaction and determinism checks.

**Gate Status**: PASS (no violations noted; proceed to Phase 0)

## Project Structure

### Documentation (this feature)

```text
specs/[###-feature]/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)
<!--
  ACTION REQUIRED: Replace the placeholder tree below with the concrete layout
  for this feature. Delete unused options and expand the chosen structure with
  real paths (e.g., apps/admin, packages/something). The delivered plan must
  not include Option labels.
-->

```text
src/
├── cli/
│   ├── commands/        # Cobra commands shared by CLI and TUI wrappers
│   └── tui/             # Bubble Tea TUI orchestrating CLI services
├── core/
│   ├── scanner/         # repo walk, pairing example↔real
│   ├── parser/          # env/yaml/json normalization
│   ├── diff/            # classification engine
│   ├── writer/          # apply/create with backups/dry-run
│   ├── matching/        # fuzzy matching engine
│   ├── provider/        # provider interface + Azure Key Vault impl
│   └── state/           # local metadata store (no secrets)
└── models/              # shared models for config pairs, diffs, mappings

tests/
├── unit/
├── integration/
├── e2e/
└── fixtures/            # repo fixtures with example/real configs and vault mocks
```

**Structure Decision**: Single CLI/TUI Go project under `src` with dedicated core modules and shared models; tests organized by unit/integration/e2e with fixtures.


## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |
