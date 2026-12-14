# Tasks — fix-notify-router-pass-serialize

Section 0 records the spec lane's measures on base `dce577be` (clone
`~/.tmp-ci/notify-pass-spec`, logs `~/.tmp-ci/notify-pass-spec-logs/`).
Sections 1 to 3 open ONLY after spec approval. Always export
`TMPDIR="$HOME/.tmp-ci"`, run focused Go tests through `./devtool test`
(which wraps `scripts/compile-slot.sh`, `GOFLAGS=-p=4 GOMAXPROCS=4`, and
`-race`), keep edits strictly inside the 2-file zone map (`internal/notify/router.go` and
`internal/notify/router_serialize_test.go`; zero edits under
`internal/server/routes_notify.go`, zero edits under `web/src/`, zero
schema migrations), and use deterministic synchronization without
retries, skips, or widened deadlines.

## 0. Measure & Spec (done on base `dce577be`)

- [x] 0.1 Audit `internal/notify/router.go` (`Pass`, `FlushPerRun`,
      `FlushHeld`, `FlushDaily`, `Run`, `routeEvent`, `flushBatches`,
      `flushBatch`, `allow`, `deliver`) and
      `internal/server/routes_notify.go` (`ensureNotifyJobs`,
      `NotifyRouter`, `pluginEventDeliverer`, `dispatcherFor`,
      `refuseUnavailable`), plus `(*db.DB).ClaimJob`,
      `(*auth.AuditWriter).Record`, `(*Server).notifyVisibility`, and
      `live.EmitAlarm`: confirmed `passMu` must serialize `Pass`,
      `FlushPerRun`, `FlushHeld`, and `FlushDaily`; confirmed `Pass`
      currently calls `FlushPerRun`/`FlushHeld` (must switch to unlocked
      `flushBatches` to prevent self-deadlock); confirmed no re-entrancy
      or lock-order cycle through `r.store`, `r.deliverer`, `r.audit`,
      or `r.Visible`.
- [x] 0.2 Run deterministic barrier scratch probe
      (`probe-concurrent-pass.log`, `-race`, removed before commit):
      proved 5/5 (`100%`) `Pass` vs `Pass` double-delivery and
      double-audit (`maxInFlight=2`, `deliverCalls=2`, `auditSent=2`,
      `auditSkipped=2`), plus `FlushDaily` vs `FlushDaily` (`2`),
      `Pass` vs `FlushDaily` (`maxInFlight=2`), `FlushPerRun` vs
      `FlushPerRun` (`2`), and `FlushHeld` vs `FlushHeld` (`2`);
      confirmed `TestJSDetectorContractIT/lifecycle` passes alone
      (`probe-js-detector-lifecycle-alone.log`, `0.44s`).
- [x] 0.3 Assemble `specs/integrations/spec.md` delta via rooted
      `~/.tmp-ci/notify-pass-spec-logs/build-deltas.py` (`--check
      --root` verified fail-before-write and pass-after-write, `0` lost
      words; `server-ops/spec.md` inspected, no delta owed), validate
      strict, vocabulary, org-scope, `./devtool typos`, and A4
      (`design.md <= 80` lines, zero `:line` citations).

## 1. Product fix (`internal/notify/router.go`)

- [x] 1.1 Add unexported `passMu sync.Mutex` to `notify.Router` in
      `internal/notify/router.go` with a doc comment explaining
      in-process pass/flush serialization and the non-reentrant callback
      contract.
- [x] 1.2 Guard exported `(*Router).Pass`, `(*Router).FlushPerRun`,
      `(*Router).FlushHeld`, and `(*Router).FlushDaily` with
      `r.passMu.Lock(); defer r.passMu.Unlock()`.
- [x] 1.3 Inside `(*Router).Pass`, replace `r.FlushPerRun(ctx)` and
      `r.FlushHeld(ctx)` with unlocked `r.flushBatches(ctx,
      DigestPerRun)` and `r.flushBatches(ctx, bucketHeld)` so `Pass`
      never self-deadlocks; verify `(*Router).Run` still calls
      `r.Pass(ctx)` without holding `passMu`.

## 2. Concurrency & deadlock-freedom pins (`internal/notify/router_serialize_test.go`)

- [x] 2.1 Add `internal/notify/router_serialize_test.go` implementing
      parallel-safe pins (P1, P3, and P4 use the non-deadlocking
      holder-gate handshake: Goroutine 1 pauses inside `Deliver` holding
      `passMu`, starts Goroutine 2, and releases only once Goroutine 2
      either enters `Deliver` or is observed parked on `passMu` under a
      bounded safety ceiling — zero sleeps on passing runs, deterministic
      overlap on mutants):
      - P1: concurrent `Pass` vs `Pass` on one
        `detector.generation.activated` event (1 visible + 1 invisible
        sub) with holder-gate `Deliver` barrier and unsynchronized hit
        counter under `-race` (`maxInFlight == 1`, `deliverCalls == 1`,
        `AuditSent == 1`, `AuditSkipped == 1`, cursor advanced,
        follow-up `Pass` delivers `0`).
      - P2: `Pass` with both a due `DigestPerRun` batch and a due
        `bucketHeld` batch finishes within a bounded deadline (`5s`),
        delivers both once, and deletes digest rows without
        self-deadlock.
      - P3: concurrent `Pass` vs `FlushDaily` (both entry orders) and
        concurrent `FlushDaily` vs `FlushDaily` with holder-gate
        `Deliver` barrier and unsynchronized `-race` counter
        (`maxInFlight == 1`, single delivery per due batch, rows
        deleted).
      - P4: concurrent `FlushPerRun` vs `FlushPerRun` (and `Pass` vs
        `FlushPerRun`, both entry orders) plus concurrent `FlushHeld` vs
        `FlushHeld` (and `Pass` vs `FlushHeld`, both entry orders) with
        holder-gate `Deliver` barrier and unsynchronized `-race` counter
        (`maxInFlight == 1`, single delivery per due batch, rows
        deleted).
      - P5 (unit): transport error in `Pass` and `FlushDaily` releases
        `passMu` so a follow-up retry completes within bounded deadline
        and delivers once.

## 3. Mutation verification & lane gates

- [x] 3.1 Verify every named mutant (`M1`, `M2`, `M3`, `M4a`, `M4b`,
      `M5`) deterministically (`100%`) reds its pin in scratch edits
      under `-race` and restore clean source.
- [x] 3.2 Run focused tests through `./devtool test` (compile-slot +
      `GOFLAGS=-p=4 GOMAXPROCS=4` + `-race`):
      - `./devtool test '.' './internal/notify'`
      - `./devtool test '^TestJSDetectorContractIT$/^lifecycle$' './internal/server -count=10'`
      - `./devtool test '^(TestVisibilityNotifyDeliveryIT|TestNotifyMachineAudienceDeliveryBoundary|TestNotifyRunLessUserBoundary)$' './internal/server'`
      - `bash scripts/check-org-scope.sh`,
        `bash scripts/check-vocabulary.sh`, `./devtool typos`, and
        `./devtool lint` once at the end; confirm empty diff under
        `internal/server/routes_notify.go`, `web/src/`, and
        `internal/db/migrations/`.
