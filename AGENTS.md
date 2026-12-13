# AGENTS.md — CashLog API (Antigravity & Obsidian Integration)

## 1. Codebase & Architecture Rules (Mandatory)
- **Primary Technical Context**: Always read and follow `CLAUDE.md` and `CONTEXT.md` in this repository root before designing, editing, or testing code. Before changing any business rule, inspect `planning/adr/` and `planning/specs/` first — do not silently deviate from settled ADRs (e.g., ADR-0001).
- **Quick Non-Negotiables** (details in `CLAUDE.md` and `CONTEXT.md`):
  - **Architecture**: Go (`1.25.0`) + Fiber v2 Clean Architecture (`delivery/http` → `usecase` → `domain` → `repository/{postgres,redis}` + `infrastructure/gemini`). Module: `github.com/Jaruvat303/cashlog`.
  - **Testing & CI**: Test at the usecase seam in an external test package (`package usecase_test`) mocking repositories with `testify/mock`; write direct unit tests for pure business rules (e.g., BR-1). Run `go build ./...` and `go test -v -race ./...` (CI also enforces `golangci-lint`).
  - **Docs & Planning Separation**: Never hand-edit `docs/` (`docs.go`, `swagger.json`, `swagger.yaml` — regenerate via `swag init -o docs`). Keep specs, ADRs, and tickets strictly inside `planning/{adr,specs,tickets}/`.
  - **Language & Domain Terms**: Code, identifiers, and comments in English; domain-facing strings (category names, API error messages) in Thai. Use `Owner Alias` and `Transfer` per `CONTEXT.md`.
  - **Auth, Rate Limits & Client Contract**: Keep `X-API-Key` middleware scoped to `/api/v1` (never block `/health`, `/metrics`, `/swagger`). Preserve rate limits (`60 req/60s` general, `10 req/60s` for `/upload-slip`) and never commit `.env` or `google-credentials.json`. Flag any response DTO or `error_code` change that impacts the Flutter client (`cashlog`).
  - **Deployments**: Pushing to `develop` triggers Cloud Run `development` deploy; pushing to `main` triggers `production` deploy.

## 2. Obsidian Second Brain Sync (`JarBrain`)
This project is tracked in the user's Obsidian vault **`JarBrain`** (`/Users/jarovat/SecondBrain/JarBrain`).
Always follow `/Users/jarovat/SecondBrain/JarBrain/99_System/System_Context.md` (8-field YAML frontmatter, MOC-First discovery, strict `04_Archive/` exclusion).

- **Project Hub**: `/Users/jarovat/SecondBrain/JarBrain/01_Projects/Project_Cashlog_API.md`
- **Related Mobile Project Hub**: `/Users/jarovat/SecondBrain/JarBrain/01_Projects/Project_Cashlog.md`
- **Domain MOC**: `/Users/jarovat/SecondBrain/JarBrain/90_MOCs/MOC_Tech.md`

### Separation of Concerns
- **Keep in this Repo**: Source code, `CLAUDE.md`, `CONTEXT.md`, `planning/{adr,specs,tickets}/`, Swagger `docs/`, and git history.
- **Keep in Obsidian (`JarBrain`)**: High-level roadmap/milestones, session progress summaries, architectural/product Decision Log, cross-repo coordination with `Project_Cashlog`, and reusable engineering lessons (`03_Resources/`).

### Sync Workflow
1. **When resuming or planning work**: Read `01_Projects/Project_Cashlog_API.md` (alongside `CLAUDE.md`, `CONTEXT.md`, and `git status`/`git log`) to restore current milestones, open items, and recent decisions.
2. **After completing a feature, major fix, ADR, or work session**: Offer to update (or update when requested) `01_Projects/Project_Cashlog_API.md`:
   - Check off completed items or add new tasks under **Milestones & Action Items**.
   - Append a concise row to **Session & Progress Log** (date, summary, commit hash/PR/notes).
   - Record significant technical/product choices in **Decision Log** with rationale (mirroring major ADRs at a high level).
   - Update `updated` to today's date (`YYYY-MM-DD`) and refresh `summary` if the project focus changed.
3. **Reusable Knowledge Extraction**: When a non-obvious technical lesson is discovered (e.g., Go Clean Architecture, GORM/Postgres indexing, Redis cache invalidation, Fiber middleware, Gemini OCR patterns), offer to save it as an atomic note in `03_Resources/` using `99_System/Templates/Template_Atomic.md` and link it from both `Project_Cashlog_API.md` and `MOC_Tech.md`.
