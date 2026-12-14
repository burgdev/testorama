# Tasks — fix-test-mechanics-batch-5

Per item, numbered in the dispatch brief's order. Section 0 records the
spec lane's own measures on tip `ded0d817` (logs under
`~/.tmp-ci/tmb5-logs/`). Sections 1 to 6 open ONLY after spec approval.
Always export `TMPDIR="$HOME/.tmp-ci"`, run heavy Go commands under
`scripts/compile-slot.sh` with `GOFLAGS=-p=4 GOMAXPROCS=4` (plain single-package
`go test`, no race battery), run Vitest with `--maxWorkers=1` for focused
specs, use port `8995` for any security harness server (backgrounded via
`setsid nohup ... > log 2>&1 < /dev/null &`, PID recorded, exe-checked stop),
and keep changes strictly inside the 29-file zone map (ZERO edits under
`web/src/`).

## 0. The measures (spec lane, tip `ded0d817`, done)

- [x] 0.1 Item 1 census & BEFORE hijack probes (`item1-baseline-*.log`,
      `item1-_probe_tmb5_*.log`, `item1-twofile-obs.log`): exact 19
      mounted-view specs with bare `useToastStore()` verified (8 install
      `pinia` in `global.plugins`, 11 omit it; `settingsLinkTypes.spec.ts`
      splits `beforeEach` and `mountEditor` across two Pinias). Alone on a
      quiet box (`load 1.97–2.03`), all 5 representative baselines passed
      (`jsDetectorsEditor` `44/44` `1.75 s`; `defectsUnifiedRegistry`
      `21/21` `2.47 s`; `filterGroupsEditor` `15/15` `720 ms`;
      `modalContainment` `4/4` `1.15 s`; `defectsDetailV2` `24/24`
      `6.16 s`). Reproduced exact active-Pinia hijack across all 4 classes:
      Class 1a `jsDetectorsEditor` (`2500 ms` delay before `settled` ->
      `expected false to be true`, exact train red; 2-file shape beside
      `defectsDetailV2` stretched `jsDetectorsEditor` to `dt=5575 ms`);
      Class 1b `defectsUnifiedRegistry` (`3600 ms` delay -> `waitForFact`
      timeout); Class 2 `filterGroupsEditor` (`500 ms` gap in `W1d` +
      `5700 ms` in `W2` -> `expected [ Array(1) ] to deeply equal []`);
      Class 3 `ui/modalContainment` (`+8100 ms` post-unmount -> cell 3's
      `8000 ms` timer hijacked `getActivePinia()`).
- [x] 0.2 Item 2 live Chromium blind-spot probes (`serve-src.mjs` port
      `8995`, `CSP={none,go,nginx}`; `item2-probe-{none,go,nginx}.json`,
      `item2-ws-legit-{none,go,nginx}.log`): old `watchBeacons` missed all
      15 probes (`0/15`). Proved BS1 (`window.fetch` intercepted before
      network AND before Blink CSP — `0` CSP errs even in `go`, `1/1` in
      `window.__probeCalls`); BS2 (nested `/__beacon/nested/*` missed by
      `**/__beacon*`, caught by `**/__beacon**`); BS3 (arbitrary
      host/path `img` and `sendBeacon` caught by catch-all `**/*` + `go`
      CSP errs cross-origin); BS4 (`WebSocket` caught by
      `page.on('websocket')` while preserving native `go`/`nginx`
      `connect-src` CSP errors — whereas `page.routeWebSocket` masks CSP
      errors; `<link rel="prefetch">` caught as routed HTTP by catch-all
      `**/*` + `go` `default-src` CSP error cross-origin; `<link
      rel="preconnect">` and `<link rel="dns-prefetch">` measured `0`
      across every listener and CSP mode — out of reach). Inventoried
      every legitimate shell HTTP URL and `window.__probeCalls` prefix
      across all 3 real security routes.
