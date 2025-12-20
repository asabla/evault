---

description: "Task list for implementing HashiCorp Vault provider support and provider selection"
---

# Tasks: HashiCorp Vault provider support

**Input**: Design documents from `specs/002-vault-provider-selection/`  
**Prerequisites**: `specs/002-vault-provider-selection/plan.md`, `specs/002-vault-provider-selection/spec.md`, `specs/002-vault-provider-selection/research.md`, `specs/002-vault-provider-selection/data-model.md`, `specs/002-vault-provider-selection/contracts/openapi.yaml`

**Tests**: Mandatory. Include unit, integration, and E2E coverage for new/changed behavior.

## Format: `[ID] [P?] [Story] Description with file path`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (`[US1]`, `[US2]`, `[US3]`)

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Wire dependencies and create file scaffolding required by all stories

- [ ] T001 Add HashiCorp Vault Go client dependency in `go.mod`
- [ ] T002 [P] Scaffold Vault provider implementation file at `src/core/provider/vault.go`
- [ ] T003 [P] Scaffold provider registry/availability helpers at `src/core/provider/registry.go`
- [ ] T004 [P] Scaffold CLI provider selection helpers at `src/cli/commands/provider_select.go`
- [ ] T005 [P] Add minimal provider descriptor model at `src/models/provider.go`
- [ ] T006 Run dependency tidy after adding Vault client in `go.sum`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core provider primitives that MUST be complete before implementing any user story flows

- [ ] T007 Implement provider identifiers and display names in `src/core/provider/registry.go`
- [ ] T008 Implement provider availability checks in `src/core/provider/registry.go`
- [ ] T009 Implement deterministic provider ordering for prompts/output in `src/core/provider/registry.go`
- [ ] T010 Implement Vault provider config loading from environment in `src/core/provider/vault.go`
- [ ] T011 Implement minimal Vault provider availability probe in `src/core/provider/vault.go`
- [ ] T012 [P] Add unit tests for provider registry ordering and availability in `tests/unit/provider_registry_test.go`
- [ ] T013 [P] Add integration test harness for a fake Vault HTTP server in `tests/integration/vault_server_test.go`

**Checkpoint**: Provider registry exists, providers can be checked for availability, and Vault provider can be instantiated without exposing secrets.

---

## Phase 3: User Story 1 - Auto-detect and prompt for provider (Priority: P1) 🎯 MVP

**Goal**: Default provider selection is `auto`; if multiple providers are usable, prompt the user to pick one.

**Independent Test**: Running `go run ./src/cli vaults --provider auto` in a simulated environment with two usable providers prompts once and proceeds with the chosen provider.

### Tests for User Story 1

- [ ] T014 [P] [US1] Unit test auto-selection: single provider -> no prompt in `tests/unit/provider_select_auto_test.go`
- [ ] T015 [P] [US1] Unit test auto-selection: multiple providers -> prompt required in `tests/unit/provider_select_auto_test.go`
- [ ] T016 [P] [US1] Unit test non-interactive auto-selection fails clearly in `tests/unit/provider_select_auto_test.go`
- [ ] T017 [P] [US1] Integration test auto-selection uses Vault when selected in `tests/integration/provider_select_integration_test.go`
- [ ] T018 [P] [US1] E2E test auto-selection prompts when multiple providers are usable in `tests/e2e/provider_auto_prompt_cli_test.go`

### Implementation for User Story 1

- [ ] T019 [US1] Replace hardcoded `auto|azure|mock` validation to include Vault in `src/cli/commands/vaults_map_sync.go`
- [ ] T020 [US1] Implement interactive provider prompt (stdin) in `src/cli/commands/provider_select.go`
- [ ] T021 [US1] Implement non-interactive detection (no stdin) and actionable error in `src/cli/commands/provider_select.go`
- [ ] T022 [US1] Implement `auto` provider resolution using registry availability in `src/cli/commands/provider_select.go`
- [ ] T023 [US1] Update `vaults` command to use shared selection in `src/cli/commands/vaults_map_sync.go`

**Checkpoint**: Auto selection works, prompts only when needed, and fails fast in non-interactive environments unless explicit provider is supplied.

---

## Phase 4: User Story 2 - Explicitly select provider (Priority: P2)

**Goal**: Users can select `--provider vault` (or other supported provider) and commands run without prompting.

**Independent Test**: Running `go run ./src/cli vaults --provider vault` performs provider selection deterministically and never prompts.

### Tests for User Story 2

- [ ] T024 [P] [US2] Unit test explicit provider selection bypasses prompting in `tests/unit/provider_select_explicit_test.go`
- [ ] T025 [P] [US2] Unit test explicit provider unknown -> error in `tests/unit/provider_select_explicit_test.go`
- [ ] T026 [P] [US2] Integration test explicit Vault selection drives ListVaults via fake server in `tests/integration/vault_provider_integration_test.go`
- [ ] T027 [P] [US2] E2E test `--provider mock` still works unchanged in `tests/e2e/secrets_mock_cli_test.go`

