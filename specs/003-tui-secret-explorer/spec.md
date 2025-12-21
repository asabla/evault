# Feature Specification: TUI Secret Explorer

**Feature Branch**: `003-tui-secret-explorer`  
**Created**: 2025-12-21  
**Status**: Draft  
**Input**: User description: "Let's add proper tui support for searching and managing secrets, envs and exploring available keys from vaults. Keep in mind the latest spec number is 002"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Search and Inspect Secrets (Priority: P1)

As a CLI/TUI user, I want to search for secrets and inspect their metadata safely, so I can quickly find what I need without leaking secret values.

**Why this priority**: Finding the right secret/key is the first step for any management action and enables confidence before making changes.

**Independent Test**: Can be fully tested by opening the TUI, searching, selecting a result, and verifying only non-sensitive metadata is shown.

**Acceptance Scenarios**:

1. **Given** at least one configured vault with secrets, **When** I open the TUI and enter a search query, **Then** I see a filtered list of matching secrets.
2. **Given** a secret is selected, **When** I open its details panel, **Then** the UI shows safe metadata (name/path, version info if available, timestamps if available) and does not display secret values.
3. **Given** I clear the search query, **When** the query becomes empty, **Then** the UI returns to showing the unfiltered list for the current scope.

---

### User Story 2 - Explore Available Keys by Vault and Environment (Priority: P2)

As a user, I want to explore the set of available keys grouped by vault and environment, so I can understand coverage, spot missing keys, and discover what can be synchronized.

**Why this priority**: Exploration reduces misconfiguration and prevents failed sync operations by making the keyspace visible.

**Independent Test**: Can be fully tested by browsing vaults/environments and confirming the key list updates correctly for each selection.

**Acceptance Scenarios**:

1. **Given** multiple vaults are configured, **When** I switch between vaults in the TUI, **Then** the available key list updates to show keys from the selected vault only.
2. **Given** at least one environment is configured, **When** I filter or switch environment context, **Then** the UI only shows keys relevant to that environment mapping.
3. **Given** keys exist across multiple vaults, **When** I choose an “all vaults” scope, **Then** the UI aggregates results and clearly indicates each key’s originating vault.

---

### User Story 3 - Manage Secrets and Environment Mappings Safely (Priority: P3)

As a user, I want to perform management actions (create/update/delete, and env mapping maintenance) through the TUI with clear safety checks, so I can take action without accidental destructive changes.

**Why this priority**: Management actions are higher risk and should come after users can confidently find and understand secrets.

**Independent Test**: Can be tested by attempting a write operation, verifying confirmation steps, and confirming the resulting state reflects the action.

**Acceptance Scenarios**:

1. **Given** I attempt a destructive action (delete/unmap), **When** I confirm, **Then** the action executes and the UI reflects the new state.
2. **Given** I attempt a destructive action, **When** I cancel at the confirmation step, **Then** no changes are applied.
3. **Given** an action fails (permissions, connectivity, invalid input), **When** the failure occurs, **Then** the UI shows a clear, user-friendly error and keeps the user in control (no partial UI corruption).

---

### Edge Cases

- Search query matches no items: show an empty-state message and keep navigation usable.
- Vault or environment list is empty: show a clear setup hint (without prescribing implementation).
- Vault is unreachable or authentication fails: show the failure, allow retry, and avoid losing prior view state.
- Large keyspaces: scrolling and search remain responsive; the UI provides feedback for long-running loads.
- Names that differ only by case or separator characters: results remain deterministic and do not duplicate entries.

## Requirements *(mandatory)*

### Assumptions

- Users already have at least one vault provider configured (per spec `002-vault-provider-selection`).
- The TUI is intended for interactive use in a terminal and must remain usable without a mouse.
- Secret values are treated as sensitive at all times; the default experience avoids displaying them.

### Functional Requirements

- **FR-001**: System MUST provide a TUI entry point that allows users to browse secrets and keys.
- **FR-002**: System MUST support searching/filtering secrets by a user-provided query.
- **FR-003**: System MUST allow users to scope exploration by vault.
- **FR-004**: System MUST allow users to scope exploration by environment where environments are defined.
- **FR-005**: System MUST show safe secret metadata and MUST NOT display secret values by default.
- **FR-006**: System MUST provide a deliberate user opt-in step before any action that modifies or deletes secrets or mappings.
- **FR-007**: System MUST present clear outcomes for management actions: success confirmation and actionable error messages on failure.
- **FR-008**: System MUST keep results deterministic (same inputs produce the same ordering and grouping).
- **FR-009**: System MUST support navigation and actions using keyboard-only interaction.
- **FR-010**: System MUST include test coverage for new/changed behavior at an appropriate level (unit/integration/E2E).

### Key Entities *(include if feature involves data)*

- **Vault**: A configured secret store that can be queried for available keys.
- **Secret Key**: The identifier (name/path) used to reference a secret.
- **Environment**: A named context representing where secrets are used (e.g., dev/staging/prod) and any mapping rules applied to it.
- **Mapping**: The association between an environment and one or more secret keys (and optionally which vault they come from).
- **Management Action**: A user-initiated operation such as create, update, delete, map, or unmap.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can find a specific secret key via search in under 30 seconds for common use cases.
- **SC-002**: 90% of users can complete the “browse vault → filter → inspect metadata” flow without referring to documentation.
- **SC-003**: Zero secret values are displayed in the default browsing and search experience.
- **SC-004**: For a repository with 1,000 available keys, the TUI remains responsive during navigation and provides timely feedback during loads.

