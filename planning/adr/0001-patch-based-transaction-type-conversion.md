# PATCH-based transaction type conversion with global category-type validation

Context: `PATCH /transactions/:id` couldn't change `transaction_type` at all (out of scope per TASK-012), forcing users to delete and recreate a transaction just to fix a misclassified expense/income/transfer. While designing the fix we also found `category_id` was never validated against `Category.Type`, an existing gap that would surface immediately once type-switching landed.

Decision: Extend the existing `PATCH /transactions/:id` to accept `transaction_type` across all pairs (income↔expense↔transfer) in a single request, rather than a dedicated `/convert` endpoint. The request must supply, in the same call, every field the new type requires (e.g. `from_account_id`+`to_account_id` for transfer) — an incomplete request is rejected, not staged. Fields that don't belong to the new type are cleared automatically by the server; the client never needs to send explicit nulls. Also add `category.Type == transaction_type` validation globally, across Create and every Update path, not only the type-change path.

Considered options: a separate conversion endpoint (rejected — breaks from the single-PATCH pattern used everywhere else in this API); allowing the new type to persist with missing fields, filled in by a later PATCH, mirroring the nullable auto-scan pattern (rejected — that pattern exists because auto-scan genuinely doesn't have the data yet; a deliberate manual edit has no such excuse, and leaving a transfer with only one side is worse than briefly rejecting the request).

Consequences: `UpdateTransaction` validation now branches on the (old type, new type) pair instead of just the current type, which is a real jump in complexity versus the previous single-type validation.
