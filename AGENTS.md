# evault Agent Guide (root scope)

- Build: `make build`; quick smoke: `make smoke`.
- Format: `gofmt -w ./src ./tests`; keep goimports-style grouping (std, third-party, internal).
- Lint: `go vet ./...`; tidy deps with `go mod tidy` when needed.
- Tests (all): `go test ./...`.
- Single package test: `go test ./tests/unit -run TestName` (adjust package path as needed).
- E2E focus: `go test ./tests/e2e -run TestName`.
- CLI build+run: `go run ./src/cli/main.go` or built binary commands from README.
- Target Go 1.24; prefer stdlib over extra deps.
- Naming: Go conventions; exported identifiers need doc comments; interfaces end with -er when meaningful.
- Types: keep interfaces small and consumer-owned; prefer concrete types internally.
- Errors: return errors, avoid panics; wrap with `fmt.Errorf("context: %w", err)`; propagate `context.Context` for I/O/remote calls.
- Logging/UX: Cobra commands under `src/cli`; keep user-facing errors clear and lowercased without punctuation; avoid noisy logs in libraries.
- Concurrency: guard shared state; prefer channels over shared locks; be mindful of goroutine leaks.
- Testing: table-driven tests where practical; seed fixtures under `tests/fixtures`.
- Config/state: loaders live in `src/core` and `src/models`; keep config defaults centralized.
- No Cursor/Copilot rules present; this file is authoritative for agents.
- Keep changes minimal and in scope; do not add copyright headers.
- Update documentation near code when behavior changes.
- Follow Go fmt ordering; avoid unused code and one-letter names beyond loops.
- Scope: applies to entire repository unless overridden by nested AGENTS.

## Active Technologies
- Go 1.24 + Cobra (CLI), existing Azure SDK dependencies, HashiCorp Vault Go API client (for Vault integration) (002-vault-provider-selection)
- Repo-local mapping metadata store (no secret values); local filesystem for config files and backups (002-vault-provider-selection)
- Go 1.24 (`go.mod`) + Cobra (CLI), stdlib; providers: Azure SDK + HashiCorp Vault client (`go.mod`) (003-tui-secret-explorer)
- Local filesystem (config files + mapping metadata store); remote providers via `src/core/provider` (003-tui-secret-explorer)

## Recent Changes
- 002-vault-provider-selection: Added Go 1.24 + Cobra (CLI), existing Azure SDK dependencies, HashiCorp Vault Go API client (for Vault integration)
