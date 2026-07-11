# BugFix — Calc Core Add Regression

## Metadata

- Document ID: `BUG-905`
- Title: `Calc Core Add returns wrong sum`
- Phase: `bugfix`
- Status: `cancelled`
- Owner: `FlowPilot`
- Reviewers: `none`
- Created: `2026-07-11`
- Last Updated: `2026-07-11`
- Parent Documents: `none`
- Child Documents: `none`
- Related Documents: `CA-911`
- Replaces: `none`
- Tags: `calc-core, arithmetic, not-reproducible`

## AI Quick View

### Summary

- Report claimed `Add(1, 1)` returned a wrong value due to an erroneous offset in `Add`.
- Repository investigation found `Add` has returned `a + b` since commit `412386bb`; the offset never existed in git history.
- `go test ./...` passes today; no production fix was applied.

### Current Ask

- Close as not reproducible in this repository. No code change required.

### Key Decisions

- `V-1` `Add(1, 1)` must equal `2`; existing `TestAdd` must pass without modification.
- `D-1` Do not land a bugfix CA or commit without a matching `calc.go` delta.

### Constraints

- Do not change `AddBy2`, `Subtract`, `Multiply`, `Divide`, or calc-format helpers.
- Preserve prior calc-core truth: Divide zero-guard returns 0; Multiply/Subtract/AddBy2 intact.

### Open Questions

- Whether the regression existed only in an uncommitted working tree or another environment.

### Source Refs

- `calc.go` — `return a + b` since `412386bb`
- `git log -- calc.go`, `git blame calc.go`
- `CA-911`

## 1. Issue Summary

A report alleged that integer addition via `Add` produced incorrect results because an erroneous constant offset was subtracted from every sum. Investigation could not reproduce the defect in committed repository history.

## 2. Parent Links

- impacted coding plan: none
- impacted tech design: none
- impacted system spec: none

## 3. Environment and Reproduction

- environment: local Go module; git commit `HEAD`
- reproduction steps: call `Add(1, 1)` or run `TestAdd`
- frequency: not reproducible on committed history (`412386bb` onward)

## 4. Expected vs Actual

- expected: `Add(1, 1) == 2`
- actual (at investigation): `Add(1, 1) == 2`; `TestAdd` passes

## 5. Impact

- users affected: none confirmed in repository
- workflows affected: none confirmed in repository
- severity: n/a — defect not present in committed code

## 6. Root Cause

- hypothesis: accidental offset left in `Add` during local editing
- confirmed cause: none in repository history; `git blame` shows `return a + b` since `412386bb` with no `- 2` or `- 123` variant ever committed
- evidence: `git log -- calc.go`, `git blame calc.go`, passing `TestAdd`, empty `git diff HEAD -- calc.go`

## 7. Fix Strategy

- `F-1` No production change. Document verification outcome in `CA-911` and cancel this bug as not reproducible.

## 8. Validation

- `V-1` `go test ./...` passes, including `TestAdd`
- `V-2` `Add(1, 1) == 2`
- `V-3` `git diff HEAD -- calc.go` is empty (no phantom bugfix)

## 9. Regression Guard

- tests: `TestAdd` in `calc_test.go`
- alerts: none
- audit checks: `CA-911` (change_type `docs`, not `bugfix`)

## 10. Follow-Up Document Updates

- upstream docs that must change: none
- notes left unchanged on purpose: other arithmetic helpers unchanged; prior Task-900 divide semantics preserved