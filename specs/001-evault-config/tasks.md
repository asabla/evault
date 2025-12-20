---

description: "Task list for evault config hygiene tool"
---

# Tasks: evault config hygiene tool

**Input**: Design documents from `/specs/001-evault-config/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/

**Tests**: Tests are mandatory for new behavior (unit, integration, E2E).
**Organization**: Tasks are grouped by user story to enable independent implementation and testing.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- Single project: `src/`, `tests/` at repository root
- CLI/TUI tree from plan.md: `src/cli`, `src/core`, `src/models`, `tests/unit`, `tests/integration`, `tests/e2e`, `tests/fixtures`

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [X] T001 Establish Go module and dependencies (cobra, bubbletea, viper/custom loader, azure sdk, testify, gomock) in `go.mod`
- [X] T002 Create project layout per plan (src/cli, src/core/*, src/models, tests/{unit,integration,e2e,fixtures})
- [X] T003 [P] Add baseline tooling configs (lint/vet/format scripts) in `Makefile` and `scripts/`
- [X] T004 [P] Bootstrap CLI entrypoint wiring root command in `src/cli/main.go`
- [X] T005 [P] Add shared logging/redaction config defaults in `src/core/state/config.go`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

- [X] T006 [P] Define shared models (ConfigurationPair, KeyEntry, Issue, ApplyPlan, SecretMapping, VaultDescriptor) in `src/models/config.go`
- [X] T007 [P] Implement repo-local state store scaffolding for mappings/metadata in `src/core/state/store.go`
- [X] T008 [P] Define provider interfaces (list vaults, search secrets, fetch value with redaction guards) in `src/core/provider/provider.go`
- [X] T009 [P] Add matching engine skeleton with deterministic fuzzy matcher hooks in `src/core/matching/matcher.go`
- [X] T010 Implement repository walker skeleton with example pattern detection in `src/core/scanner/walk.go`
- [X] T011 [P] Implement parsing/normalization pipeline for env/yaml/json with deterministic ordering in `src/core/parser/normalizer.go`
- [X] T012 [P] Implement diff/classification framework with category enums and hash comparison helpers in `src/core/diff/classifier.go`
- [X] T013 Add writer safety utilities (dry-run flag plumbing, backup path helpers, confirmation hooks) in `src/core/writer/safety.go`
- [X] T014 Seed reusable fixtures (example/real pairs, vault mocks) in `tests/fixtures/`

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Generate config health report (Priority: P1) 🎯 MVP

**Goal**: Scan repository and produce categorized report (missing files, missing keys, empty values, unchanged placeholders) without modifying files.

**Independent Test**: Run CLI scan on seeded repo and verify report categories and redaction without writes.

### Tests for User Story 1

- [X] T015 [P] [US1] Unit tests for parser normalization and diff classification in `tests/unit/parser_diff_test.go`
- [X] T016 [P] [US1] Integration test for scan/report flow on fixtures in `tests/integration/scan_report_test.go`
- [X] T017 [P] [US1] E2E test for `evault scan` CLI output (json/table) in `tests/e2e/scan_cli_test.go`

### Implementation for User Story 1

- [X] T018 [P] [US1] Complete scanner pairing logic with example↔real matching rules in `src/core/scanner/pairer.go`
- [X] T019 [P] [US1] Implement normalized parsing for env/yaml/json with placeholder detection in `src/core/parser/loader.go`
- [X] T020 [P] [US1] Implement diff/classification producing issues with deterministic ordering in `src/core/diff/report.go`
- [X] T021 [P] [US1] Add report formatter (json/table) with redaction in `src/core/scanner/report.go`
- [X] T022 [US1] Implement Cobra command `scan` wiring core services and flags in `src/cli/commands/scan.go`
- [X] T023 [P] [US1] Add deterministic hashing helpers for placeholder comparisons in `src/core/diff/hash.go`
- [X] T024 [US1] Integrate scan flow into Bubble Tea TUI wrapper reusing command tree in `src/cli/tui/scan.go`

**Checkpoint**: User Story 1 independently testable and delivers MVP scan/report

---

## Phase 4: User Story 2 - Guided creation of real configs (Priority: P2)

**Goal**: Allow developers to create missing real configs from examples with dry-run, confirmations, and optional backups.

**Independent Test**: Run create/apply flow on fixtures with missing real files; verify dry-run output, confirmations, and backup creation before writes.

### Tests for User Story 2

- [ ] T025 [P] [US2] Integration test for apply plan generation and backup behavior in `tests/integration/apply_plan_test.go`
- [ ] T026 [P] [US2] E2E test for `evault apply` dry-run→confirm→write flow in `tests/e2e/apply_cli_test.go`

### Implementation for User Story 2

- [ ] T027 [P] [US2] Implement apply plan builder deriving actions from scan report in `src/core/writer/plan.go`
- [ ] T028 [P] [US2] Implement backup and restore helpers with deterministic naming in `src/core/writer/backup.go`
- [ ] T029 [P] [US2] Implement apply executor honoring dry-run/confirmation in `src/core/writer/executor.go`
- [ ] T030 [US2] Implement Cobra command `apply` with prompts and safety flags in `src/cli/commands/apply.go`
- [ ] T031 [P] [US2] Integrate apply/create guidance into TUI flow reusing commands in `src/cli/tui/apply.go`

**Checkpoint**: User Story 2 independently testable; safe create flow operational

---

## Phase 5: User Story 3 - Secret mapping and sync (Priority: P3)

**Goal**: Connect to Azure Key Vault (CLI auth default, API key optional), suggest mappings for missing keys, persist metadata, and sync secrets locally with redaction.

**Independent Test**: With test vault, run mapping flow to confirm suggestions, metadata persistence, and redacted sync output without exposing secrets.

### Tests for User Story 3

- [ ] T032 [P] [US3] Unit tests for provider interface mocks and matching thresholds in `tests/unit/provider_matching_test.go`
- [ ] T033 [P] [US3] Integration test for mapping persistence and state store serialization in `tests/integration/mapping_store_test.go`
- [ ] T034 [P] [US3] E2E test for `evault map` and `evault sync` redaction behavior in `tests/e2e/secret_sync_cli_test.go`

### Implementation for User Story 3

- [ ] T035 [P] [US3] Implement Azure provider (CLI auth default, API key fallback) in `src/core/provider/azure.go`
- [ ] T036 [P] [US3] Implement secret search and fuzzy suggestion pipeline using matcher in `src/core/provider/suggest.go`
- [ ] T037 [P] [US3] Extend state store to persist secret mappings metadata in `src/core/state/store.go`
- [ ] T038 [US3] Implement Cobra commands `vaults`, `map`, and `sync` with redaction defaults in `src/cli/commands/vaults_map_sync.go`
- [ ] T039 [P] [US3] Integrate secrets flows into TUI (list/search/map/sync) reusing commands in `src/cli/tui/secrets.go`

**Checkpoint**: User Story 3 independently testable; secrets mapping and sync deliver redacted flows

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [ ] T040 [P] Documentation updates for CLI/TUI flows and quickstart in `specs/001-evault-config/quickstart.md` and `README.md`
- [ ] T041 [P] Performance and determinism tuning (bounded concurrency settings, stable ordering) in `src/core/*`
- [ ] T042 Security and UX hardening (redaction audit, error messaging) across `src/core` and `src/cli`
- [ ] T043 Run quickstart validation commands end-to-end in `scripts/` or CI config

---

## Dependencies & Execution Order

- Setup (Phase 1) → Foundational (Phase 2) → User Stories (Phases 3–5 in priority order P1→P2→P3) → Polish (Phase 6)
- User Story dependencies: US1 requires Phase 2; US2 requires Phase 2 and can reuse scan outputs; US3 requires Phase 2 and benefits from US1 scan data but should remain independently testable.
- Within each story: write tests first, then models/services, then CLI/TUI wiring.

## Parallel Execution Examples

- Phase 1: T003, T004, T005 can proceed in parallel.
- Phase 2: T006–T009 can run in parallel (different files); T010–T014 can run concurrently once interfaces exist.
- User Story 1: Parallelize T015–T017 tests; T018–T020 implementations; T023 alongside T018–T020 after hashing helpers stubbed.
- User Story 2: Parallelize T025–T026 tests; T027–T029 implementations in separate files.
- User Story 3: Parallelize T032–T034 tests; T035–T037 implementations; T039 can proceed after command scaffolds exist.

## Implementation Strategy

- MVP First: Complete Phases 1–2, then Phase 3 (US1) and validate independently.
- Incremental Delivery: After US1, deliver US2 then US3, each with independent tests before integration.
- Parallel Team Strategy: After Phase 2, assign US1/US2/US3 to different owners with [P] tasks to minimize blocking.
