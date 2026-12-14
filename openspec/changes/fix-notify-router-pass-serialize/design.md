# Design — fix-notify-router-pass-serialize

Measured on base `dce577be` (`~/.tmp-ci/notify-pass-spec-logs/`). Zero edits
under `web/src` (A18: code review alone) and zero migrations. Code cited by
symbol only (A4).

## 1. Measure, Root Cause & Deadlock Audit

- **Failure & deterministic measure**: In `precut9` (`server-shard-3.log`),
  `TestJSDetectorContractIT/lifecycle` (`internal/server/it_detectors_test.go`)
  recorded 2 routing rows for owner (want 1) and 2 visibility skips for dev
  (want 1); alone it passed (`probe-js-detector-lifecycle-alone.log`).
  Scratch barrier probe on `dce577be` (`probe-concurrent-pass.log`, `-race`)
  proved 100% deterministic overlap today: `Pass` vs `Pass` 5/5 (`maxInFlight=2`,
  `deliverCalls=2`, `auditSent=2`, `auditSkipped=2`), `FlushDaily` vs
  `FlushDaily` (`deliverCalls=2`), `Pass` vs `FlushDaily` (`maxInFlight=2`),
  `FlushPerRun` vs `FlushPerRun` (`deliverCalls=2`), and `FlushHeld` vs
  `FlushHeld` (`deliverCalls=2`).
- **Root cause (PRODUCT)**: `(*notifyPlane).ensureNotifyJobs`
  (`internal/server/routes_notify.go`) registers `notify.route` (`RunOnStart`,
  calling `(*Router).Pass`) and `notify.digest.daily` (calling
  `(*Router).FlushDaily`) on `ops.Registry`, while integration tests and
  embedders call `(*Server).NotifyRouter().Pass` directly. `(*db.DB).ClaimJob`
  isolates distinct worker processes by owner ID (`jobs.owner = excluded.owner`
  permits same-owner reclaim, and the two jobs hold distinct lease rows).
  `notify.Router` (`internal/notify/router.go`) has no in-process mutex, so
  overlapping callers read the same cursor or digest rows before either
  advances the cursor or deletes flushed rows.
- **Deadlock & re-entrancy audit**:
  - `(*Router).Pass` currently invokes exported `r.FlushPerRun` and
    `r.FlushHeld`; locking `passMu` on all four exported methods without
    calling unlocked internal helpers from `Pass` would self-deadlock under
    Go's non-reentrant `sync.Mutex`.
  - `r.store` (`*notify.Store`), `r.deliverer` (`pluginEventDeliverer`),
    `r.audit` (`(*auth.AuditWriter).Record`), and `r.Visible`
    (`(*Server).notifyVisibility`) hold no reference to `Router`, never
    invoke `Router` methods, and have no lock-order cycle with `passMu`
    (`live.EmitAlarm` emits `notify.channel_unavailable`, outside
    `SubscribableEvents`; `(*notifyPlane).ensureNotifyJobs` starts job loops
    asynchronously). `routes_notify.go` needs zero edits.

## 2. Fix Shape (`internal/notify/router.go`)

- Add unexported `passMu sync.Mutex` to `notify.Router`, documenting that
  in-process pass/flush entrypoints serialize on it and that injected
  callbacks (`Deliverer`, `AuditFunc`, `VisibilityFunc`, `Now`) must not
  re-enter `Router`'s pass/flush methods.
- Acquire `r.passMu.Lock(); defer r.passMu.Unlock()` at the top of the four
  exported pass/flush entrypoints ONLY: `(*Router).Pass`,
  `(*Router).FlushPerRun`, `(*Router).FlushHeld`, and `(*Router).FlushDaily`.
- Inside `(*Router).Pass`, replace calls to `r.FlushPerRun(ctx)` and
  `r.FlushHeld(ctx)` with unlocked `r.flushBatches(ctx, DigestPerRun)` and
  `r.flushBatches(ctx, bucketHeld)` (leaving `flushBatches`, `flushBatch`,
  `routeEvent`, `allow`, `deliver`, `dayStart`, and `inQuiet` unlocked
  internal helpers). `(*Router).Run` keeps calling `r.Pass(ctx)` without
  holding `passMu`. `defer r.passMu.Unlock()` guarantees release on every
  error return (cursor/tail/transport hold).
