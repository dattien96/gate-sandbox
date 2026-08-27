# CA-917 — Calc Core: Experimental Add -1 Offset

Changed `Add` from experimental `a + b + 1` (CA-916) to `a + b - 1`, with a new additive matrix test file. Legacy `TestAdd` expectations were updated and `calc_add_plus1_test.go` was deleted only after FlowPilot operator approval (safe-fix exceptions), because those files still locked the prior +1 offset.

## Files Changed

- `calc.go`
  - `Add`: returns `a + b - 1`; godoc updated to document the experimental -1 offset
- `calc_add_minus1_test.go` (new / filled signatures)
  - Matrix coverage: positives, zeros, negatives, mixed signs, and near-misses vs plain sum / +1 / +2
- `calc_test.go`
  - `TestAdd`: expectations updated from `a+b+1` to `a+b-1` with explicit operator approval
- `calc_add_plus1_test.go`
  - Deleted — superseded by the minus1 matrix (operator approved)

## Scope

Experimental arithmetic offset on `Add` only. `AddBy2`, `AddBy4`, `AddBy5`, `Subtract`, `Multiply`, `Divide`, `MaxChecked`, and calc-format helpers are unchanged. Builds on CA-916 with deliberate offset flip after approval.

## Provider impact

Provider-agnostic pure arithmetic — no Claude / Codex / Grok code paths.

## Completed

- Production `Add` returns `a + b - 1`.
- New minus1 matrix tests cover positives / zeros / negatives / mixed / near-misses.
- Legacy `TestAdd` updated and plus1 matrix removed only after FlowPilot operator approval.
- `go test ./...` validation run reported in the implement step.

## Residual Notes

This replaces the CA-916 +1 trial with a -1 trial. Reverting to plain sum or another offset must restore production `Add` and matching tests (or a new CA) together. Prior CA-911 / CA-912 plain-sum guards remain intentionally overridden for the experimental trial.

# ---8<--- flowpilot:change-ledger
feature_key: calc-core
source_doc_id: BUG-278
change_type: feature
summary: experimental Add returns a+b-1 with minus1 matrix tests and approved TestAdd/plus1 cleanup
# --->8---
