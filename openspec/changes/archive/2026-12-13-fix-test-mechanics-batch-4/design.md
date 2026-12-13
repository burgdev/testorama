# Design — fix-test-mechanics-batch-4

Measured on tip `3dba4e62` (logs under `~/.tmp-ci/tmb4-spec-logs/`).

## 1. Measures on tip `3dba4e62`

| Item | Probe (tip `3dba4e62`) | Measured result | Log |
|---|---|---|---|
| 1 | `TestTLSListenerTakesTheServeContext` `-count=24` | 24/24 PASS (0.045 s) | `item1-baseline-24.log` |
| 1 | `newTLSListener(dead, "127.0.0.1:0")` | **BINDS**: `listener=true err=<nil>` | `item1-probe-tip.log` |
| 1 | `newTLSListener(dead, "127.0.0.1:1")` | reaches `bind(2)`: `permission denied` (`isCanceled=false`) | `item1-probe-tip.log` |
| 1 | Plain `"127.0.0.1:0"` / redirect `":80"` (`ListenConfig.Listen`, dead ctx) | **BINDS** (`listener=true`) / reaches `bind(2)` (`permission denied`) | `item1-probe-tip.log` |
| 1 | `newTLSListener(dead, "localhost:0")` x2000 + concurrent `tcp` lookup | **REPRODUCED precut 1**: `bound=2/2000` | `item1-probe-tip-localhost-race.log` |
| 1 | Sketched `listenTCP` guard on all 5 probes + live benchmark | **0/2000** bound; all 4 shapes `context.Canceled`; cost **11.28 ns/op** | `item1-probe-guarded.log`, `item1-probe-tip.log` |
| 2 | `TestSeedScratchTwoRunsAtOnceShareNoFile` `-count=5` alone | 5/5 PASS (5.74 s each, 0 unknown requests) | `item2-alone-5.log` |
| 2 | Full `seedStub` request trace (demo + journey pairs) | 36 reqs each (`GET /healthz`, `/api/v1/projects/demo/...`); **0** `/api/v1/health` | `item2-probe-requests.log` |
| 2 | `go test -p 2` (`cmd/devtool` + `cmd/testorama` focused) | PASS (6.67 s / 3.42 s); both run concurrently in Tier 1 wave 1 | `item2-p2-neighbours.log` |
| 2 | Controlled port-steal replay on `TestE2EConfigFileCleanBoot` | 322 ms TOCTOU window (`freePort` -> `migrate` -> `doctor`); stub captured `GET /api/v1/health (UA=Go-http-client/1.1)`; `waitHealthy` **FALSE-GREEN** while `serve` exited `exit status 1` (`address already in use`) | `item2-probe-portsteal.log` |
| 2 | `testorama serve --config` with `addr = "127.0.0.1:0"` | `migrate`+`doctor`+banner `http://127.0.0.1:<port>` + `/api/v1/health` `200 {"db":"ok",...,"status":"ok"}` | `item2-probe-portsteal.log` |
| 3 | `-race` old (`cap=600/min`, `N=720`, cliff `60.0 req/s`): `GOMAXPROCS=4/2/1` idle | `499.80` / `572.39` / `682.67 req/s` (`1.44` / `1.26` / `1.06 s`) — `429` hit (`107–111`) | `item3-probe-race.log` |
| 3 | `-race` old: `GOMAXPROCS=1` + 8 or 24 local busy goroutines | **`48.25` / `48.51 req/s`** (`14.92` / `14.84 s`) — **`map[401:720]`** (`0` `429`s; precut 2 shard 1: `33.67 s` = `21.38 req/s`) | `item3-probe-race.log` |
| 3 | `-race` Shape (a) (`IPRatePerMin: 6`, `N=12`, cliff `0.20 req/s`): idle + 1-core contention | `19–24 ms` idle, **`255–280 ms`** contended (`42.88–46.97 req/s`) — **`map[401:6 429:6]`**, `Retry-After:"10"`, IP B `401`/`200` | `item3-probe-race.log` |

