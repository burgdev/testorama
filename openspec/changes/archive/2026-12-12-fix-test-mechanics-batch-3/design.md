# Design — fix-test-mechanics-batch-3

Batch law (A16): like items combine into one proposal, one spec with a
section per item, one implementation lane and one code review (GLM,
routine tier, by mutation). NO UI REVIEW (A18): the batch touches test
files alone; its proofs are an empty `git diff` under `web/src` and no
non-test Go file moved. Every measurement below was taken on tip
`90932871` with logs under `~/.tmp-ci/tmb3-spec-logs/` (indexed in
tasks 0). Code is cited by symbol, ledger beats by heading time (A4).

## 1. The asks, absorbed and returned

| # | the ask (the dispatch's words) | absorbed | returned |
|---|---|---|---|
| 1 | three Tier-3 load-class server tests (`TestRemoteImportIdentityExecutorDerived`, `TestTriageMuteExpiryAutoLifts`, `TestTrackerWebhookFloodGuardE2E`), waits per load contract | all 3 Go `_test.go` tests onto `internal/testutil/wait`, explicit state transition and concurrent flood wave | other grandfathered `projectImportStatus` / `eventually` callers untouched |
| 2 | web unit cadence pin (`reportBackgroundLoading.spec.ts`, 3 for 2 under load of 15) | full spec hardened: top-level imports, settled `RunOverviewView` boot, stubbed `fetch` (L8) | nothing |
| 3 | journey flakes under grown seed and loaded box (`nav` badge G6, `run-switcher-row-semantics` dark 390 U2/U3, `pluginRules`, `run-switcher-cursor-after-filter` pin 2) | all 4 journey specs' own preconditions, fact waits and teardown | 2 product bugs (`RunSwitcher` dark active `unstable` 3.87:1 contrast; `DashboardsLanding` unguarded `router.replace`); `dashboards.e2e.ts` (2) and `filter-card-clipped.e2e.ts` (4) grown-seed cells; host `ERR_NETWORK_CHANGED` |
| 4 | 19 void awaits in 5 narrow-tier files (checker's list) | all 19 sites in all 5 files (`void=0 nonThenable=0` tree-wide) | 7 union-promise awaits (real awaits, outside class) |
| 5 | 17 regex-over-text rows in `auditFixCluster2.spec.ts` | all 24 CSS regexes in the file (17 SFC rule rows + 2 SFC negative style checks + 5 `.css` theme-block slices -> 0 CSS regexes) | 4 non-CSS JS/template regexes in the same file |

ZONES: 14 test files alone — 3 Go `_test.go` files (`internal/server/`),
3 web unit specs (`web/tests/`), 8 web journey specs (`web/tests/journey/`).
No product file (`web/src/**`, non-test Go, `helpers.ts`). The
`TorDialog` exit-timer flake and dialog leaker class are DONE by
`fix-test-mechanics-batch-2` (`02:01, Dec 12`) and not this batch's.

## 2. The measures on the tip (`90932871`)

1. **Server load-class tests** (`item1-alone-norace.log`,
   `item1-alone-race.log`, `item1-rig-norace.log`, `item1-rig-race.log`,
   and Dec 11 Tier-3 logs `run1-shards/server-shard-2.log`,
   `run2-shards/server-shard-0.log`):
   - `TestRemoteImportIdentityExecutorDerived`: alone non-race **1.03 s**
     (Dec 11: 0.87 s); alone `-race` **13.24 s** (only 4.5x below its
     raw 60 s cap); rig 20 hogs non-race **5.02 s** (PASS,
     `cpu-busy=99% peak-runnable=45 rc=0`); rig 20 hogs `-race` **FAIL
     106.82 s** (`cpu-busy=99% peak-runnable=48 rc=1`, raw 60 s cap hit
     with `filesFetched: 301, imported: 301, phase: finish, status: running`;
     Dec 11 Run 1 failed at 65.48 s in `phase: import, imported: 256`).
   - `TestTriageMuteExpiryAutoLifts`: alone non-race **0.65 s** (Dec 11:
     0.60 s); alone `-race` **7.84 s**; rig non-race **2.82 s** (PASS);
     rig `-race` **59.88 s** (barely survived the 250 ms POST-to-GET
     window; Dec 11 Run 2 failed at 10.33 s: `mute visible: 200
     map[data:[] page:map[limit:50 offset:0 total:0]]`).
   - `TestTrackerWebhookFloodGuardE2E`: alone non-race **1.46 s** (Dec
     11: 1.37 s); alone `-race` **8.66 s**; rig non-race **3.94 s**
     (PASS); rig `-race` **FAIL 62.07 s** (`flood beyond the burst must
     429, got 0`, reproducing Dec 11 Run 2's 19.51 s red because 70
     sequential SQLite-backed calls outlast the 60/min = 1/s refill).
2. **Web unit cadence pin** (`item2-alone.log`, `item2-probe-overview.log`,
   `item2-probe-rig.log`, `item2-t2-timing.log`, `item2-t2-isolated-red.log`):
   - Whole file alone (`--maxWorkers=1`): 7 passed in 4.42 s (cell 1 =
     3.38 s). Tracing `before = counts()` proved cell 1 had
     `before.summary=1, dashCalls=0` while cells 2–7 had `summary=2,
     dashCalls=1`: `ReportDetailBody.vue`'s `defineAsyncComponent` for
     `RunOverviewView.vue` calls `api('/testruns/l1')` + `dashboards/data`
     on mount, misses cell 1 on a quiet box, warms Vite's cache after
     cell 1, and lands inside `before` for cells 2–7.
   - Cell 2 alone (`-t "the 45s cadence"`, QUIET box, unmodified tip):
     **FAIL 4.22 s — `expected 3 to be 2`** (`item2-t2-isolated-red.log`),
     reproducing Tier-3 Part C's exact red (`02:08, Dec 12`)
     deterministically! Tracing timestamps (`item2-t2-timing.log`)
     showed both extra calls firing at `dt=14864` ms (not 45,000 ms):
     unstubbed `globalThis.fetch` in `useLiveStore().connect` failed 4x
     against loopback and fell back to `_startPolling()`, while
     `RunOverviewView.vue` resolved and fired its own `/testruns/l1`.
   - Under `scripts/stress-run.sh` (`item2-probe-rig.log`, `cpu-busy=99%
     peak-runnable=56 rc=1`): **5 failed, 2 passed** — cell 1 timed out
     at 20,068 ms inside cold `import('TestRunReportView.vue')`, leaking
     its late mount into cell 2 (`before.summary=2, list=2, tree=2`).
3. **Four journey specs** (private embedded server on port 8985, clean
   seed `item3-clean-seed.log` vs grown seed `item3-grown-seed.log`,
   live diagnostics `item3-live-diagnostics.log`, `item3-nav-yank-repro.log`):
   - Clean seed: **25 passed (40.8 s)** across all four files (`nav` 13,
     `pluginRules` 1 in 6.2 s, `run-switcher-cursor-after-filter` 7 in
     1.2–1.9 s, `run-switcher-row-semantics` 4 in 1.5–3.6 s).
   - `nav.e2e.ts` (G6): reading `release-run4b2-journeys-grown-seed.log`
     and `error-context.md` refuted the "cleared badge" premise — the
     badge was rendered (`Test runs 1: 1 new test run`); `runs.click()`
     failed `toHaveURL(/\/projects\/demo\/testruns$/)` with URL
     `.../projects/demo/dashboards/dsh_...`. Holding `GET
     /api/v1/projects/demo/dashboards` 800 ms on our grown seed
     reproduced the exact yank (`item3-nav-yank-repro.log`:
     `beforeClick .../demo/dashboards` -> `rightAfterClick .../demo/testruns`
     -> `afterYank .../demo/dashboards/dsh_c1ad505699b3f3467fa46a2dfb1d4d71`):
     `DashboardsShell.vue`'s `mode="out-in"` mounts `DashboardsLanding.vue`
     after 120 ms and its `onMounted` calls `router.replace` after
     `store.load('demo')` without checking unmount.
   - `run-switcher-row-semantics.e2e.ts` (dark 390 touch U2/U3): on the
     grown seed after `listbox-hosts-kind` + `mobileDefectsComments`,
     **BOTH dark 390 touch cells failed identically** (23 passed, 2
     failed, `item3-grown-seed.log`): `postResults` uploads bare
     `api/login` with empty `statusDetails` into `demo`; `mobileDefectsComments`
     confirmed the first open queue suggestion (`api/login`), turning
     `world.live` and `world.chip` from `failed` to `unstable`. Live
     Chromium axe (`item3-live-diagnostics.log`) measured dark
     `.rs-opt.active .tor-status-label.unstable > span:nth-child(2)` at
     **3.87:1** (`#f59e0b` on `#465050`, 13 px normal, expected 4.5:1)
     — a real product contrast defect.
   - `pluginRules.e2e.ts`: 6.2 s clean, 6.5 s grown; its single Dec 12
     red (`journey-14-files.log`, 508 ms) was a missing `testplugin`
     build in that lane's private start script. Measuring our two runs
     exposed two test defects: `landProposals` uses a manual
     `waitForTimeout(500)` loop, and `.journey/conf/plugins.yaml` grew
     from 1 to 3 entries leaving **2 leaked `testorama.journey.rules-*`
     child processes** alive (`ps` check).
   - `run-switcher-cursor-after-filter.e2e.ts` (pin 2): 7/7 clean and
     7/7 grown. Its one Dec 12 red (`rsw-pair-AB-HEAD.log`, pin 2 Base)
     passed every cursor assertion and failed `clean` solely on host
     `net::ERR_NETWORK_CHANGED` for `/assets/plural-BsNTTcQG.js`. Code
     inspection found `FACT` narrowed to 5,000 ms (below config's 8 s)
     and `openEveryRun` pressing `Escape` before the scope-off option
     list settles.
4. **Void awaits** (`item4-void-awaits.txt`, `void-awaits.cjs`):
   `totalAwaits=17124 void=19 nonThenable=0 sum=19 files=5 unionPromise=7`
   — `filterGroupsEditor.spec.ts` (1: `await del.click()`),
   `detectors-id-column.e2e.ts` (1), `entityIdPrefixOnFill.e2e.ts` (6),
   `milestone-picker-keyboard-model.e2e.ts` (10),
   `report-attachments-sheet.e2e.ts` (1). Baselines green: 13 unit
   cells (`item4-5-unit-baseline.log`), 57 journey cells
   (`item4-journeys-baseline.log`).
5. **CSS regexes in `auditFixCluster2.spec.ts`** (`item4-5-unit-baseline.log`,
   `item5-false-green-media.log`): 29 passed baseline; 28
   `.toMatch`/`.not.toMatch` calls remain — 17 SFC rule-block rows
   across 8 SFCs + 2 SFC negative style checks + 5 `.css` theme-block
   slices = **24 CSS regexes** (plus 4 non-CSS JS/template regexes).
   Wrapping `BaseTrigger.vue`'s `.bt-meta` inside `@media (pointer:
   coarse)` left the spec **GREEN (29 passed)** (`item5-false-green-media.log`).

## 3. The rulings

### 3.1 Item 1 — three server load-class tests (load contract, `wait.For`)

- **`TestRemoteImportIdentityExecutorDerived`** (`it_remoteimport_identity_test.go`):
  add `projectImportStatusWait(t, c, project, jobID, want string, b wait.Bound) map[string]any`
  calling `wait.For` (`internal/testutil/wait`), with `t.Cleanup`
  logging `last` when `!done && t.Failed()` so timeout errors retain
  the last job payload alongside `wait.For`'s bound/quiet/multiple
  line. Call it with a `wait.Bound` carrying `What: "project import job
  reaches done"`, `Quiet` set to the measured quiet time (with the
  `// quiet box:` comment naming the build, `-race` or non-race, that
  matches `Quiet`) and `Multiple` wide enough for a 20-hog saturated
  `-race` run (e.g. `// quiet box (-race): 13s`, `Quiet: 15*time.Second,
  Multiple: 20, Every: 50*time.Millisecond`, bound 5 m < 20 m shard cap;
  the implementer measures quiet and rig `-race` and sets `Quiet` and
  `Multiple` from the measure, never a blind literal). Other
  `projectImportStatus` callers stay untouched.
