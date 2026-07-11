# CA-912 — Calc Core: Strengthen TestAdd for 1+1

Extended `TestAdd` to assert `Add(1, 1) == 2` in addition to the existing `Add(2, 3) == 5` check. This locks in the BUG-905 acceptance criterion without changing production arithmetic.

## Files Changed

- `calc_test.go`
  - `TestAdd`: also fails when `Add(1, 1) != 2`

## Scope

- Test-only regression guard for the reported `1 + 1 != 2` case.
- No changes to `calc.go` (`Add` remains `a + b`), `AddBy2`, `Subtract`, `Multiply`, `Divide`, or calc-format helpers.
- Builds on CA-911 (BUG-905 closed as not reproducible): production code was already correct; this only hardens the suite.

## Residual Notes

None. `go test ./...` passes with the strengthened assertion. If a broken `Add` offset reappears, this test will fail immediately.

# ---8<--- flowpilot:change-ledger
feature_key: calc-core
source_doc_id: BUG-905
change_type: other
summary: strengthen TestAdd to assert Add(1,1)==2 as BUG-905 regression guard
# --->8---
