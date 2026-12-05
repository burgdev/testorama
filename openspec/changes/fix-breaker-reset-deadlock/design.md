# Design: the breaker reset's self-deadlock

Read by symbol on `63a2d1c2`; nothing under `internal/` changed to `94f92451`.

## 1. Context

- THE POOL and THE WRITER: as the sibling's design 1. `db.Open`
  (SQLite) sets `write.SetMaxOpenConns(1)` with `_txlock=immediate`.
  `Service.Audit` is a closure over `AuditWriter.Record`, which makes
  one autocommit `InsertAudit` on the write POOL. It is best-effort:
  it returns nothing, logs `audit: write failed action=…` and counts
  the action before the write.
- THE BREAKER (`breaker.go`): in-memory state per `breakKey{org,
  producer}` under `breakerMu`, holding `open`, `consecutive` and
  `lastTripAt`. Its header says it plainly: "the breaker itself is
  machinery state, not a settings row; the AUDIT rows are the
  persistent record". `breakerBlocks(ctx, q, org, producer)` works
  like this. A closed circuit is a map lookup. An open one reads the
  reset row on `q` (`readBreakerResetAt`). When `resetAt > lastTripAt`
  it calls `breakerClose(ctx, org, producer, "manual")`, which sets
  `open=false, consecutive=0` and then calls `breakerAudit`
  (`detector.breaker.reset`, actor `system`, target
  `detector:<producer>@org:<org>`, after `{"path":"manual"}`). Otherwise
  it applies the cooldown.
- THE RESET ROW: an operator writes it through the admin settings API
  (audited there); `WriteBreakerManualReset` writes it for tests. It is
  committed before any probe can read it.

## 2. The paths, by symbol

A call-graph scan over `internal/triage`'s non-test sources (direct
calls, BFS) finds exactly ONE route from a Write Tx to `auditf`
through matching: `breakerBlocks` → `breakerClose` → `breakerAudit` →
`auditf`. With `breakerBlocks` cut, neither holder below reaches
`auditf`.

| the Tx holder (its goroutine) | reaches `classifyAsyncSelection(ctx, tx, …)` through |
| --- | --- |
| `Consumer.processResult` (the poll loop): `BeginTx` on `d.Write`, `matchInput{asyncTypes: true}` | `matchResultTx` → `matchTypeForInput`, and → `ladderResolveTx` |
| `resolveParkUnitTx` (the sweep loop, `parkSweepTick`): `BeginTx` on `d.Write`, `in.asyncTypes = true` | directly, and again through `matchResultTx` when it re-drives |

Every other `matchResultTx` / `matchTypeForInput` caller
(`custom_patterns.go`, `fingerprint_aliases.go`, `defect_merge.go`)
builds its input with `asyncTypes` false, so `classifyAsyncSelection`
returns at its consumer-only arm before the breaker. The probes on
`s.db.Read` (`runFingerprintHooks`, `jsRunPinned`, `jsSeedReady`,
`Preview`, `pluginDetectGroup`) and the trip/auto-reset writer
`breakerRecord` run on producer-call paths with no Write Tx in scope.
So does `resetPluginProducerRecords` (the plugin enable, after the host
accepts). Today these are lawful and they stay so.

## 3. The ruling, applied

The sibling's ruling (proposal, Why) puts audit rows after the commit,
in the same shape, and never lets a failed row undo a write or vanish
silently. Its rows recorded the transaction's own writes, so a
rolled-back save had nothing to record. THIS row records a transition
of in-memory state. The transaction neither writes nor commits that
state, and the reset that justifies it is the operator's
already-committed settings row. So the transition and its row move
TOGETHER, out of the transaction:

- inside the Tx, the reset is only observed;
- once the Tx has ended, the circuit closes and its row is attempted,
  the close and the row as one step.

On the commit path this is "after the commit, where every sibling
audit stands". On a rolled-back path the reset stays true: the
operator's row is committed and the Tx's discarded classification
does not change it. So the apply runs then too, and the transition is
neither lost nor recorded falsely. (The reviewer may rule "commit path
only". The note then waits in memory for the next apply, and nothing
is lost either way. Design 4.3.)

## 4. The mechanism

1. OBSERVE INSIDE. `breakerState` gains `resetSeen int64`. A new
   observing probe, `breakerObserve(ctx, q, org, producer) bool`, does
   what `breakerBlocks` does today with one difference: on
   `resetAt > lastTripAt` it sets `st.resetSeen = max(st.resetSeen,
   resetAt)` under `breakerMu` and answers false. It does not close or
   audit, and its only I/O is the read on `q`. `classifyAsyncSelection`'s
   arm (4) calls `breakerObserve`. Later probes inside the same Tx
   re-read the row and answer false again; the answers are unchanged.