- **`TestTriageMuteExpiryAutoLifts`** (`it_triage_test.go`): POST the
  mute with `until := time.Now().Add(time.Hour).UnixMilli()` (exercises
  `CreateMute`'s future-`until` path, immune to load), assert
  `GET /mutes?case=<caseID>` returns 200 with 1 mute, then backdate
  `mutes.until` via `e.dbh.Rebind("UPDATE mutes SET until = ? WHERE id = ?")`
  (`time.Now().Add(-time.Second).UnixMilli()`, matching
  `TestTriageScopeOnlyVerifiedWindow`). Replace the test's three
  `eventually` waits (suggestion, mute expired and lifted, expiry lift
  history) with `wait.For` carrying measured `Quiet` and `Multiple`
  covering saturated `-race` runs (`Every: 30*time.Millisecond`).
- **`TestTrackerWebhookFloodGuardE2E`** (`it_tracker_test.go`):
  pre-sign all wave payloads on the test goroutine, then spawn a
  barrier-aligned concurrent wave (`ready` WaitGroup + `start`
  channel, e.g. 80 goroutines) hitting `e.ts.URL +
  "/api/v1/trackers/locked-gh/webhook"` via `e.client`, storing
  `(code, retryAfter, body, err)` in a pre-allocated slice (never
  calling `t.Fatal` inside goroutines). After `wg.Wait()`, assert on
  the test goroutine: zero transport errors, every status is 200 or
  429, `ok >= 50`, `limited >= 5`, and every 429 carries `error ==
  "rate-limited"` and a non-empty `Retry-After` header. Replace
  `time.Sleep(1100 * time.Millisecond)` with `wait.For` (`Quiet:
  1100*time.Millisecond`, `Multiple: 20`, `Every: 100*time.Millisecond`)
  polling unique delivery ids (`flood-after-%d`) until a delivery
  returns 200 with `duplicate == false` (`ipLimiter.Allow` preserves
  fractional refill across 429s and never records 429 deliveries).

### 3.2 Item 2 — `reportBackgroundLoading.spec.ts`

1. Pre-import `TestRunReportView.vue` and `RunOverviewView.vue` at
   module top level (beside `createRouter` and `routes`), moving cold
   transform cost out of cell 1's 20 s timeout.
2. In `mountReport()`, settle until `RunOverviewView`'s boot fetch
   (`/dashboards/data` + its `/testruns/l1` call) has landed before
   returning, so `before = counts()` is identical (`summary=2`) across
   whole-file, isolated `-t` and shuffled runs.
3. Stub `globalThis.fetch` in `beforeEach` with an AbortSignal-aware
   pending promise (never erroring into reconnect fallback, rejecting
   with `AbortError` on abort) and restore + assert restored
   (`globalThis.fetch === origFetch`) in `afterEach` (L8). Because
   `finishedTimer` starts at fake `t = 0` inside `mountReport()`, cell 2
   ("the 45s cadence") asserts `counts().summary === before.summary`
   after advancing `44_699` ms past its 300 ms boot settle (elapsed
   44,999 ms from mount, 1 ms before the tick at `t = 45_000`), then
   advances `1` ms to `t = 45_000` (`before.summary + 1`).

### 3.3 Item 3 — four journey specs (clean + grown seed)

- **`nav.e2e.ts` (G6)**: before clicking `demo` in `project-switcher`,
  arm `page.waitForResponse` matching `method === 'GET'` and exact
  pathname `new URL(r.url()).pathname === '/api/v1/projects/demo/dashboards'`
  (anchored to the end so it cannot capture the parallel
  `/dashboards/templates` call, whose `data.length` is always `> 0`);
  after clicking `demo`, await that response, read its `data.length`,
  and await the landing's settled fact — when `> 0` (grown seed),
  `toHaveURL(/\/projects\/demo\/dashboards\/[^/]+$/)` and
  `dashboard-tabs` visible; when `0` (clean seed),
  `toHaveURL(/\/projects\/demo\/dashboards$/)` and
  `dashboard-template-picker` visible — before `runs.click()`.
- **`run-switcher-row-semantics.e2e.ts`**: scope `postResults`'s three
  results per run with `STAMP`-unique `name`, `historyId`, and
  `statusDetails` (`message` and `trace` carrying `STAMP` and `tag`) so
  no earlier journey's defect or mute on `demo`'s `api/login` can flip
  `world.live` or `world.chip` to `unstable`; assert
  `d.verdict === 'failed'` before opening the switcher; in `openSwitcher`,
  await finished `.tor-pop` animations (`getAnimations()`) before
  `scanPanel` runs.
- **`pluginRules.e2e.ts`**: convert `landProposals`'s manual
  `waitForTimeout(500)` loop to `expect.poll(...)`; wrap `landProposals`
  and the test body in `try`/`finally` in strict order — (1) remove
  `.journey/plugins/<pluginId>` FIRST (`rmSync(..., { recursive: true,
  force: true })`), (2) rewrite `.journey/conf/plugins.yaml` removing
  only this run's `pluginId` block (preserving `testorama.journey.detector`),
  and (3) poll `GET /api/v1/plugins` until `pluginId` disappears from
  the active host (`Host.Load` auto-discovers every subdirectory under
  `.journey/plugins/` while `fsnotify` watches `.journey/conf/` alone).
- **`run-switcher-cursor-after-filter.e2e.ts`**: in `openEveryRun`,
  await `optionsCount(page, WORLD.length - leftOut.length, ...)` after
  clicking `SCOPE` and assert an immediate `OPTIONS.count()` holds
  that count right before `Escape`; drop `FACT = { timeout: 5_000 }`
  so waits use `playwright.config.ts`'s standard 8 s bound. Do NOT
  exempt `ERR_NETWORK_CHANGED` in `helpers.ts`.

### 3.4 Item 4 — the nineteen void awaits

Drop every `await` on all 19 void sites in the 5 narrow-tier files
(`filterGroupsEditor.spec.ts`: `del.click()` keeps its following
`await flushPromises()`; 18 `clean(...)` calls in the 4 journey files).
No assertion changes; `void-awaits.cjs` must read `void=0 nonThenable=0`.

### 3.5 Item 5 — `auditFixCluster2.spec.ts` CSS rule-parse sweep

Extend `styleRules` with `cssRules(file)` (the same brace-walker over
raw `.css` files, comments stripped, tracking `under`) and re-cut all
**24** remaining CSS regexes in `auditFixCluster2.spec.ts`:
- 17 SFC rule assertions across 8 SFCs (`BaseTrigger`, `ParamVariantTable`,
  `AttachmentPairView` positive + negative `opacity`, `ConnectionDataSection`,
  `ProfilePasswordSection`, `ResolutionPolicyForm`, `CaseVersionLabelForm`,
  `TorInlineForm` `.tor-iff` `background`+`border` and its three `:deep`
  rules): assert `under === ''`, exact `commaMembers` match, and
  `declarations` match (or absence of `opacity` on `.pair-teaser-line.ctx`).
- 2 SFC negative CSS assertions: `TorInlineForm.vue` has no rule at any
  `under` declaring `opacity` matching `^0?\.\d`; the 4 inline-form
  consumers have no rule whose `commaMembers` includes `.form`.
- 5 standalone `.css` theme-block assertions (`src/styles/brand.css`
  and `../internal/reports/assets/brand.css`): match the parsed
  `:root[data-theme='dark']` (quote-optional for the viewer mirror) and
  `:root:not([data-theme='dark'])` blocks at `under === ''` and check
  their parsed `declarations`, dropping the fragile `css.slice(...)`
  text windows. The 4 non-CSS JS/template regexes stay outside this
  class. All 29 test titles and counts stay unchanged.

## 4. The deltas' basis (three letters move)

- `test-strategy` / "The tiers and what each may depend on": names
  `fix-test-mechanics-batch-3` finishing the cluster audit's CSS sweep
  and adds the unit-test isolation rule for views with lazy async
  children or live transports (one scenario).
- `test-strategy` / "Every timing bound states its margin and what it
  proves": codifies the load-class remediation shapes and `stress-run.sh`
  proof for server integration tests red only under parallel shards or
  saturation (one scenario).
- `journey-battery` / "A journey states its own preconditions": codifies
  grown-seed preconditions (stamp-scoped case identity in `demo`,
  settled dashboards landing redirect, temporary plugin teardown)
  against `.journey/`'s data-kept design (one scenario).

## 5. Every pin with its mutant

| # | the pin | reds under |
|---|---|---|
| 1a | `TestRemoteImportIdentityExecutorDerived`: `projectImportStatusWait` via `wait.For` (`Quiet`/`Multiple`), last payload logged on fail | raw 60 s deadline restored under `-race` rig reds (`item1-rig-race.log`, 106.82 s) while `wait.For` passes (`stress:` line); unreachable `want` with short test-scoped bound reds naming `What`, bound, `Quiet`, `Multiple` and logs `last`; `Quiet: 0` refused before polling |
| 1b | `TestTriageMuteExpiryAutoLifts`: far-future `until`, live visibility, `Rebind` DB backdate, 3 `wait.For` polls | 300 ms hold between POST and GET: OLD test reds (`data:[]`), new green; backdate dropped (short bound): new reds at `wait.For("mute expired and lifted")`; passes under `-race` rig (`stress:` line) |
| 1c | `TestTrackerWebhookFloodGuardE2E`: barrier-aligned concurrent wave (80), `Retry-After` + envelope check, `wait.For` refill | `AllowWebhook` bypassed (or rate >80): reds `got 0`; `Retry-After` dropped: reds; refill zeroed in `ipLimiter.Allow` (scratch copy, short bound): `wait.For` reds naming `What`, bound, `Quiet`, `Multiple`; under `-race` rig: OLD reds (`got 0`), new green (`stress:` line) |
| 2 | `reportBackgroundLoading.spec.ts`: pre-imported view + `RunOverviewView`, settled boot, stubbed `fetch` (L8), 44,999 ms elapsed from mount (`44_699` after 300 ms settle) + 1 ms tick | `finishedTimer` removed: OLD cell 2 false-greens via fallback, new reds at 45 s; `fetch` stub dropped: cell 2 reds at pre-tick silence check (unstubbed `fetch` falls back before 45 s); boot settle dropped + delayed import: reds `expected 3 to be 2`; `fetch` restore dropped: `afterEach` reds; green whole, `-t`, shuffled and under rig |
| 3a | `nav.e2e.ts` G6: exact-pathname `GET /api/v1/projects/demo/dashboards` + settled landing (`board` URL + `dashboard-tabs` on grown, `dashboard-template-picker` on clean) | 800 ms route delay on `GET /projects/demo/dashboards` on grown seed: OLD reds yanked to `/dashboards/dsh_...`, new green; landing wait deleted: reds under same 800 ms hold |
| 3b | `run-switcher-row-semantics.e2e.ts`: `STAMP`-scoped results + `verdict === 'failed'` precondition + settled `.tor-pop` animations | grown seed after `listbox-hosts-kind` + `mobileDefectsComments`: OLD reds dark 390 touch (`unstable`, 3.87:1), new green with `verdict === 'failed'`; `STAMP` scoping reverted on grown seed: reds precondition `verdict === 'failed'` |
| 3c | `pluginRules.e2e.ts`: `expect.poll` in `landProposals` + `finally` (dir removed first, then `plugins.yaml` rewritten, then `GET /api/v1/plugins` polled until gone) | `finally` dropped OR reversed (YAML rewritten and reloaded past 250 ms debounce before dir deleted): `pluginId` stays active in `GET /api/v1/plugins`; `TESTPLUGIN_RULES` dropped: `expect.poll` reds naming the booking fact |
| 3d | `run-switcher-cursor-after-filter.e2e.ts`: pre-Escape `optionsCount` + immediate count check; standard 8 s config bound | 6 s delay on `GET /testruns` reds old `FACT` (5 s) while config's 8 s passes; under 500 ms scope-off delay, immediate pre-Escape `OPTIONS.count()` check reds when pre-Escape `optionsCount` wait is dropped and passes with it |
| 4 | 5 narrow-tier files: all 19 void awaits dropped | `void-awaits.cjs --root <clone>` reads `void=0 nonThenable=0` (down from 19 in 5 files); 13 unit cells + 57 journey cells green; re-adding any `await clean(...)` or `await del.click()` makes checker non-zero |
| 5 | `auditFixCluster2.spec.ts`: all 24 CSS regexes re-cut to `styleRules` / `cssRules` / `commaMembers` / `declarations` | `.bt-meta` moved under `@media (pointer: coarse)`: OLD green (measured), new red; `.tor-iff` `border` moved into a comment: OLD green, new red; `opacity: 0.5` added in `TorInlineForm` or `.pair-teaser-line.ctx`: new red; `brand.css` dark `--color-nav-item-text-active` swapped or moved under `@media`: new red; `.form {}` added to a consumer `<style>`: new red; grep for CSS `.toMatch`/`.not.toMatch` in file reads 0 |

## 6. Hazards

- **The load contract's letter** (`DEVELOPMENT.md` gates table;
  `docs-site/docs/developers/test-strategy.md` L3, L6): Tier 1 promises
  green under `scripts/stress-run.sh "$(nproc)"` (`just test-saturated`);
  Tier 2 and Tier 3 promise green on a quiet box with a race slot held
  at `RACE_P` and make no formal promise under the rig. Still, the three
  server tests redded under parallel `-race` shards, and our rig `-race`
  run reproduced two reds directly and pushed the third to 59.88 s.
  Running the three isolated tests under `scripts/stress-run.sh` (both
  non-race and `-race`, with the `stress:` report line) proves the
  load-class shape without violating the load contract's tier split.
  `wait.For` records `margin<10x` and NEVER fails a passing wait on it;
  no literal deadline is widened blindly without `Quiet` and `Multiple`.
