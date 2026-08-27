# CA-915 — Calc Core: Ensure Add Exported Godoc

Ensured `Add` in `calc.go` has a clear exported godoc comment documenting that it returns the sum of two integers. No arithmetic behavior change.

## Files Changed

- `calc.go`
  - `Add`: clarified exported godoc to `Add returns the sum of two integers a and b.`
- No test-signature stubs were produced by the prior step for this docs-only contract (`declared_paths: calc.go` only); existing `TestAdd` coverage left untouched.

## Scope

Docs-only ensure on the `Add` helper. Existing `Add`, `AddBy2`, `AddBy4`, `AddBy5`, `Subtract`, `Multiply`, `Divide`, `MaxChecked`, and calc-format helpers are behaviorally unchanged. Builds on CA-914 / CA-912 without altering that coverage.

## Provider impact

Provider-agnostic pure arithmetic documentation — no Claude / Codex / Grok code paths.

## Completed

- Exported godoc on `Add` documents sum semantics.
- `go test ./...` passes.
- Pre-existing tests untouched.

## Residual Notes

None. Comment-only change; runtime semantics remain `a + b`.

# ---8<--- flowpilot:change-ledger
feature_key: calc-core
source_doc_id: BUG-278
change_type: docs
summary: ensure Add exported godoc documents that it returns the sum of two integers
# --->8---
