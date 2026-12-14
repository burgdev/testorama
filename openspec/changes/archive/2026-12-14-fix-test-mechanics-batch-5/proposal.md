# Fix the test mechanics in one batch, the fifth: nineteen mounted-view toast specs + static guard, security beacon-capture blind spots, hosted MCP rate-limit throughput oracles, cgo warm-soak address-space growth accounting, and tracker-outage test-order race (five items, zero pixels under web/src)

## Why

THE OWNER'S DIRECTIVE, verbatim (2026-12-13, `Fix the open issues first`,
and 2026-12-10 batch law carried from batches 1 to 4):

> Fix the open issues first.
> Yes, do the lane speed up changes. ... If possible combine issues
> into one proposal/spec. We need much better development speed with
> sinimilar quality and guard rails ..

THE BATCH AND TEST-MECHANICS LAWS (AGENTS.md A16, A18; dispatch brief):

> LIKE ITEMS BATCH INTO ONE CHANGE: one proposal, one spec with a
> section per item, one implementation lane, one code review, NO UI
> REVIEW because zero pixels move under `web/src`. A test red only
> under load is the test's defect; no skip, no widened deadline, no
> retry; NO product change unless the measure proves the product (or a
> missing test-config knob) needs one.

THE QUEUE this batch empties holds five open test-mechanics defects on
the record, led by two live reds in the master's release train:

1. **Item 1 (URGENT — live red on the record: the nineteen mounted-view
   toast specs + static AST guard)**:
   `web/tests/jsDetectorsEditor.spec.ts`'s `the kill switch: told,
   toasts, closes` cell reddened in the master's release train tier-one
   leg under load 30 (`expected false to be true`: the toast never seen)
   and passed alone 3/3. This is the exact class measured and ranked by
   `fix-defects-inert-keys-toast`'s code review
   (`_work/briefs/code-review-fix-defects-inert-keys-toast.prereview-glm54.md`):
   an earlier cell's real-clock toast auto-dismissal timer (`3500 ms`
   plain / `6000 ms` error / `8000 ms` action) survives `wrapper.unmount()`
   and, when it fires during a later cell, Pinia's `wrappedAction` calls
   `setActivePinia` with the dead cell's Pinia, hijacking the global
   active Pinia read by bare `useToastStore()`. The helper (`piniaOf`,
   `toastsOf`, `drainToasts` in `web/tests/helpers/stableFact.ts`) is
   already landed and reviewed; 19 sibling mounted-view specs still read
   bare `useToastStore()` and lack `drainToasts` in `afterEach`.
2. **Item 2 (Security suite's `watchBeacons` four blind spots)**:
   `fix-attachment-echarts-sanitize`'s code review
   (`_work/briefs/code-review-fix-attachment-echarts-sanitize.prereview-glm54.md`,
   section 6) named four capture blind spots in `watchBeacons`
   (`web/tests/security/security.e2e.ts` + `probe-init.js`): (1) patched
   `window.fetch` intercepts before the network layer (logged in
   `window.__probeCalls`, never asserted); (2) glob `**/__beacon*` does
   not cross `/`, missing nested paths; (3) narrow host/path allowlist
   (`http://exfil.test/**`, `**/__beacon*`) misses arbitrary hosts and
   paths; (4) channels outside routed HTTP (WebSocket, `<link
   rel="prefetch">`, `<link rel="preconnect">`, `<link
   rel="dns-prefetch">`).
3. **Item 3 (Two throughput-oracle hosted MCP rate-limit tests)**:
   Returned from `fix-test-mechanics-batch-4`:
   `TestMCPHostedSessionRateLimit` (`300` requests against `240/min`,
   refill `4.0 req/s`, cliff `20.0 req/s`) and
   `TestMCPHostedPreAuthRateLimitReplay` (`620` requests against
   `600/min`, refill `10.0 req/s`, cliff `310.0 req/s`) in
   `internal/server/it_mcp_test.go`.
4. **Item 4 (Cgo warm-soak address-space growth oracle)**:
   `TestPoolWarmSoakHoldsItsHeadroomInACgoBuild`
   (`internal/script/worker_test.go`) reddened once in the PR sweep's
   shard five on a 2-vCPU runner (`worker's address space grew 80MB job
   over job (65 samples): the warm child is accumulating`) while passing
   every run on this host.
5. **Item 5 (LIVE RED from the master's release train: tracker-outage
   test-order race & recovery backoff hazard)**:
   `TestTrackerOutageNeverBreaksTriageE2E`
   (`internal/server/it_tracker_test.go`) reddened in the release train's
   `-race` battery shard four under UTC on a saturated box (load 30:
   `timed out waiting for job failed visibly` after `36.56 s`), while
   passing alone under `-race` on the train's tree 3/3 (`11.9`, `13.4`,
   `13.0 s` — dominated by `dbtemplate`'s one-time binary migration).

EVERY ITEM WAS MEASURED FIRST ON TIP `ded0d817` (clone
`~/.tmp-ci/tmb5`, logs under `~/.tmp-ci/tmb5-logs/`):