### Implementation for User Story 2

- [ ] T028 [US2] Update provider flag help text to include vault in `src/cli/commands/vaults_map_sync.go`
- [ ] T029 [US2] Implement explicit provider routing (azure/mock/vault) in `src/cli/commands/provider_select.go`
- [ ] T030 [US2] Wire explicit provider selection into `map` and `sync` flows in `src/cli/commands/vaults_map_sync.go`
- [ ] T031 [US2] Implement Vault provider ListVaults mapping to mounts in `src/core/provider/vault.go`
- [ ] T032 [US2] Implement Vault provider SearchSecrets using safe listing and deterministic ranking in `src/core/provider/vault.go`
- [ ] T033 [US2] Implement Vault provider FetchSecret (no printing) in `src/core/provider/vault.go`

**Checkpoint**: Explicit provider selection works across `vaults`, `map`, and `sync` without interactive prompts.

---

## Phase 5: User Story 3 - Understand detected providers (Priority: P3)

**Goal**: Users can view which providers are detected as available/unavailable and why.

**Independent Test**: Running `go run ./src/cli providers` prints a stable list of providers with availability and actionable reasons.

### Tests for User Story 3

- [ ] T034 [P] [US3] Unit test provider discovery output ordering and fields in `tests/unit/providers_command_test.go`
- [ ] T035 [P] [US3] Integration test discovery marks Vault unavailable when `VAULT_ADDR` missing in `tests/integration/providers_discovery_integration_test.go`
- [ ] T036 [P] [US3] E2E test `providers` command produces non-empty output in `tests/e2e/providers_cli_test.go`

### Implementation for User Story 3

- [ ] T037 [US3] Implement `providers` Cobra command in `src/cli/commands/providers.go`
- [ ] T038 [US3] Implement provider discovery function returning descriptors in `src/core/provider/registry.go`
- [ ] T039 [US3] Add JSON output format for provider discovery in `src/cli/commands/providers.go`

**Checkpoint**: Users can inspect provider detection results without running any provider-dependent operation.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Safety, determinism, docs alignment, and broad test coverage

- [ ] T040 [P] Ensure all provider-related user-facing errors are lowercased/no punctuation in `src/cli/commands/provider_select.go`
- [ ] T041 [P] Ensure Vault provider never prints secrets even on errors in `src/core/provider/vault.go`
- [ ] T042 Add deterministic ordering for Vault mount listings and secret candidates in `src/core/provider/vault.go`
- [ ] T043 [P] Update docs for provider selection and Vault prerequisites in `README.md`
- [ ] T044 Run formatting on code changes via `gofmt` for `src/` and `tests/`
- [ ] T045 Run full test suite via `go test ./...` to validate changes

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies
- **Foundational (Phase 2)**: Depends on Setup; blocks all user stories
- **User stories (Phases 3–5)**: Depend on Foundational; can proceed in priority order (P1 → P2 → P3)
- **Polish (Phase 6)**: Depends on completion of all desired user stories

### User Story Dependencies

- **US1 (P1)**: Depends on provider registry + shared selection helper (Phase 2)
- **US2 (P2)**: Depends on shared selection helper and Vault provider implementation start (Phases 2–3)
- **US3 (P3)**: Depends on provider discovery function (Phase 2)

### Parallel Opportunities

- Phase 1 tasks T002–T005 can run in parallel.
- Phase 2 test tasks (T012, T013) can run in parallel with implementation tasks once scaffolding exists.
- Within each story, unit/integration/e2e test tasks are parallelizable ([P]) across different files.

---

## Parallel Example: User Story 1

```text
Run in parallel:
- T014 [P] [US1] Unit test auto-selection: single provider -> no prompt (tests/unit/provider_select_auto_test.go)
- T015 [P] [US1] Unit test auto-selection: multiple providers -> prompt required (tests/unit/provider_select_auto_test.go)
- T016 [P] [US1] Unit test non-interactive auto-selection fails clearly (tests/unit/provider_select_auto_test.go)

Then implement:
- T020 [US1] Implement interactive provider prompt (stdin) (src/cli/commands/provider_select.go)
- T022 [US1] Implement auto provider resolution using registry availability (src/cli/commands/provider_select.go)
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1–2 (scaffold + provider registry + availability)
2. Implement US1 selection behavior and prompts (Phase 3)
3. Validate via unit/integration/e2e tests for US1

### Incremental Delivery

- Deliver provider selection improvements (US1/US2) first, then add discovery visibility (US3).
- Keep provider behavior deterministic and secret-safe at every step.