- [x] 0.3 Item 3 baseline & 1-core contention probes
      (`item3-baseline-p{4,1}.log`, `item3-probe-cliffs.log`): idle plain
      `GOMAXPROCS=1` hit `14,457 req/s` (`42 ms`) on
      `TestMCPHostedPreAuthRateLimitReplay` and `12,330 req/s` (`20 ms`)
      on `TestMCPHostedSessionRateLimit`. Under `GOMAXPROCS=1` + 16/64/160
      busy goroutines (plain build, no `-race`), `PreAuth` (`600/min`,
      `N=620`, cliff `310 req/s`) dropped to `49.38–49.75 req/s`
      (`12.46–12.56 s`) and deterministically FAILED (`401=620, 429=0`);
      `Session` (`240/min`, `N=300`, cliff `20 req/s`) dropped to
      `49.5 req/s` (`5.3 s`, bleeding `20–22` extra tokens, only `2.47x`
      above cliff); tiny-cap `IPRatePerMin: 8` (`N=16`, cliff
      `0.267 req/s`) passed in `324–325 ms` across all spinner counts
      (`185x` margin). Also discovered `newMCPEnvIPRate`'s bootstrap call
      consumed token #1 on `127.0.0.1` and `routesMCP` hardcodes
      `mcpPerMin = 240`.
- [x] 0.4 Item 4 warm-soak baseline & 2-vCPU `/proc/<pid>/maps` anatomy
      (`item4-baseline.log`, `item4-trajectory-2vcpu.log`,
      `item4-smaps.log`, `item4-arena.log`, `item4-static-trajectory.log`):
      alone quiet (`load 2.13`), static soak grew `0 kB` `VmSize` /
      `<= 1.9 MiB` `VmRSS`; cgo soak passed (`579 MiB` free). Across 60+
      cgo lives under `taskset -c 0,1` `GOMAXPROCS=2` (quiet, busy8,
      busy24), measured the exact discrete lattice: `+65608 kB` mid-life
      Go heap arena (`s7`/`s9`/`s13`/`job=128`: `4096 kB` heap + `61440 kB`
      `PROT_NONE` reservation + `72 kB` metadata) + `+8196 kB` per lawful
      new cgo pthread (`8192 kB` stack + `4 kB` guard) + `256–512 kB`
      metadata = `73804 kB` at `+1` thread (`82000–82512 kB` = `80 MB >
      81920 kB` at `+2` threads, reproducing the PR shard-5 arithmetic),
      while `VmRSS` stayed `17.0–19.6 MiB` (`<= 2.5 MiB` delta) on every
      life.
- [x] 0.5 Item 5 tracker-outage measures & race reproduction
      (`item5-baseline-alone.log`, `item5-probe-race.log`,
      `item5b-probe-fixed.log`): `TestTrackerOutageNeverBreaksTriageE2E`
      passed alone (`load 2.49 -> 2.19`, `GOMAXPROCS=4`: `1.31`, `1.18`,
      `1.14 s`; `eventuallyBound = 20s`, `TrackerPoll = 20ms`, `failVis =
      31ms` quiet / `71ms` at `GOMAXPROCS=1` + 32 spinners, `recover =
      1.004s`). Proved shard 4's `36.56 s` red is a post-`seedDefect`
      race (`stub.failAll = true` ran AFTER `seedDefect`): a `100 ms`
      pause reproduced `createsBeforeLock=1`, `state=done`, `failedJobs=[]`
      (guaranteed `20 s` dead-wait). Fixed shape (`stub.failAll = true`
      BEFORE `seedDefect`, `wait.For` at unchanged `20 s` bound,
      idempotent backoff reset on `state=failed`) ran in `350 ms` quiet,
      `307 ms` at 32 spinners, and `256 ms` under simulated `attempts=8`
      burnout (`margin=280x–645x`).

## 1. Item 1 — Convert all nineteen mounted-view toast specs + static AST guard

- [x] 1.1 Convert all 11 Class-B specs (adding `pinia` into
      `global.plugins` on every mount, routing all toast reads/writes/absence
      checks through `toastsOf(wrapper)` / `useToastStore(piniaOf(wrapper))`,
      unmounting tracked wrappers and calling `drainToasts` in `afterEach`
      after unmount and before `vi.useRealTimers()`):
      `web/tests/jsDetectorsEditor.spec.ts`,
      `web/tests/jsDetectorsSection.spec.ts`,
      `web/tests/filterGroupsEditor.spec.ts`,
      `web/tests/caseDescription.spec.ts`,
      `web/tests/dashboardKeyboardUndo.spec.ts`,
      `web/tests/defectCompareGroups.spec.ts`,
      `web/tests/propertyTypeRegistry.spec.ts`,
      `web/tests/requirementsConfigForm.spec.ts`,
      `web/tests/resolutionPolicyForm.spec.ts`,
      `web/tests/settingsProjectPlane.spec.ts`,
      `web/tests/ui/modalContainment.spec.ts`.