- **The journey recipe's data-kept design** (`justfile` `_journey-stop`,
  `_journey-serve`): `.journey/` intentionally keeps DB rows, storage
  and `conf/plugins.yaml` across runs until `just journey-clean`. A
  journey that assumes zero dashboards in `demo`, collides on bare
  seeded case names like `api/login`, or appends plugins without
  teardown passes on every clean landing check and reds on the first
  grown-seed Tier-3 run. Every Item 3 fix must be verified on BOTH a
  fresh seed and a grown seed (with a board in `demo`, prior
  `listbox-hosts-kind` + `mobileDefectsComments` runs, and a prior
  `pluginRules` run).
- **Two real product defects outside our zone**: measuring Item 3
  uncovered (i) dark `.rs-opt.active .tor-status-label.unstable` at
  3.87:1 contrast (`RunSwitcher.vue` / `brand.css`) and (ii)
  `DashboardsLanding.vue`'s unguarded `router.replace` after unmount.
  The implementer MUST NOT edit `web/src/**` to fix either — both
  return in section 8 with live proof so A16/A18's zero-pixel boundary
  holds.
- **No `t.Fatal` in worker goroutines** (Item 1c): in
  `TestTrackerWebhookFloodGuardE2E`, worker goroutines must record
  results into a slice and return; all `t.Fatalf` checks run on the
  test goroutine after `wg.Wait()`, or `-race` / Go's test runner
  panics on a red.