## 2. Item 1 — Pre-bind context guard (`internal/commands/full/serve.go`)

**Root cause**: Go stdlib `(*net.ListenConfig).Listen` resolves via `net.(*Resolver).internetAddrList` and `lookupIPAddr`. Numeric (`127.0.0.1:0`, `127.0.0.1:1`) and empty (`:80`) hosts return before consulting `ctx`. Even named hosts (`localhost:0`) run `singleflight.DoChan` on an uncancelled `lookupGroupCtx` and `select` between `<-ctx.Done()` and `<-ch`; under preemption or concurrent `tcp` lookups both channels are ready and Go's uniform-random `select` picks `<-ch` half the time, binding on a dead context.

**Fix (small product fix + pins)**: Add unexported `listenTCP(ctx context.Context, addr string) (net.Listener, error)` in `internal/commands/full/serve.go` with `select { case <-ctx.Done(): return nil, ctx.Err(); default: }` preceding `(*net.ListenConfig).Listen(ctx, "tcp", addr)`, and route all three bind sites through it (`newTLSListener`, plain `Serve`, `:80` `httpRedirectAddr` in `Serve`). **Helper-home ruling**: unexported `listenTCP` in `internal/commands/full/serve.go` is the least change here and adds 0 bytes to `cmd/testo-client` (`TestThinNoHeavyDeps` bans `internal/commands/full`); when the returned binds (`cmd/testorama-srv/serve.go`, `internal/offline/offline.go`) are unified later, the shared home MUST be `internal/server` (imported by all three callers, banned from `cmd/testo-client`), NEVER `internal/commands` (which `cmd/testo-client` imports). Retire the incidental `localhost:0` leg from `TestTLSListenerTakesTheServeContext` (keeping the 2000x concurrent replay as a one-time handoff measure only); pin dead-context refusal on `127.0.0.1:0` AND an already-occupied loopback address (`net.Listen("tcp", "127.0.0.1:0")` passed live -> must return `context.Canceled`, never `EADDRINUSE`, proving `bind(2)` was never reached even under UID 0) on both `newTLSListener` and `listenTCP`, plus `httpRedirectAddr` (`:80`) and live bind/shutdown. Extend AST pin `TestServeBindsThroughListenTCP` on `serve.go`: (a) every `.Listen(` sits inside `listenTCP` (floor 1); (b) `ctx.Done()` guard precedes `.Listen(` inside `listenTCP`; (c) every `listenTCP` (floor 3) and `newTLSListener` (floor 1) call in `serve.go` passes identifier `ctx` as arg 0. Delta: ADDED requirement `A cancelled serve refuses every TCP listener bind` in `server-ops`.

## 3. Item 2 — Eliminate `cmd/testorama` `freePort` TOCTOU & harden `seedStub`

**Root cause**: Neither seed script (`web/tests/journey/seed-journey.sh`, `web/scripts/demo-seed.sh`) nor `cmd/devtool` ever calls `/api/v1/health`. In Tier 1's parallel sweep (`internal/server` runs separately), `cmd/testorama` is the sole plain-HTTP caller of `GET /api/v1/health` over `freePort`-allocated ports (9 call sites, ~45 server boots per run across 6 files, running beside `cmd/devtool` in wave 1). Linux `bind(127.0.0.1:0)` draws from 14,116 odd ports (`32768..60999`); `freePort` closes with zero `TIME_WAIT`. When `seedStub b` binds that freed port during `cmd/testorama`'s TOCTOU window (up to 322+ ms in `configfile_e2e_test.go`), `waitHealthy` sends `GET /api/v1/health` (`Go-http-client/1.1`), `seedStub.unknownRoute` records it and answers `200 OK {"data":{}}`, `cmd/testorama` false-greens despite `EADDRINUSE`, and `cmd/devtool` fails.

