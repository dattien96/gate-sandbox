# CA-913 — Calc Core: AddBy5 Helper

Added `AddBy5(n int)` to `calc.go` so callers can increment a value by 5 without spelling out the offset at each call site.

## Files Changed

- `calc.go`
  - `AddBy5`: returns `n + 5`
- `calc_test.go`
  - `TestAddBy5`: covers positive, zero, and negative inputs

## Scope

Add a small arithmetic helper that always adds 5 to the input integer. Existing `Add`, `AddBy2`, `AddBy4`, `Subtract`, `Multiply`, `Divide`, and calc-format helpers (`Sign`, `Clamp`) are unchanged. Builds on CA-912 (TestAdd regression guard) without altering that coverage.

## Completed

`AddBy5` is exported and covered by unit tests for positive, zero, and negative values.

## Residual Notes

None. This is a pure integer increment-by-five helper with no overflow handling beyond Go's native int wraparound.

# ---8<--- flowpilot:change-ledger
feature_key: calc-core
source_doc_id: Task-909
change_type: feature
summary: add AddBy5 helper that returns n + 5
# --->8---
