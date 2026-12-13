# Tasks — fix-test-mechanics-batch-4

Per item, numbered in the dispatch brief's order. Section 0 records the
spec lane's own measures on tip `3dba4e62` (logs under
`~/.tmp-ci/tmb4-spec-logs/`). Sections 1–4 open ONLY after spec
approval. Always export `TMPDIR="$HOME/.tmp-ci"`, run heavy Go commands
under `scripts/compile-slot.sh` with `GOFLAGS=-p=4 GOMAXPROCS=4`, never
take the race slot during focused work unless the box is free, and keep
changes strictly inside the 11-file zone map (zero edits under `web/`).

## 0. The measures (spec lane, tip `3dba4e62`, done)

- [x] 0.1 Item 1 baseline & probes: `TestTLSListenerTakesTheServeContext`
      `-count=24` green in 0.045 s (`item1-baseline-24.log`). On
      unmodified tip (`item1-probe-tip.log`): `newTLSListener(dead,
      "127.0.0.1:0")` **bound** (`listener=true err=<nil>`);
      `newTLSListener(dead, "127.0.0.1:1")` reached `bind(2)`
      (`permission denied`, `isCanceled=false`); plain `127.0.0.1:0`
      **bound** (`listener=true`); redirect `:80` reached `bind(2)`
      (`permission denied`). Concurrent `tcp` localhost lookup x2000
      reproduced precut 1 (`item1-probe-tip-localhost-race.log`:
      `bound=2/2000`). Sketched `listenTCP` guard (`item1-probe-guarded.log`):
      all 4 shapes refused with `context.Canceled`, `bound=0/2000` on
      `localhost:0`; live `select` cost `11.28 ns/op`.
- [x] 0.2 Item 2 baseline & probes: `TestSeedScratchTwoRunsAtOnceShareNoFile`
      `-count=5` green alone (`item2-alone-5.log`, 5.74 s each). Full
      stub trace (`item2-probe-requests.log`): 36 requests per seed
      (`GET /healthz` + `/api/v1/projects/demo/...`), **0**
      `/api/v1/health`. Repo-wide audit of `v1/health` proved
      `cmd/testorama` is the sole plain-HTTP caller over `freePort`
      ports in Tier 1's parallel sweep (9 call sites, ~45 server boots
      per run across 6 files, running beside `cmd/devtool` in wave 1;
      `item2-p2-neighbours.log`).
      Controlled port-steal replay on `TestE2EConfigFileCleanBoot`
      (`item2-probe-portsteal.log`): 322 ms unbound TOCTOU window
      (`freePort` -> `migrate` -> `doctor`); stub captured `GET
      /api/v1/health (UA=Go-http-client/1.1)` and `waitHealthy`
      **false-greened** on `200 {"data":{}}` while `testorama serve`
      exited `exit status 1` (`bind: address already in use`);
      `testorama serve --config` with `addr = "127.0.0.1:0"` passed
      `migrate`, `doctor`, `waitForServeBanner`, and `/api/v1/health`
      (`200 {"db":"ok",...,"status":"ok"}`).
- [x] 0.3 Item 3 baseline & `-race` probes (`item3-probe-race.log`):
      read `server.Options.IPRatePerMin` (`internal/server/middleware_auth.go`)
      and `auth.MiddlewareConfig.IPRatePerMin` / `auth.DefaultIPPerMin`
      (`600`/min, refill `10.0 req/s`, 720-request cliff `60.0 req/s`).
      Under `-race` on tip `3dba4e62`: old 720-request loop achieved
      `499.80` / `572.39` / `682.67 req/s` (`GOMAXPROCS=4/2/1` idle,
      107–111 `429`s), but dropped to **`48.25` / `48.51 req/s`**
      (`14.92` / `14.84 s`) under `GOMAXPROCS=1` + 8 or 24 local busy
      goroutines, reproducing **`map[401:720]`** (`0` `429`s, matching
      precut-2 shard 1 `33.67 s` / `21.38 req/s`). Under the same
      1-core contention, Shape (a) (`server.Options{IPRatePerMin: 6}` +
      `TrustedProxies: []string{"127.0.0.1/32"}` in the tip probe; task
      3.1 adds `"::1/128"`, `N = 12`, cliff `0.20 req/s`) finished in
      **`255–280 ms`** with **`map[401:6 429:6]`**, `Retry-After: "10"`,
      and bystander IP B `401`/`200`.

