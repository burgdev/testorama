# Fix defects inert-keys toast bleed: isolate toast reads to the mount's Pinia and drain toast dismissal timers per cell (test-hygiene fix, zero pixels under `web/src`)

## Why

THE FAILURE (master's final pre-cut train `precut4` on approved tip
`b2800547`, `~/.tmp-ci/landing-precut4-logs/unit-suite.log` and
`tz-utc-web-unit.log`): both whole-suite `--maxWorkers=2` runs failed on
the SAME single cell out of `5355` tests (`322 passed | 1 failed`):
`web/tests/defectsWorkflows.spec.ts` > `the keyboard map (§2.5)` >
`occurrence keys [ ] o b are registered but inert: no toast, nothing
(fix 6; c went live with V3-A)` (`65 ms` and `78 ms`), asserting
`expect(useToastStore().toasts.length).toBe(0)` and receiving `1`
(`AssertionError: expected 1 to be +0`).

THE QUESTION THE MEASURE DECIDED:
- (a) Product defect: one of `[`, `]`, `o`, `b` emits a toast under
  slower async timing or shares a path with `c` (`confirmCursorRow`).
- (b) Test defect: the test reads a foreign toast or fails to isolate
  store state/timers across cells.

THE MEASURE ON TIP `ad108e72` (clone `~/.tmp-ci/kb-spec`, logs under
`~/.tmp-ci/kb-spec-logs/`) **REFUTED (a) AND PROVED (b)**:

1. **Product audit (`web/src`)**: `[`, `]`, `o`, `b` are not registered
   anywhere in `web/src/components/defects/keymap.ts`
   (`DEFECTS_KEY_ROWS`, `installDefectsKeys`),
   `web/src/components/defects/DefectView.vue` (`detailKey`,
   `detailAccepts`), `web/src/views/DefectsView.vue` (`onRightKeydown`),
   or `web/src/components/ui/keys.ts` (`installGlobalKeys`). Key `c`
   (`confirmCursorRow`) handles only `c` with no fallthrough or shared
   path. On the mount's own Pinia (`toastsOf(wrapper)`), pressing `[`,
   `]`, `o`, `b` ALWAYS leaves `toasts` empty (`[]`), even on failing
   runs.
2. **Observed rates**:
   - **Whole suite (`pnpm exec vitest run --maxWorkers=2`)**: `0/2` pass
     (`2/2` fail) in `precut4` (`unit-suite.log`, `defectsWorkflows.spec.ts`
     `8266 ms`; `tz-utc-web-unit.log`, `8623 ms`); `1/1` pass (`0/1`
     fail) on an idle box in `kb-spec` (`suite-run2.log`, `429.70 s`,
     non-interfering probe; `suite-run1.log` also passed `323/323` in
     `429.13 s` before the `toastsOf` ordering interference was caught
     and removed). Combined non-interfering whole-suite rate: **`1/3`
     pass (`2/3` fail)**.
   - **File alone (`tests/defectsWorkflows.spec.ts`)**: `2/3` pass
     (`1/3` fail, run 1 at `tests 8.44 s`) in `alone-3x.log`; `9/10`
     pass (`1/10` fail, run 5 at `tests 8.11 s`, `58 ms`) in
     `alone-probe.log`; `10/10` pass (`0/10` fail, quiet idle box at
     `tests 7.20 s`, gap `#3 dismiss` -> inert-keys cell `3234–3294 ms`,
     `~206–266 ms` faster than the `3500 ms` TTL) in
     `clean-alone-10x.log`. Combined non-interfering alone rate:
     **`21/23` pass (`2/23` fail, `8.7%`)**.
   - **Controlled load & artificial latency**:
     - Under 2 concurrent vitest files (`sweetspot.log`, 20 runs beside
       `defectsCustomPatterns.spec.ts`, matching `--maxWorkers=2`),
       **`6/20` runs (`30%`)** reached the inert-keys assertion with
       `activePinia !== mountPinia` (hijacked by `#1 confirm-as-new`'s
       `3500 ms` timer on Pinia `#11`).
     - Under 8 CPU-burn loops (`alone-busy.log`, 11 runs, stretching
       file runtime to `~20.8 s`), `1/11` failed a **sibling** cell
       (`link: the combobox searches, the toast carries Undo, the POST
       holds`) via the **exact same hijack**: `#6 close-as-fixed-now`'s
       `3500 ms` timer on Pinia `#8` fired mid-cell, flipping
       `activePinia` to empty Pinia `#8` so `toastWith(...)` returned
       `undefined` right after `toast.push("Case Checkout test linked.")`
       succeeded on Pinia `#16`.
     - With `300 ms` artificial latency after `mountDefects()` in the
       inert-keys cell (`controlled-verify.log`, bringing the quiet
       `3234 ms` gap onto `3500 ms`), the cell reproduced
       `AssertionError: expected 1 to be +0` deterministically (`rc=1`)
       with `mountPinia=#23`, `activePinia=#13`, `mountToasts=[]`, and
       `activeToasts=[{"id":18,"kind":"info","text":"Ignored in future (sug-1).","action":{"label":"Undo"}}]`.
