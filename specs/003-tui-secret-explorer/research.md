# Research: TUI Secret Explorer

This document resolves Phase 0 “NEEDS CLARIFICATION” items for `003-tui-secret-explorer` and captures key technical decisions.

## Decision: TUI implementation approach

**Decision**: Implement a “real” TUI using Go + Charmbracelet Bubble Tea (plus Bubbles/Lip Gloss as needed) while keeping CLI parity by calling the same core services and/or invoking Cobra command handlers.

**Rationale**:
- Spec 001 docs already intended Bubble Tea as the TUI approach, but current code is only a subprocess shim (`src/cli/tui/*.go`).
- Bubble Tea provides a structured model/update/view loop that naturally supports multiple modes and quick switching while preserving view state.
- Fits the repository’s CLI-first ergonomics: the TUI can wrap or reuse existing command logic and shared core packages.

**Alternatives considered**:
- Keep the current approach (exec CLI commands): too limiting for multi-mode stateful UI, preview panes, and responsive navigation.
- Other TUI libs (tview/tcell/termui/gocui): possible, but Bubble Tea is already referenced in prior design docs and is a good fit for mode-based state machines.

## Decision: Multi-mode navigation model

**Decision**: Model the TUI as a single root program with a mode/state machine and per-mode view models:
- `LocalConfigMode`: local config discovery, key search, and safe previews.
- `RemoteSecretsMode`: vault selection + secret/key search, with explicit vault attribution (and “all vaults” aggregation).

**Rationale**:
- User requirement: “change mode back and forth depending on what we’re doing” and avoid losing context.
- Bubble Tea encourages decomposing into small models that can be stored and resumed.

**Alternatives considered**:
- Separate executables for each mode: mode switching would restart the process and lose state.
- One monolithic model without submodels: harder to test and maintain.

## Decision: Local discovery source of truth

**Decision**: Reuse existing walker/parsing logic where possible, but introduce a new local discovery step that lists supported config files under the current directory (not only `.example*` files).

**Rationale**:
- Current scanning is example-driven: it only discovers files containing `.example` (`src/core/scanner/scan.go`).
- The feature requires browsing “configuration files within the current directory” and previewing them.

**Alternatives considered**:
- Reuse `scanner.Scan(root)` directly: only covers `.example` pairs, not general local configs.

## Decision: Safe local preview behavior

**Decision**: Default previews are structural (keys + value state + presence), not raw file values.
- For “file preview”, show either:
  - masked rendering (`KEY=<redacted>` style), or
  - normalized representation without values.

**Rationale**:
- Constitution and spec: never show secret values by default.
- Existing local parsing pipeline already avoids storing values in `models.KeyEntry` (only `RealValueState`), which is safe to display.

**Alternatives considered**:
- Show raw file text: violates secret-safety unless a robust redaction layer exists.

## Decision: Remote exploration source of truth

**Decision**: Remote mode uses `src/core/provider.SecretProvider` (`ListVaults`, `SearchSecrets`) and existing CLI wiring in `src/cli/commands/vaults_map_sync.go` for consistent provider selection and auth behavior.

**Rationale**:
- Preserves provider abstraction and default Azure CLI auth.
- Keeps CLI-first parity: TUI uses the same provider selection logic and request semantics as the CLI.

## Decision: Deterministic ordering and performance

**Decision**: All list/search results are deterministically sorted:
- Local: sort by path, then key.
- Remote: sort by vault, then key/secret name, then score.

**Rationale**:
- Constitution IV + FR-008.
- A deterministic UI prevents confusion when switching between modes/scopes.

## Decision: Testing strategy for TUI

**Decision**: Add tests at all three layers, with TUI tests focusing on model-level update logic:
- Unit: Bubble Tea models (mode switching, filtering, selection).
- Integration: local discovery + parsing + preview generation; remote provider calls using mock provider.
- E2E: CLI parity tests remain; add a minimal “tui smoke” test if feasible (non-interactive) or test the underlying model transitions headlessly.

**Rationale**:
- Constitution III.
- UI rendering is hard to assert end-to-end in CI; the repository already prefers headless deterministic tests.
