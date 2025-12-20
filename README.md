# evault

Cross-platform Go CLI/TUI for config hygiene, apply, and secrets mapping.

## Quickstart
- Build: `go build -o evault ./src`
- Scan: `./evault scan --root . --output json`
- Apply (dry-run default): `./evault apply --root . --dry-run --output-json`
- Secrets: `./evault vaults` to list, `./evault map --vault mock-vault --query API_KEY --threshold 0.5 --output-json`, `./evault sync --vault mock-vault --secret API_KEY --output-json`

## Development
- Test: `go test ./...`
- Lint: `go vet ./...`
- Format: `gofmt -w ./src ./tests`
