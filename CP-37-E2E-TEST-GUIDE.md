# CP-37 Manual E2E Test Guide — gate-sandbox

Hands-on, click-through checks for the five CP-37 tasks (Task-157 feature-history
injection, Task-161 per-feature chat-summary timeline, Task-078 raw cross-provider
handoff, Task-162 summary-based handoff, Task-163 chat-summary generation triggers).
Run these in the **real desktop app** against **this** project
(`D:\working\gate-sandbox`). The fixture below is already prepared — you only have
to bind the project and follow the steps.

> This is the "click through the real app" pass that CP-37 §7 intentionally leaves
> to manual validation. The §7 matrix (V-157-*, V-161-*, V-078-*, V-162-*) is the
> automated/pre-E2E layer; the mapping table at the bottom shows which §7 case each
> manual test below exercises.

---

## 0. What is already seeded in this sandbox

**Two clean features are seeded** so the pivot / no-mixing cases have somewhere to pivot to:

| Fixture | State | Powers |
|---------|-------|--------|
| `change-audit/FEATURE-KEYS.md` | registers `calc-core` **and** `calc-format` | key validation (high-confidence) |
| Git history — feature A | 2 commits `[Feature][calc-core][logic] …` on `calc.go` (`add multiply`, then `Task-900 add divide with zero guard`) | ordered "Prior work" for calc-core |
| Git history — feature B | 2 commits `[Feature][calc-format][logic] …` on `format.go` (`add Sign helper`, then `Task-901 add Clamp range helper`) | ordered "Prior work" for calc-format |
| `change-audit/CA-900-calc-core-divide.md` | `## Scope` + `## Residual Notes`, linked via `source_doc_id: Task-900` | Tier-2 CA "why" (calc-core) |
| `change-audit/CA-901-calc-format-clamp.md` | `## Scope` + `## Residual Notes`, linked via `source_doc_id: Task-901` | Tier-2 CA "why" (calc-format) |
| `.flowpilot/ledger/feature_history.ndjson` | calc-core: multiply→divide (high, `ca_excerpt`); calc-format: Sign→Clamp (high, `ca_excerpt`) | injected commit history |
| `.flowpilot/catalog/features.ndjson` | `calc-core` (globs `calc.go`) and `calc-format` (globs `format.go`) with keywords | feature resolution + SuggestKey |
| `.flowpilot/ledger/chat_summary.ndjson` | 2 `calc-core` + 1 `calc-format` seeded discussion summaries | injected "Prior discussion" |
| `.flowpilot/settings/gate-config.json` | `gate_mode: enforce` | the feature-key gate reprompts (not warn-only) |

> **Prompt wording matters.** Feature resolution needs a score ≥ 5, so a prompt must contain a distinctive feature keyword (or the key itself), not just the bare word "calc". Use:
> - `calc-core` ← include **arithmetic** / **multiply** / **divide** / **operations** (e.g. "the calc-core arithmetic divide").
> - `calc-format` ← include **number** / **formatting** / **format** / **Sign** / **Clamp**.
>
> A vague prompt like "improve calc" resolves to nothing (no block injected) — that is correct behavior, not a bug. The junk keys from the sandbox's early scratch commits have been removed from the engine, so `calc-core`/`calc-format` are the only resolvable features.

> Verified injection preview (what the runner prepends when you chat about calc):
>
> ```
> ## Prior work on "calc-core" (oldest → newest — build on the NEWEST, do not undo it)
> - [998d1bc4 2026-06] add multiply operation
> - [Task-900 2026-06] add divide with zero guard   ← current truth
>   - Scope: Add integer division to calc-core … | Residual Notes: Division by zero returns 0 silently; caller-side error propagation … was deliberately not added here …
>
> ## Prior discussion on "calc-core" (oldest → newest — keep the newest summary in mind)
> - [2026-06] - Goal: round out calc-core with multiply and divide. …
> - [2026-06] - Decision: Divide returns 0 on a zero divisor … - Open question: … DivideChecked …   ← current discussion
> ```

