# CA-901 — Calc Format: Clamp Helper

Added `Clamp(n, lo, hi int)` to `format.go` to constrain a value to an inclusive range.

## Files Changed

- `format.go`
  - `Clamp`: returns `lo`/`hi` when `n` falls outside `[lo, hi]`, else `n`

## Scope
Add a range-clamping helper to calc-format for bounded number rendering.

## Completed
Clamp implemented and exported; Sign unchanged.

## Residual Notes
Clamp does not validate that lo <= hi; an inverted range silently uses the bounds as given. Input validation was deliberately deferred to the caller and is left for a follow-up.

# ---8<--- flowpilot:change-ledger
feature_key: calc-format
source_doc_id: Task-901
change_type: feature
summary: add Clamp range helper to calc-format
# --->8---
