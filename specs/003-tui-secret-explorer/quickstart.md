# Quickstart: TUI Secret Explorer

This feature adds a multi-mode terminal UI for exploring local configuration files and remote vault keys.

## Prerequisites

- Go 1.24
- A configured secret provider (see spec `002-vault-provider-selection`):
  - Azure Key Vault via Azure CLI login, or
  - Vault via `VAULT_ADDR` + token env vars, or
  - Mock provider for development/testing.

## Run

Build:

- `make build`

Run TUI:

- Remote mode (mock provider): `go run ./src/cli/main.go tui --mode remote --provider mock`
- Local mode: `go run ./src/cli/main.go tui --mode local --root . --provider mock`

Non-interactive smoke run (CI-friendly):

- `go run ./src/cli/main.go tui --provider mock --smoke`

## Intended TUI modes (spec 003)

### Remote mode (vault explorer)

- Browse vaults for the selected provider
- Search for keys/secrets and display which vault they belong to
- Support “all vaults” scope that aggregates results and preserves vault attribution

### Local mode (config explorer)

- Discover supported configuration files under the current directory
- Search keys across a file or across local scope
- Preview configuration safely (keys + value states only; no secret values)

## Safety notes

- Secret values must never be displayed by default.
- Any write/destructive action must be opt-in with `--enable-writes` and explicit confirmation.
- Write operations need a secret value source. For TUI put/update, set `EVAULT_TUI_PUT_VALUE` before pressing `p`.

## Tests

- All tests: `go test ./...`
- Unit only: `go test ./tests/unit -run TestName`
- E2E only: `go test ./tests/e2e -run TestName`
