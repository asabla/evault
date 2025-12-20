# Quickstart

## Prereqs
- Go 1.23+
- Azure CLI logged in (default auth), or API key available for fallback

## Install
- Build single binary: `go build -o evault ./src`
- Run CLI help: `./evault --help`

## Commands (CLI-first)
- Scan: `./evault scan --root . --output json`
- Report (human): `./evault scan --root . --output table`
- Apply missing configs (dry-run default): `./evault apply --root . --dry-run --output-json`
- Vaults: `./evault vaults`
- Map keys to secrets: `./evault map --vault myvault --query API_KEY --threshold 0.5 --output-json`
- Sync secrets locally: `./evault sync --vault myvault --secret API_KEY --output-json`

## TUI
- Launch guided mode: `./evault tui`
- TUI reuses CLI commands/flags; no divergent behavior.

## Safety defaults
- Dry-run enabled by default for write paths; confirmations required before writes.
- Backups created before mutation; restore available on failure.
- Secrets never printed; comparisons use in-memory hashes only.