## 1. Item 1 — Pre-bind context guard on serve listeners (`internal/commands/full/`)

- [x] 1.1 `internal/commands/full/serve.go`: add `listenTCP(ctx
      context.Context, addr string) (net.Listener, error)` with
      `select { case <-ctx.Done(): return nil, ctx.Err(); default: }`
      before `(*net.ListenConfig).Listen(ctx, "tcp", addr)`. Route all
      three listener bind sites through `listenTCP`: `newTLSListener`,
      the plain HTTP bind in `Serve`, and the `httpRedirectAddr` (`:80`)
      bind in `Serve`. Update the inline comments to reflect the
      guaranteed pre-bind check.
- [x] 1.2 `internal/commands/full/serve_context_test.go`:
      - Update `TestTLSListenerTakesTheServeContext` to retire the
        incidental `localhost:0` leg and pin dead-context refusal
        (`errors.Is(err, context.Canceled)` and `ln == nil`) on
        `127.0.0.1:0` AND an already-occupied loopback address
        (`ln0 := net.Listen("tcp", "127.0.0.1:0")`, passing
        `ln0.Addr().String()` -> must return `context.Canceled`, never
        `EADDRINUSE`, proving `bind(2)` was never reached even under
        UID 0), while keeping the live bind and `srv.Shutdown` close leg.
      - Add `TestListenTCPTakesTheServeContext` pinning dead-context
        refusal on `127.0.0.1:0`, an already-occupied loopback address,
        and `httpRedirectAddr` (`:80`), plus a live `127.0.0.1:0`
        bind/close.
      - Add AST guard `TestServeBindsThroughListenTCP` parsing
        `serve.go` and asserting: (a) every `.Listen(` call sits inside
        `listenTCP` (exact floor = 1); (b) inside `listenTCP`, the
        `ctx.Done()` guard precedes the `.Listen(` call; (c) every
        `listenTCP` call (exact floor = 3) and `newTLSListener` call
        (exact floor = 1) in `serve.go` passes identifier `ctx` as
        arg 0.
- [x] 1.3 Prove Item 1: run `./internal/commands/full` (including
      `TestTLSListenerTakesTheServeContext`,
      `TestListenTCPTakesTheServeContext`,
      `TestServeBindsThroughListenTCP`, `TestTLSListenerRoundTrip`,
      `TestTLSListenerBadCertFails`) at `-count=24` plus a one-time
      2000x concurrent `localhost:0` handoff regression replay
      (0/2000 binds, scratch-only, not committed); prove mutants
      M1a–M1e in `design.md` §5 red and restore each cleanly.

## 2. Item 2 — Atomic `:0` server boots in `cmd/testorama` & `seedStub` 404/UA hardening

- [x] 2.1 `cmd/testorama/e2e_test.go`:
      - Add shared `waitE2EHealth(t, base, authHeader, logs, exited)`
        backed by `wait.For` whose `Quiet` is measured post-banner on
        the quiet box (documented per L3, ceiling `<= 15 s`, never
        widened), peeking `exited` on every tick (`select { case err :=
        <-exited: ...; default: }`, complying with
        `TestE2ECleanupWaitsOnce`) and asserting HTTP 200 with JSON
        `"status":"ok"`.
      - Convert `startE2EServer` to boot `testorama serve --addr
        127.0.0.1:0` with `&syncBuf{}`, read `base :=
        waitForServeBanner(t, &logs, p.exited)`, and verify via
        `waitE2EHealth` (zero `freePort`).
      - Harden `startE2EServerAddr` (used solely by
        `TestE2ECIUploadWatchRetriesDeadServer`) to use `&syncBuf{}` and
        call `waitForServeBanner(t, &logs, p.exited)` BEFORE
        `waitE2EHealth`, so a stolen port fails on child exit with zero
        requests sent to a foreign stub.
      - Add `TestE2ENoFreePortServerBoot` (AST guard across all
        `cmd/testorama/*_test.go` files) inspecting every `*ast.Ident`
        reference to `freePort` (calls and aliases; allowed only in
        `func freePort` and `TestE2ECIUploadWatchRetriesDeadServer`,
        exact floor = 1) AND import-resolved `net.Listen` /
        `net.ListenConfig` uses (allowed only in `freePort` and
        `throttleTUSProxy`, floored 1 each), with its static reach
        stated in the comment (package files only; external helpers not
        traced); add a focused unit pin for `waitE2EHealth` (rejecting
        `200 {"data":{}}` and fast-failing on an exited child).
