<!--
Sync Impact Report
- Version change: UNSET → 1.0.0
- Modified principles: none (initial creation)
- Added sections: Core Principles, Architecture & Integrations, Workflow & Safety, Governance
- Removed sections: none
- Templates requiring updates: ✅ .specify/templates/plan-template.md, ✅ .specify/templates/tasks-template.md, ✅ .specify/templates/spec-template.md
- Follow-up TODOs: TODO(RATIFICATION_DATE): original adoption date unknown
-->

# evault Constitution

## Core Principles

### I. Code Quality & Maintainability
MUST keep implementations small, readable, and modular; enforce clear contracts and
separation of concerns; require documentation for public surfaces; prevent one-off
hacks by preferring reusable libraries; refactor opportunistically to reduce debt.
Rationale: maintainable code enables safe iteration and reliable automation.

### II. CLI-First UX with Optional TUI
All capabilities MUST be invocable via CLI with consistent flags, stdin/stdout
behavior, and machine/human-readable output modes; provide an optional TUI only as
an additive layer for interactive workflows without diverging behavior. Rationale:
CLI-first guarantees scriptability and deterministic automation while supporting
interactive convenience.

### III. Comprehensive Automated Testing (Unit/Integration/E2E)
Every change MUST include automated unit, integration, and end-to-end coverage for
new or altered behavior; tests run headless and deterministically; failures block
release. Rationale: full-layer testing prevents regressions and validates contracts
across boundaries.

### IV. Performance & Deterministic Output at Scale
Operations MUST sustain large repositories with predictable latency and memory
bounds; outputs MUST be deterministic given identical inputs; capture performance
budgets and assert them in tests when feasible. Rationale: reproducibility and
scalability keep automation trustworthy.

### V. Non-Destructive & Secret-Safe Operations
Default to dry-run and explicit confirmations before writes; when writing, create
backups or reversible plans; never print secret values—always redact and compare
via hashes only; default Azure authentication uses Azure CLI login, with API key
support as a non-default fallback; design integrations behind provider interfaces
so core logic is not coupled to Azure. Rationale: safety and secrecy are mandatory
for user trust and compliance.

## Architecture & Integrations

- Provider interface abstraction MUST isolate secret/config backends to prevent
  Azure coupling; new providers can be added without core changes.
- Default authentication path is Azure CLI session; API key flows are opt-in and
  must respect the same secret-safety rules.
- CLI/TUI layers MUST share commands and flags to avoid diverging behavior.
- Performance expectations and deterministic output requirements MUST be captured
  as explicit acceptance criteria for features touching large repositories.

## Workflow & Safety

- Dry-run is the default for any operation that mutates state; confirmations are
  required before committing changes; backups or rollback artifacts MUST be
  produced for write paths.
- Test discipline: unit, integration, and E2E suites MUST be authored or updated
  alongside feature work; tests MUST cover CLI-first and TUI parity where TUI
  exists.
- Secret handling: redact outputs by default, never log secrets, and allow only
  hash-based comparisons during validations.
- Performance and determinism checks MUST gate releases when features affect
  repository-scale operations.

## Governance

- Constitution compliance is a required review gate for every change; reviewers
  MUST verify CLI-first parity, testing completeness, non-destructive behavior,
  performance budgets, and secret-safety adherence.
- Amendments: propose via PR with a Sync Impact Report, update dependent
  templates, and record version/date changes; approvals require explicit
  acknowledgment of governance impacts.
- Versioning: MAJOR for removals or incompatible policy changes; MINOR for new
  principles or material expansions; PATCH for clarifications without semantic
  change.
- Reviews and audits: run periodic audits to ensure dry-run defaults, secret
  redaction, performance assertions, and provider abstractions remain intact.

**Version**: 1.0.0 | **Ratified**: TODO(RATIFICATION_DATE): original adoption date unknown | **Last Amended**: 2025-12-20
