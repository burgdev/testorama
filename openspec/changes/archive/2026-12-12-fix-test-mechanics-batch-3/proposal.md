# Fix the test mechanics in one batch, the third: the Tier-3 load-class server tests, the report background-loading cadence flake, the grown-seed journey flakes, the narrow-tier void awaits and the cluster audit's remaining CSS regexes (five items, tests alone, no pixel under web/src, no non-test Go file)

## Why

THE OWNER'S DIRECTIVE, verbatim (2026-12-10, carried from the first
two test-mechanics batches; this is the third change under it):

> Yes, do the lane speed up changes. ... If possible combine issues
> into one proposal/spec. We need much better development speed with
> sinimilar quality and guard rails ..

THE BATCH LAW this change runs under (AGENTS.md's A16; carried from
`fix-test-mechanics-batch` and `fix-test-mechanics-batch-2`):

> LIKE ITEMS BATCH INTO ONE CHANGE: one proposal, one spec with a
> section per item, one implementation lane, one code review; NO UI
> REVIEW because the batch moves no pixel under web/src (its proof at
> the landing: an empty diff under web/src unless an item names a
> product file, which then RETURNS to the queue instead).

THE QUEUE this batch empties comes from the Tier-3 merge-to-main gate
runs of Dec 11 and Dec 12 and the returns of `fix-test-mechanics-batch-2`,
cited by the ledger's (`openspec/FOLLOWUPS.md`) beat headings:

- `17:09, Dec 11, the board` and `18:08, Dec 11, the board`: the Tier-3
  server battery redded under parallel shards on three load-class Go
  integration tests (`TestRemoteImportIdentityExecutorDerived`,
  `TestTriageMuteExpiryAutoLifts`, `TestTrackerWebhookFloodGuardE2E`),
  each green alone and green in the serial run (`19:10, Dec 11, the
  board`), queued by name under DEVELOPMENT.md's gates-table ruling
  (a test red only under saturation is a load-class defect of the test,
  never "the box was busy"); returned from `fix-test-mechanics-batch-2`
  (`20:09, Dec 11` and `20:24, Dec 11`).
- `02:08, Dec 12, the board`: Tier-3 Part C redded on one web unit
  cadence pin (`web/tests/reportBackgroundLoading.spec.ts`, "a polling
  tick does the LIGHT check only": `expected 3 to be 2` under a load
  of fifteen; alone seven passed).
- `00:38, Dec 12`, `01:04, Dec 12`, `02:01, Dec 12`, `03:35, Dec 12`:
  journey flakes under a grown `.journey/` seed and a loaded box
  (`nav.e2e.ts` nav badges G6, `run-switcher-row-semantics.e2e.ts` dark
  390 touch U2 and U3, `pluginRules.e2e.ts` once,
  `run-switcher-cursor-after-filter.e2e.ts` pin 2 once).
- `01:04, Dec 12` and `fix-test-mechanics-batch-2` section 8: the
  nineteen void awaits in five narrow-tier files (unblocked now that
  `fix-narrow-tier-overflow` closed at `23:09, Dec 11`) and the
  seventeen rule-shaped CSS regular expressions left in
  `web/tests/auditFixCluster2.spec.ts` after `fix-micro-2026-12-11`
  and `fix-test-mechanics-batch-2` re-cut their eight.

The `TorDialog` exit-timer flake and the dialog wrapper leaker class
were closed by `fix-test-mechanics-batch-2` (`02:01, Dec 12`) and are
NOT part of this batch.

EVERY ITEM IS MEASURED FIRST ON THE TIP `90932871` (the numbers in
design 2 are this lane's own, each with its log under
`~/.tmp-ci/tmb3-spec-logs/`). Measuring refuted two ledger premises
and uncovered two real product defects outside this batch's tests-only
zone; per A16 both product defects return to the queue with live
evidence rather than swelling this batch into `web/src`.

## What Changes

One lane, one code review (GLM, the routine tier, by mutation), no UI
review, one landing by strict pathspec. Five items, tests alone:

- **1. The server battery's three load-class Go tests** (absorbed WHOLE;
  three `_test.go` files, no non-test Go file):
  - `TestRemoteImportIdentityExecutorDerived`
    (`internal/server/it_remoteimport_identity_test.go`): replace its
    raw `projectImportStatus(..., 60*time.Second)` deadline with a
    `wait.For`-backed helper (`internal/testutil/wait`, `projectImportStatusWait`)
    declaring measured `Quiet` and `Multiple` per L3 and logging the
    last job payload on failure (never a blindly widened literal
    deadline).
  - `TestTriageMuteExpiryAutoLifts`
    (`internal/server/it_triage_test.go`): eliminate the 250 ms
    wall-clock race between mute creation and the active-list
    visibility GET by creating the mute with a far-future `until`,
    asserting visibility while live, backdating `mutes.until` past now
    via `e.dbh.Rebind` for the real expiry sweep (the same idiom
    `TestTriageScopeOnlyVerifiedWindow` already uses in the same file),
    and converting its three `eventually` waits to `wait.For` with
    measured `Quiet` and `Multiple`.
  - `TestTrackerWebhookFloodGuardE2E`
    (`internal/server/it_tracker_test.go`): replace the 70-request
    sequential loop (which takes 19–62 s under `-race` load while the
    60/min bucket refills 1 token/s, producing zero 429s) with a
    barrier-aligned concurrent wave that drains the in-memory limiter
    burst ahead of SQLite, verify the 429 envelope and `Retry-After`
    header on the test goroutine after `wg.Wait()`, and replace the
    fixed 1100 ms refill sleep with `wait.For` polling unique delivery
    ids until refill admits a fresh 200 delivery.
  Every fix is verified under `scripts/stress-run.sh` with its
  `stress:` report line recorded (both non-race Tier 1 and `-race`).

