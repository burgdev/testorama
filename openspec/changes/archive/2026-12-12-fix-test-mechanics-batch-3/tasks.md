# Tasks — fix-test-mechanics-batch-3

Per item, numbered by item (the dispatch's order). Every task records
its evidence in the lane's log dir; the code review reads the whole
record. Section 0 is the spec lane's own measures on tip `90932871`
(done, logs under `~/.tmp-ci/tmb3-spec-logs/`). The implementer
re-measures at its base before each item; any extra site or product
defect discovered RETURNS to the queue (A16), never swells the lane or
crosses into `web/src` / non-test Go files.

Always export `TMPDIR="$HOME/.tmp-ci"` (nothing under bare `/tmp`),
NEVER run `pnpm install` while `web/node_modules` is a symlink, run
heavy Go builds under `scripts/compile-slot.sh` with `GOFLAGS=-p=4
GOMAXPROCS=4`, and NEVER run a whole-battery sweep (isolated replays
and touched files only).

## 0. The measures (the spec lane's, tip `90932871`, done)

- [x] 0.1 Item 1: isolated Go replays non-race (`item1-alone-norace.log`:
      1.03 s, 0.65 s, 1.46 s), `-race` (`item1-alone-race.log`: 13.24 s,
      7.84 s, 8.66 s), rig non-race (`item1-rig-norace.log`: 5.02 s,
      2.82 s, 3.94 s, `cpu-busy=99% peak-runnable=45 rc=0`), rig `-race`
      (`item1-rig-race.log`: `TestRemoteImportIdentityExecutorDerived`
      FAIL 106.82 s on 60 s cap in `phase: finish, imported: 301`;
      `TestTrackerWebhookFloodGuardE2E` FAIL 62.07 s `got 0`;
      `TestTriageMuteExpiryAutoLifts` 59.88 s; `cpu-busy=99%
      peak-runnable=48 rc=1`).
- [x] 0.2 Item 2: `reportBackgroundLoading.spec.ts` alone
      (`item2-alone.log`: 7 passed, 4.42 s; `item2-probe-overview.log`:
      cell 1 `summary=1 dashCalls=0` vs cells 2–7 `summary=2 dashCalls=1`),
      isolated `-t "the 45s cadence"` on quiet box (`item2-t2-isolated-red.log`:
      **FAIL 4.22 s `expected 3 to be 2`**; `item2-t2-timing.log`: both
      extra calls at `dt=14864` ms via unstubbed `fetch` fallback +
      lazy `RunOverviewView`), and under `scripts/stress-run.sh`
      (`item2-probe-rig.log`: 5 failed, 2 passed, `cpu-busy=99%
      peak-runnable=56 rc=1`).
- [x] 0.3 Item 3: private embedded server on port 8985 (started in
      background, pid recorded, streams closed, stopped via
      `stop-recorded-pid.sh`). Clean seed (`item3-clean-seed.log`: 25
      passed, 40.8 s). Grown seed (`item3-grown-seed.log`: 23 passed, 2
      failed — both dark 390 touch cells of `run-switcher-row-semantics`
      flipped to `unstable` and failed axe `color-contrast`; live axe
      in `item3-live-diagnostics.log`: **3.87:1**, `#f59e0b` on
      `#465050`; `pluginRules` leaked 2 live `testplugin` processes in
      `.journey/conf/plugins.yaml`). `nav.e2e.ts` G6 redirect-yank
      reproduced live with 800 ms delay on `GET /projects/demo/dashboards`
      (`item3-nav-yank-repro.log`: yanked from `/testruns` back to
      `/dashboards/dsh_...`).
- [x] 0.4 Item 4: `void-awaits.cjs --root ~/.tmp-ci/tmb3-spec`
      (`item4-void-awaits.txt`: `totalAwaits=17124 void=19 nonThenable=0
      sum=19 files=5 unionPromise=7`); baselines green: 13 unit cells
      (`item4-5-unit-baseline.log`) and 57 journey cells
      (`item4-journeys-baseline.log`).
- [x] 0.5 Item 5: `auditFixCluster2.spec.ts` baseline 29 passed
      (`item4-5-unit-baseline.log`); 24 CSS regexes (17 SFC rule rows +
      2 SFC negative checks + 5 `.css` theme-block slices) verified
      against parsed rules; false-green mutant (`BaseTrigger.vue`
      `.bt-meta` moved under `@media (pointer: coarse)`) stayed green
      at 29 passed (`item5-false-green-media.log`).

## 1. The server battery's three load-class tests (three Go `_test.go` files)

- [x] 1.1 `internal/server/it_remoteimport_identity_test.go`: add
      `projectImportStatusWait` backed by `wait.For`
      (`internal/testutil/wait`), logging the `last` job payload via
      `t.Cleanup` when `!done && t.Failed()`. Switch
      `TestRemoteImportIdentityExecutorDerived` to it with a `wait.Bound`
      whose `Quiet` and `Multiple` come from measured quiet and rig
      `-race` timings (comment naming measurement source and build,
      `-race` or non-race, matching `Quiet`; never a blind literal
      deadline). Leave other callers untouched.
- [x] 1.2 `internal/server/it_triage_test.go`: in
      `TestTriageMuteExpiryAutoLifts`, POST the mute with
      `until = time.Now().Add(time.Hour).UnixMilli()`, assert active
      visibility (`GET /mutes?case=...` returns 1), backdate
      `mutes.until` past now via
      `e.dbh.Rebind("UPDATE mutes SET until = ? WHERE id = ?")`
      (matching `TestTriageScopeOnlyVerifiedWindow`), and replace its
      three `eventually` polls with `wait.For` declarations carrying
      measured `Quiet` and `Multiple`.
- [x] 1.3 `internal/server/it_tracker_test.go`: in
      `TestTrackerWebhookFloodGuardE2E`, pre-sign wave payloads on the
      test goroutine, replace the 70-request sequential loop with a
      barrier-aligned concurrent wave (e.g. 80 goroutines collecting
      `(code, retryAfter, body, err)` in a slice, zero `t.Fatal` inside
      goroutines), assert `ok >= 50`, `limited >= 5`,
      `error == "rate-limited"`, and non-empty `Retry-After` after
      `wg.Wait()`, and replace `time.Sleep(1100 * time.Millisecond)`
      with `wait.For` polling unique delivery ids (`flood-after-%d`)
      until 200 (`duplicate == false`).
- [x] 1.4 Prove Item 1: pre-compile non-race and `-race` test binaries
      for `./internal/server` under `scripts/compile-slot.sh`
      (`GOFLAGS=-p=4 GOMAXPROCS=4`), run ONLY the 3 tests alone
      (non-race and `-race`) and under `scripts/stress-run.sh "$(nproc)"`
      (non-race and `-race`), recording each run's `wait:` margin lines
      and `stress:` report line. Prove all mutants of design 5 rows
      1a–1c (1a restored raw 60 s deadline under `-race` rig +
      unreachable `want`; 1b 300 ms POST-to-GET hold on old vs new +
      backdate dropped; 1c `-race` rig red on old vs green on new +
      `AllowWebhook` bypassed + `Retry-After` dropped + refill zeroed
      in `ipLimiter.Allow` under short bound).

## 2. The web unit cadence pin (`web/tests/reportBackgroundLoading.spec.ts`)

- [x] 2.1 Move `TestRunReportView.vue` and `RunOverviewView.vue` to
      top-level imports; settle `RunOverviewView`'s boot fetch inside
      `mountReport()` before returning; stub `globalThis.fetch` in
      `beforeEach` with an AbortSignal-aware pending SSE promise and
      restore + assert `globalThis.fetch === origFetch` in `afterEach`
      (L8); in cell 2 ("the 45s cadence"), advance `44_699` ms after
      the 300 ms boot settle (44,999 ms elapsed from mount, 1 ms before
      `finishedTimer`'s tick at `t = 45_000`) asserting
      `counts().summary === before.summary`, then advance `1` ms to
      `t = 45_000`.
- [x] 2.2 Prove Item 2: whole file green (7 passed), cell 2 alone
      (`-t "the 45s cadence"`) green (was red on the tip), shuffled
      with 3 seeds green, and green under `scripts/stress-run.sh
      "$(nproc)"` with `stress:` report line recorded. Prove all
      mutants of design 5 row 2 (dropping `finishedTimer` in a scratch
      edit reds cell 2 instead of false-greening; dropping the
      `globalThis.fetch` stub reds cell 2 at the pre-tick silence
      check; dropping boot settle under delayed import reds; dropping
      `fetch` restore reds `afterEach`).

## 3. The four journey flakes (clean seed and grown seed)

- [x] 3.1 `web/tests/journey/nav.e2e.ts` (G6): arm
      `page.waitForResponse` matching `method === 'GET'` and exact
      pathname `new URL(r.url()).pathname === '/api/v1/projects/demo/dashboards'`
      (anchored to the end so it cannot capture `/dashboards/templates`)
      before clicking `demo` in `project-switcher`, await it, and await
      the landing's settled state (board URL + `dashboard-tabs` when
      boards exist; `dashboard-template-picker` when zero) before
      `runs.click()`.
- [x] 3.2 `web/tests/journey/run-switcher-row-semantics.e2e.ts`: scope
      `postResults`'s names, `historyId` and `statusDetails` (`message`,
      `trace`) by `STAMP` and `tag`; assert `d.verdict === 'failed'`
      before opening the switcher; await finished `.tor-pop` animations
      in `openSwitcher` before `scanPanel`.
