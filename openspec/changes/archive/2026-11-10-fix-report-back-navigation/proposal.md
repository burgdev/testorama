# Fix the report test-detail back navigation

## Why

Owner report (2026-11-09, demo round, verbatim — recorded in
add-defect-view-refactoring's proposal): "On a test detail the < back
button does not work."

Measured root cause (the parity oracle first — the vendored awesome
dist, `internal/reports/vendor/awesome/app-*.js`): awesome's
result-open navigation PASSES NO `replace` (push), only its in-detail
tab switches use `replace:!0`. Browser Back from an open test in
awesome therefore deselects and returns to the overview INSIDE the
report.

Testorama's `#<resultId>` selection wrote the hash with REPLACE-only,
hash-only locations — two broken affordances:

1. **Back exits the report.** `selectResult` (tree row, search hit,
   prev/next) and `openFailureGroup` used `router.replace({ hash })`:
   no history entry exists for "detail open", so browser Back (and the
   mouse back button) leaves the report entirely instead of returning
   to the overview — for an Allure-trained user, back "does not work".
   The in-app `(< back)` itself stayed functional, which is why unit
   probes around it stayed green while the behavior was still wrong.
2. **Every hash write wiped the URL query.** vue-router re-derives the
   query from the given location alone (`rawLocation.query || {}` in
   the installed dist): a `{hash}`-only location silently drops
   `?nav=0` and `?show=hidden`. Verified live on the demo: selecting a
   test in a bare `?nav=0` embed spontaneously grew the app shell; a
   `?show=hidden` maintainer deep link would lose its flag
   mid-session (true-ups and fetch-by-id then query without it).

## What changes

1. **Open = push, step = replace** (web/src/views/TestRunReportView.vue,
   one `writeSelectionHash` helper): opening a test (tree/search
   selection, failure-group drill-down) PUSHES; rapid stepping
   (prev/next + arrows) REPLACES the selection entry (a walk never
   piles history entries — Back after ten arrows lands on the
   overview, not on selection nine); dismissal (`(< back)`, Overview,
   the close X) stays REPLACE — a dismissal, not a navigation.
2. **Query preservation on every selection hash write**: the helper
   (and ComposedResultDetail's history-dot push + history-row links)
   carries `{ ...route.query }` — `?nav=0` bare embeds stay bare,
   `?show=hidden` deep links keep their maintainer flag.
3. **The route.hash watcher stays the one source of truth** (deep
   links, back/forward, same-run pushes) — unchanged; the push now
   additionally exercises it on back/forward.
4. **Failing probes first** (`web/tests/reportBackNavigation.spec.ts`):
   Back-from-detail returns to the overview inside the report
   (forward re-opens), stepping never piles entries, the drill-down
   is its own entry, the query survives select and dismiss, and a
   regression guard pins the in-app `(< back)` close.

Non-goals: no changes to the vendored viewer, no new routes, no
LastRunsStrip link changes (same query-drop disease, different lane's
component — flagged, not touched).

## Tasks

- [x] Probe file written first and confirmed RED (4/5) on the
      pre-fix tree
- [x] `writeSelectionHash` helper: open=push / step=replace +
      query preservation (TestRunReportView)
- [x] Failure-group drill-down pushes; prev/next steps replace
- [x] History-dot push + history-row links keep route.query
      (ComposedResultDetail)
- [x] Stale "replaceState, never history spam" comments corrected
      (view header + routes.ts)
- [x] All probes green; the mandated suites green
      (reportV3List, composedResultDetail, testRunReport, 128+5)
- [x] `just check` (web) clean, `just lint` zero new findings