- **2. The web unit cadence pin** (absorbed WHOLE;
  `web/tests/reportBackgroundLoading.spec.ts`): measuring exposed three
  test defects behind `expected 3 to be 2` (reproduced deterministically
  EVEN ON A QUIET BOX when running cell 2 alone with `-t "the 45s
  cadence"`): (a) `ReportDetailBody.vue`'s lazy `defineAsyncComponent`
  for `RunOverviewView.vue` calls `api('/testruns/l1')` on mount and
  races the `before = counts()` snapshot on the first cold test; (b)
  `mountReport` dynamically imports `TestRunReportView.vue` inside test
  1's 20 s timeout (timing out under `stress-run.sh` and leaking its
  late mount into test 2); (c) `globalThis.fetch` is never stubbed, so
  `live.connect` dials the real loopback network, fails four times and
  triggers `_startPolling()` before 45 s (causing cell 2 to pass on
  the fallback instead of `finishedTimer`). Fix: top-level import of
  `TestRunReportView.vue` and `RunOverviewView.vue`, settle
  `RunOverviewView`'s boot fetch inside `mountReport` before any cell
  reads `before = counts()`, stub `globalThis.fetch` in `beforeEach`
  with an AbortSignal-respecting pending stream restored and asserted
  in `afterEach` (L8), and assert pre-tick silence at 44,999 ms elapsed
  from mount (44,699 ms after cell 2's 300 ms settle) before advancing
  1 ms to `t = 45,000`.

- **3. The journey flakes under a grown seed and a loaded box**
  (absorbed for the four named journey files; two uncovered product
  defects and two other grown-seed files RETURN in design 8):
  - `web/tests/journey/nav.e2e.ts` (`nav badges G6`): measuring refuted
    the "badge cleared by earlier visit" premise (the badge was
    present). On a grown seed carrying a dashboard in `demo`,
    `DashboardsShell.vue`'s `mode="out-in"` crossfade mounts
    `DashboardsLanding.vue`, whose async `store.load('demo')` calls
    `router.replace` onto `/dashboards/<id>` after `runs.click()`
    already navigated to `/testruns`. Fix: await the `GET
    /api/v1/projects/demo/dashboards` response and the landing's
    settled view (board URL + `dashboard-tabs` when boards exist, else
    `dashboard-template-picker`) before clicking `Test runs`. The
    unguarded `router.replace` after unmount in `DashboardsLanding.vue`
    RETURNS as a product defect.
  - `web/tests/journey/run-switcher-row-semantics.e2e.ts` (dark 390
    touch U2 and U3): measuring on clean vs grown seeds proved a
    shared-state collision — `postResults` uploads bare `api/login`
    with empty `statusDetails` into `demo`, colliding with
    `listbox-hosts-kind` + `mobileDefectsComments` (which confirms the
    first queue suggestion, flipping `world.live` and `world.chip` from
    `failed` to `unstable`). That collision exposed a real dark-mode
    product contrast bug: `.rs-opt.active .tor-status-label.unstable`
    measures **3.87:1** (`#f59e0b` on `#465050`, under 4.5:1 AA) in
    live Chromium axe. Fix in this batch: scope `postResults` case
    names, `historyId` and `statusDetails` by `STAMP`, assert
    `d.verdict === 'failed'` before opening the switcher, and await
    finished `.tor-pop` animations before `scanPanel`. The 3.87:1
    dark-mode contrast defect in `RunSwitcher.vue` / `brand.css`
    RETURNS with live axe numbers.
  - `web/tests/journey/pluginRules.e2e.ts`: the one recorded red was a
    missing `testplugin` build in a lane's private start script, but
    grown-seed measurement uncovered two real test defects —
    `landProposals` uses a manual `waitForTimeout(500)` loop and
    appends `testorama.journey.rules-*` to `.journey/conf/plugins.yaml`
    without cleanup (leaking live `testplugin` subprocesses on every
    run). Fix: convert the poll to `expect.poll(...)` and wrap setup
    and flow in `try`/`finally` that deletes `.journey/plugins/<pluginId>`
    first, then rewrites `.journey/conf/plugins.yaml` removing this
    run's block, and polls `GET /api/v1/plugins` until `pluginId`
    disappears from the active host.
  - `web/tests/journey/run-switcher-cursor-after-filter.e2e.ts` (pin 2):
    the one recorded red was a host-level Chromium `net::ERR_NETWORK_CHANGED`
    on a static chunk while all cursor assertions passed (never masked
    in `helpers.ts`). Fix in the spec itself: in `openEveryRun`, await
    the scope-off option list settling before pressing `Escape`, and
    remove the custom `5_000` ms `FACT` cap so waits use the config's
    standard 8 s bound (not widened).

- **4. The nineteen void awaits in five narrow-tier files** (absorbed
  WHOLE, verified at tip `90932871`: `void=19, nonThenable=0` in 5
  files of 17,124 awaits): drop every void `await` in
  `web/tests/filterGroupsEditor.spec.ts` (1: `del.click()`, already
  followed by `flushPromises()`), `detectors-id-column.e2e.ts` (1),
  `entityIdPrefixOnFill.e2e.ts` (6),
  `milestone-picker-keyboard-model.e2e.ts` (10) and
  `report-attachments-sheet.e2e.ts` (1), bringing the void-await
  checker across `web/tests` to **zero**.

- **5. The audit spec's remaining CSS regex-over-text rows** (absorbed
  WHOLE for every CSS rule regex in `web/tests/auditFixCluster2.spec.ts`):
  measuring at tip `90932871` found 28 `.toMatch`/`.not.toMatch` calls
  total — **17** SFC style-block rule assertions across 8 SFCs (the
  ledger's 17), plus **2** SFC negative style regexes (`TorInlineForm`
  no-opacity, four consumers no `.form` rule) and **5** standalone
  `.css` theme-block slice+regex checks (`brand.css` and viewer mirror
  `brand.css`), for **24** CSS regexes in all, plus **4** JS/template
  regexes outside the CSS rule-parse class. All 24 CSS regexes re-cut
  to the file's brace-walking rule reader (`styleRules` extended with
  `cssRules` for raw `.css`, `commaMembers`, `declarations`), leaving
  **zero** CSS regexes in `auditFixCluster2.spec.ts`.