- [x] 3.3 `web/tests/journey/pluginRules.e2e.ts`: convert
      `landProposals`'s manual `waitForTimeout(500)` loop to
      `expect.poll(...)`; wrap `landProposals` and the test body in
      `try`/`finally` in strict order: (1) remove
      `.journey/plugins/<pluginId>` FIRST, (2) rewrite
      `.journey/conf/plugins.yaml` removing only this run's `pluginId`
      block, (3) poll `GET /api/v1/plugins` until `pluginId` disappears
      from the active host.
- [x] 3.4 `web/tests/journey/run-switcher-cursor-after-filter.e2e.ts`:
      in `openEveryRun`, await `optionsCount` after clicking `SCOPE`
      and assert an immediate `OPTIONS.count()` holds that full count
      right before `Escape`; drop the narrowed `5_000` ms `FACT` cap so
      fact waits use the config's 8 s default. Do NOT edit `helpers.ts`.
- [x] 3.5 Prove Item 3: against a private embedded server (built by
      hand without `pnpm install`, `testplugin` built, started in
      background with pid recorded and streams closed, stopped via
      `stop-recorded-pid.sh`), run all 4 journey files on a CLEAN seed
      (25 passed) AND on a GROWN seed (board created in `demo` +
      `listbox-hosts-kind` + `mobileDefectsComments` + prior
      `pluginRules` run: 25 passed, zero leaked `testorama.journey.rules-*`
      entries in `plugins.yaml`, zero in `GET /api/v1/plugins`, zero
      leaked child processes). Prove all mutants of design 5 rows
      3a–3d (3a 800 ms hold on `GET /projects/demo/dashboards` old red
      vs new green; 3b `STAMP` scoping reverted on grown seed reds
      `verdict === 'failed'`; 3c teardown dropped OR reversed — YAML
      rewritten and reloaded past 250 ms debounce before dir deleted —
      leaves `pluginId` active in `GET /api/v1/plugins`; 3d 6 s
      `GET /testruns` delay reds old 5 s `FACT` while 8 s passes, and
      under 500 ms scope-off delay dropping pre-Escape `optionsCount`
      reds the immediate pre-Escape `OPTIONS.count()` check).