2. APPLY OUTSIDE. `breakerApplyResets(ctx)` locks `breakerMu`. Each
   circuit with `resetSeen > 0` is handled by a compare-and-set:
   `open && resetSeen > lastTripAt` closes it (`open=false,
   consecutive=0`) and collects its key. In every case `resetSeen`
   returns to 0, so a circuit that re-tripped since (`lastTripAt`
   refreshed past the reset) stays open with no row. Then it unlocks.
   For each collected key, in sorted order, it writes the row through
   `breakerAudit` with the shape of section 1 and `path: "manual"`, on
   the caller's `ctx`.
   The apply is GLOBAL: it closes every noted circuit, whichever Tx noted it, so one caller's apply may write the row for a note that another goroutine's still-open Tx made. That is lawful: the applier holds no Tx of its own (on SQLite its row waits for the pool; on Postgres it may commit first), and the close rests on the operator's committed row.
3. THE HOLDERS. `Consumer.processResult` and `resolveParkUnitTx` run
   `breakerApplyResets(ctx)` once their Tx has ended, on EVERY return
   path: the commit, the early commits (the 24 h reap, the pruned
   result) and every error return. Their connection is back in the
   pool by then. (A defer registered before the rollback defer runs
   after it.) The Tx's own writes and their order are untouched.
4. THE TX-FREE PROBES. `breakerBlocks` keeps its signature and its
   callers. It becomes `breakerObserve` followed by `breakerApplyResets`,
   so these paths still close and audit at once, through the same
   compare-and-set. Two probes that observe one reset write ONE row
   (today `breakerClose` closes unconditionally and both can audit).
   `breakerClose` stays for `resetPluginProducerRecords` (the
   plugin-enable path, `path: "plugin-enable"`), unchanged.
5. WHAT DOES NOT MOVE: `readBreakerResetAt`, the cooldown, the
   half-open probe, `breakerRecord`'s trip and auto-reset rows, every
   classification answer, and the hook's signature.

## 5. The failure law: which rows are lost, and how it is seen

- The apply returns nothing, and the Tx has ended before the first
  row is attempted. No audit outcome can change the event's result,
  the park's resolution or the cursor.
- A failed row is logged by `AuditWriter.Record` (`audit: write
  failed`, with the action named) and counted as every sibling's.
  There is no retry, as with every sibling.
- THE ROW LOST is exactly the failed `detector.breaker.reset` row. The
  CLOSE STANDS: the circuit is closed in memory and the operator's
  settings row (audited by the settings surface) still records the
  reset. The loss is loud and never silent. A crash between the Tx's
  end and the apply loses the note and the row. Memory is gone with
  the process, so the circuit restarts closed, as every breaker does
  at boot. Nothing records a close that did not happen.
- THE WINDOW (accepted): a failing batch recorded between a Tx's observe and its apply re-trips the open circuit (`lastTripAt` passes the reset), so the compare-and-set leaves it open and writes no manual row. The cooldown and the auto reset still recover it, and a later reset closes it. Today's probe-ordered race is the same; the Tx only widens it.

## 6. The pins and their mutants