3. **The toast's text and stack**:
   - **Toast text**: `"Ignored in future (sug-1)."` (`kind: "info"`,
     `action: { label: "Undo" }`, TTL `8000 ms`).
   - **Origin push stack** (earlier cell `#3 dismiss`, Pinia `#13`):
     - Toast `#18` (`"Ignored in future (sug-1)."`, TTL `8000 ms`):
       `useToastStore.push` (`web/src/stores/toast.ts`) <-
       `wrappedAction` (`pinia`) <- `useToastStore.info` <-
       `wrappedAction` <- `dismiss`
       (`web/src/components/defects/DismissSuggestionAsk.vue`).
     - Toast `#19` (`"Suggestion dismissed"`, no action, TTL `3500 ms`):
       `useToastStore.push` (`web/src/stores/toast.ts`) <-
       `wrappedAction` (`pinia`) <- `useToastStore.info` <-
       `wrappedAction` <- `onSuggestionDismissed`
       (`web/src/views/DefectsView.vue`).
   - **Hijack timer stack** (`t = t_push + 3500 ms`, firing mid-cell
     during `occurrence keys [ ] o b`):
     `useToastStore.dismiss` (`web/src/stores/toast.ts`) <-
     `wrappedAction` (`pinia`, `createSetupStore` -> `action`, which
     unconditionally executes `setActivePinia(pinia)`) <-
     `Timeout._onTimeout` (`web/src/stores/toast.ts`, `rearm`) <-
     `listOnTimeout` (`node:internal/timers`).
4. **Mechanism**: Earlier real-timer cells in
   `web/tests/defectsWorkflows.spec.ts` (notably `#3 dismiss` on Pinia
   `#13` and `#1 confirm-as-new` on Pinia `#11`) push toasts through
   `useToastStore.push`, which arms real-clock auto-dismissal
   `setTimeout` callbacks via `rearm` (`3500 ms` plain, `8000 ms` with
   action) stored in `web/src/stores/toast.ts`'s module-scope `timers`
   map. Calling `wrapper.unmount()` does not dispose Pinia stores or
   cancel those timeouts (`pinia`'s `install` registers no unmount
   hook), and `defectsWorkflows.spec.ts`'s `afterEach` never drains
   toasts. When `#3 dismiss`'s `3500 ms` timeout for `"Suggestion
   dismissed"` fires `3.5 s` later — right inside `occurrence keys [ ] o
   b` whenever total file runtime sits in the `8.1–8.6 s` band (as in
   both `precut4` runs) — its callback calls `dismiss` on Pinia `#13`'s
   store; Pinia's `wrappedAction` unconditionally executes
   `setActivePinia(pinia_13)`, hijacking global `activePinia` away from
   the current cell's Pinia (`#23`), while `"Ignored in future (sug-1)."`
   (`8000 ms` TTL) still sits in Pinia `#13`'s `toasts` array. The cell
   then calls bare `useToastStore().toasts.length`, reads Pinia `#13`,
   and fails with `1` instead of `0` while its own mount's Pinia holds
   `0` toasts.
5. **Shape ruled — Test-hygiene fix (Shape (b), zero changes under
   `web/src/`)**: `web/src/stores/toast.ts` has no production bug (the
   SPA mounts one Pinia in `web/src/main.ts` and `dismiss(id)` already
   clears its timeout via `clearTimeout` and `timers.delete`), and `[`,
   `]`, `o`, `b` are genuinely inert. The breach is strictly against two
   existing test laws:
   - `openspec/specs/test-harness/spec.md`, Requirement `A vitest spec
     waits on a fact the component publishes` (`Scenario: The store is
     another instance`): `defectsWorkflows.spec.ts` still calls bare
     `useToastStore()` across `toastWith`, `runAction`, and both zero-
     toast assertions instead of reading through `toastsOf(wrapper)` /
     `piniaOf(wrapper)`.
   - `openspec/specs/test-strategy/spec.md`, Requirement `A cell
     restores what it stubs`: cells pushing toasts on real timers leave
     live dismissal timeouts outliving their cell (and wrappers unmounted
     only on happy paths rather than through `createTrackedMount`).

## Owner-requirements table

| Ask (verbatim / ruling) | Disposition |
|---|---|
| Measure first: instrument `toast.ts` uncommitted, capture toast text & stack, alone vs suite rates, controlled load & artificial latency, name mechanism symbol by symbol | Absorbed whole (`~/.tmp-ci/kb-spec-logs/`, Section 0 of `tasks.md`, Section 1–2 of `design.md`) |
| Rule shape: product fix (with `web-ui-defects` delta) OR test-hygiene fix (isolates store + drains timers; pin fails if toast fires) | Ruled **test-hygiene fix** (zero `web/src` edits; deltas on `test-harness` and `test-strategy`; NO UI review per A18) |
| Open `openspec/changes/fix-defects-inert-keys-toast/` (or batch if class found in other keyboard specs with `toasts.length).toBe(0)` after key presses: candidates named, not fixed) | Opened `fix-defects-inert-keys-toast/` (`defectsWorkflows.spec.ts` is the sole keyboard spec with `toasts.length).toBe(0)` after key presses; 19 sibling bare-`useToastStore()` specs named as Returned candidates in `design.md`, not fixed) |
| Deltas through rooted `build-deltas.py` (`--check --root` exit 0, 0 lost words); gates: validate strict, vocabulary, `./devtool typos`, A4 line counts & symbols-not-lines | Absorbed whole (`~/.tmp-ci/kb-spec-logs/build-deltas.py`, zero lost words, all gates green) |

