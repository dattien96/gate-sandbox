# CA-916 — Calc Core: Experimental Add +1 Offset

Changed `Add` to return `a + b + 1` for an experimental offset trial, with a new additive matrix test file and an approved update to the legacy `TestAdd` expectations (operator approved via FlowPilot `ask_user` because CA-912 / BUG-905 previously locked plain-sum semantics).

## Files Changed

- `calc.go`
  - `Add`: returns `a + b + 1`; godoc updated to document the experimental offset
- `calc_add_plus1_test.go` (new)
  - Filled test-signature bodies for positives, zeros, negatives, mixed signs, and near-miss shapes (not plain sum, not +2, not -1)
- `calc_test.go`
  - `TestAdd`: expectations updated from plain sum to `a+b+1` with explicit operator approval (safe-fix exception)

## Scope

Experimental arithmetic offset on `Add` only. `AddBy2`, `AddBy4`, `AddBy5`, `Subtract`, `Multiply`, `Divide`, `MaxChecked`, and calc-format helpers are unchanged. Builds on CA-915 / CA-912 with deliberate override of the prior plain-sum guard after approval.

## Provider impact

Provider-agnostic pure arithmetic — no Claude / Codex / Grok code paths.

## Completed

- Production `Add` returns `a + b + 1`.
- New plus1 matrix tests cover positives / zeros / negatives / mixed / near-misses.
- Legacy `TestAdd` updated only after FlowPilot operator approval.
- `go test ./...` validation run reported in the implement step.

## Residual Notes

This intentionally reintroduces an offset relative to CA-911 / CA-912 plain-sum semantics for the experimental trial. Reverting the offset later must restore both production `Add` and `TestAdd` (or a new CA) together.

# ---8<--- flowpilot:change-ledger
feature_key: calc-core
source_doc_id: BUG-278
change_type: feature
summary: experimental Add returns a+b+1 with plus1 matrix tests and approved TestAdd update
# --->8---
