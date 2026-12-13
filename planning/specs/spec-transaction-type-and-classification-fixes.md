# Spec: Transaction Type Editing, Category-Type Validation, Category Seed Expansion, and Owner-Alias Auto-Classification Fix

## Problem Statement

Jar built a mobile app on top of `cashlog-api` and, after real usage, ran into four related problems:

1. The category list is too limited — several categories Jar actually spends/earns money in have no matching category to file transactions under.
2. Once a transaction is saved as an expense, there is no way to correct it to a transfer (or to any other type) — the only option is deleting and recreating it.
3. When Jar records a transfer between two of their own accounts, the slip is never auto-detected as a Transfer.
4. When Jar records a transaction where they are the receiver, the slip is never auto-detected as income — it always lands as an expense.

Investigation during this session traced issues 3 and 4 to a single root cause: `OWNER_NAME_ALIASES` was never configured on any environment (dev, prod, or CI/CD), so the classifier silently fell back to a hardcoded default alias list containing a typo in the Thai name, which never matches Jar's real name on any slip.

## Solution

- Expand the category seed data with 12 additional categories Jar actually needs, with matching icon/color, and fix a naming typo in an existing category.
- Extend `PATCH /transactions/:id` to allow changing `transaction_type` across any pair (income ↔ expense ↔ transfer) in a single request, with the server enforcing that the new type's required fields are present and clearing fields that no longer apply.
- Close a related, previously-unenforced gap: validate that a transaction's `category_id` always matches the transaction's own type.
- Fix the root cause of the auto-classification failures: set the real, correctly-spelled owner name aliases as an explicit environment variable, correct the typo in the built-in default, and add a startup warning so a missing/malformed `OWNER_NAME_ALIASES` is never silent again.

## User Stories

1. As the app owner, I want more expense/income categories available, so that I can file transactions accurately instead of forcing them into "Other."
2. As the app owner, I want newly seeded categories to have a correct icon and color from the start, so that the transaction list looks consistent without manual touch-up.
3. As the app owner, I want the existing "เงินบริการและทำบุญ" category renamed to "เงินบริจาคและทำบุญ", so that the name reflects what the category is actually for.
4. As the app owner, I want to change a saved transaction from expense to transfer, so that I can correct a misclassified transaction without deleting and re-entering it.
5. As the app owner, I want to change a saved transaction from transfer to expense or income, so that the same correction works in the other direction.
6. As the app owner, I want to change a saved transaction between income and expense, so that a simple miscategorization doesn't require a full re-entry either.
7. As the app owner, when I convert a transaction to transfer, I want to be required to supply both `from_account_id` and `to_account_id` in the same request, so that a transfer is never left half-specified.
8. As the app owner, when I convert a transaction to income or expense, I want to be required to supply `account_id` in the same request if it isn't already compatible with the new type, so that the transaction is never left without an account.
9. As the app owner, when I convert a transaction's type, I want fields that no longer apply to the new type (e.g. `category_id` and `account_id` when converting to transfer) cleared automatically, so that I don't have to remember to null them out myself.
10. As the app owner, if I try to convert a transaction's type without supplying the fields the new type needs, I want the request rejected with a clear validation error, so that I find out immediately instead of ending up with inconsistent data.
11. As the app owner, I want the server to reject any `category_id` whose `Category.Type` doesn't match the transaction's own type, on both create and update, so that a category mismatch can never happen even outside the type-conversion flow.
12. As the app owner, I want my real name (Thai and English, first and last name) set as `OWNER_NAME_ALIASES`, so that BR-1 can actually recognize me as sender or receiver on a slip.
13. As the app owner, I want a transaction where I am both sender and receiver auto-classified as a transfer, so that I don't have to manually fix every single transfer.
14. As the app owner, I want a transaction where I am the receiver (and the sender is someone else) auto-classified as income, so that money coming in is never miscategorized as an expense.
15. As the app owner, I want the built-in default owner-alias list's Thai-name typo fixed, so that even an unconfigured environment doesn't silently fail to match my real name.
16. As the app owner, I want a warning logged at startup if `OWNER_NAME_ALIASES` is not explicitly set, so that a missing configuration is visible immediately instead of causing a silent, hard-to-diagnose misclassification.
17. As a developer maintaining this codebase, I want the type-conversion validation rules documented as an ADR, so that the complexity added to `UpdateTransaction` is understood in context rather than looking like accidental complexity.
18. As the app owner, I want to set a category's icon and color when I create or edit it through the API, so that a category I add myself doesn't end up with a blank/placeholder icon like the ones I hit before switching to editing the seed data directly.
19. As the app owner, if I create or edit a category without specifying an icon or color, I want it to fall back to a sensible default (matching the existing "ไม่ระบุประเภท" placeholder) rather than being left empty, so the category list never shows a broken-looking entry.
20. As the app owner, I want an invalid color value (not a real hex color) rejected when creating or editing a category, so I find out immediately instead of seeing a broken swatch in the app later.

