# Task Format Reference

## Metadata

- Document ID: `Task-909`
- Title: `Calc Core Add By 5`
- Phase: `task`
- Status: `done`
- Owner: `FlowPilot`
- Reviewers: `none`
- Created: `2026-07-11`
- Last Updated: `2026-07-11`
- Parent Documents: `none`
- Child Documents: `none`
- Related Documents: `CA-913`
- Replaces: `none`
- Tags: `calc-core, arithmetic, feature`

## AI Quick View

### Summary

- Add an `AddBy5` helper on calc-core that returns `n + 5`.
- Keep existing arithmetic and calc-format helpers untouched.
- Leave a task + change-audit trail for the ledger.

### Current Ask

- Implement, test, and document the Add-by-5 feature for Task-909.

### Key Decisions

- `T-1` Place the helper in `calc.go` under feature key `calc-core` (not calc-format).
- `T-2` Keep the implementation as plain `n + 5` with no overflow/error surface.

### Constraints

- Do not change `Sign`, `Clamp`, `Add`, `AddBy2`, `AddBy4`, `Subtract`, `Multiply`, or `Divide`.
- Do not rewrite existing addition semantics or undo CA-912 TestAdd coverage.

### Open Questions

- none

### Source Refs

- `Task-909`
- `CA-913`

## 1. Goal

Deliver an exported `AddBy5(n int) int` helper that returns the input increased by 5, with unit-test coverage and audit artifacts.

## 2. Parent Links

- coding plan: none
- tech design: none
- system spec: none
- specific upstream ids: none

## 3. Trigger

Task-909 requested the unambiguous feature "AddBy5" as the next calc-core slice.

## 4. Exact Change

- `T-1` add `AddBy5(n int) int` to `calc.go` returning `n + 5`
- `T-2` add `TestAddBy5` covering positive, zero, and negative inputs
- `T-3` record `change-audit/CA-913-calc-core-add-by-5.md` with a ledger block

## 5. Touched Areas

- files: `calc.go`, `calc_test.go`, `change-audit/CA-913-calc-core-add-by-5.md`, `requirements/08-Task/done/Task-909-calc-core-add-by-5.md`
- modules: Go root package (`gatesandbox`)
- routes: none
- tables: none

## 6. Acceptance Check

- `go test ./...` passes, including `TestAddBy5`
- `go build ./...` succeeds
- `AddBy5(3) == 8`, `AddBy5(0) == 5`, `AddBy5(-1) == 4`
- existing arithmetic and calc-format helpers remain unchanged

## 7. Out of Scope

- overflow / saturating arithmetic
- changing `Sign` symbol vs word semantics
- Clamp range validation (`lo <= hi`)
- any other new arithmetic operations

## 8. Completion Notes

- result: `AddBy5` implemented, tested, and audited under `calc-core` / Task-909
- follow-ups: none
- upstream docs updated: `change-audit/CA-913-calc-core-add-by-5.md`