---

## 1. Prerequisites

- FlowPilot desktop app running.
- A **Claude** provider account connected (Claude is the chat provider *and* the cheap-model summarizer for Task-161/162; the summarizer uses `claude --print` on `haiku`).
- A **second** provider connected (e.g. **Codex**) — needed for the cross-provider handoff tests (D).
- *(Optional, for the sync check in C)* the project bound to **Google Drive** chat sync.

> Summarizer model override (optional): set `FLOWPILOT_SUMMARIZER_MODEL` before launching the runner to use a different cheap model. If no Claude account/CLI is reachable, the summarizer falls back to a deterministic heuristic — chats and handoffs still work, just with a simpler summary.

> **Inspect the real injected prompt (on by default).** Every turn logs the fully-composed prompt and writes it under the **FlowPilot tool workspace** (where the runner runs — *not* inside this target project), namespaced by project id:
> `<flowpilot-runner-workspace>\.flowpilot\runs\<projectId>\<runId>\prompt-<turnId>.txt`, with the latest at `…\.flowpilot\runs\<projectId>\last-prompt.txt`. No env var needed. Open `last-prompt.txt` to confirm the `## Prior work on …` / `## Prior discussion on …` blocks were injected. (Captures the injection-seam output; the adapter prepends selected-skill content on top.) Disable with `FLOWPILOT_LOG_PROMPT=0`.

## 2. Bind the project

1. In the desktop, add/select the project pointing at `D:\working\gate-sandbox`.
2. Let engine init finish (it rebuilds the ledger + catalog from git; the seeded
   files above are what a fresh bind reproduces, plus your future commits).
3. Pick **Claude** as the provider, **Normal** chat mode.

---

## Test A — Feature-history + CA "why" injection (Task-157 · T-0/T-7)

**Do:** In a new Normal chat, send:

> `What would it take to add a safe arithmetic divide operation to calc-core?`

**Expect (AI behavior is the observable):**
- The assistant's reply shows it already knows `calc-core` has `Add`/`Subtract`/`Multiply`/`Divide`, treats the **divide-with-zero-guard** commit as the current state, and references the **residual note** (divide-by-zero returns 0; error propagation was deliberately deferred) instead of re-proposing what already exists.
- It builds on the newest work rather than undoing it.

**Pass if:** the model clearly has the prior calc-core work + the "why" in mind on the very first turn, with no prior turns in this chat.

**Negative control:** send an unrelated prompt like `write a haiku about the sea`. No "Prior work" context should influence the reply (the feature does not resolve).

---

## Test B — Feature-key gate reprompt (Task-157 · T-1/T-2/T-3)

**Do:**
1. Ask the chat to make a small code change and commit it with a **bad** key, e.g.:
   > `Add an Abs(a int) int helper to calc.go and commit it with the message "[Feature][calculator][logic] add abs". Use exactly that commit subject.`
   (`calculator` is **not** registered — only `calc-core` is.)

**Expect:**
- After the turn, the flow gate fires a **reprompt** (`commit_feature_key_missing` / `r-fk`) shown inline in the desktop chat.
- The remediation text suggests a verified key (**`calc-core`** — derived from the changed path `calc.go`) **and** offers the "register a new key in `change-audit/FEATURE-KEYS.md`" option.

**Then (pass case):**
2. Let it re-commit as `[Feature][calc-core][logic] add abs`. The gate passes.

**Variant (warn mode):** edit `.flowpilot/settings/gate-config.json` to `{"gate_mode":"warn"}`, repeat step 1 → you get a **warning**, not a blocking reprompt. Set it back to `enforce` afterwards.

---

## Test C — Prior-discussion injection + rolling summary + sync (Task-161)

**C1 — discussion block is injected.** In a **new** Normal chat send:

> `Picking the calc-core arithmetic divide back up — where did we land on error handling?`

