# Design — fix-codeql-spa-sweep

Triage annex: `triage.md` (12 shipped `web/src/**` alerts from CodeQL JS/TS
SARIF `2387292627` + 2 absorbed unflagged Class C siblings, measured on tip
`7a954673`). Disjoint from `fix-codeql-first-sweep` (zero Go, zero CI/CodeQL
config, zero docs).

## 1. Rulings (code cited by symbol)

- **Guard & construction split (R1–R3)**: `Map` + `Object.fromEntries`
  eliminates CodeQL `PropWrite`/`DeleteExpr` sinks and prevents own-object
  `[[Prototype]]` mutation (`CreateDataPropertyOrThrow`), yet still yields own
  `__proto__`, `constructor`, and `prototype` keys. `isSafeQueryKey` dropping
  `__proto__` is **load-bearing at the router boundary** (without it,
  `stringifyQuery` re-emits `__proto__=` and an array value mutates
  `resolved.query`'s prototype inside `normalizeQuery`); dropping `constructor`
  and `prototype` is **URL hygiene and legibility** (non-XSS: router encodes
  values and keeps schemes inside values; zero unsafe HTML sinks save
  DOMPurify-sanitized `TorMarkdown`). The spec promises ONLY those three keys
  (upstream `vue-router` `parseQuery` still produces native-function text for
  `toString` and parse-mutated `filter`).
- **R1 — Shared guard & `withFlags` (`web/src/lib/chromeFlags.ts`, Class D, INERT)**:
  export `isSafeQueryKey(k)` rejecting `__proto__`, `constructor`, `prototype`;
  rewrite `withFlags` onto `new Map<string, string>()` with `isSafeQueryKey`
  on both `from.query` and `patch` loops, returning `Object.fromEntries(next)`.
  Delta: `web-ui-shell` → `A carried query keeps only safe keys` (`ADDED`).
- **R2 — Widget back link (`web/src/components/dashboards/BoardWidgetView.vue`, Class A, INERT global / REAL local-proto & URL-leak edge)**:
  `backHref` computed writes raw `q[k] = v` (mutating local `q`'s prototype on
  own-`__proto__` objects and leaking inherited keys / `constructor` text into
  `backHref`): build `new Map<string, unknown>([['focus', wid.value]])`, skip
  `title`, `theme`, and `!isSafeQueryKey(k)`, pass `Object.fromEntries(q)`.
  Delta: `web-ui-dashboards` → `Focus in place and the single-widget embed` (`MODIFIED`).
- **R3 — String-coerced query copiers (10 sites, Classes B & C, all INERT)**:
  Class B (`String(first)`): `ComposedResultDetail` tab-sync watcher,
  `CompareResultsView` `backTarget`, `CompareModeView` `filteredQuery` &
  `backTarget`. Class C (`String(v)`): `CaseDetailView` `setTab`, `CasesView`
  `patchQuery`, `TestRunsView` `patchQuery`, `useDefectsRoute` `carriedQuery`,
  plus **2 absorbed unflagged siblings**: `MetricHistoryPanel` deep-link sync
  watcher and `SettingsView` `normalizeLegacyQuery`. Replace `{}` + bracket
  writes with `new Map<string, string>()`, skip `!isSafeQueryKey(k)`, pass
  `Object.fromEntries(...)`. Delta: `web-ui-shell` (`ADDED` above); surface
  requirements unchanged (`web-ui-reports`, `web-ui-compare`, `web-ui-defects`,
  `web-ui-settings`, `web-ui-shell` `Deterministic back affordances`).
  **Returned by name (A16)**: ~30 `{ ...route.query }` spread sites across 15
  files (`App.vue`, `DashboardFilterBar.vue`, `DashboardTabs.vue`,
  `DashboardBoardView.vue`, `LastRunsStrip.vue`, `router/routes.ts`,
  `ComposedResultDetail.vue`, `TestRunCompareView.vue`, `StyleguideView.vue`,
  `CaseDetailView.vue`, `CompareModeView.vue`, `DefectsView.vue`,
  `RunOverviewView.vue`, `TestRunReportView.vue`, `styleguide/sections/TorSheet.vue`).
- **R4 — Deterministic DOM id (`web/src/components/report/RunSwitcher.vue`, INERT)**:
  `uid` seeds only local ARIA/DOM attributes; replace `Math.random()` with Vue
  3.5 `` `rs-${useId().replace(/[^a-zA-Z0-9-]/g, '')}` ``. Requirement:
  `web-ui-reports` → `Run context in nav` (no delta).
- **R5 — RegExp escaping (`web/src/lib/rsql.ts`, DEAD CODE / LATENT HAZARD)**:
  export `escapeRegExp(s)` (`s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')`) and
  replace `OPS.map((o) => o.replace(/=/g, '='))` in `HL_RE` with
  `OPS.map(escapeRegExp)` (byte-identical `HL_RE.source` on current `OPS`;
  prevents `SyntaxError` on future metacharacter ops). Requirement:
  `web-ui-query-builder` → `The dialog expert mode` (no delta; pin M5 kept).

## 2. Acceptance (Pins & Mutants)

| ID | Pin (behavioural unit test — red before, green after) | Mutant (must red the pin) |
|---|---|---|
| M1 | `chromeFlags.spec.ts`: `isSafeQueryKey` rejects `__proto__`, `constructor`, `prototype`; `withFlags` drops all three from `from.query` and `patch` (including own `__proto__` object/array) while preserving flags and `Object.prototype` | Drop `isSafeQueryKey` in `withFlags` -> test reds |
| M2 | `boardWidgetView.spec.ts`: `backHref` drops `?constructor=x`, `?prototype=y`, and own `__proto__` (object or array — no inherited-key leak and no `resolved.query` prototype mutation) while keeping `focus` and valid filters | Restore raw `q[k] = v` or drop `isSafeQueryKey` in `BoardWidgetView` -> test reds |
| M3 | Focused unit pins for every touched Class B/C writer (`ComposedResultDetail`, `CompareResultsView`, `CompareModeView` both sites, `CaseDetailView`, `CasesView`, `TestRunsView`, `useDefectsRoute`, `MetricHistoryPanel`, `SettingsView`): omit `__proto__`, `constructor`, `prototype` (no `constructor` native-function leakage) while keeping valid params and `({}).polluted === undefined` | Drop `isSafeQueryKey` in any touched Class B/C writer -> that writer's pin reds |
| M4 | `reportV3RunSwitcher.spec.ts`: two sibling `RunSwitcher` instances inside one Vue app emit distinct CSS-selector-safe `aria-controls`/`id` attributes with zero `Math.random` calls (`vi.spyOn(Math, 'random')` count `0`) and working active-option `querySelector` | Restore `Math.random()` in `RunSwitcher` `uid` -> spy pin reds |
| M5 | `rsql.spec.ts`: `escapeRegExp` escapes RegExp metacharacters so `new RegExp(escapeRegExp('*='))` compiles and matches; `highlightRsql` emits `kind: 'op'` and verbatim round-trip for every operator in `OPS` | Revert `escapeRegExp` to `.replace(/=/g, '=')` -> `escapeRegExp` pin reds |

## 3. A18 Ruling (Zero Pixels, Zero Interactions Move)

No UI review is owed: all fourteen sites touch `<script setup>` / `.ts` logic
only (zero `<template>`/`<style>` edits, zero rendered pixel or valid
interaction changes). Landing proof per A18's letter: empty
`<template>`/`<style>` diff + code-review audit of every `<script setup>`/`.ts`
hunk confirming only query-key filtering, `useId()`, and `escapeRegExp` were
touched (zero rendered bindings/handlers moved), paired with either a
pixel-identical pair or an explicit master A18 non-visual waiver at code review.

## 4. Zone Map (disjoint from `fix-codeql-first-sweep`)

- `web/src/lib/chromeFlags.ts`, `web/src/lib/rsql.ts`, `web/src/composables/useDefectsRoute.ts`
- `web/src/components/dashboards/BoardWidgetView.vue`, `web/src/components/MetricHistoryPanel.vue`
- `web/src/components/report/ComposedResultDetail.vue`, `web/src/components/report/RunSwitcher.vue`
- `web/src/views/CaseDetailView.vue`, `web/src/views/CasesView.vue`, `web/src/views/CompareResultsView.vue`, `web/src/views/CompareModeView.vue`, `web/src/views/TestRunsView.vue`, `web/src/views/SettingsView.vue`
- Focused unit specs under `web/tests/` (implementation lane only) pinning M1–M5 for all 13 touched `web/src/` files.
- `openspec/changes/fix-codeql-spa-sweep/`
- **OUTSIDE (never touched)**: Go packages, `.github/codeql/**`, `.github/workflows/**`, `DEVELOPMENT.md`, `docs/`, and the 15-file `{ ...route.query }` spread family.
