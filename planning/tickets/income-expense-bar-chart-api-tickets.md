# Tickets: Income vs Expense Trend API (backend)

Builds `GET /api/v1/transactions/trend` for the monthly/yearly income-vs-expense bar chart. Spec: planning/specs/income-expense-bar-chart-api.md

Sliced by layer (backend first, then app) per Jar's choice in the grill session. The app's tickets live in the cashlog-app repo; its data-layer ticket is blocked by B2 being on dev.

Work the frontier: B1 → B2.

---

### B1 — Index `transaction_date` and share the Bangkok period helper

**Parent**: planning/specs/income-expense-bar-chart-api.md

**What to build**: A prefactor with no API change. The transactions table gains an index on `transaction_date`, and the logic that turns (year, month) into a Bangkok-local `[start, end)` range moves into one shared helper that `CalculateSummary` now uses. Summary responses stay byte-for-byte the same.

**Acceptance criteria**:
- [ ] GORM `index` tag on `TransactionDate`; AutoMigrate creates the index on dev (confirm in Supabase that the index exists)
- [ ] Shared period helper exists and `CalculateSummary` uses it; no other place computes month boundaries
- [ ] Helper tests: 00:30 on the 1st (Bangkok) and 23:30 on the last day both fall in that month; Dec → Jan rollover is correct
- [ ] All existing `CalculateSummary` tests pass unchanged
- [ ] `GET /transactions/summary` on dev returns the same totals as before the change for the current month

**Blocked by**: None — can start immediately.

---

### B2 — Trend endpoint for month and year modes

**Parent**: planning/specs/income-expense-bar-chart-api.md

**What to build**: `GET /api/v1/transactions/trend?granularity=month|year&year=` returns chart-ready buckets. Month mode gives 12 zero-filled buckets for the year; year mode gives one bucket per year from the first transaction year to now (max 10). Transfers excluded, `net` included, no cache, deployed on dev and documented in swagger.

**Acceptance criteria**:
- [ ] `TransactionRepository` port has the aggregate-by-period and first-transaction-year methods; the Postgres implementation filters with a sargable `transaction_date` range and groups by the truncated Bangkok local time
- [ ] `TransactionUseCase.GetTrend` implemented; no new usecase introduced
- [ ] Response matches the contract: `granularity`, `year` (null in year mode), `buckets[]` with `year`, `month` (null in year mode), `total_income`, `total_expense`, `net`; ascending order; wrapped in `SuccessResponseDTO` via `response.OK`
- [ ] Defaults: `granularity=month`, `year` = current Bangkok year
- [ ] Invalid `granularity` or `year` outside 2000 to (current + 1) → 400 with field-level errors via `GlobalErrorHandler`
- [ ] Month mode always returns exactly 12 buckets, including future months as zero
- [ ] Year mode starts at the first transaction year, is capped at 10 years, and returns one zero bucket for the current year on an empty DB
- [ ] Transfers do not affect any total; `transaction_type` is compared using the domain's lowercase constants
- [ ] Usecase tests cover all the cases above using a fake repository port
- [ ] Swagger annotations added and swagger regenerated (docs/ not hand-edited)
- [ ] Verified on dev: a transaction near a month boundary lands in the right bucket, and the current month's trend totals equal the summary endpoint's totals

**Blocked by**: B1 — Index `transaction_date` and share the Bangkok period helper