**False-green impossibility proof**: `waitE2EHealth` alone (`exited` peek + JSON `"status":"ok"`) could still be fooled by a foreign Testorama server holding a stolen port. What makes any foreign server — another Testorama instance included — impossible to fool the test is **exclusive kernel port ownership via atomic `127.0.0.1:0` bind plus reading the bound URL from our child's own stderr banner**: `serve.go` binds `ln` before printing `"serving on <url>"`, so once `waitForServeBanner` reads `<url>` from our child's pipe, the kernel already owns that port exclusively for our child (and in `startE2EServerAddr`, a stolen fixed port exits `EADDRINUSE` before any banner prints, sending zero HTTP probes). `waitE2EHealth` and `seedStub` `404` are defence in depth.

**Fix (tests only — zero product or seed-script change)**:
- Switch every server-boot path in `cmd/testorama` (`startE2EServer`, `TestE2EConfigFileCleanBoot`, `TestE2EConfigExportRoundTrip`, `startE2EServerAuthKeys`, `startE2EServerWithImports`, `TestE2EInitRoundTrip`, `startE2EServerEnvStorage`) to bind `127.0.0.1:0` directly, capture output via `&syncBuf{}`, and obtain the bound URL from `waitForServeBanner`.
- Add shared `waitE2EHealth(t, base, authHeader, logs, exited)` using `wait.For` whose `Quiet` is **measured post-banner on the quiet box** (L3; ceiling `<= 15 s`, never widened), peeking `exited` on every tick (honouring `TestE2ECleanupWaitsOnce`) and requiring HTTP `200` with JSON `"status":"ok"`.
- Keep `startE2EServerAddr` solely for `TestE2ECIUploadWatchRetriesDeadServer`'s dead-to-live leg, hardened to call `waitForServeBanner` BEFORE `waitE2EHealth` so a stolen port fails on child exit with zero requests sent to a foreign stub.
- In `TestE2EConfigFileCleanBoot`'s env-override leg, write a second config in a separate `t.TempDir()` whose `addr` equals server 1's still-bound address, override with `TESTORAMA_ADDR=127.0.0.1:0`, and assert a distinct bound URL.
- Add AST guard `TestE2ENoFreePortServerBoot` over `cmd/testorama/*_test.go`: inspects every `*ast.Ident` reference to `freePort` (calls AND aliases; allowed only in `func freePort` and `TestE2ECIUploadWatchRetriesDeadServer`, floor 1) AND import-resolved `net.Listen`/`net.ListenConfig` uses (allowed only in `freePort` and `throttleTUSProxy`, floored 1 each). Static reach: scans `cmd/testorama/*_test.go` only; does not trace helpers imported from external packages.
- In `cmd/devtool/seed_scratch_test.go`, change `seedStub.unknownRoute` to answer `404 Not Found` (never `200`) and include `r.UserAgent()` in `rec.unknown`; pin with `TestSeedStubUnknownRouteRefusesWith404AndNamesUA`. Do NOT add `/api/v1/health` to `seedStub`.

## 4. Item 3 — Configurable-cap pre-auth hammer (`internal/server/it_auth_fixes_test.go`, `internal/auth/auth_fixes_test.go`)

**Root cause**: `TestIPRateLimitHammerIntegration` uses `newAuthEnv` (`IPRatePerMin: 0` → `auth.DefaultIPPerMin = 600`/min: burst `600`, continuous refill `10.0 tokens/s`) and sends `720` sequential requests. For `720` requests to exhaust `600 + 10*T`, wall time `T` MUST stay `< 12.0 s` (**sustained rate > `60.0 req/s`**, 6x the steady-state cap). Under `-race` shards (`-parallel 6`) or 2-vCPU CI runners, sequential throughput drops below `60.0 req/s` (`48.25 req/s` under 1-core contention; `21.38 req/s` in precut 2 shard 1) and all 720 requests return `401`.