## What Changes

- **`web/tests/helpers/stableFact.ts` & `web/tests/helpers/stableFact.spec.ts`**:
  - Export `drainToasts(target: VueWrapper | Pinia)` alongside `piniaOf`
    and `toastsOf`: resolves the mount's Pinia, returns immediately if
    `'toast' in pinia.state.value` is false (no store instantiation, no
    `activePinia` change), otherwise dismisses every toast in
    `useToastStore(pinia).toasts` via `store.dismiss(t.id)` (cancelling
    every armed timeout in `web/src/stores/toast.ts`'s `timers` map),
    empties `store.queue`, and restores the prior `activePinia`.
  - Pin `drainToasts` deterministically under fake timers in
    `stableFact.spec.ts`: reproduce the exact `3500 ms` `activePinia`
    hijack without `drainToasts`, prove `drainToasts` after
    `wrapper.unmount()` cancels all timers so `getActivePinia()` stays
    on `piniaB` past `10_000 ms`, prove post-unmount `piniaOf(w)` works,
    and prove the no-toast-store no-op preserves `activePinia`.
- **`web/tests/defectsWorkflows.spec.ts`**:
  - Adopt `createTrackedMount()` (`web/tests/helpers/trackedMount.ts`)
    and track every Pinia created in `mountDefects()`; drain every cell's
    Pinias via `drainToasts` in `afterEach` (in Vitest LIFO hook order:
    tracked wrapper unmount + layer assertion FIRST, `drainToasts`
    SECOND while the cell's clock is still active, body wipe +
    `vi.useRealTimers()` + `sessionStorage.clear()` THIRD).
  - Route EVERY toast read and action in `defectsWorkflows.spec.ts`
    through the mount's own Pinia (`toastsOf(wrapper)` /
    `useToastStore(piniaOf(wrapper))`) — including `toastWith`,
    `runAction`, `Enter on a focused control`, and `occurrence keys [ ]
    o b` — leaving zero bare `useToastStore()` calls in the file.
  - Strengthen `occurrence keys [ ] o b` to assert zero toasts on
    `toastsOf(wrapper)`, zero router pushes, and zero mutating API calls
    after pressing `[`, `]`, `o`, `b`, plus a deterministic
    post-`afterEach` (`onTestFinished`) check on a toast-pushing cell
    proving `afterEach` drained its Pinia's toasts.

**DELTAS** (two MODIFIED requirements via rooted `build-deltas.py`, zero
lost words):
- `test-harness` / **MODIFIED** `A vitest spec waits on a fact the
  component publishes`: explicitly binds absence assertions and store
  actions (not only positive waits) to the mount's own Pinia (`toastsOf`
  / `piniaOf`), naming the orphaned dismissal-timer `setActivePinia`
  hijack mechanism and `drainToasts`.
- `test-strategy` / **MODIFIED** `A cell restores what it stubs`: extends
  the per-cell teardown obligation alongside dialog exit timers to toast
  auto-dismissal timers (`drainToasts` in `afterEach` after wrapper
  unmount and before restoring real timers).

**NO UI REVIEW (A18)**: zero pixels move under `web/src`.

## Impact

- **Zone map (3 test files only; `web/src` untouched)**:
  - `web/tests/helpers/stableFact.ts`
  - `web/tests/helpers/stableFact.spec.ts`
  - `web/tests/defectsWorkflows.spec.ts`
  - **OUTSIDE (never edited)**: `web/src/**` (including
    `web/src/stores/toast.ts`, `web/src/views/DefectsView.vue`,
    `web/src/components/defects/**`), `web/tests/helpers/trackedMount.ts`,
    and the 19 Returned candidate spec files named in `design.md` §5.
- **Proofs at landing**: `git diff <base>..<landing> -- web/src` is
  EMPTY; zero bare `useToastStore()` calls remain in
  `web/tests/defectsWorkflows.spec.ts`; `stableFact.spec.ts` and
  `defectsWorkflows.spec.ts` pass alone (including with `300 ms`
  artificial latency alignment) and under concurrent load; mutants M1–M5
  in `design.md` §4 all red cleanly; `build-deltas.py --check --root`
  exits `0` with `TOTAL lost words: 0`; `openspec validate
  fix-defects-inert-keys-toast --strict`, vocabulary, `./devtool typos`,
  `web` typecheck (`vue-tsc`), and `dev lint` (once at the end) are
  green.
