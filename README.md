# evault

Cross-platform Go 1.23 CLI/TUI for scanning config files, planning/applying safe changes, and mapping secrets to cloud vaults.

## What it does
- Scans project roots to find drift and unsafe config patterns.
- Generates apply plans and runs them in dry-run or write modes.
- Lists, maps, and syncs secrets with supported vault backends (e.g., Azure Key Vault).

## Install / Build
- Prereq: Go 1.23.
- Build binary: `go build -o evault ./src`.
- Quick smoke run: `scripts/quickstart.sh` (builds, scans, applies, maps, syncs against examples).
- Run without installing: `go run ./src/cli/main.go <command> [flags]`.

## Usage
- Scan: `./evault scan --root . --output json`.
- Apply (dry-run default): `./evault apply --root . --dry-run --output-json` (drop `--dry-run` to write changes).
- Secrets: `./evault vaults`; `./evault map --vault mock-vault --query API_KEY --threshold 0.5 --output-json`; `./evault sync --vault mock-vault --secret API_KEY --output-json`.

## Development
- Format: `gofmt -w ./src ./tests` (keep std/third-party/internal imports grouped).
- Lint: `go vet ./...` (or `scripts/lint.sh`).
- Test all: `go test ./...`.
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