- **Item 1's measure CONFIRMED the 19-spec census, two structural
  classes (11 of 19 omit `pinia` from `global.plugins`, 8 pass it; plus
  `settingsLinkTypes.spec.ts` splits `beforeEach` and `mountEditor`
  across two distinct Pinias), and reproduced the active-Pinia hijack
  across all four behavioural classes**:
  - Class 1a (`jsDetectorsEditor.spec.ts`, no `pinia` in
    `global.plugins`): passes alone (`44/44`, `tests 1.75 s` at load
    `1.97`); a `2500 ms` delay between `fire` and `settled` reproduces
    the exact release-train error (`AssertionError: expected false to be
    true` on `the kill switch: told, toasts, closes`); under a 2-file
    Vitest run beside `defectsDetailV2.spec.ts`, `jsDetectorsEditor`
    already stretched to `dt=5575 ms` inside the `3.5 s`/`6.0 s` expiry
    band.
  - Class 1b (`defectsUnifiedRegistry.spec.ts`, `pinia` in
    `global.plugins`, bare reads inside `waitForFact`): passes alone
    (`21/21`, `tests 2.47 s`); a `3600 ms` delay before `waitForFact`
    reproduces a `waitForFact` timeout (`activePinia` hijacked to dead
    Pinia).
  - Class 2 (`filterGroupsEditor.spec.ts`, zero-toast absence + dual
    `6000 ms` error pushes on one Pinia in `W1d`): passes alone (`15/15`,
    `tests 720 ms`); a `500 ms` gap between `W1d`'s two error pushes and
    `5700 ms` in `W2` reproduces `AssertionError: expected [ Array(1) ]
    to deeply equal []` (toast 1 expires and hijacks `activePinia` while
    toast 2 is still live).
  - Class 3 (`ui/modalContainment.spec.ts`, bare store write + un-drained
    `8000 ms` actionable toast): passes alone (`4/4`, `tests 1.15 s`);
    at `+8100 ms` after cell 3 unmounts `ToastStack`, cell 3's timer
    fires and hijacks `getActivePinia()` back to cell 3's dead Pinia.