- Plain `sync.Mutex` (no `ctx`-selectable semaphore or pre-lock `ctx.Err()` fast-path): `passMu` stays zero-value safe and matches `notifyPlane.mu`/`ops.Registry.mu`; every locked entrypoint immediately passes `ctx` to its first `r.store.*(ctx)` query (`database/sql` short-circuits on cancelled `ctx` with zero routing/cursor mutation), `Server.Close` cancels `jobsCtx` for holder and waiter together, and no HTTP handler calls `Router` pass/flush methods.
- Main-spec delta: `MODIFIED` on `openspec/specs/integrations/spec.md`
  (`Notification router over the canonical outbox`); `server-ops/spec.md`
  inspected and owes no delta.

## 3. Acceptance — Pins & Named Mutants (Zone: 2 files)

Concurrent pins (P1, P3, P4) use a non-deadlocking holder-gate handshake (Goroutine 1 pauses inside `Deliver` holding `passMu`, starts Goroutine 2, and releases only once Goroutine 2 either enters `Deliver` — mutant overlap, 100% load-independent — or is observed parked on `passMu` under a bounded safety ceiling) so passing runs finish fast with zero sleeps and mutants `M1`/`M3`/`M4a`/`M4b` overlap deterministically.

| Pin | Behaviour verified (`internal/notify/router_serialize_test.go`, parallel-safe) | Named mutant (must red 100%) |
|---|---|---|
| P1 | Concurrent `Pass` vs `Pass` on 1 `detector.generation.activated` event (1 visible sub + 1 invisible sub) with holder-gate `Deliver` barrier + unsynchronized hit counter under `-race`: `maxInFlight == 1`, `deliverCalls == 1`, `AuditSent == 1`, `AuditSkipped == 1`, cursor advances, follow-up `Pass` delivers 0 | `M1`: remove `passMu` lock from `(*Router).Pass` (barrier overlap `maxInFlight == 2`, double delivery/audit, `-race` hit) |
| P2 | `Pass` with both a due `DigestPerRun` batch and a due `bucketHeld` batch finishes within bounded deadline, delivers both once, and deletes digest rows without self-deadlock | `M2`: call locking `r.FlushPerRun` or `r.FlushHeld` from inside `(*Router).Pass` (immediate self-deadlock, fails bounded deadline) |
| P3 | (a) Concurrent `Pass` (immediate event) and `FlushDaily` (due prior-day daily batch) in both entry orders with holder-gate `Deliver` barrier + unsynchronized `-race` counter: `maxInFlight == 1`, both deliver once; (b) concurrent `FlushDaily` vs `FlushDaily`: `maxInFlight == 1`, `deliverCalls == 1`, `AuditSent == 1`, rows deleted | `M3`: remove `passMu` lock from `(*Router).FlushDaily` (`Pass` vs `FlushDaily` overlaps + `FlushDaily` vs `FlushDaily` double-delivers, `-race` hit) |
| P4 | Concurrent `FlushPerRun` vs `FlushPerRun` (and `Pass` vs `FlushPerRun`, both entry orders) on a due per-run batch, and concurrent `FlushHeld` vs `FlushHeld` (and `Pass` vs `FlushHeld`, both entry orders) on a due held batch, with holder-gate `Deliver` barrier + unsynchronized `-race` counter: `maxInFlight == 1`, `deliverCalls == 1`, `AuditSent == 1`, rows deleted | `M4a`: drop `passMu` from `(*Router).FlushPerRun`; `M4b`: drop `passMu` from `(*Router).FlushHeld` (each double-delivers + `-race` hit) |
| P5 | Transport error in `Pass` and `FlushDaily` releases `passMu` so the retry call succeeds within bounded deadline; server ITs (`TestJSDetectorContractIT/lifecycle` `-count=10`, `TestVisibilityNotifyDeliveryIT`, `TestNotifyMachineAudienceDeliveryBoundary`, `TestNotifyRunLessUserBoundary`) pass under `-race` | `M5`: unlock `passMu` only on nil-error return instead of `defer` (post-error retry deadlocks within bounded deadline) |