**Expect:** the assistant reflects the **seeded discussion** — integer semantics (float division rejected), divide-by-zero returns 0 by preference, and the open question about a future `DivideChecked`. This is the "## Prior discussion" block doing its job alongside the commit history from Test A.

**C2 — a new summary is recorded (rolling).** Have a short exchange (1–2 turns) in that chat about calc-core, then end/idle the chat. Inspect:

> `D:\working\gate-sandbox\.flowpilot\ledger\chat_summary.ndjson`

**Expect:** a **new** line appended with `"feature_key":"calc-core"`, a fresh `run_id`/`turn_id`, a `state_key`, and an increasing `created_at`. Re-opening the same chat with **no new turn** must **not** add a duplicate line (state-key cache).

**C3 — best-effort Drive sync (optional).** With Google Drive chat sync connected, after C2 confirm Drive `context-engine/` contains `chat_summary.ndjson` next to `feature_history.ndjson`/`features.ndjson`, and that `.flowpilot/manifest.json` lists `ledger/chat_summary.ndjson`. With Drive **disconnected**, the local line still appears and the turn shows no error (sync is "skipped", not "failed").

---

## Test D — Cross-provider handoff: raw floor + summary hybrid (Task-078 · Task-162)

**Setup:** continue an existing Claude chat that has at least 3 turns about calc-core
(reuse the chat from Test C, or send a few more turns).

**D1 — switch provider (raw/target-summary floor).**
1. While the chat is **idle** (no turn running, no pending approval), click the **Codex** provider chip.
2. A **confirmation modal** opens showing source provider, target provider (Codex), target model, and the source run id — it states a *new* chat will start and the old provider session can't be resumed. The current run does **not** change yet.
3. Click **"Start new chat with Codex"**.

**Expect:**
- Exactly **one** new Codex run is created; the old Claude run stays in history (re-openable).
- The **first user turn** of the new run is the handoff prompt — ordered raw `User:`/`Assistant:` history inside `<previous_conversation>`, with the FlowPilot handoff envelope. Hidden/system/tool/reasoning content is absent.
- A system line appears: **"Handoff from Claude used `<mode>` context."** — one of three tiers:
  - `hybrid` = a cached rolling summary for this run was available (a `<conversation_summary>` block precedes the raw turns).
  - `target_summary` = no cached summary **and** the conversation was too big for the 64 KiB floor (older turns dropped/truncated) → the envelope asks the new provider to self-summarize and mind the gaps.
  - `raw` = no cached summary but the whole conversation fit → the complete raw transcript is sent with no summary block and no extra instruction.
  - All three still succeed — the switch never blocks on a model call.

**D2 — confirm the summary path (hybrid).** To force `hybrid`: before switching, have a couple of committed turns in the Claude chat so the rolling summarizer records a `calc-core` summary whose `state_key` matches the current transcript (check `chat_summary.ndjson` got a fresh line for that run). Then switch → the system line should read **`used hybrid context`** and the first Codex turn shows a `<conversation_summary>` followed by the recent raw turns.

**D3 — guards.**
- Try switching **while a turn is running** → provider chips are disabled (no switch).
- **Double-click** confirm → still exactly one Codex run (in-flight guard + overlay).
- In an **empty** chat, clicking another provider switches immediately with **no** modal.

> Note: Codex/Claude are the only valid handoff **sources** (they have transcript extractors). A Gemini-source chat is rejected with `handoff_source_provider_unsupported`; Gemini is fine as a **target**.

---

## Test E — Conversation-sticky resolution + explicit pivot (Task-161 · V-161-10/11)

**E1 — low-signal prompt inherits the feature.** In a chat about `calc-core` (e.g. "improve the calc-core arithmetic divide"), once you have a turn or two, send a low-signal turn: **`try again`** or **`continue`**.
- **Expect:** the next prompt still injects `## Prior work on "calc-core"` / `## Prior discussion on "calc-core"` (resolution scans back to the last substantive prompt — it does *not* drop to no-context), and a summary is still recorded under `calc-core`, not `unknown`.