## 4. The nineteen void awaits (five narrow-tier files)

- [x] 4.1 Re-run `void-awaits.cjs --root <clone>` at base and record
      the count (19 in 5 files at tip `90932871`; any extra site
      outside these 5 files RETURNS per A16).
- [x] 4.2 Drop the 19 void `await` keywords across
      `web/tests/filterGroupsEditor.spec.ts` (1),
      `web/tests/journey/detectors-id-column.e2e.ts` (1),
      `web/tests/journey/entityIdPrefixOnFill.e2e.ts` (6),
      `web/tests/journey/milestone-picker-keyboard-model.e2e.ts` (10)
      and `web/tests/journey/report-attachments-sheet.e2e.ts` (1).
- [x] 4.3 Prove Item 4: `void-awaits.cjs --root <clone>` prints
      `void=0 nonThenable=0`; `filterGroupsEditor.spec.ts` green (13
      passed); all 4 journey files green on the private server (57
      passed); re-adding one `await clean(...)` makes checker non-zero.

## 5. The audit spec's remaining CSS regex-over-text rows (`web/tests/auditFixCluster2.spec.ts`)

- [x] 5.1 Add `cssRules(file)` (the same comment-stripping balanced-brace
      walker over raw `.css` files) and re-cut all 24 remaining CSS
      regex assertions (17 SFC rule rows across 8 SFCs, 2 SFC negative
      style checks, 5 `brand.css` + viewer mirror theme-block slices)
      to `styleRules` / `cssRules` / `commaMembers` / `declarations`.
      Keep all 29 test titles and counts unchanged; leave the 4 non-CSS
      JS/template regexes untouched.
- [x] 5.2 Prove Item 5: `auditFixCluster2.spec.ts` 29 passed; zero CSS
      `.toMatch`/`.not.toMatch` calls left in the file; prove all
      mutants of design 5 row 5 (`.bt-meta` under `@media (pointer:
      coarse)` old green vs new red; `.tor-iff` `border` in comment old
      green vs new red; `opacity: 0.5` in `TorInlineForm` or
      `.pair-teaser-line.ctx` red; `brand.css` dark token swapped or
      under `@media` red; `.form {}` in a consumer `<style>` red).

## 6. The deltas, proofs and gates

- [x] 6.1 Deltas: `python3 build-deltas.py --root <clone> --check`
      prints `TOTAL lost words 0` on the base tip.
- [x] 6.2 No-pixel and no-Go-product proofs (A18): `git diff
      <base>..<tip> -- web/src` is EMPTY; every touched `.go` file is a
      `*_test.go` file; complete zone check (only the 14 test files and
      this change's spec files touched).
- [x] 6.3 Web law gates: `bash scripts/token-lint.sh`,
      `glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`, `vue-tsc`, and ESLint (zero new
      warnings against base).
- [x] 6.4 Repo gates: `openspec validate fix-test-mechanics-batch-3
      --strict`, `bash scripts/check-vocabulary.sh`, `./devtool typos`,
      and `dev lint` ONCE at the end.
- [x] 6.5 Handoff report: per item, before/after numbers (alone vs
      loaded/grown, `stress:` lines, mutant reds, symbols not line
      numbers), complete pathspec list, and all 8 returns (design 8)
      with their evidence and owners.