- **Item 2's measure PROVED all four blind spots live in Chromium
  against `serve-src.mjs` on port `8995` across `CSP={none,go,nginx}`**
  (`item2-probe-{none,go,nginx}.json`, `item2-ws-legit-{none,go,nginx}.log`):
  - BS1 (`window.fetch` for `/__beacon`, `http://exfil.test/leak` with
    `keepalive: true`, `/secret-exfil`): old `watchBeacons` = `0`,
    `page.route` = `0`, `consoleErrors` = `0` in ALL THREE modes (even
    under `CSP=go`, because `probe-init.js`'s patched `window.fetch`
    intercepts before Blink's CSP check!), while `window.__probeCalls`
    captured `1/1` on every call.
  - BS2 (nested `/__beacon/nested/a` and `http://other.test/__beacon/nested/b`):
    old `**/__beacon*` = `0` in ALL THREE modes; widened `**/__beacon**`
    and catch-all `**/*` caught `1/1` (`none`, `nginx`, and same-origin
    in `go`; cross-origin blocked by Blink `img-src` CSP with console
    error in `go`).
  - BS3 (arbitrary `/secret-exfil.png`, `https://evil.example/leak.png`,
    `navigator.sendBeacon` same & cross): old `watchBeacons` = `0` in
    ALL THREE modes; catch-all `**/*` caught ALL 4 in `none`/`nginx` and
    BOTH same-origin vectors in `go` (where `CSP=go` permits same-origin
    paths), while `CSP=go` blocked both cross-origin vectors with CSP
    console errors.
  - BS4 (non-HTTP / non-routed channels):
    - `WebSocket` (`ws://exfil.test/ws-cross` and same-origin
      `ws://127.0.0.1:<port>/__ws_same`): old `watchBeacons` = `0`.
      `page.on('websocket')` (preferred over `page.routeWebSocket`,
      which patches `window.WebSocket` before Blink's CSP check and
      suppresses CSP console errors!) catches BOTH in `none` and
      same-origin in `go`/`nginx`, while Blink CSP (`connect-src`)
      blocks cross-origin `ws://` with a console error in BOTH `go` AND
      `nginx`!
    - `<link rel="prefetch">`: IS routed HTTP in Chromium! Old
      `watchBeacons` = `0`; catch-all `**/*` catches same-origin in ALL
      three modes and cross-origin in `none`/`nginx`, while `CSP=go`
      (`default-src 'self'`) blocks cross-origin with a console error.
    - `<link rel="preconnect">` and `<link rel="dns-prefetch">`: measured
      `0` across `page.route`, `page.on('request')`,
      `page.on('websocket')`, `page.routeWebSocket`, AND console CSP
      errors in ALL THREE modes (`none`, `go`, `nginx`) — genuinely out
      of Playwright's and CSP's reach (speculative DNS/TCP hints outside
      the Fetch/CSP pipeline), named explicitly with this reason.
  - Legitimate request inventory across all three real routes (report +
    Meta, dashboard, report `#r-fail` + Attachments): non-module HTTP is
    strictly SPA documents (`/`, `/index.html`, `/projects/...`),
    `/env.js`, `/probe-init.js`, and `web/public/` icons (`/logo.svg`,
    `/logo_mono.svg`, `/favicon.svg`); zero WebSockets; `window.fetch`
    calls are strictly same-origin `/api/v1/...` and
    `/testruns/run-probe/...`.
- **Item 3's measure REPRODUCED the pre-auth cliff WITHOUT `-race` and
  UNCOVERED two source-level facts**:
  - `TestMCPHostedPreAuthRateLimitReplay` (`600/min`, `N=620`, cliff
    `310.0 req/s`): passes alone (`14,457 req/s`, `42 ms`); under
    `GOMAXPROCS=1` + 16/64/160 busy goroutines (plain build, no `-race`),
    throughput fell to `49.38–49.75 req/s` (`12.46–12.56 s`),
    deterministically reproducing `401=620, 429=0, tripped=false`! Also
    measured a hidden test bug: `newMCPEnvIPRate`'s bootstrap `POST
    /api/v1/admin/users` from `127.0.0.1` consumed token #1 (`401=599`
    instead of `600`, `401=7` instead of `8` at tiny cap 8) — fixed by
    routing the flood through `TrustedProxies` + `X-Forwarded-For`.
  - `TestMCPHostedSessionRateLimit` (`240/min`, `N=300`, cliff
    `20.0 req/s`): passes alone (`12,330 req/s`, `20 ms`); under
    `GOMAXPROCS=1` + 16/64/160 spinners (plain build), rate fell to
    `49.5 req/s` (`5.3 s`, burning 20–22 extra refilled tokens — only
    2.47x above the `20.0 req/s` cliff; precut-2 `-race` measured
    `21.38 req/s` right on the cliff).
  - **Source discovery**: unlike `IPRatePerMin`, `s.mcp.limiter` in
    `internal/server/routes_mcp.go` (`routesMCP`) hardcodes `const
    mcpPerMin = 240` — `server.Options.IPRatePerMin` does NOT configure
    it! Moreover, `TestMCPHostedPreAuthRateLimitReplay` guards the **gate
    order** (`mcpAuthorize` before `s.mcp.limiter`), which only fails
    under an inverted-order mutant when `IPRatePerMin > mcpPerMin` (the
    production `600 > 240` asymmetry). Adding one option field
    `server.Options.MCPSessionRatePerMin` (`<= 0` fail-safely defaults
    to `mcpPerMin = 240`, zero production behaviour change) fixes BOTH
    tests and preserves the gate-order oracle (`IPRatePerMin: 8 >
    MCPSessionRatePerMin: 4`, `N=16`, cliff `0.267 req/s` — **1,162x**
    lower than `310 req/s`; `MCPSessionRatePerMin: 6`, `N=12`, cliff
    `0.20 req/s` — **100x** lower than `20 req/s`). Under 1-core
    contention (`16/64/160` spinners), tiny-cap `N=16` finished in
    `324–325 ms` (185x margin over `60 s` cliff!).
- **Item 4's measure CRACKED the exact byte-level cause of the PR
  shard-5 `80MB` red via `/proc/<pid>/maps` on `taskset -c 0,1`
  (`GOMAXPROCS=2`)**:
  - `warmSoak` does NOT compute a slope: it asserts `l.maxVS - l.minVS
    <= arena` (`80 << 10 = 81920 kB`) right above `l.maxThreads <=
    l.firstThreads + 4`.
  - Live `/proc/<pid>/maps` diffs across 60+ cgo worker lives under
    2-vCPU quiet and busy runs (`item4-trajectory-2vcpu.log`,
    `item4-smaps.log`, `item4-arena.log`) measured the exact discrete
    lattice: (a) ONE mid-life Go heap arena reservation at samples
    `s7`/`s9`/`s13`/`job=128`: **`+65608 kB`** (`[anon: Go: heap] 4096 kB`
    + `[anon: Go: heap reservation](---p) 61440 kB` + `[anon: Go:
    immortal metadata] 72 kB`); (b) **`+8196 kB`** per lawful new cgo
    pthread (`[anon:rw-p] 8192 kB` stack + `[anon:---p] 4 kB` guard
    page, observed at samples `s1..s24`); (c) `256–512 kB` of `[anon:
    Go: immortal metadata]`. Meanwhile **`VmRSS` stayed flat** at
    `17.0–19.6 MiB` (`maxRSS - minRSS <= 2.5 MiB`) on every life — even
    when `VmSize` jumped `+73804 kB` (`+72 MiB`), and on the static
    fixture `VmSize` grew `0 kB` and `VmRSS` grew `<= 1.9 MiB`!
  - Because both the `65608 kB` arena jump and `8196 kB` thread jumps
    occur mid-life (`s7..s24`), discarding warm-up jobs alone would NOT
    eliminate the flake. Instead, `warmSoak`'s `80 << 10` (`81920 kB`)
    threshold forgot the `8196 kB` glibc pthread stack cost of the
    `firstThreads + 4` lawful threads already permitted on the next line:
    1 arena (`65608 kB`) + just 2 lawful threads (`16392 kB`, half the
    `+4` allowance) + `0..512 kB` metadata = `82000–82512 kB > 81920 kB`,
    printing `82000 >> 10 == 80MB` (`grew 80MB job over job`).
  - Fix (tests only — zero product changes, headroom `WorkerAddressSpace`
    and `WorkerHeapSoft` and 4-minute timeout UNCHANGED): account for
    observed lawful thread stacks in `allowVS = arenaKB +
    uint64(min(max(0, l.maxThreads - l.firstThreads), 4))*pthreadStackKB`
    (`80 MiB` at 0 new threads up to `112 MiB` at the capped `+4` threads
    — 15.4 MiB margin above the measured 1-arena + metadata floor at
    every thread count, still catching any 2-arena `128+ MiB` virtual
    leak) AND add a `VmRSS` resident-growth ceiling (`64 MiB` — >25x the
    `2.5 MiB` healthy noise floor, catching any genuine resident leak
    even inside one arena), pinned by a deterministic unit test
    `TestWarmSoakGrowthOracle` and a live leak mutant.
- **Item 5's measure PROVED a test-order race (not a too-tight wait
  bound!) plus a latent Phase-2 retry-backoff saturation cliff**
  (`item5-baseline-alone.log`, `item5-probe-race.log`,
  `item5b-probe-fixed.log`):
  - Read `TestTrackerOutageNeverBreaksTriageE2E`
    (`internal/server/it_tracker_test.go`), `eventually`
    (`internal/server/it_triage_test.go`: `eventuallyBound = 20s`,
    `time.Sleep(30ms)`), `newTrackerEnv` (`Triage.PollInterval = 40ms`,
    `Triage.SweepInterval = 80ms`, `TrackerPoll = 20ms`),
    `routes_tracker.go` (jobs API `GET .../jobs` is read-only; no HTTP
    run-now trigger), and `tracker.Plane.workOnce` (`internal/tracker/plane.go`:
    retry backoff `500ms << min(attempts, 6)`, capped at `30s`,
    `maxAttempts = 8`).
  - Alone on a quiet box (`load 2.49 -> 2.19`, plain `GOMAXPROCS=4`):
    `1.31 s`, `1.18 s`, `1.14 s` (3/3 PASS). Phase breakdown
    (`GOMAXPROCS=1` quiet): `env = 175 ms`, `put = 1 ms`, `seed = 70 ms`,
    **`failVis = 31 ms`**, `recover = 1.004 s` (attempt-1 `1 s` backoff).
    Under `GOMAXPROCS=1` + 32 busy goroutines, **`failVis` is still only
    `70–71 ms`** (`280x` below `20 s`!) — the `11.9–13.4 s` alone `-race`
    figure is `dbtemplate`'s one-time binary migration (~10–11 s under
    `-race`) plus ~1.3 s of test work.
  - **Root cause of shard 4's `36.56 s` red**:
    `TestTrackerOutageNeverBreaksTriageE2E` sets `stub.failAll = true`
    **AFTER** `defectID := e.seedDefect(t)`. Inside `seedDefect`,
    `POST .../confirm` commits the defect (`known`) and writes
    `defect.created` (`"state": "known"`) to `event_outbox` before returning HTTP 200.
    Under load-30 preemption between `confirm`'s commit and
    `stub.failAll = true`, the live `20 ms` tracker tailer + worker claim
    `create_issue` and POST to `stubTS` while `stub.failAll == false` ->
    `stubTS` answers `200 OK` -> job lands `state = 'done'` ->
    `GET .../jobs?state=failed` stays empty **forever**, burning the full
    `20 s` `eventuallyBound` (`~16.5 s` setup under load 30 + `20 s` =
    `36.56 s`). Reproduced 100% on tip with a `100 ms` scheduling stall
    after `seedDefect`: `createsBeforeLock=1`, `state=done`,
    `failedJobs=[]` (widening the deadline would NEVER fix it!).
  - **Second latent hazard (Phase 2 recovery)**: while `stub.failAll ==
    true`, if load delays reaching `stub.failAll = false`, background
    retries burn attempts `2..8` so backoff reaches `30 s > 20 s` or
    exhausts `maxAttempts = 8` (never retries).
  - **Road chosen (tests-only, zero product change, `20 s` bound
    UNCHANGED)**: (a) arm `stub.failAll = true` **BEFORE** `seedDefect`
    (closes the outage race deterministically); (b) replace both raw
    `eventually` calls with `wait.For` (`Quiet: 100ms, Multiple: 200` ->
    same `20 s` ceiling, `>280x` contended / `>300x` quiet), failing fast
    if `create_issue` ever enters `state == "done"`; (c) after setting
    `stub.failAll = false`, open the retry backoff window inside the
    recovery poll (`UPDATE tracker_jobs SET updated_at = 0, attempts = 1
    WHERE ... AND state = 'failed' AND updated_at > 0`, the exact house
    pattern from `plane_test.go` `TestPlaneTransientErrorsRetry` and
    batch 3's `TestTriageMuteExpiryAutoLifts`, race-free even if an
    in-flight `running` 502 finishes right after `stub.failAll = false`).
    Measured fixed shape (`item5b-probe-fixed.log`, `GOMAXPROCS=1`):
    quiet `failVis=63ms`, `recover=31ms`, `total=350ms`; 32 spinners
    `failVis=71ms`, `recover=71ms`, `total=307ms`; 32 spinners +
    simulated `attempts=8` burnout `failVis=70ms`, `recover=70ms`,
    `total=256ms` (`margin=280x–645x` on the unchanged `20 s` bound).

## Owner-requirements table

| Ask (verbatim / ruling) | Disposition |
|---|---|
| Batch under `openspec/changes/fix-test-mechanics-batch-5/` (spec-as-list with a section each; design <= 120 lines; A4 symbols not line numbers; no skip, no widened deadline, no retry) | Absorbed whole (`proposal.md`, `design.md` <= 120 lines, `tasks.md`, two rooted deltas with 0 lost words) |
| Item 1: convert ALL 19 mounted-view specs reading bare `useToastStore()` to the mount's own store (`piniaOf`/`toastsOf`) + `drainToasts` in `afterEach` after unmount; measure BEFORE per spec class (two-file + delay) & AFTER (0 hijacks, every spec whole); add static grep/AST guard failing on bare `useToastStore()` in mounted-view specs | Absorbed whole (19 specs converted + `web/tests/toastStoreLaw.spec.ts` TypeScript AST guard, empty ratchet list; `test-harness` and `test-strategy` deltas retiring the 19-spec grandfathering) |
| Item 2: measure all 4 `watchBeacons` blind spots (patched `window.fetch`, `**/__beacon*` nested path, narrow host/path allowlist, non-HTTP channels WS/prefetch/preconnect); assert patched fetch log, widen glob `**/__beacon**` + catch-all route classified by destination, catch WebSocket via `page.on('websocket')`, assert CSP errors, name unreachable hints honestly; prove mutants red | Absorbed whole (`web/tests/security/security.e2e.ts`, `probe-init.js`, `README.md`; live Chromium measures across `CSP={none,go,nginx}`; self-test + all E1–E4/href/tooltip cells wired; `<link rel="preconnect">`/`dns-prefetch` named out of Playwright/CSP reach with measured reason; no `security` delta owed) |
| Item 3: convert `TestMCPHostedSessionRateLimit` (cliff `20 req/s`) and `TestMCPHostedPreAuthRateLimitReplay` (cliff `310 req/s`) in `internal/server/it_mcp_test.go` to tiny caps + cap+k requests like batch 4, named margins (100x+ load), green under 1 core with busy goroutines, assertions as strong as before | Absorbed whole + source ruling: `IPRatePerMin` covers pre-auth, while `routesMCP` hardcodes `mcpPerMin = 240`; add `server.Options.MCPSessionRatePerMin` (`<= 0` -> `240`, frozen-clock unit pin) so both tests configure tiny caps AND `TestMCPHostedPreAuthRateLimitReplay` preserves `IPRatePerMin: 8 > MCPSessionRatePerMin: 4` (keeping gate-order mutant red); `test-strategy` delta |
| Item 4: measure `TestPoolWarmSoakHoldsItsHeadroomInACgoBuild` (`internal/script/worker_test.go`) growth oracle under small `GOMAXPROCS` + busy goroutines, fix noise floor with margin named, bound & deadline unchanged | Absorbed whole (tests-only in `internal/script/worker_test.go`: thread-stack-accounted `VmSize` ceiling `arenaKB + min(newThreads, 4)*pthreadStackKB` + `64 MiB` `VmRSS` resident-growth ceiling + `TestWarmSoakGrowthOracle`; `WorkerAddressSpace`, `WorkerHeapSoft`, `firstThreads+4`, and 4m timeout unchanged; no delta owed) |
| Item 5 (release-train red): measure `TestTrackerOutageNeverBreaksTriageE2E` (`internal/server/it_tracker_test.go`) and `eventually`; fix by least road under `Every timing bound states its margin and what it proves` (deterministic trigger/state transition over blind widening; proof test still reds when failure never surfaces) | Absorbed whole (tests-only in `internal/server/it_tracker_test.go`: measured `failVis=31ms` quiet / `71ms` contended vs `20s` bound and proved post-`seedDefect` `stub.failAll` race + Phase-2 backoff burnout; arm `stub.failAll = true` BEFORE `seedDefect`, fail fast on `state=done`, open retry backoff deterministically on recovery, convert both waits to `wait.For` at unchanged `20 s` bound `Quiet: 100ms, Multiple: 200`; no delta owed because bound and law letter are unchanged) |
| Deltas ONLY where an item changes a stated law's letter (cite `test-strategy` `Every timing bound states its margin` and `test-harness`'s law) | Honoured: 3 MODIFIED requirements across 2 capabilities (`test-harness` + `test-strategy`, Items 1 & 3); NO delta for Item 2 (`security`), Item 4 (`test-harness` sandbox pool), or Item 5 (`test-strategy`, bound unchanged) — rationale stated below |

## What Changes

### Item 1 — Sweep all nineteen mounted-view toast specs + static AST guard

- **Convert all 19 mounted-view specs** (`web/tests/caseCollab.spec.ts`,
  `caseDescription.spec.ts`, `dashboardKeyboardUndo.spec.ts`,
  `defectCompareGroups.spec.ts`, `defects.spec.ts`,
  `defectsConfirmPattern.spec.ts`, `defectsDetailV2.spec.ts`,
  `defectsUnifiedRegistry.spec.ts`, `detectionPolicyForm.spec.ts`,
  `filterGroupsEditor.spec.ts`, `jsDetectorsEditor.spec.ts`,
  `jsDetectorsSection.spec.ts`, `pluginRuleOptIn.spec.ts`,
  `propertyTypeRegistry.spec.ts`, `requirementsConfigForm.spec.ts`,
  `resolutionPolicyForm.spec.ts`, `settingsLinkTypes.spec.ts`,
  `settingsProjectPlane.spec.ts`, `ui/modalContainment.spec.ts`):
  - Ensure every mounted wrapper installs a tracked `Pinia` via
    `global: { plugins: [..., pinia] }` (fixing the 11 Class-B specs,
    the 17 un-plugged mounts in `caseCollab.spec.ts`, and the split
    two-Pinia setup in `settingsLinkTypes.spec.ts`).
  - Replace every bare `useToastStore()` read, absence assertion, and
    store action with `toastsOf(wrapper)` or
    `useToastStore(piniaOf(wrapper))` (zero bare `useToastStore()`
    calls remain in any of the 19 files).
  - Unmount every tracked wrapper and call `drainToasts(p)` for every
    Pinia created in the cell in `afterEach`, strictly AFTER wrapper
    unmount and BEFORE `vi.useRealTimers()` and `document.body.innerHTML
    = ''` (respecting Vitest LIFO hook order where `createTrackedMount`
    is used, and draining fake-timer cells before restoring real timers).
- **Add static AST guard `web/tests/toastStoreLaw.spec.ts`**:
  - Parses every `*.spec.ts` / `*.test.ts` file under `web/tests/` with
    the TypeScript compiler API (`ts.createSourceFile`).
  - Identifies mounted-view specs semantically (importing `mount`,
    `shallowMount`, or `createTrackedMount`), with ONLY
    `web/tests/helpers/stableFact.spec.ts` allowlisted (and asserted
    present) as the hijack pin itself.
  - Fails on any zero-argument `useToastStore()` call (direct, via
    static/dynamic import alias, or via namespace/member call such as
    `toastMod.useToastStore()`; cross-file renamed barrel re-exports sit
    beyond a per-file `ts.createSourceFile` AST and zero barrel
    re-exports of `useToastStore` exist in the repo) with an EMPTY
    ratchet list and anti-vacuous file-count floors (`>= 200` scanned
    specs, `>= 50` mounted-view specs).

### Item 2 — Close the four `watchBeacons` blind spots in the security browser suite

- **`web/tests/security/probe-init.js`**: record resolved full URLs
  (`new URL(u, window.location.href).href`, falling back to raw `u` in
  `try/catch` on malformed input) into `window.__probeCalls`
  on every patched `window.fetch` call (keeping all existing mock API
  responses intact).
- **`web/tests/security/security.e2e.ts`**:
  - Tighten `watchBeacons(page, baseOrigin)` to capture:
    1. Catch-all `page.route('**/*', ...)` registered FIRST and widened
       `**/__beacon**` glob registered SECOND (Playwright `page.route`
       dispatches LIFO via `_routes.unshift`, so `**/__beacon**` preempts
       even allowlisted prefixes instead of being shadowed dead code),
       where the catch-all passes through only the exact measured harness/app
       allowlist (`document` navigations for `/` / `/index.html` /
       `/projects/**`, `script` requests for `/env.js`, `/probe-init.js`,
       `/src/**`, `/nm/**`, and `image` requests for `web/public` icons
       `/logo.svg`, `/logo_mono.svg`, `/favicon.svg`), fulfilling
       and classifying every other HTTP request (nested beacons,
       arbitrary paths/hosts, `sendBeacon`, CSS `background-image`,
       `<link rel="prefetch">`) into `sameOrigin` vs `crossOrigin`.
    2. `page.on('websocket', ...)` listener capturing every WebSocket
       attempt into `websockets` without suppressing Blink's native
       `connect-src` CSP enforcement (explicitly NOT `page.routeWebSocket`).
  - Add `readUnexpectedFetchCalls(page, baseOrigin)` reading
    `window.__probeCalls` and classifying every URL outside the measured
    mock API allowlist (parsed via `try/catch`: `new URL(entry).origin === baseOrigin`
    with `pathname.startsWith('/api/v1/')` or
    `pathname.startsWith('/testruns/run-probe/')`; malformed/unparseable
    entries fail closed and are counted as unexpected in `crossOrigin`)
    into `sameOrigin` vs `crossOrigin`.
  - Wire `watchBeacons` + `readUnexpectedFetchCalls` + `websockets` +
    `errors.consoleErrors` assertions across ALL existing security
    groups (href-sink, stored widget tooltips, E1–E3, E4).
  - Add a live Chromium `watchBeacons` self-test block covering BS1
    (patched `fetch`), BS2 (nested `/__beacon/nested/...`), BS3
    (arbitrary host/path `<img>` and `sendBeacon`), and BS4 (`WebSocket`
    + `<link rel="prefetch">`) across `CSP={none,go,nginx}` (verifying
    both harness capture and Blink CSP errors under `go`/`nginx`).
- **`web/tests/security/README.md`**: document the tightened capture
  contract and explicitly name `<link rel="preconnect">` and `<link
  rel="dns-prefetch">` as out of Playwright's and CSP's reach (measured
  `0` across all channels and CSP modes because Blink executes them as
  speculative transport/DNS hints outside the Fetch/CSP pipeline).

### Item 3 — Configurable tiny caps for both hosted MCP rate-limit tests

- **`internal/server/middleware_auth.go`**: add `MCPSessionRatePerMin
  int` to `server.Options` (doc comment: `<= 0` defaults fail-safely to
  `mcpPerMin = 240`; `> 0` sets a custom per-minute session cap).
- **`internal/server/routes_mcp.go`**: store resolved `perMin` on
  `mcpPlane` (`mcpPerMin` when `s.opt.MCPSessionRatePerMin <= 0`, else
  `s.opt.MCPSessionRatePerMin`), construct `auth.NewIPRateLimiter(perMin)`,
  and print `s.mcp.perMin` in the 429 guidance text (unchanged `240`
  in every production boot).
- **`internal/server/it_mcp_test.go`**:
  - Extend `newMCPEnv` helper plumbing to pass `server.Options` cleanly.
  - Convert `TestMCPHostedSessionRateLimit` (`t.Parallel()`) to
    `IPRatePerMin: -1, MCPSessionRatePerMin: 6`, sending `12` requests
    on `sid1` (refill `0.10 req/s`, cliff `0.20 req/s` — **100x** lower
    than old `20.0 req/s`, **247x** below 1-core contention): assert
    pre-cap non-429 reach (`>= 6`), `429` + positive-integer
    `Retry-After` + `error == "rate-limited"` + `message == "MCP session
    rate limit exceeded"`, zero unexpected statuses, AND per-session
    isolation (a second session `sid2` stays unthrottled).
  - Convert `TestMCPHostedPreAuthRateLimitReplay` (`t.Parallel()`) to
    `IPRatePerMin: 8, MCPSessionRatePerMin: 4` with
    `TrustedProxies: []string{"127.0.0.1/32", "::1/128"}`, sending `16`
    unauthenticated requests from `X-Forwarded-For: 198.51.100.10`
    (refill `0.133 req/s`, cliff `0.267 req/s` — **1,162x** lower than
    old `310.0 req/s`, **185x** below 1-core contention): assert
    pre-cap `401` reach (`>= 8`), `429` + positive-integer `Retry-After`
    + verbatim pre-auth `error == "rate-limited"` / `message == "per-IP
    rate limit exceeded"`, AND cross-IP isolation (`198.51.100.20`
    receives `401`). Because `IPRatePerMin (8) > MCPSessionRatePerMin
    (4)`, inverting gate order in `handleMCP` trips the session bucket
    on request 5 and reds immediately.
- **`internal/server/routes_mcp_test.go`** (`package server`): add
  frozen-clock unit test `TestMCPSessionRateLimitDefaultZeroUses240`
  verifying `MCPSessionRatePerMin: 0` and `-1` both install a `240/min`
  (`mcpPerMin`) limiter (240 allowed for session A, 241st denied with
  `retryAfter > 0`, session B still allowed).

### Item 4 — Thread-stack-accounted `VmSize` growth & `VmRSS` creep oracle in `warmSoak`

- **`internal/script/worker_test.go`**:
  - Extend `procSample` / `sampleProc` to read `VmRSS:` alongside
    `VmSize:` and `Threads:` from the same `/proc/<pid>/status` file.
  - Extract pure helper `checkWarmLife` (used by `warmSoak` and tested
    directly by `TestWarmSoakGrowthOracle`):
    - Headroom check **unchanged**: `boundKB - min(l.maxVS, boundKB) >=
      needFree` (`WorkerHeapSoft = 256 MiB` free under
      `WorkerAddressSpace = 1920 MiB`).
    - Thread check **unchanged**: `l.maxThreads <= l.firstThreads + 4 &&
      l.maxThreads <= 48`.
    - `VmSize` growth check: `allowVS := arenaKB +
      uint64(min(max(0, l.maxThreads - l.firstThreads), 4)) * pthreadStackKB`
      where `arenaKB = 80 << 10` (1 Go heap arena `64 MiB` + `16 MiB`
      metadata/margin) and `pthreadStackKB = 8196` (measured
      `/proc/<pid>/maps`: `8192 kB` glibc stack + `4 kB` guard page per
      lawful OS thread in cgo builds; clamped at the `+4` thread cap so a
      simultaneous thread+VS leak reports both errors; max `112 MiB`),
      with the `/proc/<pid>/maps` measurement and margin documented in
      the test comment.
    - `VmRSS` resident-growth check: `l.maxRSS - l.minRSS <= 64 << 10`
      (`64 MiB` — >25x the measured `<= 2.5 MiB` healthy resident noise
      floor, catching any genuine resident leak even inside one arena).
  - Keep the 4-minute soak context timeout, `soakSlice`, `soakJobs`,
    `WorkerAddressSpace`, and `WorkerHeapSoft` completely unchanged.
  - Add deterministic unit pin `TestWarmSoakGrowthOracle` covering the
    PR shard-5 lawful cgo trace, 2-arena `VmSize` leak, resident `VmRSS`
    leak, thread leak, and headroom breach.

### Item 5 — Fix tracker-outage test-order race & recovery backoff hazard

- **`internal/server/it_tracker_test.go`**
  (`TestTrackerOutageNeverBreaksTriageE2E`, tests-only; zero product
  changes; `20 s` wait ceiling unchanged):
  - Arm `stub.failAll = true` **BEFORE** calling `e.seedDefect(t)` so
    the `create_issue` job enqueued by `confirm` can never observe a
    healthy stub during a scheduling pause.
  - Replace the raw `eventually(t, "job failed visibly", ...)` call with
    `wait.For` declaring `Quiet: 100 * time.Millisecond, Multiple: 200,
    Every: 30 * time.Millisecond` (`20 s` bound, unchanged ceiling;
    `31 ms` quiet / `71 ms` 1-core-contended reading documented in the
    bound comment), polling `GET /api/v1/projects/proj/trackers/gh-api/jobs`
    and failing fast (`t.Fatalf`) if `create_issue` is ever observed in
    `state == "done"`, returning true once `state == "failed"` carries
    `"HTTP 502"` in `lastError`.
  - Keep the mid-outage triage mutation assertion (`POST .../transition`
    to `"fixed"` returns `200`, `state == "fixed"`) intact.
  - After setting `stub.failAll = false`, replace the raw
    `eventually(t, "recovered create completes", ...)` call with
    `wait.For` (`Quiet: 100 * time.Millisecond, Multiple: 200, Every: 30
    * time.Millisecond` -> same `20 s` ceiling). Inside the poll closure,
    when `GET .../issues` has not yet linked the issue, run the
    idempotent state transition `UPDATE tracker_jobs SET updated_at = 0,
    attempts = 1 WHERE defect_id = ? AND tracker = 'gh-api' AND op =
    'create_issue' AND state = 'failed' AND updated_at > 0` so neither
    load-burned exponential backoff (`30 s > 20 s`), exhausted
    `maxAttempts = 8`, nor an in-flight `running` 502 finishing right
    after `stub.failAll = false` can starve recovery.

## Deltas owed (and why Items 2, 4, and 5 owe none)

- **OWED (`test-harness` — MODIFIED `A vitest spec waits on a fact the
  component publishes`)**: Item 1 changes the stated law's letter by
  retiring `fix-defects-inert-keys-toast`'s nineteen-spec grandfathering
  and enforcing zero bare `useToastStore()` across ALL mounted-view
  specs via static AST guard `web/tests/toastStoreLaw.spec.ts` (empty
  ratchet list).
- **OWED (`test-strategy` — MODIFIED `A cell restores what it stubs`
  and MODIFIED `Every timing bound states its margin and what it
  proves`)**:
  - `A cell restores what it stubs` retires the same nineteen-spec
    grandfathering clause (`drainToasts` in `afterEach` now covers all
    nineteen specs).
  - `Every timing bound states its margin and what it proves` extends
    batch 4's configurable-cap law (`server.Options.IPRatePerMin`) to
    include `server.Options.MCPSessionRatePerMin` (`<= 0` -> `240/min`)
    and the gate-order asymmetry rule (`IPRatePerMin >
    MCPSessionRatePerMin`) for hosted `/mcp` rate-limit tests.
- **NONE OWED for Item 2 (`security`)**: `security/spec.md`
  (`Browser-driven security regressions run in CI` and `Ingested content
  is untrusted`) already mandates zero beacons and zero console/CSP
  errors; tightening `watchBeacons` closes harness blind spots without
  altering the letter of any security requirement (and avoids cross-change
  drift with open `security` deltas on the train).
- **NONE OWED for Item 4 (`test-harness` `The sandbox pool and
  memory-bound tests hold under saturation`)**: the stated law already
  requires the soak's headroom and creep assertions to hold under
  saturation with their samples intact; accounting for lawful cgo
  pthread stacks in `VmSize` and adding a `VmRSS` creep ceiling fixes a
  test-oracle bug while leaving every stated bound unchanged.
- **NONE OWED for Item 5 (`test-strategy` `No oracle waits on a
  transient state` & `Every timing bound states its margin and what it
  proves`)**: both `wait.For` bounds keep the existing `20 s` ceiling
  unchanged (`Quiet: 100ms, Multiple: 200`), and arming the stub outage
  before `seedDefect` plus backdating the retry backoff window on
  recovery strictly applies the laws already stated in `test-strategy`
  without altering their letter.

**NO UI REVIEW (A18)**: zero pixels move under `web/src`.

## Impact

- **Zone map (29 files total: 2 tiny product option-plumbing Go files +
  27 test/harness files; ZERO files under `web/src/`)**:
  - Item 1 (20): the 19 listed `web/tests/**/*.spec.ts` files +
    `web/tests/toastStoreLaw.spec.ts` (new).
  - Item 2 (3): `web/tests/security/security.e2e.ts`,
    `web/tests/security/probe-init.js`, `web/tests/security/README.md`.
  - Item 3 (4): `internal/server/middleware_auth.go` (1 field on
    `Options`), `internal/server/routes_mcp.go` (option read +
    guidance), `internal/server/it_mcp_test.go`,
    `internal/server/routes_mcp_test.go` (new).
  - Item 4 (1): `internal/script/worker_test.go`.
  - Item 5 (1): `internal/server/it_tracker_test.go`.
  - OUTSIDE (never edited): `web/src/**`, `web/tests/helpers/stableFact.ts`,
    `web/tests/helpers/stableFact.spec.ts`, `web/tests/defectsWorkflows.spec.ts`,
    `web/tests/dashboardsUxOverhaul.spec.ts`, `web/tests/defectsPattern.spec.ts`,
    `web/tests/security/serve-src.mjs`, `internal/auth/**`,
    `internal/tracker/**`, `internal/server/it_triage_test.go`,
    `internal/script/limits.go`, `internal/script/worker.go`,
    `internal/script/child.go`.
- **Proofs at landing**: `git diff <base>..<landing> -- web/src` is
  EMPTY; all 19 converted specs + `toastStoreLaw.spec.ts` + law specs
  (`glyphLaw`, `designSystemLaw`, `reportTypeFloor`) + `scripts/token-lint.sh`
  + `vue-tsc -b` + `eslint` green; `security.e2e.ts` green across
  `CSP={none,go,nginx}`; Item 3 green under `GOMAXPROCS=1` + busy
  goroutines + `TestEveryTestEnvClosesItsServer` +
  `TestEnvBootFreshCountReadsZero`; Item 4 green on static & cgo soaks
  under `taskset -c 0,1` + `TestWarmSoakGrowthOracle`; Item 5
  `TestTrackerOutageNeverBreaksTriageE2E` green quiet and under
  `GOMAXPROCS=1` + 32 spinners (including simulated `attempts=8`
  burnout); all named mutants M1a–M1e, M2a–M2f, M3a–M3h, M4a–M4e,
  M5a–M5d proven red and cleanly restored;
  `build-deltas.py --check` (`TOTAL lost words: 0`), `openspec validate
  fix-test-mechanics-batch-5 --strict`, vocabulary, `./devtool typos`,
  and `dev lint` (once at the end) green.
