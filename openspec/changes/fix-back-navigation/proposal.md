# Proposal: fix-back-navigation (the test-detail back button, round 2)

## Why (owner, verbatim)

> "On a test detail the < back button does not work"

Round 1 of this report (2026-11-09) was the report's `#<rid>` selection law
(commit 85a3f48: open = PUSH, step = REPLACE, query always kept — measured
against the vendored awesome oracle). This round is a DIFFERENT surface with
the same symptom, plus law violations the new wiring introduced around it.

## The problem

**Reproduced live** (scratch server, demo seed; every report context walked:
tree click, search hit, deep link, `?nav=0` bare mount, run switch via the
topbar switcher, compare-crumb entry, back/forward cycling — all green; the
journey suite and `reportBackNavigation.spec.ts` stay green). The break is on
the DIRECT-COMPARE test-detail surface:

- `CompareResultsView` — the two-result diff page reached from the test
  detail's History-tab **vs** links, the results two-row pick, and SHAREABLE
  deep links — rendered `< Back` as `router.back()`: history roulette.
  Opened directly (a pasted link, a new tab, a bookmark — this URL exists to
  be shared), the history stack behind the entry is empty and the click did
  NOTHING: the literal owner report. In-app entries worked only by accident
  of what happened to sit behind the entry.
- Every sibling surface already follows the deterministic-back law
  (fix-one-shell's back-link law: "a back link to the section list"):
  ResourceState → the section list, DefectCompareView → the defect, the
  report's `(< back)` → the run overview. CompareResultsView was the only
  history-dependent back.

**Plus** the 85a3f48 query-keep law violated by test-detail links that
landed after it (a hash-only / partial location makes vue-router re-derive
the query from the given location alone, silently dropping the session
flags): the report's own last-runs strip cells
(`LastRunsStrip.vue`), the case detail's history rows
(`CaseDetailView.vue`), and the detail pane's vs links
(`ComposedResultDetail.vue` — both the history-tab and matrix forms).
A `?nav=0` bare embed would grow the app shell mid-session; a `?show=hidden`
maintainer deep link would lose its flag across the jump.

## What changes

- **Deterministic back on the compare view:** `< Back` becomes a
  router-link to the pair's run report (same-run `?run=` first, then the
  loaded pair's left side, then `?leftRun` — resolvable before the docs
  land), falling back to the runs list when no run is resolvable (guidance
  and error states included). The title names the destination ("Back to the
  run report" / "Back to test runs").
- **Query-keep on the deterministic back:** the session flags (`?nav=0`,
  `?show=hidden`) ride along; the compare's OWN pair params
  (`left/right/leftRun/rightRun/run/case`) are dropped — they belong to the
  compare page, not the report.
- **Query-keep on the deep links:** the last-runs strip cells, the case
  detail's history rows, and the vs links carry the flags
  (`query: { ...route.query }`, or the narrowed `sessionFlags()` for the
  compare-bound vs links).
- **Regression spec** (`web/tests/backContract.spec.ts`): pins the four
  deterministic-back cases (verified to FAIL on the pre-fix code) and the
  three query-keep surfaces. The report's own contexts stay pinned by
  `reportBackNavigation.spec.ts` (round 1), re-verified green.

## Impact

web: CompareResultsView, LastRunsStrip, CaseDetailView,
ComposedResultDetail + tests (backContract new, lastRunsStrip mount
updated — the component now reads route.query so its mounts install a
router). No API change. The run-pairing compare page (testrun-compare,
reached via the cross-run vs redirect) keeps its trail + browser Back —
verified live; a dedicated in-page back there is future work if the owner
wants it.