- **No `pnpm install` through symlinked `web/node_modules`** and
  **nothing under bare `/tmp`**: always export `TMPDIR="$HOME/.tmp-ci"`,
  build web by hand when starting a private journey server, and start
  servers in the background with pid recorded, streams closed, stopped
  via `scripts/stop-recorded-pid.sh`.

## 7. The lane's gates and proofs

- **No-pixel and no-Go-product proofs (A18)**:
  `git diff <base>..<tip> -- web/src` is EMPTY; every changed `.go`
  file ends in `_test.go`; zero UI review owed.
- **Item 1 Go proofs** (isolated tests only, NEVER whole battery;
  compile under `scripts/compile-slot.sh` with `GOFLAGS=-p=4
  GOMAXPROCS=4`): all 3 tests green alone (non-race and `-race`) and
  green under `scripts/stress-run.sh "$(nproc)"` (non-race and `-race`,
  each with its `stress:` report line recorded), plus named mutants.
- **Item 2, 4, 5 web unit proofs**: `reportBackgroundLoading.spec.ts`
  whole, `-t "the 45s cadence"` isolated, 3 shuffled seeds, and under
  `scripts/stress-run.sh "$(nproc)"` (`stress:` line); `filterGroupsEditor.spec.ts`
  and `auditFixCluster2.spec.ts` green; law specs (`glyphLaw`,
  `designSystemLaw`, `reportTypeFloor`) and `scripts/token-lint.sh`
  green; `void-awaits.cjs --root <clone>` at `void=0 nonThenable=0`;
  vue-tsc and eslint zero new findings.