**DELTAS** (three MODIFIED requirements across two capabilities, cut
from the current main specs' own bytes through `build-deltas.py --root`,
zero words lost):
- `test-strategy` / "The tiers and what each may depend on": names this
  batch finishing the cluster audit's CSS sweep and codifies unit-test
  isolation for views mounting lazy async children or live transports
  (one scenario).
- `test-strategy` / "Every timing bound states its margin and what it
  proves": codifies the load-class remediation shapes for server
  integration tests red only under parallel shards or `scripts/stress-run.sh`
  (one scenario).
- `journey-battery` / "A journey states its own preconditions": codifies
  grown-seed preconditions (stamp-scoped case identity in `demo`,
  settled dashboards landing redirect, temporary plugin teardown)
  against the recipe's data-kept `.journey/` design (one scenario).

**NO UI REVIEW**, by A16 and A18: zero pixels move under `web/src` and
no non-test Go file moves.

## Impact

- Zones (14 test files alone; NO product file):
  - Go tests (3): `internal/server/it_remoteimport_identity_test.go`,
    `internal/server/it_triage_test.go`,
    `internal/server/it_tracker_test.go`.
  - Web unit specs (3): `web/tests/reportBackgroundLoading.spec.ts`,
    `web/tests/filterGroupsEditor.spec.ts`,
    `web/tests/auditFixCluster2.spec.ts`.
  - Web journey specs (8): `web/tests/journey/nav.e2e.ts`,
    `web/tests/journey/run-switcher-row-semantics.e2e.ts`,
    `web/tests/journey/pluginRules.e2e.ts`,
    `web/tests/journey/run-switcher-cursor-after-filter.e2e.ts`,
    `web/tests/journey/detectors-id-column.e2e.ts`,
    `web/tests/journey/entityIdPrefixOnFill.e2e.ts`,
    `web/tests/journey/milestone-picker-keyboard-model.e2e.ts`,
    `web/tests/journey/report-attachments-sheet.e2e.ts`.
  - OUTSIDE, read and never edited: every file under `web/src/**`,
    every non-test Go file, `web/tests/journey/helpers.ts`,
    `web/tests/milestones.spec.ts`, `web/tests/journey/dashboards.e2e.ts`,
    `web/tests/journey/filter-card-clipped.e2e.ts`.
- Proofs at the landing: `git diff <base>..<landing> -- web/src` is
  EMPTY; `git diff --name-only <base>..<landing> -- '*.go' | grep -v '_test\.go$'`
  is EMPTY; all three Go tests pass under `scripts/stress-run.sh`
  (non-race and `-race`, `stress:` line logged); `reportBackgroundLoading.spec.ts`
  passes whole, `-t` isolated, shuffled and under `scripts/stress-run.sh`;
  all 8 journey files pass on BOTH a clean seed and a grown seed;
  `void-awaits.cjs` reads `void=0 nonThenable=0`; `auditFixCluster2.spec.ts`
  carries zero CSS `.toMatch`/`.not.toMatch` calls; every named mutant
  reds; `build-deltas.py --root <clone> --check` prints `TOTAL lost words 0`;
  `openspec validate fix-test-mechanics-batch-3 --strict`, vocabulary,
  typos and `dev lint` (once at the end) are green.
- Specs affected: `openspec/specs/test-strategy/spec.md` (two MODIFIED
  requirements), `openspec/specs/journey-battery/spec.md` (one MODIFIED
  requirement).
- Returns (design 8, each with its evidence and owner): dark
  `.rs-opt.active .tor-status-label.unstable` 3.87:1 contrast defect;
  `DashboardsLanding.vue` unguarded `router.replace` after unmount;
  `dashboards.e2e.ts` (2 cells) and `filter-card-clipped.e2e.ts` (4
  cells) grown-seed assumptions; `milestones.spec.ts` dialog-leaker
  adoption (batch 2's 7th file, outside this batch); the 116 other
  post-law `waitForTimeout` journey sites; the 4 non-CSS JS/template
  regexes in `auditFixCluster2.spec.ts`; the 7 union-promise awaits;
  and host-level Chromium `net::ERR_NETWORK_CHANGED` (never masked).