- [x] 2.2 Convert the remaining five e2e test files under
      `cmd/testorama/*_test.go` off `freePort` onto `127.0.0.1:0` +
      `&syncBuf{}` + `waitForServeBanner` + `waitE2EHealth`:
      - `cmd/testorama/configfile_e2e_test.go`:
        `TestE2EConfigFileCleanBoot` (`127.0.0.1:0` for server 1;
        separate `t.TempDir()` config carrying server 1's still-bound
        address overridden by `TESTORAMA_ADDR=127.0.0.1:0` for server 2,
        asserting `base2 != base`) and `TestE2EConfigExportRoundTrip`
        (`127.0.0.1:0`); remove the old unguarded `waitHealthy`.
      - `cmd/testorama/mcp_e2e_test.go`: `startE2EServerAuthKeys`
        (`127.0.0.1:0`, bearer auth header passed to `waitE2EHealth`).
      - `cmd/testorama/upload_url_e2e_test.go`:
        `startE2EServerWithImports` (`127.0.0.1:0`, `&syncBuf{}`).
      - `cmd/testorama/autodiscovery_e2e_test.go`:
        `TestE2EInitRoundTrip` (`--addr 127.0.0.1:0`, `&syncBuf{}`).
      - `cmd/testorama/tus_e2e_test.go`: `startE2EServerEnvStorage`
        (`127.0.0.1:0`).
- [x] 2.3 `cmd/devtool/seed_scratch_test.go`: change
      `seedStub.unknownRoute` to answer `404 Not Found` (never `200`)
      and record `r.UserAgent()` alongside method + path in
      `s.rec.unknown`; add `TestSeedStubUnknownRouteRefusesWith404AndNamesUA`.
      Do NOT add `GET /api/v1/health` to `seedStub`.
- [x] 2.4 Prove Item 2: run `./cmd/devtool` (`TestSeedScratch...` +
      `TestSeedStubUnknownRouteRefusesWith404AndNamesUA`, `-count=5`),
      full `./cmd/testorama` (including `TestE2ECleanupWaitsOnce`,
      `TestE2EChildEnvIsolationGuard`, `TestE2ENoFreePortServerBoot`),
      and `go test -p 2 -count=3` of `./cmd/devtool` and
      `./cmd/testorama` together (under `scripts/compile-slot.sh`, no
      `-race`); prove mutants M2a–M2e in `design.md` §5 red and restore
      each cleanly.

## 3. Item 3 — Configurable-cap pre-auth hammer (`internal/server/`, `internal/auth/`)

- [x] 3.1 `internal/server/it_auth_fixes_test.go`: rewrite
      `TestIPRateLimitHammerIntegration` (keeping `t.Parallel()`) to
      boot via `server.OpenEnvDB` + `server.NewWithOptions(...,
      server.Options{IPRatePerMin: 6})` with `cfg.TrustedProxies =
      []string{"127.0.0.1/32", "::1/128"}` (the IPv6 loopback added so
      an IPv6-only `httptest.NewServer` fallback never collapses IP A and
      IP B onto one key) and `t.Cleanup(func() { _ = d.Close() })`
      registered before `serveEnv(t, srv)` (obeying
      `TestEnvBootFreshCountReadsZero` and
      `TestEveryTestEnvClosesItsServer`). Send `12` requests with
      unknown token `tor_hammerunknownbutshaped0123456789` from IP A
      (`X-Forwarded-For: 198.51.100.10`), asserting `codes[401] >= 6`,
      `codes[429] > 0`, `codes[401]+codes[429] == 12`, positive-integer
      `Retry-After`, and JSON `error == "rate-limited"` / `message ==
      "per-IP rate limit exceeded"`. Immediately probe IP B
      (`X-Forwarded-For: 198.51.100.20`) with both an unknown token
      (`401`) and `adminToken` (`200`), asserting neither is `429`.