- **Item 3 & 4 journey proofs**: all 8 touched journey files green on
  a clean seed AND on a grown seed (with a dashboard in `demo` plus
  `listbox-hosts-kind` + `mobileDefectsComments` + prior `pluginRules`),
  against a private embedded server stopped by `stop-recorded-pid.sh`.
- **Spec & repo gates**: `build-deltas.py --root <clone> --check`
  (`TOTAL lost words 0`), `openspec validate fix-test-mechanics-batch-3
  --strict`, `scripts/check-vocabulary.sh`, `./devtool typos`, and
  `dev lint` once at the end.

## 8. The returned items (the master's queue; none absorbed)

1. **Dark active-row `unstable` contrast defect (PRODUCT, `web/src`)**:
   `.rs-opt.active .tor-status-label.unstable > span:nth-child(2)`
   (`--tor-status-unstable-text: #f59e0b` over `--color-control-bg-hover`
   on `--color-bg-raised`, `#465050`) measured **3.87:1** (< 4.5:1 AA,
   13 px normal) in live Chromium axe (`item3-live-diagnostics.log`).
   Owner: next contrast batch (`fix-unstable-on-active-row-contrast`,
   product edit + UI review).
2. **`DashboardsLanding.vue` unguarded `router.replace` after unmount
   (PRODUCT, `web/src`)**: `onMounted` awaits `store.load(project.value)`
   and calls `router.replace` with no unmount/route check, yanking any
   navigation away while `store.load` is in flight (`item3-nav-yank-repro.log`).
   Owner: `fix-dashboards-landing-unmount-guard` (product edit + unit pin).
