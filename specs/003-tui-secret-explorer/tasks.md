---

description: "Task list for feature implementation"
---

# Tasks: TUI Secret Explorer

**Input**: Design documents from `specs/003-tui-secret-explorer/`

**Prerequisites**: `specs/003-tui-secret-explorer/plan.md` (required), `specs/003-tui-secret-explorer/spec.md` (required for user stories), `specs/003-tui-secret-explorer/research.md`, `specs/003-tui-secret-explorer/data-model.md`, `specs/003-tui-secret-explorer/contracts/openapi.yaml`, `specs/003-tui-secret-explorer/quickstart.md`

**Tests**: Required by Constitution + `FR-010`; include unit, integration, and E2E coverage for new behavior.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., `US1`, `US2`, `US3`)
- Every task includes exact file paths in descriptions

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Add Bubble Tea dependencies and wire a real TUI entry point.

- [X] T001 Add Bubble Tea deps to `go.mod` and `go.sum` (`github.com/charmbracelet/bubbletea`, `github.com/charmbracelet/bubbles`, `github.com/charmbracelet/lipgloss`)
- [X] T002 Create TUI Cobra command scaffold in `src/cli/commands/tui.go` (flags: `--mode`, `--root`, `--provider`, `--vault-scope`, `--threshold`, `--smoke`)
- [X] T003 [P] Add Bubble Tea program entry in `src/cli/tui/app/app.go` (create `Run(ctx, cfg)` returning error)
- [X] T004 [P] Define shared keybindings/help text in `src/cli/tui/app/keys.go`
- [X] T005 [P] Define shared layout/styles in `src/cli/tui/app/styles.go` (Lip Gloss styles only)
- [X] T006 Update TUI shims to route into real program in `src/cli/tui/secrets.go` (replace exec shim with `app.Run`)
- [X] T007 Update TUI shims to route into real program in `src/cli/tui/scan.go` (replace exec shim with `app.Run`)
- [X] T008 Update TUI shims to route into real program in `src/cli/tui/apply.go` (keep read-only behavior for now; route into `app.Run`)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core data shapes + core services required by all TUI stories.

**⚠️ CRITICAL**: No user story work should begin until this phase is complete.

- [X] T009 Add TUI domain types in `src/models/tui.go` (`LocalConfigFile`, `LocalKey`, `RemoteKey`, `TUIConfig`)
- [X] T010 Add local config discovery service in `src/core/scanner/local_discovery.go` (deterministic file listing; ignore `.git/` and `.backup/`)
- [X] T011 Add local key extraction helper in `src/core/parser/local_keys.go` (returns `[]models.LocalKey` without storing values)
- [X] T012 Add remote aggregation helper in `src/core/provider/aggregate.go` (search one vault or `all` using `SecretProvider` + `ListVaults`)
- [X] T013 Add Bubble Tea root state model in `src/cli/tui/app/state.go` (matches `specs/003-tui-secret-explorer/data-model.md` `ViewState` shape)
- [X] T014 Add Bubble Tea root model/update loop skeleton in `src/cli/tui/app/model.go` (mode switching, status line, quit)
- [X] T015 Add remote mode submodel scaffolding in `src/cli/tui/app/remote_model.go` (vault list state, query, results)
- [X] T016 Add local mode submodel scaffolding in `src/cli/tui/app/local_model.go` (root dir, file list state, query, key list)
- [X] T017 [P] Add unit tests for mode switching and state persistence in `tests/unit/tui_mode_switch_test.go`
- [X] T018 [P] Add integration tests for local discovery determinism in `tests/integration/tui_local_discovery_test.go`
- [X] T019 [P] Add integration tests for remote aggregation with mock provider in `tests/integration/tui_remote_aggregate_test.go`
- [X] T020 Add E2E smoke command path and test in `tests/e2e/tui_smoke_cli_test.go` (exercise `go run ./src/cli tui --smoke`)

**Checkpoint**: Foundation ready  user story implementation can now begin.

---

## Phase 3: User Story 1 - Search and Inspect Secrets (Priority: P1) 🎯 MVP

**Goal**: Provide a keyboard-only TUI to search and inspect safe metadata for remote secrets (and local keys in local mode) without ever rendering secret values.

**Independent Test**: Run `go run ./src/cli tui --mode remote --provider mock`, type a query, select a result, and verify the details panel shows only safe metadata (name/vault/score/rank) and never secret values.

