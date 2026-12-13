# Fix the test mechanics in one batch, the fourth: cancelled serve listener binds (numeric and named), cross-package freePort health-probe steals in Tier 1, and pre-auth IP rate-limit hammer throughput dependence in `-race` shards (three items: one small product fix in serve.go + ten Go test files, zero pixels under web/src)

## Why

THE OWNER'S DIRECTIVE, verbatim (2026-12-10, carried from batches 1–3):

> Yes, do the lane speed up changes. ... If possible combine issues
> into one proposal/spec. We need much better development speed with
> sinimilar quality and guard rails ..

THE BATCH AND TEST-MECHANICS LAWS (AGENTS.md A16, A18; dispatch brief):

> LIKE ITEMS BATCH INTO ONE CHANGE: one proposal, one spec with a
> section per item, one implementation lane, one code review, NO UI
> REVIEW because zero pixels move under `web/src`. A test red only
> under load is the test's defect; no deadline is widened blindly; no
> skip, no retry; NO product change unless the measure proves the
> product wrong.

THE QUEUE this batch empties comes from the master's two pre-cut Tier-1
`TZ=UTC` passes and pre-cut 2's `-race` server battery on the release
candidate (Dec 12 17:46 and Dec 13 00:49;
`~/.tmp-ci/landing-precut1-logs/tz-utc-tier1.log`,
`tz-utc-tier1-rerun.log`,
`~/.tmp-ci/landing-precut2-logs/tz-utc-tier1.log`, and
`~/.tmp-ci/landing-precut2-logs/tz-utc-battery.log`), plus the Dec 6
ledger classification (`openspec/FOLLOWUPS.md`, `The server battery
re-read on the committed tree 94dba7aa` and `A correction in the ledger,
named`): three load-intermittent failures that would repeatedly redden
the alpha PR matrix (~200 billed minutes per run, especially on 2-vCPU
`-race` runners):

1. **Item 1 (`TestTLSListenerTakesTheServeContext`,
   `internal/commands/full/serve_context_test.go`)**: red once in
   precut 1 (`M-C6: a cancelled serve must refuse the bind, got
   listener=true err=<nil>`); green 24/24 alone (`item1-baseline-24.log`).
2. **Item 2 (`TestSeedScratchTwoRunsAtOnceShareNoFile/journey-seed`,
   `cmd/devtool/seed_scratch_test.go`)**: red once in precut 2
   (`journey-seed b: the stub met a request it has no route for: GET
   /api/v1/health — extend seedStub`; `rendezvous: 18 meets, the
   longest wait 216.256069ms, 0 answered at once behind an ended twin`);
   green 5/5 alone (`item2-alone-5.log`).
3. **Item 3 (`TestIPRateLimitHammerIntegration`,
   `internal/server/it_auth_fixes_test.go`)**: red in precut 2 `-race`
   server battery shard 1 (`33.67 s`, `720 hammering requests never hit
   the pre-auth per-IP cap (600/min): map[401:720]`) and on Dec 6 under
   load (`245 s` then failure; `0.9 s` alone).

EVERY ITEM WAS MEASURED FIRST ON TIP `3dba4e62` (logs under
`~/.tmp-ci/tmb4-spec-logs/`):

- **Item 1's measure CONFIRMED a real product hole**: Go's
  `(*net.ListenConfig).Listen` skips `ctx` altogether for numeric and
  empty hosts (`newTLSListener(dead, "127.0.0.1:0", ...)` and plain
  `listenCfg.Listen(dead, "tcp", "127.0.0.1:0")` both **bound** with
  `listener=true err=<nil>`; `127.0.0.1:1` and redirect `:80` reached
  `bind(2)` and returned `EACCES` instead of `context.Canceled`) AND
  races `ctx.Done()` against its resolver `singleflight.DoChan` channel
  on named hosts (`localhost:0` bound **2/2000** under concurrent `tcp`
  localhost lookups, reproducing precut 1 directly). Item 1 is
  therefore a **small product fix** in `internal/commands/full/serve.go`
  plus its strengthened test pins and `server-ops` delta.