- [x] 1.2 Convert all 8 Class-A specs (routing remaining bare
      `useToastStore()` calls through `toastsOf(wrapper)` /
      `useToastStore(piniaOf(wrapper))`, installing `pinia` on the 17
      un-plugged mounts in `caseCollab.spec.ts`, unifying the split two-Pinia
      setup in `settingsLinkTypes.spec.ts`, and adding wrapper unmount +
      `drainToasts` in `afterEach` before `vi.useRealTimers()`):
      `web/tests/caseCollab.spec.ts`,
      `web/tests/defects.spec.ts`,
      `web/tests/defectsConfirmPattern.spec.ts`,
      `web/tests/defectsDetailV2.spec.ts`,
      `web/tests/defectsUnifiedRegistry.spec.ts`,
      `web/tests/detectionPolicyForm.spec.ts`,
      `web/tests/pluginRuleOptIn.spec.ts`,
      `web/tests/settingsLinkTypes.spec.ts`.
- [x] 1.3 Add `web/tests/toastStoreLaw.spec.ts` using `ts.createSourceFile`
      over all `web/tests/**/*.{spec,test}.ts` files: detect mounted-view
      specs semantically (`mount`, `shallowMount`, `createTrackedMount`),
      allowlist ONLY `web/tests/helpers/stableFact.spec.ts` (asserted
      present), reject any 0-arg `useToastStore()` call (direct, via
      static/dynamic import alias, or via namespace/member call;
      documenting that cross-file renamed barrel re-exports sit beyond
      per-file AST) with an EMPTY ratchet list and
      anti-vacuous file-count floors (`>= 200` scanned, `>= 50`
      mounted-view).
- [x] 1.4 Prove Item 1: run all 19 converted specs + `toastStoreLaw.spec.ts`
      (and replay the BEFORE delay probes on the converted `jsDetectorsEditor`,
      `defectsUnifiedRegistry`, `filterGroupsEditor`, and
      `ui/modalContainment` specs showing 0 hijacks); prove mutants
      M1a–M1e red and restore each cleanly.

## 2. Item 2 — Tighten `watchBeacons` across all four blind spots

- [x] 2.1 `web/tests/security/probe-init.js`: record resolved full URLs
      (`new URL(u, window.location.href).href`, falling back to raw `u` in
      `try/catch` on malformed input) into `window.__probeCalls`
      on every patched `window.fetch` call (preserving all existing API
      mock responses).
- [x] 2.2 `web/tests/security/security.e2e.ts`:
      - Update `watchBeacons(page, baseOrigin)` to register a catch-all
        `page.route('**/*', ...)` FIRST and widened `**/__beacon**` SECOND
        (Playwright LIFO order so `**/__beacon**` preempts allowlisted
        prefixes), where `**/*` passes through ONLY the measured
        shell/asset allowlist and
        classifies every other HTTP request into `sameOrigin` vs
        `crossOrigin`, PLUS `page.on('websocket', ...)` into `websockets`
        (NOT `page.routeWebSocket`, preserving native Blink `connect-src`
        CSP enforcement).
      - Add `readUnexpectedFetchCalls(page, baseOrigin)` classifying
        `window.__probeCalls` entries outside parsed (`try/catch`)
        `new URL(entry).origin === baseOrigin` +
        `pathname.startsWith('/api/v1/')` /
        `pathname.startsWith('/testruns/run-probe/')` (malformed entries
        fail closed as unexpected in `crossOrigin`) into `sameOrigin` vs
        `crossOrigin`.
      - Wire `watchBeacons` + `readUnexpectedFetchCalls` + `websockets` +
        `errors.consoleErrors` assertions across ALL existing security
        groups (href-sink, stored tooltips, E1–E3, E4).
      - Add a live Chromium `watchBeacons` self-test across
        `CSP={none,go,nginx}` exercising BS1 (`fetch`), BS2 (nested
        `/__beacon/nested/*`), BS3 (arbitrary path/host `img` and
        `sendBeacon`), and BS4 (`WebSocket` and `<link rel="prefetch">`).