| pin | what it pins | the mutant that reds it |
| --- | --- | --- |
| W | THE WITNESS, two legs on the env's real SQLite pools, the REAL `AuditWriter` bound to `d.Write` as the hook, precondition `d.Write.Stats().MaxOpenConnections == 1`, an async primary (`plugin:counted` over `tripHook`), the circuit tripped, the reset row written after the trip. Leg 1: `Consumer.processResult` on one failed result. Leg 2: `resolveParkUnit` on a parked one. Each returns nil, the circuit reads closed, and EXACTLY ONE `detector.breaker.reset` row (`path: manual`) is in `audit_log`, read on the Read pool | M1, the close and audit put back inside the Tx (arm (4) calls the old `breakerBlocks` body): the leg hangs in `(*DB).conn` under `InsertAudit`, RED BY THE ALARM. M2, one holder's apply removed: that leg finds zero rows, RED |
| P2 | a FAKE hook which, when `detector.breaker.reset` fires, records `d.Write.Stats().InUse == 0` and whether the Tx's own write is already visible on the Read pool (leg 1: the result's park row; leg 2: the park's `attempts` bump or its resolution). Both must be true, for both holders | M1: the hook fires inside the Tx (`InUse == 1`, row not yet visible), RED in milliseconds with no hang |
| P3 | a SOURCE SCAN (go/parser, non-test files, direct calls, BFS): no path from `classifyAsyncSelection` reaches `auditf`, `breakerAudit`, `breakerClose` or `breakerApplyResets`; and `Consumer.processResult` and `resolveParkUnitTx` each call `breakerApplyResets` | M1: RED in about a second, before any database opens. M2: RED |
| P4 | ONE RESET, ONE ROW, three legs: (a) observe in a Tx, a Tx-free `breakerBlocks` closes and audits, then the holder's apply: exactly one manual row; (b) observe in a Tx, then a successful probe batch closes the circuit (`breakerRecord`, its auto row), then the holder's apply: the auto row and NO manual row; (c) observe in a Tx, then a failure re-trips (`lastTripAt` past the reset), then the apply: zero manual rows, the circuit open | M3, the apply's test `open && resetSeen > lastTripAt` dropped (it closes and audits every noted circuit): (b) writes a manual row, RED; (c) closes a fresh trip, RED. Leg (a) is the oracle of clear-on-apply and holds under M3 |
| P5 | THE FAILURE LAW: the real `AuditWriter` over a CLOSED pool as the hook. Leg 1 still returns nil, its Tx's rows committed, the circuit closed, and the log (via `slog.SetDefault`) carries `audit: write failed` naming `detector.breaker.reset` | M4, `Record`'s log line removed (in `internal/auth`, in the lane's clone only, reverted): RED |

- W RUNS FOCUSED UNDER A SHORT ALARM: `just dev test
  'TestBreakerResetOutsideTheTx' './internal/triage -timeout=60s'`.
  The flag rides the package argument and wins over the recipe's 20 m,
  as the sibling's P1. The implementer records the green time. The
  alarm must stay ten times that, or the alarm is raised to keep the
  ratio and the reason is named. Under M1 the dump names the stack.
- P3 EXTENDS THE SIBLING'S P5 (an order rule within one function,
  blind to this transitive route) in this change's own file.
- The existing breaker tests stay green unchanged:
  `TestBreakerTripResetAudit` (its manual reset probes on `e.d.Read`
  and still closes and audits at once), the park classifier tests and
  the plugin-reset tests. They are the regression oracle for 4.4 and
  4.5. The implementer runs every mutant once, reverted; the reviewers
  re-run the risky ones (A9).
- W and P2 drive `Consumer.processResult` and `resolveParkUnit` directly, never `pollOnce` or `parkSweepTick`: their Tx-free probes (the typed pre-pass, the plugin re-ask) can close the circuit before the Tx and would mask M1 and M2.

## 7. Postgres: latent, fixed by the same move

`openPostgres` gives the write pool 8 connections, and two goroutines
hold a Write Tx on this path (the consumer's poll loop and its sweep
loop, `Consumer.Start`). So the audit takes a third connection and
nothing deadlocks. The ORDER differs from SQLite's: the row commits
before the Tx does. That is not a false record here, because the close
happens in memory either way. The move makes the order the same on
both dialects. Not pinned on Postgres: the mechanism is
dialect-independent and W is the pin.

## 8. Rejected, with the reading

- THE AUDIT THROUGH THE TX: the row would roll back with an event that
  failed, while the close stood in memory. That is a silent loss, and
  a failing audit would fail the event.
- CLOSE INSIDE, ROW AFTER (only the row deferred): the row would be
  separated from the transition it records. It also keeps today's
  unconditional close, so two observers write two rows.
- NO CLOSE ON THE TX PATH (leave it to the next Tx-free probe): the
  sweep may be the only prober of a quiet producer, so the row would
  arrive late or never.
- A WIDER WRITE POOL or A TIMEOUT on the consumer's context: as the
  sibling's design 8.
- AN ASYNC EMITTER: rows lost at shutdown, no order.

## 9. The zones (one owner: the one lane)

- Z1, product code, `internal/triage`: `breaker.go`, `park.go`
  (`classifyAsyncSelection`'s arm (4), `resolveParkUnitTx`) and
  `consumer.go` (`Consumer.processResult`).
- Z2, the pins: `internal/triage/breaker_tx_audit_test.go` (new; W,
  P2 to P5).
- Z3, the docs: `docs-site/docs/guides/js-detectors.md`, one sentence
  in the manual-reset paragraph.
- UNTOUCHED: `internal/server/**`, `internal/auth/**`,
  `internal/db/**`, `cmd/**`, `web/**` and the migrations. Also
  untouched: the sibling `fix-pattern-save-deadlock`'s four files and
  test file, and `fix-server-battery-bound`'s zone.

## 10. Risks, open questions, migration

- [The apply runs once per event] → a lock and a map walk, small next
  to the event's Tx. [The rollback-path apply] → section 3, open for
  the reviewer's ruling; either answer is lawful.
- Migration: none. A revert restores the deadlock, and no data moves.
