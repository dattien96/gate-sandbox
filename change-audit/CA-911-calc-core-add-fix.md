# CA-911 — Calc Core: Verify Add Correctness (Not Reproducible)

Investigated reported BUG-905 (`Add(1, 1) != 2`) against repository history. No production code change was required or applied.

## Investigation

- `git blame calc.go` and `git log -- calc.go` show `Add` has returned `a + b` since commit `412386bb` (2026-06-25).
- No commit in history contains `return a + b - 2`, `return a + b - 123`, or any other erroneous offset.
- Current implementation: `func Add(a, b int) int { return a + b }`.
- `go test ./...` passes, including `TestAdd`.

## Scope

- Documentation only: close BUG-905 as not reproducible in this repository.
- No changes to `calc.go`, `AddBy2`, `Subtract`, `Multiply`, `Divide`, or calc-format helpers.

## Residual Notes

The regression described in BUG-905 may have existed only in an uncommitted working tree or external environment. If it reappears, capture the broken `calc.go` revision before opening a new bugfix.

# ---8<--- flowpilot:change-ledger
feature_key: calc-core
source_doc_id: BUG-905
change_type: docs
summary: verify Add returns a+b; close BUG-905 as not reproducible in repo history
# --->8---