3. **Other grown-seed journey reds from Tier-3 Part B2 (`02:01, Dec 12`)**:
   `web/tests/journey/dashboards.e2e.ts` (2 cells: `create-from-template`
   only cleans `"Last test runs"` boards and expects `"0 dashboards"`;
   `F1` hardcodes `hidden = 6 - r.shown`) and
   `web/tests/journey/filter-card-clipped.e2e.ts` (4 cells: `runPath`
   fetches `testruns?limit=50`, missing `Nightly regression` once >50
   journey runs accumulate). Owner: `fix-grown-seed-journeys` (next
   journey-mechanics batch).
4. **`web/tests/milestones.spec.ts` dialog-leaker adoption (4 cells, 3
   timers)**: batch 2's 7th leaker file, unblocked now that
   `fix-narrow-tier-overflow` closed; excluded here because the dialog
   leaker class is batch 2's closed work, not this batch's. Owner: next
   `fix-test-mechanics` or micro adoption of `trackedMount`.
5. **The 116 other post-law `waitForTimeout` sites in 24 journey files**
   (from `fix-test-mechanics-batch-2` section 8): owner `fix-journey-fixed-waits`.
6. **The 4 non-CSS JS/template regexes in `auditFixCluster2.spec.ts`**
   (`WidgetRenderer.vue`, `DashboardRuntime.vue`, `TestRunReportView.vue`):
   outside the CSS rule-parse class; owner: none unless JS/template AST
   pins are later mandated.
7. **The 7 union-promise awaits** (`void | Promise<void>`,
   `Promise<void> | undefined`, `string | Promise<string>` reported by
   `void-awaits.cjs`): real awaits on optional/union promises, not void
   awaits; owner: none (outside class).
8. **Host-level Chromium `net::ERR_NETWORK_CHANGED`** observed once on
   `run-switcher-cursor-after-filter` pin 2 (`rsw-pair-AB-HEAD.log`):
   deliberately NOT exempted in `web/tests/journey/helpers.ts` so the
   zero-failed-fetches guard stays strict; owner: box/env observation
   only unless repeated.
