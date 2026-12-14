# Tasks: add-report-ux-refinements

## 1. Split separator unification

- [x] 1.1 Shared separator style (compare treatment, thinner line,
      centered drag handle on hover, keyboard-resizable preserved) used
      by BOTH the report list/detail split and the compare entry split;
      tokenized in brand.css (DESIGN.md additions listed in the lane
      report — the fonts lane owns DESIGN.md this cycle)
- [x] 1.2 Width bounds: lower min-width both panes (240 list / 280
      content); left/list pane max-width 560px (500-600 band)
- [x] 1.3 Spec delta + tests (a11y attributes, bounds) —
      specs/ui-refactor delta; tests/splitDivider.spec.ts + the updated
      report split suites

## 2. Overview as the report default

- [x] 2.1 Report route with no selection renders the Overview dashboard
      (no "Select a test" empty state) — composed RunOverviewView,
      embedded (no Show report button)
- [x] 2.2 Closing a test (or clicking Overview) returns to the overview
      pane; nav is `(< back)` + `(Overview)`
- [x] 2.3 Run-detail route retired: redirects to the report route;
      links updated (nav.ts, App.vue highlight, the report's own old
      Overview button); journey updated
- [x] 2.4 Tests: route redirect, overview render, nav behaviors —
      tests/runViewAndMarkers.spec.ts (rewritten), testRunReport.spec.ts

## 3. Background loading

- [x] 3.1 Finished runs: background check at 45s (30-60 band) + on tab
      re-focus (visibilitychange), as a cheap summary-projection compare
      FIRST; heavy refetch only when it changed
- [x] 3.2 NO-FLICKER: unchanged data never rebuilds the test list
      (identity-stable run/results guards); scroll/selection/expanded
      state survive refreshes (tests with a fake clock + injected
      responses — tests/reportBackgroundLoading.spec.ts)
- [x] 3.3 Live runs unchanged (SSE arrivals; refresh on events)
- [x] 3.4 The 3s polling-fallback interval no longer drives full
      refetches for finished runs (the live store's onResume advisory
      gains the cheap-check gate in the report view; the store itself is
      untouched — other consumers keep their contract)
- [x] 3.5 Spec delta (specs/ui-refactor); the server-side meta endpoint
      noted as follow-up (server zone busy with orgs-slice-2)
