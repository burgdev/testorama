# Proposal: fix-codeql-spa-sweep

<change type="fix-security" scope="web">Resolve all twelve shipped SPA CodeQL JavaScript/TypeScript alerts plus two identical unflagged query copiers with measured fixes and visibility refactors</change>

## Why

GitHub CodeQL (`security-extended`, JavaScript/TypeScript analysis `2387292627`, 46 total results) ran after the repository went public. Two non-shipped results surfaced in PR check annotations and thirty-two under `web/tests/**` are excluded as non-shipped test fixtures by sibling `fix-codeql-first-sweep`. The remaining **twelve results under `web/src/**`** belong to the shipped Vue 3 SPA and are triaged and specified here (annex `triage.md`, measured on tip `7a954673` in a fresh lane clone). Round-1 review additionally identified **two identical unflagged Class C query copiers** (`MetricHistoryPanel` deep-link sync watcher and `SettingsView` `normalizeLegacyQuery`), absorbed into this batch by A16 (total: 14 sites across 13 files).

Empirical source inspection (including `vue-router` 4.6.4 `parseQuery`/`stringifyQuery`/`normalizeQuery`) and targeted Vitest probes established:

- **Twelve carried-query writers (10 flagged `js/remote-property-injection` + 2 absorbed Class C siblings)**: every key comes from browser URL query parameters (`route.query` / `from.query`), never from a Go API field, and writes one level deep into a fresh plain object literal. **Zero of twelve can pollute `Object.prototype` (`({}).polluted === undefined` on all classes).** However, **one site (`BoardWidgetView` `backHref`)** writes raw uncoerced values, mutating the local query object's prototype when an own `__proto__` entry holds an object and leaking inherited keys into `router.resolve` (`stringifyQuery` uses `for..in`); and across **all eleven non-`chromeFlags` sites**, real `vue-router` 4.6.4 `parseQuery` turns `?constructor=x` into `[Function, 'x']`, leaking `function Object()` / `function Array()` into written URLs (URL hygiene only, confirmed non-XSS: `vue-router` encodes query values and keeps schemes inside values; zero raw HTML sinks exist in the SPA save DOMPurify-sanitized `TorMarkdown`).
- **Exact division of labor (`Map` + `Object.fromEntries` vs `isSafeQueryKey`)**: `Map` + `Object.fromEntries` removes every CodeQL `PropWrite`/`DeleteExpr` sink and prevents own-object `[[Prototype]]` mutation (`CreateDataPropertyOrThrow`), **but** still produces own enumerable `__proto__`, `constructor`, and `prototype` keys. The shared `isSafeQueryKey` guard's `__proto__` drop is **load-bearing at the router boundary** (without it, `stringifyQuery` re-emits `__proto__=` into URLs and an array value at `BoardWidgetView` mutates `resolved.query`'s prototype inside `normalizeQuery`), while dropping `constructor` and `prototype` provides URL hygiene and legibility. Scope is strictly those three keys: upstream `vue-router` `parseQuery` still serializes native-function text for other `Object.prototype` keys (`toString`) or `Array.prototype`-colliding keys (`filter` when paired with `?__proto__=`).
- **One `js/insecure-randomness` site (`RunSwitcher`)**: `Math.random()` seeds only an ephemeral local DOM/ARIA id prefix (`uid`), never persisted or transmitted — **inert** (false positive triggered by the `uid` name heuristic). Replacing it with Vue 3.5's `useId()` (matching 15 sibling components) clears the alert deterministically.
- **One `js/identity-replacement` site (`web/src/lib/rsql.ts`)**: `o.replace(/=/g, '=')` inside `HL_RE` is a **dead-code no-op** — **inert on the current 9-operator `OPS` set** (`HL_RE.source` is byte-identical with true escaping), but a **latent `SyntaxError` hazard** if a regex-metacharacter operator is ever added. Replacing it with `escapeRegExp` removes the dead code and clears the alert.

By A16, all fourteen shipped SPA sites batch into one change (`fix-codeql-spa-sweep`), disjoint from `fix-codeql-first-sweep` (zero Go, zero `.github/codeql/`, zero `DEVELOPMENT.md`).

