# Tasks

## 1. Probes (written first, confirmed red)

- [x] `web/tests/reportBackNavigation.spec.ts`: back-push parity,
      query preservation (select + dismiss), step-replace, drill-down
      push, in-app back regression guard — 4/5 red pre-fix

## 2. Fix

- [x] `writeSelectionHash(hash, 'push'|'replace')` + query
      preservation; `selectResult` pushes, `goNeighbor` replaces,
      `clearSelection` replaces, `openFailureGroup` pushes
      (web/src/views/TestRunReportView.vue)
- [x] History-dot push + history-tab run links carry route.query
      (web/src/components/report/ComposedResultDetail.vue)
- [x] Comments corrected (view URL-law header; routes.ts stale
      "replaceState, never history spam")

## 3. Verify

- [x] `cd web && TMPDIR=$HOME/.tmp-ci just check` clean (vue-tsc)
- [x] `cd web && just lint` — zero findings in touched files
- [x] `pnpm vitest run tests/reportV3List.spec.ts
      tests/composedResultDetail.spec.ts tests/testRunReport.spec.ts
      tests/reportBackNavigation.spec.ts --maxWorkers=4` — 133 green
