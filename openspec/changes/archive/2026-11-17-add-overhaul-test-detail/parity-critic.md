# Parity + vision critic round (overhaul-test-detail)

Pairs captured on the fresh builds (the scratch journey server 8891
rebuilt from this tree; the demo 8670 rebuilt for the property-rich
runs), both themes; ours-vs-awesome pairs from the canonical chores
(`just parity-capture`, `meta-tab-capture.mjs`), the ours-beyond-parity
tab bodies from the change's capture script. Pairs live under
`.parity/pairs/2026-11-17T14-26-59/`, `.parity/meta-tab/` and
`_work/overhaul-test-detail/captures{,-demo}/` — transient evidence
per the allure-parity law; THIS file is the durable record.

## Round 1 — the metadata pair (ours-meta vs awesome-meta, both themes)

**~90% structural parity, no P1.** Verified: count integrity (Executor
2 = 2 rows, Other 7 = 7 rows, the tab badge 9 = the sum; the donut's
chips reconcile with the Tests badge and the pass rate), the ~32px row
rhythm, the fixed value-column start across sections, uniform chip
treatment, hairline section separators, the count-pill anatomy
mirroring Allure's "Labels 10".

Findings and fates:

- **P2 long value clipped with no recovery affordance** (the platform
  chip truncates) — **FALSE POSITIVE, already afforded**: the chip
  carries `:title="v"` (the full value on hover) + the Copy popup
  (MetadataSection lines 143-152, the fix-meta-tab anatomy). A static
  screenshot cannot show either. No change.
- P3 Attachments badge absent — zero-suppression is the convention;
  this run carries no globals. Correct.
- P3 status-casing drift (header `failed` vs overview `Failed`) —
  pre-existing surfaces (StatusChip vs the overview pill), outside
  this change's zone.
- P3 single-column density — the pane's one-column adaptation is the
  fix-meta-tab lane's recorded decision (keys like `ci.duration_ms`
  have no break points); the collapse (show-more over 8) stays.
- P3 mixed key notation — data, not UI.

## Round 2 — the Defects master-detail (ours, both themes)

Structurally sound: no overlap, no clipping, no double scrollbars,
cross-pane counts and timestamps consistent, the truncated left title
matches the right pane's full title.

Findings and fates:

- **P1 merge-suggestion row missing** — **DATA-HONEST, not a bug**:
  the demo's queue suggestions all carry `defectId: null` (new-defect
  confirms, not merge candidates); the section lists only candidates
  INTO this run's defects (the registry's own `merging` semantics —
  DefectsView's `confidence==='medium' && !!s.defectId`). **Folded the
  honest empty note anyway** ("No merge suggestions for this run's
  defects." when the run has defects but none ride them) — the
  section header never promises silently.
- **P2 the 12× vs "1 test in this run" ambiguity** — REAL: the row's
  `occurrences` is the defect's PROJECT-WIDE count (the list API's
  field), the right pane counts THIS run's tests. **Folded**: the
  row's title now names the scope ("N occurrences across all runs —
  click to show this run's tests with this defect").
- **P2 selection affordance too subtle** — **Folded**: the selected
  row carries a 3px inset accent bar + the dim count re-inks to
  secondary on the tint (verified live: `box-shadow: inset 3px 0 0
  rgb(31,169,108)`).
- P3s (the `(< back)` casing, the separator glyphs, the two
  Defects-bound links) — pre-existing grammar / different destinations
  (the defect's own page vs the run-scoped registry); no change.

## Live verification (the rebuilt demo, both folds in)

- The defect row selects in-pane (aria-pressed, accent bar), the right
  plane lists this run's tests with the joined display name, the empty
  note renders, the entry-posture back reads "Back to test runs" and
  never disables.
- The overview's trend carries the run-link strip (20 anchors, report
  hrefs) and the triage chips (flaky/untriaged/known) ride the totals
  card.
- The tab strip: Tests 16 · Meta 9 · Defects 1 · Attachments
  (zero-suppressed) — the counts reconcile.