- [x] 2.3 `web/tests/security/README.md`: document the tightened capture
      contract and explicitly record `<link rel="preconnect">` and `<link
      rel="dns-prefetch">` as out of Playwright's and CSP's reach with
      the measured reason.
- [x] 2.4 Prove Item 2: run `security.e2e.ts` end-to-end (using port
      `8995`, server stopped cleanly); prove mutants M2a–M2f red and
      restore each cleanly.

## 3. Item 3 — Configurable tiny caps for both hosted MCP rate-limit tests

- [x] 3.1 `internal/server/middleware_auth.go` &
      `internal/server/routes_mcp.go`: add `MCPSessionRatePerMin int` to
      `server.Options` (`<= 0` fail-safely defaults to `mcpPerMin = 240`,
      `> 0` sets a custom per-minute session cap), store resolved `perMin`
      on `mcpPlane`, wire `auth.NewIPRateLimiter(perMin)`, and use
      `s.mcp.perMin` in the 429 guidance text.
- [x] 3.2 `internal/server/it_mcp_test.go`:
      - Add option-passing helper plumbing beside `newMCPEnv` /
        `newMCPEnvIPRate` (preserving `t.Cleanup(d.Close)` before
        `serveEnv(t, srv)`).
      - Convert `TestMCPHostedSessionRateLimit` to `IPRatePerMin: -1,
        MCPSessionRatePerMin: 6`, `N = 12` on `sid1` (cliff `0.20 req/s`,
        named margin `100x` below old `20 req/s` and `247x` below 1-core
        contention), asserting pre-cap non-429 reach (`>= 6`), `429` +
        positive-integer `Retry-After` + `rate-limited` / `MCP session rate
        limit exceeded`, zero unexpected statuses, and `sid2` unthrottled.
      - Convert `TestMCPHostedPreAuthRateLimitReplay` to `IPRatePerMin: 8,
        MCPSessionRatePerMin: 4` (`IPRatePerMin > MCPSessionRatePerMin`
        preserving gate-order asymmetry), `TrustedProxies:
        []string{"127.0.0.1/32", "::1/128"}`, `N = 16` from
        `X-Forwarded-For: 198.51.100.10` (cliff `0.267 req/s`, named margin
        `1,162x` below old `310 req/s` and `185x` below 1-core contention),
        asserting pre-cap `401` reach (`>= 8`), `429` + positive-integer
        `Retry-After` + verbatim pre-auth body, and `198.51.100.20` gets
        `401`.
- [x] 3.3 `internal/server/routes_mcp_test.go` (`package server`): add
      frozen-clock `TestMCPSessionRateLimitDefaultZeroUses240` verifying
      `MCPSessionRatePerMin: 0` and `-1` both install a `240/min`
      (`mcpPerMin`) limiter (240 allowed for session A, 241st denied with
      `retryAfter > 0`, session B still allowed).
- [x] 3.4 Prove Item 3: run `TestMCPHostedSessionRateLimit`,
      `TestMCPHostedPreAuthRateLimitReplay`,
      `TestMCPSessionRateLimitDefaultZeroUses240`,
      `TestEveryTestEnvClosesItsServer`, and `TestEnvBootFreshCountReadsZero`
      at `GOMAXPROCS=4` and `GOMAXPROCS=1` (+ 16/64 busy goroutines);
      prove mutants M3a–M3h red and restore each cleanly.

## 4. Item 4 — Thread-stack-accounted `VmSize` growth & `VmRSS` creep oracle

