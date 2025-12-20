# Quickstart

## Prereqs
- Go 1.24+
- Azure CLI logged in (default auth), or API key available for fallback

## Install
- Build single binary: `make build` (outputs `bin/evault`)
- Run CLI help: `./bin/evault --help`

## Commands (CLI-first)
- Scan: `./bin/evault scan --root . --output json`
- Report (human): `./bin/evault scan --root . --output table`
- Apply missing configs (dry-run default): `./bin/evault apply --root . --dry-run --output-json`
- Vaults: `./bin/evault vaults` (defaults to `--provider auto`)
- Map keys to secrets: `./bin/evault map --vault myvault --query API_KEY --threshold 0.5 --output-json` (defaults to `--provider auto`)
- Sync secrets locally: `./bin/evault sync --vault myvault --secret API_KEY --output-json` (defaults to `--provider auto`)

## TUI
- Launch guided mode: `./evault tui`
- TUI reuses CLI commands/flags; no divergent behavior.

## Safety defaults
- Dry-run enabled by default for write paths; confirmations required before writes.
- Backups created before mutation; restore available on failure.
- Secrets never printed; comparisons use in-memory hashes only.
