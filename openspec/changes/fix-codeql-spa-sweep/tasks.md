# Tasks — fix-codeql-spa-sweep

Section 0 records the spec lane's measurements, Round-1 fixes, and gates on
the lane clone (logs and assembler under `~/.tmp-ci/cql-js-logs/`). Sections
1–4 open ONLY after spec approval. Zero Go files, zero `.github/codeql/`
files, zero `<template>` edits, and zero `<style>` edits (A18).

## 0. Measurement, spec, Round-1 fixes & spec gates

- [x] 0.1 Extracted all 12 `web/src/**` alerts from CodeQL JS/TS SARIF
      `2387292627` (10 `js/remote-property-injection`, 1
      `js/insecure-randomness`, 1 `js/identity-replacement`), inspected
      `vue-router` 4.6.4 `parseQuery`/`stringifyQuery`/`normalizeQuery` plus
      CodeQL's `RemotePropertyInjectionCustomizations.qll` sink model, and
      measured every site class via uncommitted Vitest probes
      (`~/.tmp-ci/cql-js-logs/probe-vitest.log`, deleted before commit).
- [x] 0.2 Applied all four Round-1 fixes and three verbatim-trivial folds:
      absorbed the 2 unflagged Class C siblings (`MetricHistoryPanel`,
      `SettingsView`) and returned the 15-file `{ ...route.query }` spread
      family by name (A16); tightened the guard/construction claim to the
      3 prototype-chain keys without overclaiming; re-homed the deltas to
      purely behavioural `web-ui-shell` (`ADDED`) + `web-ui-dashboards`
      (`MODIFIED`) and dropped `web-ui-query-builder`; tightened the A18
      proof; moved the delta assembler to `~/.tmp-ci/cql-js-logs/build-deltas.py`;
      fixed sibling count (`15`), M3/M4 precision, and devtool commands.
- [x] 0.3 Assembled both deltas (`web-ui-shell` `ADDED`, `web-ui-dashboards`
      `MODIFIED`) via `~/.tmp-ci/cql-js-logs/build-deltas.py --root`,
      verified `--check --root` exits `0` with `TOTAL lost words: 0`, and
      passed `openspec validate fix-codeql-spa-sweep --strict`,
      `bash scripts/check-vocabulary.sh`, `bash scripts/check-layout.sh`,
      `./devtool typos`, and A4 line-count checks (`design.md` <= 120 lines).

## 1. Shared query-key guard & `withFlags` (`web/src/lib/chromeFlags.ts`)

- [x] 1.1 Export `isSafeQueryKey(key: string): boolean` rejecting `__proto__`,
      `constructor`, and `prototype` in `web/src/lib/chromeFlags.ts`.
- [x] 1.2 Rewrite `withFlags` to accumulate entries in `new Map<string, string>()`
      (applying `isSafeQueryKey` to both `from.query` and `patch` loops,
      using `Map.prototype.set`/`delete`) and return `Object.fromEntries(next)`.
      Pin in `web/tests/nav/chromeFlags.spec.ts` (M1).

## 2. Remaining eleven SPA carried-query copiers (`Map` + `isSafeQueryKey` + `Object.fromEntries`)

- [x] 2.1 `web/src/components/dashboards/BoardWidgetView.vue` (`backHref`):
      build `new Map<string, unknown>([['focus', wid.value]])`, skip `title`,
      `theme`, and `!isSafeQueryKey(k)`, and pass `Object.fromEntries(q)` to
      `router.resolve`. Pin in `web/tests/boardWidgetView.spec.ts` (M2).
- [x] 2.2 Class B (`String(first)`): refactor `ComposedResultDetail.vue`
      (`watch(activeTab)`), `CompareResultsView.vue` (`backTarget`), and
      `CompareModeView.vue` (`filteredQuery` and `backTarget`) to build
      `new Map<string, string>()`, skip `!isSafeQueryKey(k)`, and materialize
      with `Object.fromEntries(...)`. Pin every site in focused unit specs (M3).
- [x] 2.3 Class C (`String(v)`): refactor `CaseDetailView.vue` (`setTab`),
      `CasesView.vue` (`patchQuery`), `TestRunsView.vue` (`patchQuery`),
      `useDefectsRoute.ts` (`carriedQuery`), `MetricHistoryPanel.vue`
      (deep-link sync watcher), and `SettingsView.vue` (`normalizeLegacyQuery`)
      to build `new Map<string, string>()`, skip `!isSafeQueryKey(k)`, and
      materialize with `Object.fromEntries(...)`. Pin every site in focused
      unit specs including `defectsRoute.spec.ts`, `metricsPanel.spec.ts`,
      and `settingsShell.spec.ts` (M3).

## 3. Deterministic DOM id & RSQL RegExp escaping

- [x] 3.1 `web/src/components/report/RunSwitcher.vue`: import `useId` from
      `'vue'` and replace the `Math.random()` `uid` initializer with
      `` `rs-${useId().replace(/[^a-zA-Z0-9-]/g, '')}` ``. Pin two sibling
      `RunSwitcher` instances inside one Vue app in
      `web/tests/reportV3RunSwitcher.spec.ts` (M4).
- [x] 3.2 `web/src/lib/rsql.ts`: export `escapeRegExp(s: string): string`
      (`s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')`) and replace
      `OPS.map((o) => o.replace(/=/g, '='))` in `HL_RE` with
      `OPS.map(escapeRegExp)`. Pin in `web/tests/rsql.spec.ts` (M5).

## 4. Proofs, mutants & landing web gates

- [x] 4.1 Run `./devtool web test` (typecheck + unit suite + lint) or focused
      Vitest runs (`--maxWorkers`) covering every touched file (`chromeFlags`,
      `boardWidgetView`, `composedResultDetail`, `compareResultsView`,
      `compareShell`/`fixCompareUnified`, `caseMasterDetail`/`caseCollab`,
      `runsFilterBar`/`runsViewOptions`, `defectsRoute`, `metricsPanel`,
      `settingsShell`, `reportV3RunSwitcher`, `rsql`, `torFilter`), and prove
      mutants M1–M5 red in scratch copies, restored cleanly.
- [x] 4.2 Run standing web gates: `bash scripts/token-lint.sh`, law specs
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`), `./devtool web lint`, and satisfy A18's
      landing proof: empty `<template>`/`<style>` diff + code-review audit of
      every `<script setup>`/`.ts` hunk confirming only query-key filtering,
      `useId()`, and `escapeRegExp` were touched (zero rendered bindings or
      handlers moved), paired with either a pixel-identical pair or an
      explicit master A18 non-visual waiver recorded at code review.
- [x] 4.3 Run spec & repo gates:
      `python3 ~/.tmp-ci/cql-js-logs/build-deltas.py --check --root <clone>`
      (exit `0`, `TOTAL lost words: 0`),
      `openspec validate fix-codeql-spa-sweep --strict`,
      `bash scripts/check-vocabulary.sh`, `bash scripts/check-layout.sh`,
      and `./devtool typos`.
