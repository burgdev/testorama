# Resolution policies: evidence-based defect verification as a layered rule

## Why

User decision 2026-11-04: the scope-only 7-day-quiet auto-verify is too
weak to be the general rule — absence of evidence with an arbitrary
horizon. Fixing stays MANUAL; verification becomes evidence-based and
configurable as a layered policy. This subsumes the defect-automation
plugin's N-consecutive-greens rule (core owns defect semantics;
plugins keep external systems — the plugin retains issue-closed sync).

## What Changes

### 1. The policy model (layered, always applied)

`resolution` policy resolved at `global > space (future) > project >
per-defect override` — the settings-plane house pattern; project may
tighten or replace, the effective source is visible (provenance badge).

Policy fields:
- `mode`:
  - `manual` — never auto-verify; humans close (fixed -> verified needs
    an explicit action).
  - `occurrence` (the new default) — a defect marked fixed auto-verifies
    after **N consecutive non-occurrences** (explicitly linked cases:
    N green latest-attempt runs after `fixed_at`; scope defects: N runs
    matching the scope with NO fingerprint/override match), optionally
    bounded by `withinDays` (if the bound passes without N, the defect
    STAYS fixed-unverified and surfaces in the triage queue for a human
    decision — never silently flips).
  - `quietWindow` — the legacy behavior (D days quiet), kept for
    compatibility, no longer the default.
- `N` (default 3), `withinDays` (optional, 0 = unbounded).

### 2. Semantics

- `fixed_at` still anchors everything; the state machine and written
  transitions are unchanged (history never rewrites; the run-verdict
  snapshot law untouched).
- The N-counter counts CONSECUTIVE evidence: an occurrence after
  `fixed_at` resets it (and per the standing law, if a HUMAN reopened,
  the defect is exempt from auto-verify for its lifetime —
  automation never fights the human).
- Policy evaluation rides the existing finish/sweep paths; the verify
  transition is written with the policy snapshot (mode, N, source) in
  the audit trail.

### 3. Migration of the old rule

`VerifyWindow` (triage.yaml) maps to a global `quietWindow` policy;
projects keep whatever the effective behavior was. The
defect-automation plugin's N-greens rule deprecates in favor of the
core policy (plugin keeps issue-closed sync + stays as an
event-driven alternative for exotic setups).

## Impact

Zones: internal/triage (policy resolution + occurrence counting +
verify transitions), migrations (policy storage on project settings +
per-defect override — next free number), the settings plane (global +
project surfaces; rides the planes-as-a-list IA), the defect
automation plugin docs, docs. Sequenced after add-triage-signature-ux
(same package; the language-families lane lands first).