**Shape chosen — (a) already configurable, tests-only (zero product change)**: `server.Options.IPRatePerMin` (`internal/server/middleware_auth.go`) already configures `auth.MiddlewareConfig.IPRatePerMin` (`internal/auth/middleware.go`: `0` = `DefaultIPPerMin`, `< 0` = off, `> 0` = custom cap), and `cfg.TrustedProxies` already wires `auth.NewProxyTrust` in `server.NewWithOptions`. Shape (b) (`auth.Now`) is rejected because `auth.Now` is a mutable package global that races under `t.Parallel()`.
- In `TestIPRateLimitHammerIntegration` (`t.Parallel()`), boot via `server.OpenEnvDB` + `server.NewWithOptions(..., server.Options{IPRatePerMin: 6})` (`cfg.TrustedProxies = []string{"127.0.0.1/32", "::1/128"}` — the IPv6 loopback added so an IPv6-only `httptest.NewServer` fallback never collapses IP A and IP B onto one key; `t.Cleanup(d.Close)` before `serveEnv(t, srv)`). Refill is `0.1 tokens/s` (1 token / 10 s); 12 requests fail to trip only if `T >= 60 s` (`< 0.20 req/s` — **300x** margin). Send 12 unknown-token requests as IP A (`X-Forwarded-For: 198.51.100.10`): assert `codes[401] >= 6`, `codes[429] > 0`, `codes[401]+codes[429] == 12`, positive-integer `Retry-After`, and JSON `error == "rate-limited"` / `message == "per-IP rate limit exceeded"`. Then probe IP B (`198.51.100.20`) with unknown (`401`) and valid admin (`200`) tokens — never `429`.
- Add `TestIPRateLimitDefaultZeroUsesDefaultIPPerMin` in `internal/auth/auth_fixes_test.go`: construct `NewMiddleware(MiddlewareConfig{Mode: ModeKeys, IPRatePerMin: 0})`, assert `DefaultIPPerMin == 600` and `m.ipLimiter` allows 600 calls for IP A at a frozen `time.Time`, denies the 601st (`retryAfter > 0`), and still allows IP B.

## 5. Acceptance & Mutants

| ID | Mutant (scratch edit, then restored) | Expected red oracle |
|---|---|---|
| M1a | Drop `select` guard in `listenTCP` | `TestTLSListenerTakesTheServeContext` & `TestListenTCPTakesTheServeContext` red (`127.0.0.1:0` binds; occupied loopback returns `EADDRINUSE`) |
| M1b | `newTLSListener` calls `listenCfg.Listen` directly | `TestTLSListenerTakesTheServeContext` & `TestServeBindsThroughListenTCP` red |
| M1c | Plain or `:80` redirect bind in `Serve` bypasses `listenTCP` | `TestServeBindsThroughListenTCP` AST pin reds naming the site |
| M1d | Pass `context.Background()` to `listenTCP` (plain/redirect) or `newTLSListener` in `Serve`, or inside `newTLSListener` | `TestServeBindsThroughListenTCP` (arg-0 `ctx` pin) and/or `TestTLSListenerTakesTheServeContext` red |
| M1e | Place `ctx.Done()` guard *after* `listenCfg.Listen` in `listenTCP` (post-listen mutant) | Occupied-loopback leg returns `EADDRINUSE` (UID-0-safe) AND `TestServeBindsThroughListenTCP` (guard-precedes-Listen check) red |
| M2a | Plant `freePort` (call or alias) or inline `net.Listen`/`net.ListenConfig` at any server-boot site in `cmd/testorama/*_test.go` | `TestE2ENoFreePortServerBoot` reds naming file + symbol; controlled port-steal replay reproduces `GET /api/v1/health` + false green |
| M2b | Drop `waitForServeBanner` before `waitE2EHealth` in `startE2EServerAddr` | Occupied-port unit/probe test shows `GET /api/v1/health` reaches foreign stub; guarded version sends 0 requests and fails on `EADDRINUSE` |
| M2c | Drop `exited` peek or `"status":"ok"` JSON check in `waitE2EHealth` | Focused `waitE2EHealth` pin against `200 {"data":{}}` stub or exited channel reds |
| M2d | Drop `TESTORAMA_ADDR=127.0.0.1:0` on server 2 in `TestE2EConfigFileCleanBoot` | Server 2 fails `bind: address already in use` on server 1's held port |
| M2e | Revert `seedStub.unknownRoute` to `200` or drop `User-Agent` | `TestSeedStubUnknownRouteRefusesWith404AndNamesUA` reds |
| M3a | Skip `m.ipLimiter.Allow` in `auth.Middleware.Wrap` | `TestIPRateLimitHammerIntegration` reds (`codes[429] == 0`) |
| M3b | Drop `IPRatePerMin` wiring in `server.initAuth` (falls back to 600) | `TestIPRateLimitHammerIntegration` reds (`codes[429] == 0` over 12 reqs) |
| M3c | Key `ipLimiter` on a constant / ignore `clientIP` | IP B receives `429` instead of `401`/`200`; `TestIPRateLimitHammerIntegration` reds |
| M3d | Drop `Retry-After` or alter `rate-limited` envelope | `TestIPRateLimitHammerIntegration` reds naming the missing header/body |
| M3e | Break `IPRatePerMin == 0` branch or change `DefaultIPPerMin` | `TestIPRateLimitDefaultZeroUsesDefaultIPPerMin` reds in <1 ms |
| M3f | Revert `TestIPRateLimitHammerIntegration` to 600/min + 720 reqs | Fails `map[401:720]` under `-race` `GOMAXPROCS=1` + 8 local busy goroutines |

