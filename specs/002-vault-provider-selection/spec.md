# Feature Specification: Vault Provider Selection

**Feature Branch**: `002-vault-provider-selection`  
**Created**: 2025-12-20  
**Status**: Draft  
**Input**: User description: "We're going to extend the amount of supported vault providers. Where the default should be auto (where it detects all currently configured) and prompts the user which one to use. Or being able to specify which one to use."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Auto-detect and prompt for provider (Priority: P1)

As a user running the tool, I want the tool to detect which vault providers are available in my environment and ask me which one to use, so I can run the workflow without needing to know provider details upfront.

**Why this priority**: This is the default behavior and removes setup friction for most users.

**Independent Test**: Can be fully tested by running a read-only command in an environment where more than one provider is available, and verifying that the tool prompts and proceeds using the selected provider.

**Acceptance Scenarios**:

1. **Given** more than one provider is available, **When** I start a command that requires a vault provider without specifying one, **Then** I am prompted to select a provider before the command proceeds.
2. **Given** exactly one provider is available, **When** I start a command that requires a vault provider without specifying one, **Then** the tool uses that provider without prompting.
3. **Given** no providers are available, **When** I start a command that requires a vault provider, **Then** the tool stops with a clear error that includes how to make a provider available.

---

### User Story 2 - Explicitly select provider (Priority: P2)

As a user, I want to explicitly choose which provider to use for a command, so I can run reliably in automation and avoid interactive prompts.

**Why this priority**: Automation and repeatability require a non-interactive selection mechanism.

**Independent Test**: Can be fully tested by running the same command twice with an explicit provider selection and verifying there is no prompt and the same provider is used.

**Acceptance Scenarios**:

1. **Given** a provider selection is supplied, **When** I run a command that requires a vault provider, **Then** the tool does not prompt for provider selection.
2. **Given** a provider selection is supplied but that provider is not available, **When** I run a command, **Then** the tool stops with a clear error describing the mismatch.

---

### User Story 3 - Understand detected providers (Priority: P3)

As a user, I want to see which providers the tool can detect and why, so I can troubleshoot configuration issues.

**Why this priority**: Visibility reduces trial-and-error and support burden.

**Independent Test**: Can be tested by running a provider discovery view and observing that detected providers and actionable next steps are presented.

**Acceptance Scenarios**:

1. **Given** provider detection runs, **When** I request provider discovery output, **Then** I see a list of detected providers and any relevant warnings for providers that were considered but not usable.

---

### Edge Cases

- Provider detection reports multiple candidates that effectively refer to the same account/tenant; user should not be presented with confusing duplicates.
- A provider is available but lacks permissions; selection should fail fast with a clear message indicating the operation could not be authorized.
- User cancels an interactive provider prompt; the command should terminate without making changes.
- Non-interactive environments (for example, automation jobs); the tool must not attempt to prompt and must fail with an actionable error unless an explicit selection is provided.

## Requirements *(mandatory)*

### Assumptions

- The tool may support multiple vault providers over time, and different users may have different providers configured.
- The default behavior is "auto" selection, intended to work without additional flags in many cases.
- A provider is considered "available" when it can perform a minimal, read-only check under the current environment and configuration.

### Scope & Dependencies

- In scope: choosing a provider for runs, showing what providers are available, and producing clear errors when no provider can be used.
- Out of scope: changing how a specific provider authenticates, stores data, or retrieves secrets beyond what is required to determine availability.
- Dependency: at least two provider types exist or can be simulated for demonstration and testing (for example, a real provider and a test provider).

### Functional Requirements

- **FR-001**: The system MUST support selecting a vault provider explicitly for a command.
- **FR-002**: The system MUST support an "auto" default mode that chooses a provider based on what is available.
- **FR-003**: In "auto" mode, if multiple providers are available, the system MUST prompt the user to select one before proceeding.
- **FR-004**: In "auto" mode, if exactly one provider is available, the system MUST proceed without prompting.
- **FR-005**: In "auto" mode, if no providers are available, the system MUST terminate with a clear, actionable error.
- **FR-006**: The system MUST provide a way to view which providers are detected and which are unavailable, including actionable guidance for unavailable providers.
- **FR-007**: The system MUST allow commands to run without interactive prompts when a provider is explicitly selected.
- **FR-008**: When an explicitly selected provider is unavailable, the system MUST fail fast before performing provider-dependent work.
- **FR-009**: Provider selection behavior MUST be consistent across all commands that require a vault provider.
- **FR-010**: The system MUST not reveal secrets as part of provider detection, selection, or error reporting.
- **FR-011**: Provider selection MUST not change existing behavior when only one provider exists and the user does not request selection.
- **FR-012**: The system MUST support demonstrating the feature with at least two provider types, including a test-friendly provider.

### Key Entities *(include if feature involves data)*

- **Vault Provider**: A pluggable backend capable of listing vaults and retrieving secrets.
- **Provider Selection**: The user’s chosen provider for a given command invocation (either explicit or through auto-detection).
- **Provider Availability**: A determination of whether a provider is usable under current configuration and permissions.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: When multiple providers are available, users can select a provider and start an operation in under 30 seconds.
- **SC-002**: When an explicit provider is supplied, commands run without interactive prompts 100% of the time.
- **SC-003**: In environments with zero available providers, users receive an actionable error message within 5 seconds.
- **SC-004**: In usability testing, at least 90% of users can correctly identify which provider they are using (or why none are available) on the first attempt.
