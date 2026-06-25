# CA-900 — Calc Core: Divide With Zero Guard

Added `Divide(a, b int)` to `calc.go` with a zero-divisor guard that returns 0 instead of panicking.

## Files Changed

- `calc.go`
  - `Divide`: integer quotient with a `b == 0` short-circuit returning 0

## Scope
Add integer division to calc-core with a non-panicking zero guard.

## Completed
Divide implemented and exported; existing Add/Subtract/Multiply unchanged.

## Residual Notes
Division by zero returns 0 silently; caller-side error propagation (an error return or sentinel) was deliberately not added here and is left for a follow-up.

# ---8<--- flowpilot:change-ledger
feature_key: calc-core
source_doc_id: Task-900
change_type: feature
summary: add Divide to calc-core with a zero-divisor guard returning 0
# --->8---
