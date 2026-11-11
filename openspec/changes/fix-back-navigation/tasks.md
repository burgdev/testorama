# Tasks

- [x] Reproduce: walk every test-detail back context live (scratch server,
      demo seed) — report tree click / search hit / deep link / `?nav=0`
      bare / run switch (topbar switcher, All-runs toggle) / compare-crumb
      entry / browser back-forward cycling / ResourceState back links / the
      compare vs flows; confirm which surface breaks.
- [x] Root-cause: CompareResultsView's `< Back` = `router.back()` (a no-op
      on directly-opened shareable links — the owner report), plus the
      85a3f48 query-keep law violated by LastRunsStrip cells, the case
      detail's history rows, and the detail pane's vs links.
- [x] Fix: the deterministic back (router-link to the pair's run report,
      runs-list fallback; session flags kept, compare pair params dropped).
- [x] Fix: query-keep on the report deep links (strip cells, case history
      rows, vs links carry the flags).
- [x] Regression spec: `web/tests/backContract.spec.ts` — the deterministic
      back (4 cases, verified failing on pre-fix code) + the query-keep
      surfaces (3 cases).
- [x] Gates: `pnpm vue-tsc -b` clean; `pnpm vitest run` (new + neighbor
      specs green; the moving defects/background-loading flakes fail in the
      parallel full run and pass isolated, pre-existing — none in files
      this lane touched); `just journey` 30/30 on the fixed build; live
      proof of all three fixed flows on the scratch server.
