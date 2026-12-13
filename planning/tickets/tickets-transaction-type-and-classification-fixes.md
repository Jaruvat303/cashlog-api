# Tickets: Transaction Type Editing, Category-Type Validation, Category Seed Expansion, and Owner-Alias Auto-Classification Fix

Breaks down `spec-transaction-type-and-classification-fixes.md` into 5 tracer-bullet tickets. Work the frontier: tickets 01, 02, 03, 05 have no blockers and can start immediately (in any order, even in parallel); ticket 04 starts once 03 is done.

### `01` — Fix owner-alias auto-classification (BR-1 root cause)

**Parent**: spec-transaction-type-and-classification-fixes.md — "Owner-alias / auto-classification fix"

**What to build**: Correct the silent misclassification of transfers and income. A slip where Jar is both sender and receiver is recognized as a Transfer; a slip where Jar is only the receiver is recognized as Income — verified locally against real slip images, not just unit tests.

**Acceptance criteria**:
- [ ] The hardcoded default owner-alias list in the config loader has the Thai-name typo corrected and its redundant case-variant entries removed.
- [ ] Local `.env` is set with the real, correct owner name aliases (Thai first name, Thai last name, English first name, English last name).
- [ ] A startup warning is logged when `OWNER_NAME_ALIASES` is not present in the environment, so a missing/malformed value is never silent again.
- [ ] Running the local server and submitting a real transfer slip (Jar as both sender and receiver) classifies as Transfer.
- [ ] Running the local server and submitting a real incoming-money slip (Jar as receiver only) classifies as Income.
- [ ] Existing BR-1 unit tests still pass; a test covering the corrected default alias list is added.

**Blocked by**: None — can start immediately.

**Note**: Setting `OWNER_NAME_ALIASES` on the actual Cloud Run dev/prod environments and CI/CD is a deploy step Jar performs separately after this ticket — not something verified through code, and not a blocker for closing this ticket.

---

### `02` — Expand category seed data

**Parent**: spec-transaction-type-and-classification-fixes.md — "Category seed expansion"

**What to build**: The category picker in the app offers the additional categories Jar actually needs, each with a correct icon and color from the moment it's seeded — no manual touch-up required.

**Acceptance criteria**:
- [ ] 12 new categories added to the seed data (9 expense: หนี้และผ่อนบัตรเครดิต, ภาษีและธรรมเนียมราชการ, ของขวัญและงานเลี้ยง, เลี้ยงดูบุตร/ครอบครัว, ลงทุน (หุ้น/กองทุน), หวยและการพนัน, จอดรถ/ทางด่วน/ค่าปรับ, ซ่อมบ้าน/เครื่องใช้ไฟฟ้า, ธรรมเนียมธนาคาร/โอนเงิน; 3 income: เงินคืนภาษี, ดอกเบี้ยเงินฝาก/พันธบัตร, ขายของมือสอง/เศษวัสดุ).
- [ ] Each new category has a Remix Icon `icon_key` and a `color_hex` that doesn't collide with an existing category's color.
- [ ] Existing category "เงินบริการและทำบุญ" renamed to "เงินบริจาคและทำบุญ".
- [ ] Seed runs without error on a fresh database; total category count increases by 12; no duplicate category names.

**Blocked by**: None — can start immediately.

---

### `03` — Global category-type validation

**Parent**: spec-transaction-type-and-classification-fixes.md — "Global category-type validation"

**What to build**: A transaction can never end up carrying a category whose type doesn't match its own — enforced everywhere a category gets attached, not just in the upcoming type-conversion flow.

**Acceptance criteria**:
- [ ] Creating a transaction with a `category_id` whose `Category.Type` doesn't match the transaction's `transaction_type` is rejected with a validation error.
- [ ] Updating a transaction's `category_id` (with `transaction_type` unchanged) to a category whose `Type` doesn't match is rejected the same way.
- [ ] Existing valid create/update flows (matching category type) are unaffected.
- [ ] Tests added at the `TransactionUsecase` seam (mocked repos, `usecase_test` package) covering both the create and update paths, matching the style of existing tests in `transaction_usecase_test.go`.

**Blocked by**: None — can start immediately. Is itself a prefactor that ticket 04 depends on.

---

### `04` — PATCH-based transaction type conversion

**Parent**: spec-transaction-type-and-classification-fixes.md — "Transaction type conversion via PATCH"; design recorded in ADR 0001.

**What to build**: Jar can fix a misclassified transaction in place — convert it between income, expense, and transfer via the existing `PATCH /transactions/:id`, without deleting and recreating it.

**Acceptance criteria**:
- [ ] `PATCH /transactions/:id` accepts an optional `transaction_type` field (`oneof=income expense transfer`).
- [ ] Converting to `transfer` without both `from_account_id` and `to_account_id` in the same request is rejected; nothing is persisted.
- [ ] Converting to `income`/`expense` without a usable `account_id` (new or already-compatible) in the same request is rejected.
- [ ] On a successful conversion, fields that don't belong to the new type are cleared automatically by the server (no explicit nulls required from the client): converting to `transfer` clears `account_id`/`category_id`; converting to `income`/`expense` clears `from_account_id`/`to_account_id`.
- [ ] A `category_id` supplied alongside a type conversion is checked against ticket 03's validation (type match enforced on the post-conversion type).
- [ ] All six directional pairs (income→expense, income→transfer, expense→income, expense→transfer, transfer→income, transfer→expense) covered by tests at the `TransactionUsecase` seam.
- [ ] Manually verified: converting a real saved expense to a transfer via the API leaves the transaction in a fully valid, complete state matching ADR 0001.

**Blocked by**: `03` — Global category-type validation (the conversion flow relies on this validation to keep the invariant when the category no longer matches after a type change).

---

### `05` — Category create/update API accepts icon and color

**Parent**: spec-transaction-type-and-classification-fixes.md — "Category create/update API — icon and color fields"

**What to build**: Creating or editing a category through the API lets Jar set its icon and color directly, instead of the field being silently dropped and the category ending up icon-less.

**Acceptance criteria**:
- [ ] `CreateCategoryInput` and `UpdateCategoryInput` accept optional `icon_key` and `color_hex` fields.
- [ ] Creating a category without `icon_key`/`color_hex` stores the defaults `"question-fill"` / `"#64748B"`.
- [ ] Creating or updating a category with a valid `icon_key`/`color_hex` stores exactly what was given.
- [ ] Updating a category without `icon_key`/`color_hex` leaves the existing stored values unchanged.
- [ ] A `color_hex` that isn't `#` followed by 6 hex digits is rejected on both create and update.
- [ ] Tests added at the `CategoryUsecase` seam (`category_usecase_test.go`, `usecase_test` + `testify/mock`) covering the default, override, unchanged-on-omit, and invalid-color cases.

**Blocked by**: None — can start immediately (independent of tickets 01–04; touches `CategoryUsecase`, not `TransactionUsecase`).
