# Quickstart

## Prereqs
- Go 1.22+
- Azure CLI logged in (default auth), or API key available for fallback

## Install
- Build single binary: `go build -o evault ./src`
- Run CLI help: `./evault --help`

## Commands (CLI-first)
- Scan: `./evault scan --root . --format json`
- Report (human): `./evault scan --root . --output table`
- Apply missing configs: `./evault apply --plan plan.json --dry-run --backup`
- Vaults: `./evault vaults list`
- Search secrets: `./evault secrets search --vault myvault --query KEY --threshold 0.72`
- Map keys to secrets: `./evault map --root . --vault myvault --threshold 0.72`
- Sync secrets locally: `./evault sync --root . --vault myvault --dry-run`

## TUI
- Launch guided mode: `./evault tui`
- TUI reuses CLI commands/flags; no divergent behavior.

## Safety defaults
- Dry-run enabled by default for write paths; confirmations required before writes.
- Backups created before mutation; restore available on failure.
- Secrets never printed; comparisons use in-memory hashes only.