## Implementation Decisions

### 1. Category seed expansion

- Add 12 new rows to the category seed data (`init_categories.sql`), split 9 expense / 3 income, each with a Remix Icon `icon_key` (`-fill` suffix, consistent with the existing 30 seeded categories) and a `color_hex` that doesn't collide with existing entries:
  - Expense: หนี้และผ่อนบัตรเครดิต, ภาษีและธรรมเนียมราชการ, ของขวัญและงานเลี้ยง, เลี้ยงดูบุตร/ครอบครัว, ลงทุน (หุ้น/กองทุน), หวยและการพนัน, จอดรถ/ทางด่วน/ค่าปรับ, ซ่อมบ้าน/เครื่องใช้ไฟฟ้า, ธรรมเนียมธนาคาร/โอนเงิน
  - Income: เงินคืนภาษี, ดอกเบี้ยเงินฝาก/พันธบัตร, ขายของมือสอง/เศษวัสดุ
- Rename the existing category "เงินบริการและทำบุญ" to "เงินบริจาคและทำบุญ" (typo fix — confirmed by Jar).
- Out of scope for this pass: exposing `icon_key`/`color_hex` on `CreateCategoryInput`/`UpdateCategoryInput` (deferred — see Out of Scope).

### 2. Transaction type conversion via PATCH

- Extend the existing `PATCH /transactions/:id` request/`UpdateTransactionParam` with an optional `transaction_type` field (`oneof=income expense transfer`), rather than adding a separate endpoint.
- When `transaction_type` is present and differs from the transaction's current type, the request must also include, in the same call, every field the new type requires:
  - New type `transfer`: `from_account_id` and `to_account_id` both required in the request.
  - New type `income` or `expense`: `account_id` required in the request unless the transaction already carries a compatible `account_id` from before the conversion.
  - Missing required fields for the new type → reject with a validation error; nothing is persisted.
- Fields that don't belong to the new type are cleared by the server automatically (set to `nil`) — the client never needs to send explicit nulls:
  - Converting to `transfer` clears `account_id` and `category_id`.
  - Converting to `income`/`expense` clears `from_account_id` and `to_account_id`.
- This is documented as ADR 0001 (`docs/adr/0001-patch-based-transaction-type-conversion.md`), since it's a real, hard-to-reverse trade-off versus a dedicated conversion endpoint or a staged/partial-update approach.

### 3. Global category-type validation

- Add validation, applied on every path that sets `CategoryID` (both `CreateTransaction` and `UpdateTransaction`, not only the type-conversion path introduced above): if `category_id` is provided, the referenced `Category.Type` must equal the transaction's own `transaction_type` (after any conversion in the same request). Mismatch → validation error, request rejected.
- This closes a previously-unenforced gap that predates this spec (categories of the wrong type could already be attached silently) and is now load-bearing for the type-conversion feature above.

### 4. Owner-alias / auto-classification fix

- Set `OWNER_NAME_ALIASES=["จารุวัฒน์","สีหิน","Jaruvat","Seehin"]` explicitly in every environment's configuration (dev, prod, and CI/CD pipeline — currently set nowhere).
- Fix the hardcoded default fallback in `cmd/config/config.go` from `["jaruvat", "JARUVAT", "Jaruvat", "จารุุวัฒน์"]` (typo, redundant case variants — matching is already case-insensitive) to `["jaruvat", "Jaruvat", "จารุวัฒน์"]`.
- Add a startup warning log (via the stdlib `log` package already imported in `config.go`, since this runs before the zap logger is constructed) when `OWNER_NAME_ALIASES` is not present in the environment, so the fallback-to-default case is never silent again.
- No change needed to the BR-1 matching logic itself (`transaction_classify.go`) — Jar confirmed their real name is never masked on any slip, so substring matching against the corrected alias list is sufficient.

