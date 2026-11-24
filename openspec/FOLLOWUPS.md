# Follow-ups ledger — CLOSED

This side-channel is closed (2026-11-06). Every runnable item now
lives in openspec/changes/ where the spec law demands:

- **add-review-hygiene** — all server/web/data-plane findings
  (tracker leak, CSP-test mystery, isShellPath guard, launch gate,
  N3/N6/KPI bugs, archived remainders)
- **add-collapse-ui-updates** — CollapsibleSection fold-a11y +
  nav-collapse placement (lane running)

## Still blocked on the user (kept verbatim, never silently dropped)

- Em-dash placeholder sweep: ~25 sites render bare —/– as empty-value
  glyphs — decide: glyph carve-out or sweep
- add-case-collaboration 3.3b: manual authoring — user-blocked by
  design

New findings go into a change spec, never back into a ledger.

## add-custom-patterns — the case-view second-defect verb (BLOCKED, the owner's wording: "the second-defect verb in result detail + case view")

The verb is RESULT-scoped (`POST /results/{id}/defects`); the case
view has no single result to attach against. Needs an owner ruling:
which result(s) does a case-level attach target — the latest failure,
or every failure? Never a silent guess. The result-detail half is
landed (ResultDefectLinks).
