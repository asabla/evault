# evault

Cross-platform Go CLI/TUI for config hygiene, apply, and secrets mapping.

## Quickstart
- Build: `go build -o evault ./src`
- Scan: `./evault scan --root . --output json`
- Apply (dry-run default): `./evault apply --dry-run`
- Secrets (stubs): `./evault vaults`

## Development
- Test: `go test ./...`
- Lint: `go vet ./...`
- Format: `gofmt -w ./src ./tests`
