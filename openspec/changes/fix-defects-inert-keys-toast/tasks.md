# Tasks — fix-defects-inert-keys-toast

Section 0 records the spec lane's measures on tip `ad108e72` (clone
`~/.tmp-ci/kb-spec`, logs under `~/.tmp-ci/kb-spec-logs/`). Sections 1–3
open ONLY after spec approval. Keep changes strictly inside the 3-file
test zone (`git diff <base>..<tip> -- web/src` MUST stay empty).

## 0. The measures (spec lane, tip `ad108e72`, done)

- [x] 0.1 Baseline whole-suite & alone measures: `precut4` whole-suite
      logs (`~/.tmp-ci/landing-precut4-logs/unit-suite.log`,
      `tz-utc-web-unit.log`) showed `0/2` pass (`2/2` fail on
      `occurrence keys [ ] o b` at `65 ms` / `78 ms`, file runtime
      `8266 ms` / `8623 ms`). Non-interfering whole-suite run on idle
      `kb-spec` (`suite-run2.log`): `1/1` pass (`429.70 s`, `323/323`).
      Non-interfering alone runs (`alone-3x.log` `2/3`, `alone-probe.log`
      `9/10`, `clean-alone-10x.log` `10/10`): `21/23` pass (`2/23` fail
      whenever file test runtime sat in `8.1–8.6 s`).
- [x] 0.2 Controlled load & artificial-latency probes: 2 concurrent
      vitest files (`sweetspot.log`, 20 runs) hit `activePinia !==
      mountPinia` in `6/20` (`30%`); 8 CPU-burn loops (`alone-busy.log`)
      failed sibling cell `link` (`1/11`) via the same hijack (`#6
      close-as-fixed-now`'s `3500 ms` timer); `PROBE_DELAY_MS=300`
      (`controlled-verify.log`) reproduced `expected 1 to be +0`
      deterministically with `mountPinia=#23`, `activePinia=#13`,
      `mountToasts=[]`, and `activeToasts=[{"id":18,"kind":"info","text":"Ignored in future (sug-1).","action":{"label":"Undo"}}]`,
      capturing both origin push stacks (`DismissSuggestionAsk.vue`
      `dismiss`, `DefectsView.vue` `onSuggestionDismissed`) and the
      hijack timer stack (`toast.ts` `rearm` -> `pinia` `wrappedAction`
      -> `setActivePinia` -> `toast.ts` `dismiss`).
- [x] 0.3 Product audit & candidate grep: confirmed `[`, `]`, `o`, `b`
      are unregistered in `keymap.ts`, `DefectView.vue`,
      `DefectsView.vue`, and `ui/keys.ts` (`c` shares no path); verified
      `drainToasts` and post-unmount `piniaOf(w)` against real Vue 3.5 +
      Pinia (`probe-pinia.log`, `3/3` pass in `28 ms`); grepped all 323
      web specs for `toasts.length).toBe(0)` after key presses (`0`
      other keyboard specs) and bare `useToastStore()` (`19` sibling
      specs named as Returned candidates in `design.md` §5).

## 1. Shared toast-drain helper (`web/tests/helpers/`)

- [ ] 1.1 `web/tests/helpers/stableFact.ts`: export
      `drainToasts(target: VueWrapper | Pinia): void` beside `piniaOf`
      and `toastsOf` (no-op when `'toast' in pinia.state.value` is
      false; dismisses every live toast via `store.dismiss(t.id)` to
      cancel every armed timeout in `web/src/stores/toast.ts`, clears
      `store.queue`, and restores the prior `activePinia`).
- [ ] 1.2 `web/tests/helpers/stableFact.spec.ts`: add deterministic
      fake-timer pins proving: (a) without `drainToasts`, an earlier
      Pinia's `3500 ms` toast expiry hijacks `getActivePinia()` back to
      the dead Pinia leaving an `8000 ms` toast visible on bare
      `useToastStore()` while `toastsOf(wrapperB)` reads `[]`; (b)
      `drainToasts(wrapperA)` called after `wrapperA.unmount()` cancels
      all timeouts so `getActivePinia()` stays on `piniaB` past
      `10_000 ms`; (c) `piniaOf(w)` survives `w.unmount()`; (d)
      `drainToasts` on a Pinia without a `toast` store is a no-op that
      preserves `activePinia`.

## 2. Isolate Pinia reads and drain timers in `web/tests/defectsWorkflows.spec.ts`

- [ ] 2.1 Adopt `createTrackedMount()` and record every Pinia created by
      `mountDefects()`; wire `afterEach` in Vitest LIFO hook order so
      tracked wrapper unmount + `openLayers()` check run first,
      `drainToasts(p)` runs second for every recorded Pinia (including
      manually-unmounted wrappers, before restoring real timers), and
      body wipe + `vi.useRealTimers()` + `sessionStorage.clear()` run
      third.
- [ ] 2.2 Convert every toast read and action in
      `web/tests/defectsWorkflows.spec.ts` (`toastWith`, `runAction`,
      `Enter on a focused control`, `occurrence keys [ ] o b`) to read
      and invoke through `toastsOf(wrapper)` /
      `useToastStore(piniaOf(wrapper))`, leaving zero bare
      `useToastStore()` calls in the file.
- [ ] 2.3 Strengthen `occurrence keys [ ] o b` to assert zero toasts on
      `toastsOf(wrapper)`, zero `routerPush` calls, and zero mutating
      API calls after pressing `[`, `]`, `o`, `b`; add a deterministic
      post-`afterEach` (`onTestFinished`) check on `#3 dismiss` proving
      its Pinia's toasts were drained.

## 3. Proofs, mutants & gates

- [ ] 3.1 Run focused specs (`web/tests/helpers/stableFact.spec.ts`,
      `web/tests/defectsWorkflows.spec.ts`) alone (including repeated
      runs and concurrent-load runs beside `defectsCustomPatterns.spec.ts`)
      and verify `rg 'useToastStore\(\)' web/tests/defectsWorkflows.spec.ts`
      returns zero matches.
- [ ] 3.2 Prove mutants M1–M5 in `design.md` §4 red in scratch copies
      and restore each cleanly.
- [ ] 3.3 Zone & no-pixel proof (A18): verify
      `git diff <base>..<tip> -- web/src` is EMPTY and only the 3 zoned
      test files (plus spec files) changed.
- [ ] 3.4 Gates: `build-deltas.py --check --root <clone>` exits `0` with
      `TOTAL lost words: 0`; `openspec validate
      fix-defects-inert-keys-toast --strict`;
      `bash scripts/check-vocabulary.sh`; `./devtool typos`; web
      `vue-tsc` + `eslint` (once at the end); law specs
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`) and `bash scripts/token-lint.sh`.
