# evault

Cross-platform Go 1.24 CLI/TUI for scanning config files, planning/applying safe changes, and mapping secrets to cloud vaults.

## What it does
- Scans project roots to find drift and unsafe config patterns.
- Generates apply plans and runs them in dry-run or write modes.
- Lists, maps, and syncs secrets with supported vault backends (e.g., Azure Key Vault, HashiCorp Vault).

## Install / Build
- Prereq: Go 1.24.
- Build binary: `make build` (outputs `bin/evault`).
- Quick smoke run: `make smoke` (builds, scans, applies, maps, syncs against examples without requiring Azure).
- Run without installing: `go run ./src/cli/main.go <command> [flags]`.
- Script wrapper (optional): `scripts/quickstart.sh` (runs `make smoke`).

## Usage

### Vault provider selection
- Default provider selection is `--provider auto`.
- Supported providers: `azure`, `vault`, `mock`.
- If multiple providers are available in `auto` mode, the CLI prompts for a selection in interactive runs; in non-interactive runs it fails with an actionable error.
- Test/debug: set `EVAULT_DISABLE_MOCK=1` to exclude the mock provider from auto-detection (useful to exercise the "no providers available" path).

**HashiCorp Vault env vars**
- Required: `VAULT_ADDR`
- Auth: `VAULT_TOKEN` (or `VAULT_ROLE_ID` + `VAULT_SECRET_ID`)
- Optional: `VAULT_NAMESPACE`

- Scan: `./bin/evault scan --root . --output json`.
- Apply (dry-run default): `./bin/evault apply --root . --dry-run --output-json` (drop `--dry-run` to write changes).
- Providers: `./bin/evault providers --output-json`.
- Secrets (defaults to `--provider auto`): `./bin/evault vaults`; `./bin/evault map --vault myvault --query API_KEY --threshold 0.5 --output-json`; `./bin/evault sync --vault myvault --secret API_KEY --output-json`.

## Development
- Format: `make fmt`.
- Lint: `make lint`.
- Test all: `make test`.
- Single test/package: `go test ./tests/unit -run TestName` (adjust path/name as needed).
- E2E focus: `go test ./tests/e2e -run TestName`.
- Tidy deps when adding imports: `go mod tidy`.

## Debugging tips
- Run commands with `-v` (e.g., `go test -v ./src/...`) to see verbose output.
- Use `go run ./src/cli/main.go ...` for faster iterate/debug loops without rebuilding.
- Logs and user-facing errors are designed to be clear and lowercase; inspect CLI output first before digging deeper.

## Repo layout
- `src/` CLI, TUI, and core logic.
- `tests/` unit, integration, and e2e coverage; fixtures in `tests/fixtures`.
