# CA-918 — Calc Core: Restore Add Plain Sum

Restored `Add` to return plain `a + b`, ending the CA-917 experimental `a + b - 1` trial. Legacy `TestAdd` expectations were updated and `calc_add_minus1_test.go` was deleted only after FlowPilot operator approval (safe-fix exceptions), because those artifacts still locked the -1 offset.

## Files Changed

- `calc.go`
  - `Add`: returns `a + b`; godoc updated to document plain-sum semantics
- `calc_add_plain_sum_test.go` (filled signatures)
  - Matrix coverage: positives, zeros, negatives, mixed signs, and near-misses vs -1 / +1 / +2
- `calc_test.go`
  - `TestAdd`: expectations updated from `a+b-1` to plain `a+b` with explicit operator approval
- `calc_add_minus1_test.go`
  - Deleted — superseded by the plain-sum matrix (operator approved)

## Scope

Restore plain integer addition on `Add` only. `AddBy2`, `AddBy4`, `AddBy5`, `Subtract`, `Multiply`, `Divide`, `MaxChecked`, and calc-format helpers are unchanged. Builds on CA-917 by deliberately ending the -1 trial after approval; re-aligns with CA-911 / CA-912 plain-sum semantics.

## Provider impact

Provider-agnostic pure arithmetic — no Claude / Codex / Grok code paths.

## Completed

- Production `Add` returns plain `a + b`.
- New plain-sum matrix tests cover positives / zeros / negatives / mixed / near-misses.
- Legacy `TestAdd` updated and minus1 matrix removed only after FlowPilot operator approval.
- `go test ./...` validation run reported in the implement step.

## Residual Notes

None. The CA-917 -1 offset trial is closed. Future offset experiments must update production `Add` and matching tests (or a new CA) together.

# ---8<--- flowpilot:change-ledger
feature_key: calc-core
source_doc_id: BUG-278
change_type: feature
summary: restore Add to plain a+b with plain-sum matrix tests and approved TestAdd/minus1 cleanup
# --->8---
