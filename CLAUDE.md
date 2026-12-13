# CLAUDE.md

Project-specific conventions for `cashlog-api`. Read this before making any change.

## What this is

Go backend (Clean Architecture: `delivery` / `usecase` / `domain` / `repository`) using the Fiber framework, with Gemini AI OCR for reading transaction slips. Module path: `github.com/Jaruvat303/cashlog`.

## Before changing a business rule

Check `planning/adr/` and `planning/specs/` first. If the rule you're about to touch is covered by an existing ADR, follow it — don't silently deviate. If you're implementing a ticket, check `planning/tickets/` for its acceptance criteria and blocking tickets.

## Commands

- Run locally: `docker-compose up` (requires `.env` — see below; also starts a Redis cache dependency)
- Run tests: `go test ./...`
- Build: `go build ./...`

## `.env` requirements

Copy from `.env.example` if present, or ask Jar for the values. At minimum needs a DB connection, `GOOGLE_APPLICATION_CREDENTIALS` (Gemini), and `OWNER_NAME_ALIASES` (JSON array of Jar's real name variants — required for BR-1 slip auto-classification to work at all; see `planning/adr/` for context if touching this).

## Testing conventions

- Test at the usecase seam: package `usecase_test` (external test package, not `usecase`), mocking repositories with `testify/mock`. See `internal/usecase/transaction_usecase_test.go` for the pattern.
- Test external behavior (inputs/outputs against mocked repos) — not internal implementation details.
- Pure business-rule functions (e.g. BR-1 classification) get their own direct unit tests without mocks — see `internal/usecase/transaction_classify_test.go`.

## Docs folder note

`docs/` is reserved for swagger auto-generation (`docs.go`, `swagger.json`, `swagger.yaml` via `swag init -o docs`) — do not hand-edit those three files, and do not put planning documents there. Planning documents (specs, ADRs, tickets) live in `planning/` instead:

```
planning/
├── adr/       — architecture decisions, one file per decision
├── specs/     — feature specs (PRDs)
└── tickets/   — tracer-bullet ticket breakdowns
```

## Language

Code, identifiers, and comments are English. Domain-facing strings (category names, error messages returned to the app) are Thai. Conversation with Jar is normally in Thai.
