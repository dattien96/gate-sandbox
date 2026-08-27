# CA-914 — Calc Core: MaxChecked Helper

Added `MaxChecked(a, b int) (int, error)` to `calc.go` so callers can take the larger of two integers with an explicit error channel. For ordinary `int` pairs the comparison always succeeds and the error is nil.

## Files Changed

- `calc.go`
  - `MaxChecked`: returns `a` when `a >= b`, otherwise `b`, always with a nil error for valid ints
- `calc_test.go`
  - Filled test-signature bodies for equal, ordered (`a > b`, `a < b`), zero/negative, and `math.MinInt`/`math.MaxInt` cases
  - Existing helpers and pre-existing assertions left unchanged

## Scope

Add a checked max helper on calc-core. Existing `Add`, `AddBy2`, `AddBy4`, `AddBy5`, `Subtract`, `Multiply`, `Divide`, and calc-format helpers are unchanged. Builds on CA-913 (`AddBy5`) without altering that coverage.

## Provider impact

Provider-agnostic pure arithmetic — no Claude / Codex / Grok code paths.

## Completed

`MaxChecked` is exported and covered by the five scenario tests from the implement contract. `go test ./...` passes.

## Residual Notes

None. The `(int, error)` signature reserves an error channel for future checked variants; current int comparison never fails.

# ---8<--- flowpilot:change-ledger
feature_key: calc-core
source_doc_id: BUG-278
change_type: feature
summary: add MaxChecked(a, b int) (int, error) returning the larger int with nil error
# --->8---