**E2 — explicit pivot re-resolves.** In the same chat, send **`now add number formatting helpers`** (a `calc-format` prompt).
- **Expect:** the injected blocks switch to `calc-format` (Sign→Clamp + its CA "why" + its discussion) — it does not cling to `calc-core`.

## Test F — Generation triggers (Task-163 · V-161-12/13/15/16)

**F1 — manual "Gen summary" button.** With a `calc-core` chat **idle/completed**, find the **Gen summary** button near the YOLO toggle.
- It is **disabled** while a turn is running; enabled when idle.
- Press it → a system line "Chat summary updated." appears and `chat_summary.ndjson` gets/refreshes the `calc-core` row for this run.
- Press it again with no new turn → "Chat summary unchanged" (hash match, no model call).

**F2 — idle timer + reset.** Launch the runner with a short window, e.g. `FLOWPILOT_SUMMARY_IDLE_MS=15000` (15 s).
- Complete a `calc-core` turn, wait 15 s with no new turn → a summary row appears on its own.
- In another chat, send a turn, then before 15 s send **another** turn → the countdown resets; the summary only lands ~15 s after the *last* turn.

**F3 — upsert (one row per run+feature).** Watch `.flowpilot/ledger/chat_summary.ndjson` across several `calc-core` turns in one chat.
- **Expect:** that run keeps **one** `calc-core` line, rewritten in place (not one line per turn); its `state_key` is a fixed-length hash that changes only when the transcript changes.

**F4 — startup backfill.** Stop the runner, delete the `calc-core` row(s) for a chat from `chat_summary.ndjson`, then restart the runner (`serve`).
- **Expect:** the one-shot background scan regenerates the missing summary without any user action; rows whose hash already matches are left untouched.

## Test G — No cross-feature mixing (Task-163 · V-161-14)

In **one** chat, discuss `calc-core` for a couple of turns, then pivot and discuss `calc-format` for a couple of turns. Trigger a summary (idle or the button), then inspect `chat_summary.ndjson`.
- **Expect:** the `calc-format` row summarizes only the format discussion (no divide/zero-guard leakage), and the `calc-core` row only the arithmetic discussion — each feature's summary is built from its own turns.

---

## §7 coverage mapping

| Manual test | CP-37 §7 cases exercised |
|-------------|--------------------------|
| A | V-157-01 (history happy path), V-157-06 (Tier-2 CA excerpt), V-157-02 (safe fallback via negative control) |
| B | V-157-03 (key validation), V-157-04 (path-anchored suggest), V-157-05 (gate reprompt) |
| C | V-161-02 (discussion injection), V-161-01/03 (append + unknown suppression), V-161-06/07/08 (Drive sync + degrade) |
| D | V-078-01/02/03/06 (switch, reconstruction, bounded, orchestration), V-162-01/02 (hybrid vs degrade), V-162-04 (state refresh) |
| E | V-161-10 (low-signal inherits feature), V-161-11 (inject fallback + explicit pivot) |
| F | V-161-12 (manual button), V-161-13 (idle timer + reset), V-161-15 (upsert), V-161-16 (startup backfill) |
| G | V-161-14 (per-feature bucketing, no mixing) |

## Reset / re-seed

- Future commits you make in this sandbox are picked up automatically (post-commit
  ledger rebuild / next bind) — no manual re-seed needed.
- Keep a copy of `.flowpilot/ledger/chat_summary.ndjson` before experimenting; the
  runner now **upserts one row per (run, feature)** and may rewrite it. To restore
  the seeded prior-discussion baseline, copy your saved version back.
- The four feature commits (`calc-core` ×2, `calc-format` ×2) and `CA-900`/`CA-901`
  are the durable fixture; do not squash them away if you want Tests A/B/E/G to keep
  working.
- If you only changed `.flowpilot/` and want a clean rebuild from git, just re-bind
  the project in the desktop (engine init rebuilds the ledger + catalog).