### Tests for User Story 1

- [X] T021 [P] [US1] Add unit tests for remote search filtering behavior in `tests/unit/tui_remote_search_test.go`
- [X] T022 [P] [US1] Add unit tests asserting details view does not call `FetchSecret` in `tests/unit/tui_remote_details_safety_test.go`
- [X] T023 [P] [US1] Add integration test for local key extraction value-state only in `tests/integration/tui_local_keys_safety_test.go`
- [X] T024 [P] [US1] Add E2E test running mock remote search path in `tests/e2e/tui_remote_mock_cli_test.go` (uses `--smoke` / non-interactive hooks)

### Implementation for User Story 1

- [X] T025 [US1] Wire `tui` command to provider selection and app config in `src/cli/commands/tui.go` (reuse `selectSecretProvider` for `--provider`)
- [X] T026 [P] [US1] Implement remote search command handler in `src/cli/tui/app/remote_actions.go` (invoke `provider.SearchSecrets` via aggregator)
- [X] T027 [P] [US1] Implement remote results list rendering in `src/cli/tui/app/remote_view.go` (deterministic ordering, empty state)
- [X] T028 [US1] Implement remote details panel rendering in `src/cli/tui/app/remote_details_view.go` (no values; show vault/name/score/reason)
- [X] T029 [P] [US1] Implement local config file list rendering in `src/cli/tui/app/local_view.go` (paths + format + scope)
- [X] T030 [P] [US1] Implement local key list + filtering in `src/cli/tui/app/local_view.go` (show `key`, `presence`, `valueState`, `filePath`)
- [X] T031 [US1] Implement cached load behavior (avoid reload on mode switch) in `src/cli/tui/app/model.go`
- [X] T032 [US1] Add status/error surfacing for auth/connectivity failures in `src/cli/tui/app/status.go`

**Checkpoint**: User Story 1 is fully functional and testable independently.

---

## Phase 4: User Story 2 - Explore Available Keys by Vault and Environment (Priority: P2)

**Goal**: Let users browse/search by vault scope (including an "all vaults" aggregation) and apply an optional environment context when an environments file is configured.

**Independent Test**: Run `go run ./src/cli tui --mode remote --provider mock`, switch vault scope between one vault and `all`, and verify the result list updates and includes vault attribution in `all` scope.

### Tests for User Story 2

- [X] T033 [P] [US2] Add unit tests for vault scope switching and selection persistence in `tests/unit/tui_remote_scope_test.go`
- [X] T034 [P] [US2] Add integration test for `all` scope aggregation attribution in `tests/integration/tui_remote_all_scope_test.go`
- [X] T035 [P] [US2] Add unit tests for environment filter visibility rules in `tests/unit/tui_environment_filter_test.go`

### Implementation for User Story 2

- [X] T036 [US2] Add vault scope selector UI and keybinds in `src/cli/tui/app/remote_scope_view.go`
- [X] T037 [US2] Implement `all` vault scope search in `src/core/provider/aggregate.go` (fan-out deterministic merge)
- [X] T038 [US2] Display vault attribution consistently for aggregated results in `src/cli/tui/app/remote_view.go`
- [X] T039 [P] [US2] Add environments config loader in `src/core/state/environments.go` (read optional `.evault/environments.json` under root)
- [X] T040 [P] [US2] Add environment filter state + UI (hidden when no envs) in `src/cli/tui/app/environment_filter.go`
- [X] T041 [US2] Apply environment filter to mapping-aware views in `src/cli/tui/app/remote_model.go` (no-op until mappings introduce env context)

**Checkpoint**: Vault and environment exploration works and remains deterministic.

---

## Phase 5: User Story 3 - Manage Secrets and Environment Mappings Safely (Priority: P3)

**Goal**: Provide guarded management actions (map/unmap and optional secret create/update/delete) with explicit confirmations and safe defaults.

**Independent Test**: In mock mode, attempt a destructive action (unmap/delete), verify the confirmation prompt appears, then cancel and confirm no state change; repeat with confirm to validate the state updates.

### Tests for User Story 3

- [ ] T042 [P] [US3] Add unit tests for confirmation modal state machine in `tests/unit/tui_confirm_modal_test.go`
- [ ] T043 [P] [US3] Add integration test for mapping store updates via TUI actions in `tests/integration/tui_mapping_actions_test.go`
- [ ] T044 [P] [US3] Add unit tests ensuring write actions are disabled unless explicitly enabled in `tests/unit/tui_writes_disabled_test.go`