## 6. Zone Map & Returns (A16)

**Zones (11 Go files, disjoint; `web/src` diff EMPTY)**:
- Item 1: `internal/commands/full/serve.go` (product), `internal/commands/full/serve_context_test.go`.
- Item 2: `cmd/testorama/{e2e,configfile_e2e,mcp_e2e,upload_url_e2e,autodiscovery_e2e,tus_e2e}_test.go`, `cmd/devtool/seed_scratch_test.go`.
- Item 3: `internal/server/it_auth_fixes_test.go`, `internal/auth/auth_fixes_test.go`.

**Non-test TCP bind census (6 sites in 4 files; 0 binds in `internal/script`, `internal/dogfood`, `plugins/`, `cmd/devtool`, `cmd/testo-client`) & Returns (A16)**:
- **IN ZONE**: `internal/commands/full/serve.go` (`newTLSListener`, plain `Serve`, `:80` redirect `Serve` — 3 sites).
- **Returned (`cmd/testorama-srv/serve.go`, `serve`)**: `listenCfg.Listen(ctx, "tcp", cfg.Addr)` lacks pre-bind `ctx.Done()` guard.
- **Returned (`internal/offline/offline.go`, `(*Scratch).Listen()`)**: bare `net.Listen` with no `ctx` param (`fix-lint-context` R-LC-5 residue); both callers (`internal/commands/full/tui_offline.go`, `internal/commands/full/report.go`) arm cancellable `guard.ctx` via `newOfflineGuard`.
- **Returned (`examples/synthetic/audit/harness.go`, `freePort(ctx)`)**: `lc.Listen(ctx, "tcp", "127.0.0.1:0")` lacks pre-bind `ctx.Done()` guard AND uses bind-and-close `freePort` (on-demand CLI, not Tier 1).
- **Returned (`cmd/testorama-srv/startup_test.go`)**: `TestSrvStartupBudget` and `TestSrvPortBinding` use `freePort` + `/healthz`/`/readyz` polling (did not send `/api/v1/health`, same TOCTOU class).
- **Returned (`internal/server/it_mcp_test.go`, same throughput-oracle class)**: `TestMCPHostedSessionRateLimit` sends 300 requests against 240/min (cliff `20 req/s`) and `TestMCPHostedPreAuthRateLimitReplay` sends `DefaultIPPerMin+20` (620) against 600/min (cliff `310 req/s`); both named for a later batch.