### Returned / deferred by name (A16)

- **~30 bare `{ ...route.query }` object-spread sites across 15 files** (`App.vue`, `DashboardFilterBar.vue`, `DashboardTabs.vue`, `DashboardBoardView.vue`, `LastRunsStrip.vue`, `router/routes.ts`, `ComposedResultDetail.vue`, `TestRunCompareView.vue`, `StyleguideView.vue`, `CaseDetailView.vue`, `CompareModeView.vue`, `DefectsView.vue`, `RunOverviewView.vue`, `TestRunReportView.vue`, `styleguide/sections/TorSheet.vue`): distinct non-`PropWrite` class (`CopyDataProperties`, never a CodeQL `js/remote-property-injection` sink, no `__proto__` setter invocation); returned to the queue as a separate class and excluded from every delta claim here.

## Owner-requirements table

| Ruling / Ask | Disposition |
|---|---|
| Measure all 12 `web/src/**` alerts from JS/TS SARIF: 10 `js/remote-property-injection`, 1 `js/insecure-randomness`, 1 `js/identity-replacement`; absorb the 2 unflagged Class C siblings (`MetricHistoryPanel`, `SettingsView`) and return the ~30 `{ ...route.query }` spread sites (15 files) by name (A16) | Absorbed whole (`triage.md`, `design.md` §1 & §4, §Returned / deferred by name) |
| Exact guard/construction claim: `Map` + `Object.fromEntries` vs load-bearing `__proto__` drop + `constructor`/`prototype` URL hygiene; promise only those 3 keys (no overclaim over `toString`/parse-mutated `filter`) | Absorbed whole (§Why, `design.md` §1, both spec deltas) |
| Spec-as-list under `openspec/changes/fix-codeql-spa-sweep/`; `design.md` <= 120 lines; code cited by symbol (A4); assembler under `~/.tmp-ci/cql-js-logs/build-deltas.py` | Absorbed whole (`proposal.md`, `design.md` <= 120 lines, `tasks.md`, `triage.md`, external assembler) |
| Purely behavioural deltas re-homed per A4: `web-ui-shell` `ADDED :: A carried query keeps only safe keys`, `web-ui-dashboards` `MODIFIED :: Focus in place and the single-widget embed` (mechanics stripped); `web-ui-query-builder` delta deleted (zero behaviour change; requirement cited without scenario, unit pin kept) | Absorbed whole (2 deltas via `~/.tmp-ci/cql-js-logs/build-deltas.py`, `0` lost words; non-delta requirements cited in §Impact and `design.md` §1) |
| Unit test pins per fix with named mutants (M3 covering EVERY touched Class B/C writer including `MetricHistoryPanel` & `SettingsView`; M4 testing two sibling `RunSwitcher` instances inside one Vue app) | Absorbed whole (`design.md` §2 M1–M5; `tasks.md` §§1–4) |
| A18 ruling per site with tightened proof matching A18's letter: empty `<template>`/`<style>` diff + audit of `<script setup>`/`.ts` hunks paired with pixel-identical pair OR master's explicit non-visual waiver at code review | Absorbed whole (`design.md` §3, §Impact, `tasks.md` §4.2) |
| Gates: `openspec validate --strict`, vocabulary, layout, `./devtool typos`, A4 line counts, `~/.tmp-ci/cql-js-logs/build-deltas.py --check --root` exit `0` (`0` lost words); devtool commands in `tasks.md` | Verified in `tasks.md` §0 and §4 |

## What Changes

1. **Shared prototype-key guard and `Map`-based query preservation** (`web/src/lib/chromeFlags.ts`):
   - Export `isSafeQueryKey(key: string): boolean` rejecting `'__proto__'`, `'constructor'`, and `'prototype'`.
   - Rewrite `withFlags` to accumulate outgoing entries in `new Map<string, string>()` (guarding both `from.query` and `patch` loops with `isSafeQueryKey`, using `Map.prototype.set`/`delete`) and return `Object.fromEntries(next)`.