- **Item 2's measure REFUTED both initial local-sharing and
  missing-route hypotheses and proved a cross-package TOCTOU port steal
  from `cmd/testorama`**: neither `web/tests/journey/seed-journey.sh`
  (36 requests: `GET /healthz` + `/api/v1/projects/demo/...`),
  `web/scripts/demo-seed.sh` (36 requests), nor anything in
  `cmd/devtool` ever sends `GET /api/v1/health`. In Tier 1's parallel
  sweep, **`cmd/testorama` is the sole sender** of plain HTTP `GET
  /api/v1/health` to `freePort`-allocated loopback ports (9 call sites,
  ~45 server boots per run across 6 e2e test files under
  `cmd/testorama/*_test.go` running in the first concurrent wave beside
  `cmd/devtool`). Linux `bind(127.0.0.1:0)` draws from only
  14,116 odd ephemeral ports (`32768..60999`); `freePort` closes its
  socket with zero `TIME_WAIT`, leaving the port unbound across
  `migrate`+`doctor` (322 ms measured quiet in
  `TestE2EConfigFileCleanBoot`) and child boot. When `seedStub b`
  receives that freed port, `cmd/testorama`'s `waitHealthy` sends `GET
  /api/v1/health (Go-http-client/1.1)` into `seedStub b`, `seedStub`'s
  `unknownRoute` answers `200 OK {"data":{}}`, `cmd/testorama`
  **silently false-greens** even while its own `testorama serve` exits
  `EADDRINUSE`, and `cmd/devtool` fails naming `GET /api/v1/health`.
  Item 2 is therefore a **tests-only fix** (zero product or seed-script
  changes).
- **Item 3's measure CONFIRMED a throughput-oracle test defect and
  Shape (a) (already configurable, tests-only)**: the pre-auth per-IP
  limiter (`internal/auth/ratelimit.go`, `DefaultIPPerMin = 600`,
  refill `10.0 tokens/s`, burst capacity `600`) is **already
  configurable** via `server.Options.IPRatePerMin`
  (`internal/server/middleware_auth.go` → `auth.MiddlewareConfig.IPRatePerMin`
  in `internal/auth/middleware.go`: `0` = `DefaultIPPerMin`, `< 0` =
  off, `> 0` = custom per-minute cap) and `cfg.TrustedProxies`
  (`server.NewWithOptions`). For `720` sequential requests to trip even
  one `429` against `600/min`, all 720 requests must finish in under
  `12.0 s` — **sustained throughput > `60.0 req/s`** (6x the 600/min
  steady-state rate!). Under `-race` (`item3-probe-race.log`), idle
  single-test runs hit `499.80–682.67 req/s` (`GOMAXPROCS=4/2/1`), but
  under 1-core contention (`GOMAXPROCS=1` + 8 or 24 busy goroutines)
  throughput dropped to **`48.25–48.51 req/s`** (`14.92 s` > `12.0 s`),
  deterministically reproducing **`map[401:720]`** (`0` `429`s, matching
  precut 2's `33.67 s` / `21.38 req/s`). Under the exact same 1-core
  contention, Shape (a) (`server.Options{IPRatePerMin: 6}` +
  `TrustedProxies: []string{"127.0.0.1/32"}`, `N = 12`, refill
  `0.1 req/s`, 12-request cliff `0.20 req/s` — **300x** margin)
  finished in **`255–280 ms`** with **`map[401:6 429:6]`**,
  `Retry-After: "10"`, and bystander IP B unthrottled (`401`/`200`).
  Shape (b) (`auth.Now`) is rejected because `auth.Now` is a mutable
  package global that races under `t.Parallel()`; Shape (c) is
  unneeded because `server.Options.IPRatePerMin` already exists. Item 3
  is therefore **Shape (a): tests-only**, paired with a deterministic
  frozen-clock unit pin in `internal/auth/auth_fixes_test.go` covering
  the zero default (`IPRatePerMin: 0` → `DefaultIPPerMin == 600`).

## Owner-requirements table

| Ask (verbatim / ruling) | Disposition |
|---|---|
| Batch under `openspec/changes/fix-test-mechanics-batch-4/` (spec-as-list; design <= 120 lines) | Absorbed whole (`proposal.md`, `design.md` <= 120 lines, `tasks.md`, two rooted deltas) |
| Item 1: measure numeric address (`127.0.0.1:1`, `127.0.0.1:0`) with dead ctx on tip; if hole confirmed, small product fix across all three bind sites in `serve.go` (`select` on `ctx.Done()` with `default`) + delta in serve's capability citing the requirement + numeric-address scenario + test pinning hardest case | Absorbed whole (`internal/commands/full/serve.go`, `serve_context_test.go`, `server-ops` delta) |
| Item 2: measure who sends `GET /api/v1/health` and why it reached `seedStub b`; fix the real cause (script vs test/stub) without masking, skipping, retrying, or blindly widening deadlines | Absorbed whole (tests-only: 6 e2e test files under `cmd/testorama/*_test.go` switch from `freePort` to atomic `:0` + banner + liveness/JSON health check + AST guard; `cmd/devtool/seed_scratch_test.go` hardens `unknownRoute` to `404` + `User-Agent`) |
| Item 3 (steer): `TestIPRateLimitHammerIntegration` (`internal/server/it_auth_fixes_test.go`) red under precut-2 `-race` shard (`map[401:720]`); measure req/s under small `GOMAXPROCS`/contention vs 600/min, inspect limiter config, pick shape (a)/(b)/(c); keep proving cap trips for one IP and not another; no widened deadline/retry/skip | Absorbed whole — **Shape (a), tests-only** (`server.Options.IPRatePerMin: 6` + `TrustedProxies` in `internal/server/it_auth_fixes_test.go`; frozen-clock `IPRatePerMin: 0` default pin in `internal/auth/auth_fixes_test.go`; `test-strategy` delta) |
| No product change unless measure proves product wrong; no UI review if zero pixels move under `web/src` | Honoured: 1 product file (`serve.go`, proven by measure), zero seed-script edits, zero limiter edits, empty diff under `web/src` (A18) |
| Other non-test binds (`ListenConfig`/bare `net.Listen`) and `freePort` / throughput-hammer neighbours outside the three observed failures | Returned per A16 in `design.md` §6 (`cmd/testorama-srv/serve.go`, `internal/offline/offline.go` + `tui_offline.go`/`report.go`, `examples/synthetic/audit/harness.go`, `cmd/testorama-srv/startup_test.go`, `internal/server/it_mcp_test.go`) |

## What Changes

- **Item 1 — Pre-bind context guard on all three serve listeners**
  (`internal/commands/full/serve.go`, `internal/commands/full/serve_context_test.go`):
  - Add one `listenTCP(ctx, addr)` helper in `serve.go` with a
    non-blocking `select { case <-ctx.Done(): return nil, ctx.Err(); default: }`
    guard before `(*net.ListenConfig).Listen(ctx, "tcp", addr)` (cost
    measured: `11.28 ns/op`), and route all three bind sites through it:
    `newTLSListener`, the plain HTTP listener in `Serve`, and the `:80`
    `httpRedirectAddr` redirect listener in `Serve`.
  - Update `TestTLSListenerTakesTheServeContext` to retire the
    incidental `localhost:0` leg and pin dead-context refusal
    (`context.Canceled`, `nil` listener) on `127.0.0.1:0` AND an
    already-occupied loopback address (`net.Listen("tcp", "127.0.0.1:0")`
    held live -> never `EADDRINUSE`, proving `bind(2)` was never
    reached even under UID 0); add `TestListenTCPTakesTheServeContext`
    covering `127.0.0.1:0`, an occupied loopback address, and `:80`
    `httpRedirectAddr` plus live bind/close; add static AST pin
    `TestServeBindsThroughListenTCP` asserting every `.Listen(` in
    `serve.go` sits inside `listenTCP` (floor 1), the `ctx.Done()`
    guard precedes `.Listen(` inside `listenTCP`, and every `listenTCP`
    (floor 3) and `newTLSListener` (floor 1) call in `serve.go` passes
    identifier `ctx` as arg 0.
- **Item 2 — Eliminate `cmd/testorama` `freePort` TOCTOU port steals
  and harden `seedStub.unknownRoute`**
  (6 e2e test files under `cmd/testorama/*_test.go`:
  `cmd/testorama/{e2e,configfile_e2e,mcp_e2e,upload_url_e2e,autodiscovery_e2e,tus_e2e}_test.go`,
  plus `cmd/devtool/seed_scratch_test.go`):
  - Convert all server-boot helpers and tests in `cmd/testorama`
    (`startE2EServer`, `TestE2EConfigFileCleanBoot`,
    `TestE2EConfigExportRoundTrip`, `startE2EServerAuthKeys`,
    `startE2EServerWithImports`, `TestE2EInitRoundTrip`,
    `startE2EServerEnvStorage`) from `freePort` to atomic
    `127.0.0.1:0` binds whose bound URL is read via
    `waitForServeBanner` over `&syncBuf{}` (closing concurrent log-buffer
    reads too).
  - Add shared `waitE2EHealth` (backed by `wait.For` whose `Quiet` is
    measured post-banner on the quiet box per L3, ceiling `<= 15 s`,
    never widened), peeking `exited` on every tick
    (`TestE2ECleanupWaitsOnce`-compliant) and asserting HTTP 200 with
    JSON `"status":"ok"`.
  - Keep `startE2EServerAddr` solely for `TestE2ECIUploadWatchRetriesDeadServer`'s
    dead-to-live phase, hardened to call `waitForServeBanner` BEFORE
    `waitE2EHealth` so a stolen port fails immediately on child exit
    with zero `GET /api/v1/health` sent to a neighbour.
  - In `TestE2EConfigFileCleanBoot`'s env-beats-file leg, point a second
    config file in a separate `t.TempDir()` at server 1's still-bound
    address and override via `TESTORAMA_ADDR=127.0.0.1:0`, asserting a
    distinct bound URL.
  - Add AST guard `TestE2ENoFreePortServerBoot` over
    `cmd/testorama/*_test.go` inspecting every `*ast.Ident` reference
    to `freePort` (calls and aliases; allowed only in `func freePort`
    and `TestE2ECIUploadWatchRetriesDeadServer`, floor 1) AND
    import-resolved `net.Listen`/`net.ListenConfig` uses (allowed only
    in `freePort` and `throttleTUSProxy`, floored 1 each), with static
    reach stated honestly (does not trace helpers imported from
    external packages).
  - In `cmd/devtool/seed_scratch_test.go`, change `seedStub.unknownRoute`
    to answer `404 Not Found` (never `200 OK`) and include
    `r.UserAgent()` in `rec.unknown`, pinned by
    `TestSeedStubUnknownRouteRefusesWith404AndNamesUA` (do NOT add
    `/api/v1/health` to `seedStub`).
- **Item 3 — Replace throughput-dependent 720-request hammer with
  configurable-cap Shape (a) + frozen-clock default pin**
  (`internal/server/it_auth_fixes_test.go`,
  `internal/auth/auth_fixes_test.go`):
  - In `TestIPRateLimitHammerIntegration` (staying `t.Parallel()`),
    boot the full server via `server.OpenEnvDB` +
    `server.NewWithOptions(..., server.Options{IPRatePerMin: 6})` with
    `TrustedProxies: []string{"127.0.0.1/32", "::1/128"}` and `t.Cleanup(d.Close)`
    before `serveEnv(t, srv)` (obeying `TestEnvBootFreshCountReadsZero`
    and `TestEveryTestEnvClosesItsServer`).
  - Send `12` requests with an unknown-but-shaped token from IP A
    (`X-Forwarded-For: 198.51.100.10`), asserting pre-cap authn reach
    (`codes[401] >= 6`), pre-auth cap trip (`codes[429] > 0`,
    positive-integer `Retry-After`, JSON `error == "rate-limited"`,
    `message == "per-IP rate limit exceeded"`), and zero unexpected
    statuses (`codes[401] + codes[429] == 12`).
  - Immediately after IP A trips `429`, probe from IP B
    (`X-Forwarded-For: 198.51.100.20`), asserting both an unknown token
    (`401`) and a valid admin token (`200`) are NOT throttled (proving
    the cap trips for one IP and not another).
  - Add `TestIPRateLimitDefaultZeroUsesDefaultIPPerMin` in
    `internal/auth/auth_fixes_test.go` verifying with a frozen
    `time.Time` that `NewMiddleware(MiddlewareConfig{Mode: ModeKeys,
    IPRatePerMin: 0})` installs an active limiter at
    `DefaultIPPerMin == 600` (allows 600 for IP A, denies 601st with
    `retryAfter > 0`, still allows IP B).

**DELTAS** (one ADDED requirement + two MODIFIED requirements across two
capabilities via rooted `build-deltas.py`, zero words lost):
- `server-ops` / **ADDED** `A cancelled serve refuses every TCP listener
  bind`: states the behavioural pre-bind cancellation law across all
  three bind sites in `internal/commands/full/serve.go` (TLS, plain
  HTTP, `:80` redirect) with `Scenario: A cancelled serve refuses a
  bind to a numeric address` (cleanly separated from `Every production
  stop path closes its server`, which governs post-construction
  teardown ordering and stop bounds).
- `test-strategy` / **MODIFIED** `The tiers and what each may depend
  on`: adds the child-server atomic `:0` + startup-banner +
  liveness/JSON health-check and stub `404` + `User-Agent` rules
  (`cmd/testorama/*_test.go`, `cmd/devtool/seed_scratch_test.go`) and
  behavioural `Scenario: A child-server test binds an ephemeral port directly instead of probing and closing one`.
- `test-strategy` / **MODIFIED** `Every timing bound states its margin
  and what it proves`: adds the configurable-cap pre-auth rate-limit
  integration shape (`server.Options.IPRatePerMin` + `TrustedProxies` +
  frozen-clock zero-default unit pin) and behavioural
  `Scenario: A pre-auth rate-limit integration test configures a small cap instead of racing a 600/min refill`.

**NO UI REVIEW (A18)**: zero pixels move under `web/src`.

## Impact

- **Zone map (11 Go files total: 1 product file + 10 test files)**:
  - Item 1 (2): `internal/commands/full/serve.go` (product),
    `internal/commands/full/serve_context_test.go`.
  - Item 2 (7): `cmd/testorama/e2e_test.go`,
    `cmd/testorama/configfile_e2e_test.go`,
    `cmd/testorama/mcp_e2e_test.go`,
    `cmd/testorama/upload_url_e2e_test.go`,
    `cmd/testorama/autodiscovery_e2e_test.go`,
    `cmd/testorama/tus_e2e_test.go`,
    `cmd/devtool/seed_scratch_test.go`.
  - Item 3 (2): `internal/server/it_auth_fixes_test.go`,
    `internal/auth/auth_fixes_test.go`.
  - OUTSIDE (never edited): `web/**`, `web/tests/journey/seed-journey.sh`,
    `web/scripts/demo-seed.sh`, `internal/auth/ratelimit.go`,
    `internal/auth/middleware.go`, `internal/server/middleware_auth.go`,
    `internal/server/it_mcp_test.go`, `internal/offline/offline.go`,
    `internal/commands/full/tui_offline.go`,
    `internal/commands/full/report.go`, `cmd/testorama-srv/**`,
    `examples/synthetic/audit/**`.
- **Proofs at landing**: `git diff <base>..<landing> -- web/src` is
  EMPTY; Item 1 numeric/occupied-loopback/redirect pins pass
  (`-count=24` + one-time 2000x concurrent `localhost:0` handoff
  regression measure green, 0 binds) and all Item 1 mutants M1a–M1e
  red; Item 2 `cmd/devtool` and `cmd/testorama` pass alone and under
  `go test -p 2` (`-count` replay), AST guard passes, and all Item 2
  mutants M2a–M2e red; Item 3 passes under `-race` at
  `GOMAXPROCS=4/2/1` and 1-core contention
  (`TestIPRateLimitHammerIntegration`,
  `TestIPRateLimitDefaultZeroUsesDefaultIPPerMin`,
  `TestEveryTestEnvClosesItsServer`, `TestEnvBootFreshCountReadsZero`)
  and all Item 3 mutants M3a–M3f red; `build-deltas.py --check --root`
  exits 0 with zero `CHECK FAILED` and `TOTAL lost words: 0`; `openspec
  validate fix-test-mechanics-batch-4 --strict`, vocabulary, `./devtool
  typos`, and `dev lint` (once at the end) are green.
