# CA-910 — Calc Core: AddBy2 Helper

Added `AddBy2(n int)` to `calc.go` so callers can increment a value by 2 without spelling out the offset at each call site.

## Files Changed

- `calc.go`
  - `AddBy2`: returns `n + 2`
- `calc_test.go`
  - `TestAddBy2`: covers positive, zero, and negative inputs

## Scope

Add a small arithmetic helper that always adds 2 to the input integer. Existing `Add`, `Subtract`, `Multiply`, `Divide`, and calc-format helpers (`Sign`, `Clamp`) are unchanged.

## Completed

`AddBy2` is exported and covered by unit tests for positive, zero, and negative values.

## Residual Notes

None. This is a pure integer increment-by-two helper with no overflow handling beyond Go's native int wraparound.

# ---8<--- flowpilot:change-ledger
feature_key: calc-core
source_doc_id: Task-908
change_type: feature
summary: add AddBy2 helper that returns n + 2
# --->8---