- [x] 3.2 `internal/auth/auth_fixes_test.go`: add
      `TestIPRateLimitDefaultZeroUsesDefaultIPPerMin` constructing
      `NewMiddleware(MiddlewareConfig{Mode: ModeKeys, IPRatePerMin: 0})`
      and verifying at a frozen `time.Time` that `DefaultIPPerMin ==
      600`, IP A is allowed `600` times and denied on the 601st with
      `retryAfter > 0`, and IP B is still allowed at the same instant.
- [x] 3.3 Prove Item 3: run `TestIPRateLimitDefaultZeroUsesDefaultIPPerMin`
      in `./internal/auth` and `TestIPRateLimitHammerIntegration`,
      `TestEveryTestEnvClosesItsServer`, and
      `TestEnvBootFreshCountReadsZero` in `./internal/server` under
      `-race` (pre-compiled once under `scripts/compile-slot.sh`) at
      `GOMAXPROCS=4`, `2`, `1`, and `GOMAXPROCS=1` + 8 local busy
      goroutines (recording timing & `codes` maps); prove mutants
      M3a–M3f in `design.md` §5 red and restore each cleanly.

## 4. Deltas, proofs & gates

- [x] 4.1 Verify deltas on base tip: `python3 build-deltas.py --check
      --root <clone>` exits 0, zero `CHECK FAILED`, `TOTAL lost words: 0`.
- [x] 4.2 Zone & no-pixel proof (A18): `git diff <base>..<tip> -- web/src`
      is EMPTY; only the 11 zoned Go files plus this change's spec files
      changed; zero edits to `web/tests/journey/seed-journey.sh`,
      `web/scripts/demo-seed.sh`, `internal/auth/ratelimit.go`,
      `internal/auth/middleware.go`, or `internal/server/middleware_auth.go`.
- [x] 4.3 Repo gates: `openspec validate fix-test-mechanics-batch-4
      --strict`, `bash scripts/check-vocabulary.sh`, `./devtool typos`,
      and `dev lint` ONCE at the end.
- [x] 4.4 Handoff report: per-item before/after measures, mutant logs,
      complete pathspec list, and Returns (`cmd/testorama-srv/serve.go`,
      `internal/offline/offline.go` + `tui_offline.go`/`report.go`,
      `examples/synthetic/audit/harness.go`,
      `cmd/testorama-srv/startup_test.go`,
      `internal/server/it_mcp_test.go`).

## 5. Code review fix round 1 (3 defects, in-zone, no spec/delta edits)

- [x] 5.1 Defect 1 (`internal/commands/full/serve.go`, `serve_context_test.go`):
      add ownership-guarded `defer` (`if !lnOwned { _ = ln.Close() }`) closing
      `ln` on any early return before `httpSrv.Serve(ln)` takes ownership
      (covering redirect-bind failure including between-window cancel); convert
      `httpRedirectAddr` to package `var` for UID-0-safe testing; add
      `TestServeRedirectBindFailureClosesTLSListener` proving the TLS address
      is immediately rebindable after redirect failure; prove mutant M-fix1 red.
- [x] 5.2 Defect 2 (`cmd/testorama/e2e_test.go`): bound `e2eHealthProbe` via
      `http.NewRequestWithContext` and `e2eHealthTick` clamping each probe to
      `min(remaining, e2eHealthProbeTimeout)` (`2 s` cap, ~2000x the 0.85 ms
      quiet reading; `15 s` ceiling unchanged); add
      `TestWaitE2EHealthStalledEndpointBounded`; prove mutants M-fix2a/M-fix2b red.
- [x] 5.3 Defect 3 (`cmd/testorama/e2e_test.go`): make `serveBannerURL`
      line-oriented over complete `\n`-terminated lines only, anchored on
      `"testorama: serving on "` at line start (LAST complete banner wins);
      add `TestServeBannerURLParsing`; prove mutant M-fix3 red.