### Implementation for User Story 3

- [ ] T045 [US3] Add write-enable guard flag to CLI `tui` command in `src/cli/commands/tui.go` (`--enable-writes`, default false)
- [ ] T046 [US3] Add confirmation modal component in `src/cli/tui/app/confirm_modal.go` (explicit Yes/No)
- [ ] T047 [US3] Add mapping load/save plumbing in `src/cli/tui/app/mappings.go` (uses `src/core/state/store.go` with a configurable path)
- [ ] T048 [P] [US3] Add map/unmap actions for selected remote key in `src/cli/tui/app/remote_mapping_actions.go` (no secret values stored)
- [ ] T049 [US3] Show mapping status in remote details panel in `src/cli/tui/app/remote_details_view.go`
- [ ] T050 [US3] Define optional write-capable provider interface in `src/core/provider/writer.go` (e.g. `SecretWriter` with `PutSecret` and `DeleteSecret`)
- [ ] T051 [P] [US3] Implement `SecretWriter` for mock provider in `src/core/provider/mock_writer.go` (in-memory only; deterministic)
- [ ] T052 [P] [US3] Implement `SecretWriter` for Azure provider in `src/core/provider/azure_writer.go` (use Key Vault set/delete APIs; respect context)
- [ ] T053 [P] [US3] Implement `SecretWriter` for Vault provider in `src/core/provider/vault_writer.go` (KV v2 put/delete; respect mount version)
- [ ] T054 [US3] Add TUI write actions (create/update/delete) guarded by `--enable-writes` and confirmation in `src/cli/tui/app/remote_write_actions.go`
- [ ] T055 [US3] Ensure all write errors are surfaced without corrupting UI state in `src/cli/tui/app/status.go`

**Checkpoint**: Management actions are safe-by-default and fully testable in mock mode.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Determinism, performance, and documentation/test validation across all stories.

- [ ] T056 [P] Enforce deterministic sorting in all TUI lists in `src/cli/tui/app/sort.go` (local file list, local key list, remote vault list, remote result list)
- [ ] T057 Add simple caching/refresh strategy for vault listing in `src/cli/tui/app/remote_actions.go` (avoid repeated `ListVaults` calls)
- [ ] T058 Add user-friendly empty-state and setup hints in `src/cli/tui/app/empty_states.go` (no providers/vaults/config files)
- [ ] T059 [P] Run and align quickstart steps with new `tui` command in `specs/003-tui-secret-explorer/quickstart.md`
- [ ] T060 Add CI-friendly non-interactive test hooks for TUI model actions in `src/cli/tui/app/testhooks.go` (only built/used in tests)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup; blocks all user stories
- **User Stories (Phase 3+ )**: Depend on Foundational
- **Polish (Phase 6)**: Depends on completion of desired user stories

### User Story Dependency Graph

- **US1 (P1)**: Depends on Phase 2 only
- **US2 (P2)**: Depends on US1 primitives (remote mode list/search UI), plus Phase 2
- **US3 (P3)**: Depends on US1 selection/details UI and Phase 2; may reuse US2 scoping

Recommended completion order: `Setup → Foundational → US1 → US2 → US3 → Polish`.

---

## Parallel Execution Examples

### Parallel Example: Setup

- `T003` (`src/cli/tui/app/app.go`)
- `T004` (`src/cli/tui/app/keys.go`)
- `T005` (`src/cli/tui/app/styles.go`)

### Parallel Example: User Story 1

- Tests: `T021`, `T022`, `T023`, `T024` can run in parallel (different test files)
- Implementation: `T026` (`src/cli/tui/app/remote_actions.go`), `T029` (`src/cli/tui/app/local_view.go`), `T030` (`src/cli/tui/app/local_keys_view.go`) can run in parallel

### Parallel Example: User Story 3

- Provider writer implementations: `T051`, `T052`, `T053` can run in parallel (different files and providers)

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 + Phase 2
2. Implement + validate US1 (Phase 3)
3. Stop and validate `go test ./...` and the US1 independent test scenario

### Incremental Delivery

- Add US2 atop US1 without changing US1 behavior
- Add US3 with `--enable-writes` guard so browsing remains safe by default
- Finish with Phase 6 polish
