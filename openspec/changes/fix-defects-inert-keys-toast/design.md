# Design — fix-defects-inert-keys-toast

Measured on tip `ad108e72` (clone `~/.tmp-ci/kb-spec`, logs under
`~/.tmp-ci/kb-spec-logs/`) against precut4 tip `b2800547`
(`~/.tmp-ci/landing-precut4-logs/`).

## 1. Measures

| Probe | Tip / Context | Measured result | Log |
|---|---|---|---|
| Whole suite (`--maxWorkers=2`) | `b2800547` (`precut4`) | **0/2 PASS (2/2 FAIL)**: `defectsWorkflows.spec.ts` `8266 ms` / `8623 ms`; inert-keys cell `65 ms` / `78 ms`, `expected 1 to be +0` | `landing-precut4-logs/unit-suite.log`, `tz-utc-web-unit.log` |
| Whole suite (`--maxWorkers=2`, non-interfering probe) | `ad108e72` (idle box) | **1/1 PASS** (`429.70 s`, `323/323` passed; `suite-run1.log` also passed `323/323` in `429.13 s`) | `suite-run2.log`, `suite-run1.log` |
| File alone (`defectsWorkflows.spec.ts`, unmodified) | `ad108e72` (warm post-install) | **2/3 PASS (1/3 FAIL)**: run 1 (`tests 8.44 s`) failed at inert-keys cell, `expected 1 to be +0` | `alone-3x.log` |
| File alone (toast-push stack probe) | `ad108e72` | **9/10 PASS (1/10 FAIL)**: run 5 (`tests 8.11 s`, cell `58 ms`) failed with zero `toast.push` inside inert-keys cell; `#3 dismiss` -> inert-keys gap `3478 ms + ~22 ms = 3500 ms` | `alone-probe.log` |
| File alone (unmodified, quiet idle box) | `ad108e72` | **10/10 PASS** (`tests 7.20 s`, `#3 dismiss` -> inert-keys gap `3234–3294 ms`, `~206–266 ms` short of `3500 ms`) | `clean-alone-10x.log` |
| 2 concurrent vitest files (`--maxWorkers=2` load shape) | `ad108e72` (20 runs beside `defectsCustomPatterns.spec.ts`) | **`6/20` (`30%`)** reached inert-keys assertion with `samePinia=false` (`activePinia=#11`, hijacked by `#1 confirm-as-new`'s `3500 ms` timer) | `sweetspot.log`, `ss-9..20-a.log` |
| 8 CPU-burn loops (heavy saturation) | `ad108e72` (11 runs, `tests ~20.8 s`) | **10/11 PASS (1/11 FAIL)**: run 11 failed sibling cell `link` (`toastWith` returned `undefined` after `#6 close-as-fixed-now`'s `3500 ms` timer hijacked `activePinia` to Pinia `#8`) | `alone-busy.log`, `alone-busy2.log` |
| Artificial latency (`PROBE_DELAY_MS=300` post-mount) | `ad108e72` (non-interfering probe) | **FAIL (`rc=1`)**: `mountPinia=#23`, `activePinia=#13`, `mountToasts=[]`, `activeToasts=[{"id":18,"kind":"info","text":"Ignored in future (sug-1).","action":{"label":"Undo"}}]` | `controlled-verify.log`, `controlled-repro3.log` |
| Runtime prototype of `drainToasts` & post-unmount `piniaOf` | `ad108e72` (fake timers) | **3/3 PASS (`28 ms`)**: reproduces exact `3500 ms` hijack without drain; prevents it through `10_000 ms` with drain; `piniaOf(w)` survives `w.unmount()` | `probe-pinia.log` |

## 2. Mechanism (symbol by symbol) & Ruling

1. **Product audit**: `DEFECTS_KEY_ROWS` / `installDefectsKeys`
   (`web/src/components/defects/keymap.ts`), `detailKey` / `detailAccepts`
   (`web/src/components/defects/DefectView.vue`), `onRightKeydown`
   (`web/src/views/DefectsView.vue`), and `installGlobalKeys`
   (`web/src/components/ui/keys.ts`) bind none of `[`, `]`, `o`, `b`.
   `confirmCursorRow` (`c`) shares no handler with them. On `mountPinia`
   (`toastsOf(wrapper)`), pressing `[`, `]`, `o`, `b` emits zero toasts.
   `openspec/specs/web-ui-defects/spec.md` has no requirement to
   register `[`, `]`, `o`, or `b` (and `KeyboardHelp` never lists inert
   keys); `"registered"` in the cell's title is a pre-S4
   `runDefectsKeymap` test phrase, not a product deviation.
2. **Real-timer leak + Pinia `activePinia` hijack**: Earlier real-timer
   cells in `web/tests/defectsWorkflows.spec.ts` push toasts through
   `useToastStore.push` (`web/src/stores/toast.ts`), which stores a
   `setTimeout(() => this.dismiss(id), ttl)` handle in module-scope
   `timers` via `rearm` (`ttlOf`: `3500 ms` plain, `6000 ms` error,
   `8000 ms` with action). Specifically, cell `#3 dismiss` on Pinia
   `#13` pushes toast `#18` (`"Ignored in future (sug-1)."`, `action:
   Undo`, `8000 ms`) from `DismissSuggestionAsk.vue` (`dismiss`) and
   toast `#19` (`"Suggestion dismissed"`, plain, `3500 ms`) from
   `DefectsView.vue` (`onSuggestionDismissed`). Neither `wrapper.unmount`
   (Pinia's `install` registers no unmount disposal hook) nor
   `defectsWorkflows.spec.ts`'s `afterEach` cancels those timeouts.
3. Exactly `3500 ms` later (`t = t_push + 3500 ms`, hitting mid-cell
   during `occurrence keys [ ] o b` whenever total file runtime sits in
   the `8.1–8.6 s` band), `Timeout._onTimeout` fires `dismiss` on Pinia
   `#13`'s toast store. Pinia's `wrappedAction` (`createSetupStore` ->
   `action` in `pinia`) unconditionally executes `setActivePinia(pinia)`,
   overwriting global `activePinia` from the current cell's Pinia (`#23`)
   back to `#13`, then removes `#19` while leaving `#18` (`"Ignored in
   future (sug-1)."`, alive until `+8000 ms`) as the sole remaining
   toast. Bare `useToastStore().toasts.length` reads Pinia `#13` and
   fails `expected 1 to be +0`. The same hijack on `#6`/`#7`/`#8`/`#1`
   empties `useToastStore()` mid-cell during positive reads such as
   `link` (`alone-busy.log` run 11).
4. **Ruling — Shape (b), test-hygiene fix**: Zero edits under
   `web/src/`. Production (`web/src/main.ts`) creates one Pinia for the
   SPA lifetime, and `useToastStore.dismiss` already clears its timeout
   via `clearTimeout` and `timers.delete`. No UI review is owed (A18).

## 3. Fix Design

- **`web/tests/helpers/stableFact.ts`**: add `drainToasts(target:
  VueWrapper | Pinia): void`:
  - Resolve `pinia` via `'state' in target ? target : piniaOf(target)`.
  - Fast no-op when `!('toast' in pinia.state.value)` (public `Pinia`
    API only; never instantiates `toast` or mutates `activePinia`).
  - Save `prev = getActivePinia()`, obtain `store = useToastStore(pinia)`,
    call `store.dismiss(t.id)` for each snapshot element of
    `[...store.toasts]` (cancelling every timeout in `toast.ts`'s
    `timers` map), reset `store.queue = []`, and restore
    `setActivePinia(prev)` if `prev !== pinia`.
- **`web/tests/helpers/stableFact.spec.ts`**: deterministic `< 1 ms`
  fake-timer pins for `drainToasts` (reproducing the `3500 ms`
  `activePinia` hijack without drain, proving drain after
  `wrapper.unmount()` keeps `getActivePinia()` on `piniaB` through
  `10_000 ms`, proving `piniaOf(w)` works post-unmount, and proving the
  unused-store no-op preserves `activePinia`).
- **`web/tests/defectsWorkflows.spec.ts`**:
  - Register hooks in Vitest LIFO (`stack`) order so every cell (pass or
    fail) runs: (1) `createTrackedMount()` unmount + `openLayers()` check
    first; (2) `drainToasts(p)` for every Pinia recorded by
    `mountDefects()` second (covering BOTH manually-unmounted and
    auto-unmounted wrappers, while the cell's real or fake clock is
    still live); (3) body wipe, `vi.useRealTimers()`, and
    `sessionStorage.clear()` third.
  - Eliminate all bare `useToastStore()` calls: route `toastWith`,
    `runAction`, `Enter on a focused control`, and `occurrence keys [ ]
    o b` through `toastsOf(wrapper)` / `useToastStore(piniaOf(wrapper))`.
  - In `occurrence keys [ ] o b`, assert `toastsOf(wrapper)` has length
    `0`, `routerPush` was not called, and no mutating API call fired.
  - Register one `onTestFinished` check on `#3 dismiss` asserting
    `useToastStore(p).toasts` is empty post-`afterEach` (catching a
    dropped `drainToasts` deterministically without wall-clock sleeps).

## 4. Acceptance & Mutants

| ID | Mutant (scratch edit, then restored) | Expected red oracle |
|---|---|---|
| M1 | Wire one of `[`, `]`, `o`, `b` in `keymap.ts` or `DefectsView.vue` to push a toast (e.g. `toast.info(...)`) | `occurrence keys [ ] o b` in `defectsWorkflows.spec.ts` reds on `toastsOf(wrapper)` length `1 != 0` |
| M2 | Revert `occurrence keys [ ] o b` to bare `useToastStore().toasts.length` AND drop `drainToasts` from `afterEach` | Deterministic `3500 ms` hijack (`PROBE_DELAY_MS=300` or `stableFact.spec.ts` hijack pin) reds `expected 1 to be +0` (`"Ignored in future (sug-1)."`) |
| M3 | In `drainToasts`, replace `store.dismiss(t.id)` with `store.toasts = []` (leaving timers armed) | `stableFact.spec.ts` fake-timer pin reds at `3500 ms` (`getActivePinia()` hijacked back to `piniaA`) |
| M4 | Drop `drainToasts` from `defectsWorkflows.spec.ts`'s `afterEach` | `#3 dismiss` `onTestFinished` pin in `defectsWorkflows.spec.ts` reds immediately (`toasts` length `2 != 0`) |
| M5 | Revert `toastWith` or `occurrence keys [ ] o b` to bare `useToastStore()` and switch `activePinia` after mount | Bare read reds while `toastsOf(wrapper)` stays green; grep `useToastStore\(\)` in `defectsWorkflows.spec.ts` == `0` |

## 5. Zone Map & Returned Candidates (A16)

**Zone (3 test files; `web/src` diff EMPTY)**:
- `web/tests/helpers/stableFact.ts`
- `web/tests/helpers/stableFact.spec.ts`
- `web/tests/defectsWorkflows.spec.ts`

**Returned candidates (named, NOT fixed here — 19 sibling mounted-view
specs with bare `useToastStore()` calls)**:
- **Other keyboard specs with bare `useToastStore()` (0 have
  `toasts.length).toBe(0)` after key presses; 5 carry the bare-store
  Pinia-hijack class)**: `web/tests/defectsUnifiedRegistry.spec.ts` (3
  sites, including inside `waitForFact`), `web/tests/defectCompareGroups.spec.ts`
  (`expectInfoToast`), `web/tests/dashboardKeyboardUndo.spec.ts` (1),
  `web/tests/filterGroupsEditor.spec.ts` (`notes`),
  `web/tests/jsDetectorsEditor.spec.ts` (`toasts`).
- **Non-keyboard specs asserting empty toasts via bare `useToastStore()`
  (6 files)**: `web/tests/detectionPolicyForm.spec.ts` (`toasts` helper
  alongside 3 `toastsOf` sites), `web/tests/pluginRuleOptIn.spec.ts`,
  `web/tests/requirementsConfigForm.spec.ts`,
  `web/tests/resolutionPolicyForm.spec.ts`,
  `web/tests/settingsLinkTypes.spec.ts`,
  `web/tests/settingsProjectPlane.spec.ts`.
- **Other mounted-view specs with bare `useToastStore()` (8 files)**:
  `web/tests/caseCollab.spec.ts`, `web/tests/caseDescription.spec.ts`,
  `web/tests/defects.spec.ts`, `web/tests/defectsConfirmPattern.spec.ts`,
  `web/tests/defectsDetailV2.spec.ts`,
  `web/tests/jsDetectorsSection.spec.ts`,
  `web/tests/propertyTypeRegistry.spec.ts`,
  `web/tests/ui/modalContainment.spec.ts`.