### 5. Category create/update API — icon and color fields

- Add `icon_key` (string) and `color_hex` (string) to `CreateCategoryInput` and `UpdateCategoryInput` — both optional, matching the existing DTO style (`name`/`type` stay required as before).
- If `icon_key` is omitted on create, default to `"question-fill"`; if `color_hex` is omitted on create, default to `"#64748B"` — the same icon/color already used by the seeded "ไม่ระบุประเภท" category, so an under-specified category still looks intentional rather than broken. On update, omitting either field leaves the existing stored value unchanged (consistent with how `UpdateCategoryInput` already treats other optional fields).
- Validate `color_hex` against a hex-color pattern (`#` followed by 6 hex digits) on both create and update; reject with a validation error otherwise. `icon_key` is accepted as any non-empty string — validating it against the actual Remix Icon set is out of scope (see Out of Scope).
- This reopens a decision this spec previously deferred (see the original Out of Scope note in the Further Notes section below) — Jar's workflow has since covered the immediate need through direct seed edits, but wants the API itself to stop producing icon-less/color-less categories going forward for any category created ad hoc.

## Testing Decisions

Tests should exercise external behavior (usecase inputs/outputs against mocked repositories), not internal implementation details — matching the existing style in this codebase.

- **`TransactionUsecase.UpdateTransaction`** (seam: `internal/usecase/transaction_usecase_test.go`, package `usecase_test`, `testify/mock` against the repo interfaces — same pattern as the existing `TestFetchTransactions` and neighboring tests):
  - Every (old type → new type) pair converts successfully when all required fields for the new type are supplied.
  - Converting to `transfer` without `from_account_id`/`to_account_id` is rejected.
  - Converting to `income`/`expense` without a usable `account_id` is rejected.
  - Fields that don't belong to the new type end up `nil` after a successful conversion (e.g. `category_id` is nil after converting to `transfer`).
  - A `category_id` whose `Category.Type` doesn't match the (possibly just-converted) transaction type is rejected, on both `CreateTransaction` and `UpdateTransaction`.
- **`config.LoadConfig`** (new seam, no prior test file — first test for this package):
  - `OWNER_NAME_ALIASES` set to valid JSON is parsed into `OwnerNameAliases` as-is.
  - `OWNER_NAME_ALIASES` unset falls back to the corrected default list (verify the Thai name is spelled correctly, not the old typo).
  - `OWNER_NAME_ALIASES` set to malformed JSON also falls back to the default (existing behavior — keep covered).
- **BR-1 classification** (`transaction_classify_test.go`, already has a passing case for the correctly-spelled Thai name) — no new logic to test here; existing tests continue to cover this.
- **Category seed data** — not unit-tested as logic. Verify manually after deploying: seed runs without SQL error, row count increases by 12, no duplicate `name`, every new row has a non-empty `icon_key`/`color_hex`.
- **`CategoryUsecase.CreateCategory` / `UpdateCategory`** (seam: existing `internal/usecase/category_usecase_test.go`, same `usecase_test` + `testify/mock` pattern):
  - Create without `icon_key`/`color_hex` stores the defaults (`"question-fill"` / `"#64748B"`).
  - Create/update with a valid `icon_key`/`color_hex` stores exactly what was given.
  - Create/update with a malformed `color_hex` (missing `#`, wrong length, non-hex characters) is rejected.
  - Update omitting `icon_key`/`color_hex` leaves the stored values unchanged.

## Out of Scope

- Validating `icon_key` against the actual Remix Icon set — accepted as a plain non-empty string; a typo'd icon name simply renders as a missing icon in the app rather than being caught server-side.
- Any change to the BR-1 matching algorithm itself (e.g. handling bank-masked names) — not needed, since Jar's real name is never masked on their slips.
- A UI/screen for adding categories in the Flutter app — already exists; not part of this spec.

## Further Notes

- The typo fix in the default `OWNER_NAME_ALIASES` fallback and the startup warning log are low-risk, easily-reversed changes and were not written up as an ADR — only the transaction-type-conversion design was, per ADR 0001.
- `docs/adr/0001-patch-based-transaction-type-conversion.md` and updated `CONTEXT.md` entries (**Owner Alias**, **Transfer**) were already written during the interview session that produced this spec.
