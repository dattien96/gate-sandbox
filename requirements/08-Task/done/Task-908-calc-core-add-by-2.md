# Task Format Reference

## Metadata

- Document ID: `Task-908`
- Title: `Calc Core Add By 2`
- Phase: `task`
- Status: `done`
- Owner: `FlowPilot`
- Reviewers: `none`
- Created: `2026-07-11`
- Last Updated: `2026-07-11`
- Parent Documents: `none`
- Child Documents: `none`
- Related Documents: `CA-910`
- Replaces: `none`
- Tags: `calc-core, arithmetic, feature`

## AI Quick View

### Summary

- Add an `AddBy2` helper on calc-core that returns `n + 2`.
- Keep existing arithmetic and calc-format helpers untouched.
- Leave a task + change-audit trail for the ledger.

### Current Ask

- Implement, test, and document the Add-by-2 feature for Task-908.

### Key Decisions

- `T-1` Place the helper in `calc.go` under feature key `calc-core` (not calc-format).
- `T-2` Keep the implementation as plain `n + 2` with no overflow/error surface.

### Constraints

- Do not change `Sign`, `Clamp`, `Add`, `Subtract`, `Multiply`, or `Divide`.
- Do not rewrite existing addition semantics.

### Open Questions

- none

### Source Refs

- `Task-908`
- `CA-910`

## 1. Goal

Deliver an exported `AddBy2(n int) int` helper that returns the input increased by 2, with unit-test coverage and audit artifacts.

## 2. Parent Links

- coding plan: none
- tech design: none
- system spec: none
- specific upstream ids: none

## 3. Trigger

Task-908 requested the unambiguous feature "Add by 2" as the next calc-core slice.

## 4. Exact Change

- `T-1` add `AddBy2(n int) int` to `calc.go` returning `n + 2`
- `T-2` add `TestAddBy2` covering positive, zero, and negative inputs
- `T-3` record `change-audit/CA-910-calc-core-add-by-2.md` with a ledger block

## 5. Touched Areas

- files: `calc.go`, `calc_test.go`, `change-audit/CA-910-calc-core-add-by-2.md`, `requirements/08-Task/done/Task-908-calc-core-add-by-2.md`
- modules: Go root package (`gatesandbox`)
- routes: none
- tables: none

## 6. Acceptance Check

- `go test ./...` passes, including `TestAddBy2`
- `go build ./...` succeeds
- `AddBy2(3) == 5`, `AddBy2(0) == 2`, `AddBy2(-1) == 1`
- existing arithmetic and calc-format helpers remain unchanged

## 7. Out of Scope

- overflow / saturating arithmetic
- changing `Sign` symbol vs word semantics
- Clamp range validation (`lo <= hi`)
- any other new arithmetic operations

## 8. Completion Notes

- result: `AddBy2` implemented, tested, and audited under `calc-core` / Task-908
- follow-ups: none
- upstream docs updated: `change-audit/CA-910-calc-core-add-by-2.md`