- [x] 4.1 `internal/script/worker_test.go`:
      - Extend `procSample` and `sampleProc` to read `VmRSS:` alongside
        `VmSize:` and `Threads:` from `/proc/<pid>/status`, and track
        `minRSS`/`maxRSS` per warm life in `warmSoak`.
      - Extract `checkWarmLife` keeping headroom (`WorkerHeapSoft =
        256 MiB` free under `WorkerAddressSpace = 1920 MiB`), thread count
        (`<= firstThreads + 4 && <= 48`), and the 4-minute soak timeout
        UNCHANGED; set `allowVS := arenaKB + uint64(min(max(0,
        l.maxThreads - l.firstThreads), 4))*pthreadStackKB` (`arenaKB =
        80<<10`, `pthreadStackKB = 8196` kB, documented with the
        `/proc/<pid>/maps` measurement and margin); add `VmRSS` growth
        check (`maxRSS - minRSS <= 64<<10`, `>25x` the `<= 2.5 MiB`
        healthy floor).
      - Add deterministic `TestWarmSoakGrowthOracle` covering the PR
        shard-5 lawful cgo trace (`82512 kB`, `+2` threads, `2 MiB` RSS),
        2-arena `VmSize` leak, `VmRSS` resident leak, thread leak, and
        headroom breach.
- [x] 4.2 Prove Item 4: run `TestWarmSoakGrowthOracle`,
      `TestPoolWarmSoakHoldsItsHeadroom`, and
      `TestPoolWarmSoakHoldsItsHeadroomInACgoBuild` under `GOMAXPROCS=4`
      and `taskset -c 0,1` `GOMAXPROCS=2` (with and without busy
      goroutines); prove mutants M4a–M4e red (including live `2 MiB/job`
      retained-slice mutant in `worker.go`) and restore each cleanly.

## 5. Item 5 — Fix tracker-outage test-order race & recovery backoff

- [x] 5.1 `internal/server/it_tracker_test.go`
      (`TestTrackerOutageNeverBreaksTriageE2E`):
      - Arm `stub.failAll = true` BEFORE `e.seedDefect(t)`.
      - Convert both raw `eventually` calls to `wait.For` (`Quiet: 100ms,
        Multiple: 200, Every: 30ms` -> unchanged `20 s` bound, citing the
        `31 ms` quiet / `71 ms` contended readings): Wait 1 polls
        `GET /api/v1/projects/proj/trackers/gh-api/jobs`, fails fast if
        `create_issue` is ever in `state == "done"`, and passes once
        `state == "failed"` carries `"HTTP 502"` in `lastError`; Wait 2
        (after `stub.failAll = false`) runs idempotent
        `UPDATE tracker_jobs SET updated_at = 0, attempts = 1 WHERE
        defect_id = ? AND tracker = 'gh-api' AND op = 'create_issue' AND
        state = 'failed' AND updated_at > 0` inside the poll closure until
        `GET .../issues` returns the linked issue.
- [x] 5.2 Prove Item 5: run `TestTrackerOutageNeverBreaksTriageE2E`
      alone (`GOMAXPROCS=4`, `-count=5`) and under `GOMAXPROCS=1` + 32
      busy goroutines (including simulated `attempts=8` burnout); prove
      mutants M5a–M5d red (including M5b failure never surfaces -> red
      wait timeout) and restore each cleanly.

## 6. Deltas, proofs & gates

- [x] 6.1 Verify deltas on base tip: `python3
      ~/.tmp-ci/tmb5-logs/build-deltas.py --check --root <clone>` exits 0,
      zero `CHECK FAILED`, `TOTAL lost words: 0`.
- [x] 6.2 Zone & no-pixel proof (A18): `git diff <base>..<tip> -- web/src`
      is EMPTY; only the 29 zoned files plus this change's spec files
      changed.
- [x] 6.3 Web & repo gates: `bash scripts/token-lint.sh`, law specs
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`, `toastStoreLaw.spec.ts`), `vue-tsc -b`,
      `eslint` on all touched web test files, `openspec validate
      fix-test-mechanics-batch-5 --strict`, `bash
      scripts/check-vocabulary.sh`, `./devtool typos`, and `dev lint` ONCE
      at the end.
- [x] 6.4 Handoff report: per-item before/after measures, mutant logs,
      complete 29-file pathspec list, and Returns
      (`web/tests/dashboardsUxOverhaul.spec.ts`,
      `web/tests/defectsPattern.spec.ts`).
