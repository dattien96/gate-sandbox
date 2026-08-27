# CA-919 — Calc Core: DivideChecked3 With ErrDivideByZero

Added `ErrDivideByZero` and `DivideChecked3(a, b int) (int, error)` to `calc.go` so callers can divide with an explicit zero-divisor error while leaving silent `Divide` unchanged.

## Files Changed

- `calc.go`
  - `ErrDivideByZero`: sentinel error for a zero divisor
  - `DivideChecked3`: returns `(a/b, nil)` when `b != 0`; `(0, ErrDivideByZero)` when `b == 0`
- `calc_divide_checked3_test.go` (filled signatures)
  - Non-zero divisor, zero divisor, zero dividend, mixed signs, both negative
  - Guard that silent `Divide(7, 0)` still returns `0`

## Scope

Add a checked divide helper on calc-core only. Existing `Add`, `AddBy2`, `AddBy4`, `AddBy5`, `Subtract`, `Multiply`, `Divide`, `MaxChecked`, and calc-format helpers are unchanged. Builds on CA-900 (silent `Divide` zero guard) without altering that contract; CA-918 plain-sum `Add` remains intact.

## Provider impact

Provider-agnostic pure arithmetic — no Claude / Codex / Grok code paths.

## Completed

- Production `DivideChecked3` and `ErrDivideByZero` exported.
- Scenario matrix tests filled with real assertions (`errors.Is` for the sentinel).
- Silent `Divide` zero behavior preserved by an explicit regression test.
- `go test ./...` validation run reported in the implement step.

## Residual Notes

None. Float division remains rejected (integer semantics only). Overflow / wrapping beyond Go native int division is out of scope.

# ---8<--- flowpilot:change-ledger
feature_key: calc-core
source_doc_id: BUG-278
change_type: feature
summary: add DivideChecked3 and ErrDivideByZero; leave silent Divide unchanged
# --->8---
