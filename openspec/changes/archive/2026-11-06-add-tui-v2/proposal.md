# TUI v2: designer-led parity round

## Why

The user's order (verbatim law): "Check the tui UI as well. Give it to
ux designer. Should have similar flow as web ui, where useful. Only do
basic settings at the moment, but use same grouping. I don't see test
results currently. Do the splitview as well, with a toggle for the test
list and grouping. Everything is controlled with letter, if possible
show them next to text (e.g. toggle [e])."

## What Changes

- **Phase 1 — Opus audit (claude-opus-5-5, read-only)**: walk the TUI
  (source + DESIGN.md/PRODUCT.md + a live terminal session capture —
  the designer reads internal/tui*, runs the TUI against the demo API,
  captures frames) against the web UI's flow: which web patterns map
  (two-panel report, list→detail, grouping, filters), which are
  terminal-native instead. Deliverable: P1/P2/P3 findings with
  concrete fixes — they become this change's 2.x tasks.
- **The standing requirements (user law, on top of the audit):**
  1. RESULTS VISIBILITY (P0 — the user cannot see test results today):
     diagnose and fix; a run's results must be browsable.
  2. SPLIT VIEW: a two-pane layout (list/tree + detail) like the web
     report, WITH a toggle for the test list AND for grouping.
  3. KEYBOARD-FIRST: every action on a letter key; hints rendered next
     to labels ("toggle [e]") — a keymap legend.
  4. SETTINGS (basic only) with the SAME GROUPING as the web settings
     IA (the topic sections; scope switcher vocabulary where it maps).
  5. FLOW PARITY where useful — the audit names the mappings; TUI
     conventions win where the web pattern is pointless in a terminal.
- **Non-goals**: full settings parity (basic only), mouse support,
  theming.

## Tasks

- [ ] 1.1 Opus TUI audit (source + live frames; findings → 2.x)
- [ ] 1.2 Spec amendments from the audit + Claude (sonnet) review of the amended spec
- [ ] 2.x implementation batches (created from the audit)
- [ ] 3.1 Final designer pass + review, commit, archive

## Blocked

- **4.3 defects web-open** — task line: "WEB-OPEN for most views: a key
  (e.g. [O]) opening the current context's deep link in $BROWSER — runs
  list/run detail/result detail (the #hash URL law), **defects**,
  dashboards when they land, settings".
  State: **BLOCKED: no TUI defects view exists — deferred to a future
  change.** The [O] deep-link law is delivered for every view the TUI
  has (runs list, run detail, result detail, cases, dashboards,
  attachment viewer, storage-exempt — it advertises no `web [O]`);
  defects cannot deep-link because the TUI has no defects surface at
  all (only defect-aware counters: knownFails/newFails).

## Fix-round notes (closing review)

- **4.6 palette entries**: `:dashboards` and `:storage` are registered;
  the attachment viewer intentionally has **no `:attachments` entry** —
  the viewer is strictly result-scoped (`o` opens one attachment from a
  result's folded rows; there is no global attachment list to jump to).
  Documented in the palette help (`?` overlay, tree + steps: the `o`
  row) rather than silently skipped.
- **4.6 settle flash**: a live run's SSE settle on the runs list arms a
  short-lived row tint (verdict-neutral, ~2s, discrete on→off decay —
  reduced-motion-safe; plain themes render nothing).
- **4.3 attachment viewer [O]**: found while adding the dashboards case
  — the viewer advertised `web [O]` but webURL had no `viewAttachment`
  case (dead hint, same bug class); fixed to open the attachment's
  direct web link (4.2).
