# Proposal: fix-notify-router-pass-serialize

<change type="fix-product" scope="notify, router, concurrency, tests">Serialize in-process notification router passes and digest flushes</change>

## Why

During `precut9` on `dce577be` (`~/.tmp-ci/server-shard-3.log`),
`TestJSDetectorContractIT/lifecycle` (`internal/server/it_detectors_test.go`)
failed with duplicate routing audit rows for a single
`detector.generation.activated` event:

- owner's subscription recorded `2` routing rows (`want 1`, refused — no
  channel plugin runs in that environment);
- developer's subscription recorded `2` visibility skips (`want 1 — a
  content role is not the audience`).

**Root cause & audit (base `dce577be`, clone `~/.tmp-ci/notify-pass-spec`,
logs `~/.tmp-ci/notify-pass-spec-logs/`)**:

- `(*notifyPlane).ensureNotifyJobs` (`internal/server/routes_notify.go`)
  registers two jobs on `ops.Registry` on the first subscription create:
  `notify.route` (`Interval: 2s, RunOnStart: true`) calling
  `n.router.Pass(ctx)`, and `notify.digest.daily` (`Interval: 1h`)
  calling `n.router.FlushDaily(ctx)`. Meanwhile, three integration tests
  (`it_detectors_test.go`, `it_notify_isolation_test.go`,
  `it_visibility_test.go`) and embedders invoke
  `(*Server).NotifyRouter().Pass(...)` directly on the same
  `*notify.Router` instance.
- Across worker processes, `(*db.DB).ClaimJob` (`internal/db/jobs.go`)
  serializes each named job via DB lease (`jobs.lease_until <= ? OR
  jobs.owner = excluded.owner`), which explicitly permits same-owner
  reclaim and uses separate lease rows for `notify.route` vs
  `notify.digest.daily`. Within one process, `notify.Router`
  (`internal/notify/router.go`) holds NO mutex.
- Consequently, concurrent `(*Router).Pass` calls read the same cursor
  (`(*Store).Cursor`), tail the same events (`(*Store).Tail`), and
  double-route, double-deliver, and double-audit every event before
  either writes `(*Store).SetCursor`. Likewise, concurrent
  `FlushDaily`, `FlushPerRun`, and `FlushHeld` calls (or `FlushDaily`
  overlapping `Pass`) read the same due `notify_digest` rows before
  `DeleteDigestRows` and double-deliver/double-audit digest batches.
- **Deterministic measure (`probe-concurrent-pass.log`, `-race`,
  base `dce577be`)**:
  - `Pass` vs `Pass` (`detector.generation.activated`, 1 visible owner
    sub + 1 invisible dev sub, 2-party `Deliver` barrier): **5/5
    (`100%`)** overlapped (`maxInFlight=2`, `deliverCalls=2`,
    `auditSent=2`, `auditSkipped=2`, reproducing the exact `precut9`
    counts).
  - `FlushDaily` vs `FlushDaily`: `barrierHit=true`, `maxInFlight=2`,
    `deliverCalls=2`, `auditRows=2`.
  - `Pass` vs `FlushDaily`: `barrierHit=true`, `maxInFlight=2`,
    `deliverCalls=2` (overlapping inside `Deliver`).
  - `FlushPerRun` vs `FlushPerRun` and `FlushHeld` vs `FlushHeld`: both
    `barrierHit=true`, `maxInFlight=2`, `deliverCalls=2`, `auditRows=2`.
  - `TestJSDetectorContractIT/lifecycle` alone
    (`probe-js-detector-lifecycle-alone.log`): **PASS** (`0.44s`),
    confirming the `precut9` failure was timing-exposed concurrency
    overlap under shard load.
- **Deadlock & re-entrancy audit**:
  - `(*Router).Pass` currently invokes exported `r.FlushPerRun(ctx)` and
    `r.FlushHeld(ctx)`. Locking `passMu` on `Pass`, `FlushPerRun`,
    `FlushHeld`, and `FlushDaily` without keeping internal flush helpers
    unlocked would self-deadlock immediately; `Pass` must call unlocked
    `r.flushBatches(ctx, DigestPerRun)` and
    `r.flushBatches(ctx, bucketHeld)` while holding `passMu`.
  - `r.store` (`*notify.Store`), `r.deliverer` (`pluginEventDeliverer`
    in `internal/server/routes_notify.go`), `r.audit`
    (`(*auth.AuditWriter).Record`), and `r.Visible`
    (`(*Server).notifyVisibility`) never re-enter `notify.Router` and
    have no lock-order cycle with `passMu` (`live.EmitAlarm` writes
    `notify.channel_unavailable`, outside `SubscribableEvents`; HTTP
    handlers never call `Router` methods; `ensureNotifyJobs` spawns job
    loops asynchronously).
- **Ruling — PRODUCT**: In-process pass/flush serialization belongs in
  `notify.Router` (`internal/notify/router.go`). `internal/server/routes_notify.go`
  needs zero code changes; zero `web/src/` changes (A18: code review
  alone); zero schema migrations.

## Owner Requirements Table

| # | Dispatch ask | Absorption |
|---|---|---|
| 1 | Audit `internal/notify/router.go` (`Pass`, `FlushPerRun`, `FlushHeld`, `FlushDaily`, `Run`, `routeEvent`) and `internal/server/routes_notify.go` for `passMu` scope, self-deadlock, and `r.store`/`r.deliverer` re-entrancy | Audited in full: serialize exported `Pass`, `FlushPerRun`, `FlushHeld`, and `FlushDaily` with `passMu`; keep `flushBatches` unlocked so `Pass` never self-deadlocks; verified `store`, `deliverer`, `audit`, and `Visible` cannot re-enter `Router`. |
| 2 | Deterministically prove concurrent `Pass` double-deliver/double-audit today and confirm `TestJSDetectorContractIT/lifecycle` passes alone | Measured in `probe-concurrent-pass.log` (5/5 `Pass` vs `Pass`, plus `FlushDaily`/`FlushPerRun`/`FlushHeld` overlap) and `probe-js-detector-lifecycle-alone.log` (PASS in 0.44s). |
| 3 | Author change spec + owed MODIFIED delta via rooted `build-deltas.py` (`--check --root` exit 0, `0` lost words), concrete pins + mutants, zero `web/src/` diff, zero migrations | Delta assembled on `openspec/specs/integrations/spec.md` (`Notification router over the canonical outbox`; `server-ops/spec.md` inspected, no delta owed); pins P1–P5 and mutants M1–M5 in `design.md`. |

## What Changes

- **Product (`internal/notify/router.go`)**:
  - Add unexported `passMu sync.Mutex` to `notify.Router`.
  - Serialize exported `(*Router).Pass`, `(*Router).FlushPerRun`,
    `(*Router).FlushHeld`, and `(*Router).FlushDaily` with
    `r.passMu.Lock(); defer r.passMu.Unlock()`.
  - Have `(*Router).Pass` invoke unlocked `r.flushBatches(ctx,
    DigestPerRun)` and `r.flushBatches(ctx, bucketHeld)` directly so
    internal flushes never self-deadlock; keep `(*Router).Run` calling
    `r.Pass(ctx)` without holding `passMu`.
- **Tests (`internal/notify/router_serialize_test.go`)**:
  - Add parallel-safe concurrency, barrier, `-race`, and
    deadlock-freedom pins P1–P5 covering `Pass` vs `Pass`, internal
    per-run/held flush deadlock freedom, `FlushDaily` vs `Pass` and
    `FlushDaily` vs `FlushDaily`, `FlushPerRun`/`FlushHeld` concurrent
    flushes, and transport-error unlock recovery.
- **Spec delta
  (`openspec/changes/fix-notify-router-pass-serialize/specs/integrations/spec.md`)**:
  - Modifies `### Requirement: Notification router over the canonical
    outbox` (`openspec/specs/integrations/spec.md`) to require
    in-process serialization across `Pass`, `FlushPerRun`, `FlushHeld`,
    and `FlushDaily` without self-deadlock or duplicate routing/audit.

## Impact

- **Zone (2 files, disjoint; ZERO `web/src/` diff; ZERO migrations; ZERO
  edits to `internal/server/routes_notify.go`)**:
  `internal/notify/router.go`,
  `internal/notify/router_serialize_test.go` (new).
- **Compatibility**: Public method signatures, outbox cursor semantics,
  at-least-once transport retry contract, DB schema, and HTTP/plugin
  contracts stay unchanged.