2. **Eliminate dynamic bracket writes across the eleven remaining SPA carried-query copiers**:
   - `web/src/components/dashboards/BoardWidgetView.vue` (`backHref` computed): build `new Map<string, unknown>([['focus', wid.value]])`, skip `'title'`, `'theme'`, and `!isSafeQueryKey(k)`, pass `Object.fromEntries(q)` to `router.resolve`.
   - Class B (`String(first)`): `web/src/components/report/ComposedResultDetail.vue` (`watch(activeTab)`), `web/src/views/CompareResultsView.vue` (`backTarget`), `web/src/views/CompareModeView.vue` (`filteredQuery`, `backTarget`): build `new Map<string, string>()`, skip `!isSafeQueryKey(k)`, materialize with `Object.fromEntries(...)`.
   - Class C (`String(v)`): `web/src/views/CaseDetailView.vue` (`setTab`), `web/src/views/CasesView.vue` (`patchQuery`), `web/src/views/TestRunsView.vue` (`patchQuery`), `web/src/composables/useDefectsRoute.ts` (`carriedQuery`), plus absorbed unflagged siblings `web/src/components/MetricHistoryPanel.vue` (deep-link sync watcher) and `web/src/views/SettingsView.vue` (`normalizeLegacyQuery`): build `new Map<string, string>()`, skip `!isSafeQueryKey(k)`, materialize with `Object.fromEntries(...)`.
3. **Deterministic ARIA/DOM id in `RunSwitcher`** (`web/src/components/report/RunSwitcher.vue`):
   - Replace ``const uid = `rs-${Math.random().toString(36).slice(2, 9)}` `` with ``const uid = `rs-${useId().replace(/[^a-zA-Z0-9-]/g, '')}` `` using Vue 3.5's `useId()` (matching 15 sibling components).
4. **True RegExp metacharacter escaping in RSQL highlighter** (`web/src/lib/rsql.ts`):
   - Export `escapeRegExp(s: string): string` (`s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')`) and replace `OPS.map((o) => o.replace(/=/g, '='))` in `HL_RE` with `OPS.map(escapeRegExp)`.

## Impact

- **Spec deltas** (2 total, assembled via `~/.tmp-ci/cql-js-logs/build-deltas.py`, `0` lost words, purely behavioural per A4, zero overlap with `fix-codeql-first-sweep`):
  - `web-ui-shell` (`ADDED`: `A carried query keeps only safe keys`): behavioural contract that carried-query builders omit `__proto__`, `constructor`, and `prototype` while retaining legitimate session flags and query params (explicitly excluding bare spread forwards).
  - `web-ui-dashboards` (`MODIFIED`: `Focus in place and the single-widget embed`): behavioural addition that the standalone widget way-back link omits `__proto__`, `constructor`, and `prototype` without leaking inherited properties or `constructor` native-function text.
- **Requirements covered without deltas** (zero surface-specific behaviour change):
  - `web-ui-query-builder` → `The dialog expert mode` (`highlightRsql` `HL_RE.source` is byte-identical on all 9 `OPS`; unit pin M5 retained).
  - `web-ui-reports` → `Run context in nav` (`RunSwitcher` ARIA linkage unchanged under `useId()`), `Selection hash writes preserve the URL query` & `Detail tabs honesty and meta tabs`.
  - `web-ui-compare` → `The unified compare shell`; `web-ui-shell` → `Deterministic back affordances`; `web-ui-defects` → `Entry points consistent`; `web-ui-settings` → `Settings and Preferences name the page in the h1`.
- **A18 ruling**: **Zero pixels and zero user-visible interactions move across all fourteen sites** (logic-only edits in `.ts` / `<script setup>`). No UI review is owed; landing proof requires an empty `<template>`/`<style>` diff plus a code-review audit of every `<script setup>`/`.ts` hunk confirming only query-key filtering, `useId()`, and `escapeRegExp` were touched (zero rendered bindings/handlers moved), paired with either a pixel-identical pair or an explicit master A18 non-visual waiver recorded at code review.
