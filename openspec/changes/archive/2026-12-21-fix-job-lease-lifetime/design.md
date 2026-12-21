# Design: fix-job-lease-lifetime

THE LAWS THIS DESIGN KEEPS: A4 (behaviour and acceptance; code by symbol;
test mechanics the implementer's); A16 (one class, one change); A17 (one
committed-tree check per train); hard rule 4 (no migration here: no
column moves). The pins are in §7, the decisions in §8, the zone in §9.

## 1. The lease as it stands

THE WRITERS. `(*db.DB).ClaimJob` (`internal/db/jobs.go`) inserts the row
or takes it over in ONE statement: `INSERT INTO jobs (…) VALUES (…) ON
CONFLICT (name) DO UPDATE SET owner = excluded.owner, lease_until =
excluded.lease_until, … WHERE jobs.lease_until <= ? OR jobs.owner =
excluded.owner` — a claim succeeds only when the row's lease is past
`now − margin` or already the claimant's; `RowsAffected == 0` is a
skipped tick. `(*db.DB).HeartbeatJob` renews: `UPDATE jobs SET
lease_until = ?, heartbeat_at = ? WHERE name = ? AND owner = ? AND
lease_until > 0` — false when the row names another owner. `ReleaseJob`
zeroes the stamp, owner-guarded. Both writers take `now time.Time` and
derive the stamp from it BEFORE the statement runs.

THE CALLER. `(*Registry).RunOnce` (`internal/ops/jobs.go`) samples
`r.now()` at each call (`ClaimJob`, `HeartbeatJob`), runs the job under
`runCtx` (a child of ITS context) with a heartbeat goroutine at
`beat = LeaseTTL/3` (a renewal that reports false logs `job lease lost —
aborting run` and `cancel()`s the run), then makes three closing writes
on ITS context: `FinishJob` (observability), `ReleaseJob` (the protocol),
`recordRun` (the event and the audit row, best-effort by contract).

THE LOOPS. `Start` runs a goroutine per interval job on the serve's
context; `EnsureJob` gives a dynamic job `jctx, cancel :=
context.WithCancel(ctx)` and a goroutine on `jctx`; `RemoveJob` cancels
`jctx`, unregisters the job and returns — nothing waits for the run.

THE POOL. `openSQLite` (`internal/db/db.go`) builds two LAZY pools
(`sql.Open` opens nothing): the write pool `SetMaxOpenConns(1)` with
`_txlock=immediate` and the lock-taking `auto_vacuum(INCREMENTAL)` pragma
in its DSN; the first statement through it pays the connection's open
(its pragmas, its journal mode) and any lock wait (`busy_timeout`, 30 s).
`openPostgres` pings the write pool once; a connection closed idle
reopens lazily inside the next `Begin`. The ops tests' `openOpsDB` opens a
template copy through `db.Open` with no Migrate — the first write through
the pool IS the first claim.

## 2. Fact 1 — the stamp does not move while the write waits

A lease is born expired whenever the write's WAITS exceed the TTL: the
pool's lazy first connection (measured 1.308 s once in 20 under `-race`;
88–152 ms in 200 runs; 40–122 ms in this pass's 60), or the write lock
held by another process (`job run` on cron beside the server — the
reason `busy_timeout` was raised). The stamp is the call's; the commit
lands later; between them the TTL may pass. A renewal has the same order:
a holder whose renewal waits past the TTL stamps its own lease dead, and
the next challenger's tick takes it lawfully.

WHAT THE READER SEES (the brief's ask): a job claimed and at once stolen
— the challenger's run begins while the first run is in flight, begun on
a lease that was gone at its commit; the first run ends at its first
heartbeat (`WARN job lease lost — aborting run`), a beat later. In a
test with two registries: both counters at 1 after the warning — CI's
two lines in CI's order, with this fact as a REPRODUCED source and the
stalled heartbeat as the recorded one.

THE RESIDUAL THE RULING ACCEPTS: between the clock's reading and the
commit remain the statement's execution and the commit itself — on
SQLite microseconds to milliseconds once the write lock is held (the
probe measured ≈50 ms of a 1.2 s TTL under `-race`); on Postgres the
INSERT's wait on a concurrent claimant's uncommitted row (one statement's
duration). No shape short of a clock inside the database closes that,
and a database clock is neither portable (hard rule 4) nor the seam the
tests own.

## 3. Ruling 1 — the clock inside the write's transaction

THE SHAPE. `ClaimJob` and `HeartbeatJob` take `now func() time.Time`
(the registry's own field, passed as it is) and, in order: `tx, err :=
d.Write.BeginTx(ctx, nil)`; `defer tx.Rollback()`; `n := now()`; the
UNCHANGED statement through `tx.ExecContext`; `RowsAffected`; `tx.Commit()`
(its error wrapped, `db: claim job %q (commit): %w`); the function
returns the stamp it wrote — the value its run's release compares (§5).
WHY THE TRANSACTION
AND NOT THE CONNECTION: on the SQLite write pool `BEGIN` is `BEGIN
IMMEDIATE` — it pays BOTH waits a write can meet before the statement
runs, the pool's connection and the database's write lock. The probe
splits the two shapes apart (`05-mutant-M1c-conn-then-clock-no-tx.log`):
with the connection taken and no transaction the pool leg stays green
and the lock leg reds, born expired by 1.954 s; inside the transaction
both are green (`04-`, 1.149 s and 1.151 s of a 1.2 s TTL after a 3 s
wait).

THE SEAM. The clock stays the injected one. A test still decides every
timestamp — `TestClaimJobLeaseExclusivityAndSteal` ("the claim's subject
is the lease's arithmetic over the timestamps it is given") passes a
closure returning the value it used to pass; what the change moves is
WHEN the value is read. The steal predicate (`stealAt = n − margin`) and
the observability stamps (`heartbeat_at`, `last_run_at`) read the same
`n`: one clock reading per write, as before.

THE DIALECTS. SQLite: `BEGIN IMMEDIATE` takes the write lock where the
statement would have taken it anyway — the lock is held for the same
span (the statement plus the commit), no longer; that `database/sql`'s
`BeginTx` honours the DSN's `_txlock` is PROVEN by the lock leg's green
under the cure (`04-`): had `BEGIN` not taken the lock, the statement's
wait would have fallen after the reading and the leg would have red.
Postgres: `BeginTx` opens or takes a pooled connection (the lazy reopen
paid there), the INSERT's own wait stays after the reading (§2's
residual).

THE COST. One round trip more per claim and per renewal (`BEGIN`): a
claim at most once per job interval (an hour at the product's cadences),
a renewal every `beat` (40 s at the default). The statements, their
binds and their results are byte-identical.

THE SHAPES REFUSED. (a) The clock after the connection, no transaction:
the lock's wait falls after the reading — the measured 1.3 s was the
pool's, but the lock wait is the same defect's other door (§2).
(b) A renewal after the commit re-stamping the lease: a second statement
per claim; a window one write wide in which the row holds a dead lease
under our name — a challenger stealing inside it is lawful, but the
claimant then learns "not held" from its own renewal and the row's `runs`
counts a run that never began. (c) A warm-up at the pool's first use:
it moves the 1.3 s from the first write to `db.Open` — every read-only
opener (the CLI's `job list`, a status probe) would pay it — and leaves
the lock wait untouched. (d) The seed's test-side warm-up in
`openOpsDB`: a workaround for tests, not a cure; with this ruling the
cold pool cannot steal, so no warm-up is owed anywhere.

## 4. Fact 2 — three closing writes on a dead context

`RemoveJob` cancels `jctx` and returns; the run (a child of `jctx`)
returns at once; `RunOnce` then writes on `jctx`: `FinishJob` fails
silently, `ReleaseJob` fails silently (its error is discarded),
`recordRun` fails twice out loud (`job: event write failed … context
canceled`, `job: audit write failed … context canceled`). The lease the
holder last renewed stays; the next worker claims at `lease_until +
margin`. On the serve's shutdown the same three writes run under the
serve's cancelled context for any run mid-shutdown. `RemoveJob`'s doc —
"the DB lease expires or is released by RunOnce" — let either stand.

WHAT THE READER SEES (measured, `01-probe-main.log`, 5/5): the removal
returns at once, the run exits at once, the row's stamp never changes,
and the second registry's run begins 408–411 ms later — the expiry (400
ms) plus the margin (100 ms) from the last beat. At the product's
defaults another replica would wait up to 2.5 minutes to take a removed
job over. (A registry re-ensuring its own job never waited: the claim's
`OR jobs.owner = excluded.owner` arm.)

## 5. Ruling 2 — the release detached, bounded by the pool's own wait, run-scoped; the record untouched

THE SHAPE. In `RunOnce`, after the run and its wait: `rctx, cancel :=
context.WithTimeout(context.WithoutCancel(ctx), jobReleaseTimeout)`,
`defer cancel()`, `ReleaseJob(rctx, name, r.instance, <the run's last
stamp>)`. The family's precedent in this very package is the one-shot's
advisory unlock (`internal/ops/oneshot.go`: "Unlock on a short context
DETACHED from the guarded one … its values kept, its cancellation
dropped … the unlock must still reach the server before the connection
returns to the pool"); the MCP session store's detached writes (PR #56)
are the other. Synchronous, in the loop's goroutine: the release is
ordered before the record, and it is a fact a test reads the moment
`RunOnce` returns.

THE BOUND (the fix round's D2): `jobReleaseTimeout = db.SQLiteBusyTimeout
+ 5 s` — the write pool's own busy timeout (30 s; the literal
`busy_timeout(30000)` of `openSQLite`'s DSN becomes a named exported
constant the DSN is built from, so the two cannot drift) plus the
family's five seconds (`oneshot.go`, the session store); a package
variable, as `jobBusyAttempts` is, so a test can shrink it. THE
ARITHMETIC: a release's write waits at most the busy timeout for the
lock — SQLite gives up then with SQLITE_BUSY, an error, which is logged
— plus the statement; a REOPENING connection waits too, and no context
reaches that wait (the legacy `driver.Driver.Open` takes none): the
DSN's lock-taking pragma (`auto_vacuum`) pays the lock under the same
busy timeout and self-limits there — measured, a release's write
sitting in `Open`'s pragma wait past a shrunk bound (an interrupted
renewal retires the connection and sends the release there).
Thirty-five seconds therefore cuts no wait the pool would itself pay on
the normal path; the reopen corner can have its statement's wait cut
inside the bound — logged, the expiry covering — and the bound still
bounds every release as a wall clock: the reopen's own limit plus the
deadline; a hung pool (a connection that never returns, a driver stall
in the statement) still cannot pin the goroutine. The bound binds EVERY
release — a completed run's, a removed one's, a shutdown's —
unconditionally: conditioning it on the loop's cancellation would be a
check-then-act race that reopens the cancelled case, and a completed
run's release under a lock held 5–30 s (B5-04's retry exists because
such contention is normal) still waits and lands as on main. On
Postgres there is no busy timeout: a release waiting on a row lock past
35 s is cut and logged — the hung-pool class there. Probed under a
200 ms bound with the lock held by a second handle: the Warn at 202 ms,
`context deadline exceeded`, the stamp intact (`fixround/12-`) — the
driver honours the deadline inside its busy wait.

THE MISS IS LOGGED. A release whose write fails within its bound logs
ONE Warn in the zone — `job lease release failed: the expiry covers the
handover`, the job, the error — and the expiry covers that handover: an
operator can tell a release from an expiry, the distinction this change
exists to make; fact 2's discarded `_ =` is gone. A release that matches
no row is NOT a failure (below) and logs nothing.

RUN-SCOPED (the fix round's D3). The release is owner-scoped on main
(`WHERE name = ? AND owner = ?`) and the cure's own interleaving breaks
that: the SAME registry removes a job and re-ensures it while the
removed run lingers in a step blind to its context; the new loop's claim
reclaims at once by the owner arm; the disposed run's detached release
then zeroes the NEW run's lease, which aborts at its next beat on a
false `job lease lost` (on main the interleaving is harmless only
because the release never lands). So `ReleaseJob` takes the stamp the
run last wrote — the claim returns the stamp it wrote, each renewal
returns its stamp, `RunOnce` keeps the latest (stored by the heartbeat
goroutine, read after `wg.Wait()`, stable at the release) — and its
statement is `UPDATE jobs SET lease_until = 0 WHERE name = ? AND owner =
? AND lease_until = ?`: a disposed run's release matches no row (its
stamp is gone) and a newer run's lease — another worker's or the same
instance's — survives. No migration. Proven by byte-restored edit: under
the compare 5/5 green (run 2 reclaims 11–12 ms after `RemoveJob` and
keeps its stamp across ≈100 reads over three beats; `fixround/10-`),
the compare removed 5/5 red (`read 0: true`, run 2 aborted on the false
WARN; `fixround/11-`); green on Postgres (`fixround/15-`). The compare
is by VALUE: two stamps written in the same millisecond would collide —
a renewal, a removal and a reclaim inside one millisecond, which no
product path reaches; said, not pinned.

THE STOP PATHS, SAID (D1). The release is ATTEMPTED on every stop path
— a completion's, a removal's, the serve's shutdown's — and `Close` does
not wait for it: a release that lands hands the job over at once; one
that does not (a lock held past the bound, a pool closed first) leaves
the lease to expire and the next boot re-runs it. The standing
requirement "Server.Close settles the planes it owns" said "an
interrupted job leaves its lease to expire"; the delta MODIFIES it, its
parenthetical replaced by that truth.

THE LOST-LEASE WARN (Q3, folded: one line, the same branch). The
heartbeat logs `job lease lost — aborting run` whenever the renewal
reports not-ok, a failed write included; it now carries the error, so
"lost" (the row names another, or its stamp is gone) and "could not
renew" (the write failed) read apart in the log.

WHY THE RECORD STAYS ON THE LOOP'S CONTEXT. `FinishJob`, the event and
the audit row are best-effort BY CONTRACT ("a failed audit/event write
must never fail (or mask) the job's own outcome", `RunOnce`): their
absence after a removal is the standing behaviour. Detaching them would
make an aborted run leave rows and an event under today's outcome label
`error` — the wrong word for an operator's abort — on every removal and
shutdown; the metric already counts it so (`testorama_job_finished_total
{outcome="error"}`, written regardless of context). That is a ruling
about what an abort IS, returned by name (proposal, "Queued"). The two
ERROR lines per removed run remain, known.

THE DOC. `RemoveJob`: "its loop context is cancelled (aborting an
in-flight run); `RunOnce` attempts the lease's release under a context of
its own — another worker may claim the job at its next tick when it
lands; a worker that crashed mid-run is covered by the lease's expiry."
`ReleaseJob`'s own doc ("crash-free shutdown") is true of the ATTEMPT on
every stop path.

## 6. Ruling 3 — the test lands here; what its pin proves

THE REASONS are in the proposal (A16: one surface, one law, one symptom;
the handover step is fact 2's observable; A4: the spec states the pin,
the mechanics are the implementer's; one lane, one review).

THE PIN, P4. `TestEnsureJobLeaseExclusive` (its name the implementer's
to keep — CI's history continues under it) proves, under a lawful steal:
L1 no run BEGINS while another's lease is live — for every pair in flight
at one instant, the later run's entry by ITS registry's clock is at or
past the earlier run's `lease_until` plus the margin, the reference being
the row's stamp at the later claim (the claim's OWN comparison: Q1 — the
seed's ledger anchored the earlier run's ENTRY stamp, a weaker reference
that never false-reds and still catches M4-a; the reference is the
implementer's choice, named), unless the earlier run was already
dispossessed at its entry (recorded, unchecked); L2 every dispossessed run
ENDS (its exit waited for as a fact); L3 exactly one run in flight with
the row naming it. Two phases: BOTH CLOCKS REAL (the window the defect's
opportunity, never the oracle: a lawful steal read inside it is logged as
the load event it is, the count agreeing with the steals read); then the
CHALLENGER'S CLOCK set past TTL + margin + ε through `RegistryOptions.Now`
(a closure over a variable the test owns), whose next tick steals
lawfully; the law read once more over the whole ledger at the close. THE
HANDOVER: `RemoveJob` on the CURRENT holder, the drift returned to zero
first; the takeover is by the RELEASE (ruling 2) — the taker's entry at
its next tick (measured 19–40 ms) — awaited as that fact (`lease_until`
reads 0), never as an expiry; the seed's body said the opposite in its
comment and its wait, and that step is rewritten here.

THE IMPLEMENTER'S MAP (the seed's findings, starting points not rulings).
The body as built at `ee3671ef` (`git show ee3671ef:internal/ops/jobs_test.go`
in the seed's clone `~/.tmp-ci/test-mech-b11-spec`) is the starting
point. The seed's D2 (its own letter, not the review's): phase 2's
waited fact is the FORCED steal itself — the one
overlap more than the window read — never "the challenger has entered",
which a steal inside the window already satisfies (the tree's body red 5/5
under the stall, the cure green 5/5: `test-mech-b11-rv3-logs/20-`, `23-`).
The seed's D3: the law is read at the close (`checkL1` before the final
counts) — the seed's fix round dropped it; restore. R1: when the ledger's count and the row disagree at the window's end, take the reading again through the
one wait helper rather than fail. Two observations stand as notes: the L2
wait under a stacked freeze; a natural steal read as phase 2's forced one.
The seed's warm-up write (one claim through the product's path, deleted)
is the implementer's to keep or drop: with ruling 1 it no longer prevents
a steal; if kept, its comment says it paces the first claim.

Q1, RULED: the two-handle stalled-heartbeat construction (each registry
its own pool; the holder's write connection pinned ≈550 ms so its renewal
queues while the challenger's claims ride their own handle) is NOT a
standing pin. Its stall is timing-shaped — the hold must outlast a steal
due at claim + TTL + margin (≈500 ms) by its slack (≈50 ms) — a flake
candidate of the class this lineage cures; the law it exercises at the
margin's edge is L1's, which the forced steal states exactly. It stays an
evidence rig: the code review may run it once on the cured tree (source
kept in the seed's logs), and it is returned to the queue by name.

## 7. The pins and their mutants (A4: behaviour, not mechanics)

| Pin | The fact | The construction | Red under |
|---|---|---|---|
| P1-a | a claim that waits for the pool writes a live lease | the write pool's connections (`(*sql.DB).Conn`) held longer than the TTL, released — SQLite's one, Postgres's eight (`startPG`); the claim given the real clock; `lease_until` after the return ≥ the clock + TTL/2; the READ side warmed in the setup (N1: the read pool's own lazy open sat inside the reviewer's measured "remaining") | M1-a `now()` above `BeginTx` in `ClaimJob` |
| P1-b | a claim that waits for the lock writes a live lease (SQLite's leg) | a second `db.Open` over the copied file holds `BeginTx` (the write lock) longer than the TTL; the claimant's write connection warmed FIRST (so the wait is the statement's); on Postgres the same construction reads the stated residual (1.8 s in the past after a 3 s wait, `fixround/15-`) and is no pin | M1-a; M1-b `Conn` + `Close` in place of `BeginTx` + `Commit` — this leg ALONE |
| P1-c | a renewal that waits past the TTL writes a live lease | P1-a's hold around `HeartbeatJob` on a claimed row, both dialects | M1-c `now()` above `BeginTx` in `HeartbeatJob` |
| P2 | the release lands under a cancelled loop | two registries over one database (the standing test's shape), the holder's `RemoveJob`; `lease_until == 0` within a wait whose Quiet is the measured release (3 ms; declared with its multiple) | M2-a `ReleaseJob(ctx, …)`; M2-b the call deleted |
| P3 | the removal still aborts the run | a TTL with a long beat; the removal taken right after a renewal is observed on the row (`heartbeat_at` moved), so the next tick is a whole beat away; the run's return within half a beat | M2-c `runCtx` from `context.WithoutCancel(ctx)` |
| P5 | a disposed run's late release does not zero the new run's lease (§5, D3) | the same registry removes and re-ensures (`RunOnStart`) while the removed run lingers in a step blind to its context; the row's stamp never 0 over three beats, the new run in flight; both dialects | M5 `AND lease_until = ?` dropped from `ReleaseJob` |
| P6 | a release that cannot land within its bound is logged, the stamp intact (§5, D2) | the bound shrunk through its package variable; the write lock (the job's row on Postgres) held by a second handle past it; the release's write on a LIVE connection — no renewal in flight at the removal, an interrupted renewal retiring it and the release's write reopening (§5: the pragma's wait, unreachable by the bound); one Warn captured with the job and the error, at the bound | M6 the Warn dropped |
| P4 | the exclusivity test states the lease's law under a lawful steal | §6 | M4-a the claim's WHERE dropped (both arms); M4-b the standing `aRuns+bRuns != 1` assertion restored after the phase-2 steal (a test-file mutant); M4-c `cancel()` dropped in the heartbeat's not-ok branch |

The evidence of each red: this pass's (`01-`, `05-`, `06-`, `08-`, `10-`)
for P1 and P2, the reviewer's own P3 probe for M2-c (the run returning
297 ms after the removal against a half-beat bound; the record's
`14-mutant-M2c-p3.log`), the fix round's for P5 (`fixround/11-`) and
the seed's for P4 (`fixround/22-`, `21-`, `23-`; `impl-42-`–`44-`);
each cure's green is `03-`, `04-`, `07-` and `fixround/10-`, `12-`,
`15-`; M6's red is the implementation pass's to record (A9: it re-runs
every one on its own tree). The bounds follow the wait law
(`internal/testutil/wait`): Quiet the measured time, Multiple stated,
the comment saying which Quiet is; P2's fact needs no tight bound — the
expiry never writes 0 — and P3's needs its beat-aligned removal.

## 8. What the facts were silent on: the decisions

DECIDED here: the transaction, not the connection (§3); the clock as a
function, the seam kept (§3); both writers, not the claim alone (the
seed: "the same fact's other face"); synchronous, bounded by the pool's
busy timeout plus five seconds (§5; the fix round's D2); the release
run-scoped by the stamp it wrote (§5; D3); the miss logged (D2); the
lost-lease WARN carrying its error (Q3, the master's fold); the record
untouched (§5); the test here (§6); Q1 no (§6); `runs` unchanged.

LEFT TO THE IMPLEMENTER (mechanics, checked in the code review): the
test names; the closure shape at the twenty-one call sites; P1-b's Postgres
construction (an uncommitted insert on the same name holds the row lock
there — runnable on this box, which has docker (the standing parity test runs
`postgres:17-alpine` through testcontainers, green under both cures); the pin is ruled
for SQLite, and `gc_postgres_test.go`'s callers carry parity; whether the seed's warm-up write stays; the wait declarations'
numbers. Q2 (the master's ruling) adds: the Postgres leg is OWED in this
lane — P1-a, P1-c, P5 and P6 are built on `startPG` beside their SQLite
legs; P1-b is the exception the clause above names (the lock leg is
SQLite's: on Postgres it reads the stated residual, measured
`fixround/15-`, and pins nothing).

COULD NOT BE DECIDED HERE (named for the owner): whether an aborted run
should be recorded and under which outcome (the record's detachment
follows from it); whether a handbook clause is wanted at all — if so it
says the standing requirement's truth (the release attempted, `Close` not
waiting), never that a shutdown releases the leases; no page is false
without it.

## 9. The zone, the shared files, the order

ZONE: `internal/db/jobs.go` (the two writers' signatures and
transactions, their returned stamps, `ReleaseJob`'s compare, the doc
comments); `internal/db/db.go` (ONE named exported constant,
`SQLiteBusyTimeout`, the DSN's `busy_timeout(30000)` built from it);
`internal/ops/jobs.go` (`RunOnce`'s two calls, the kept stamp, its
release, its bound, its Warn, the lost-lease WARN's error, `RemoveJob`'s
doc); `internal/ops/jobs_test.go` (the pins, the two-phase body, the
closures at its call sites); `internal/ops/gc_postgres_test.go` and
`internal/db/db_test.go` (the closures at their call sites; the Postgres
legs of the pins); the change's own files. No other file.
SHARED FILES: none outside the zone (the pool is not warmed: `db.go`
changes by its one constant). THE ORDER: (1) ruling 1 with P1's legs and
their mutants; (2) ruling 2 with P2, P3, P5, P6 and theirs; (3) ruling 3
from the seed's body, its handover step by the release; (4) the Postgres
legs beside the SQLite ones; (5) the family green, `dev lint` once,
`dev typos`, the vocabulary gate. A pixel-identical
change (an empty diff under `web/`): the code review alone is owed (A18).

## 10. What the owner rules — RULED for now (the owner may overrule)

1. A job lease is measured from its write: both writers read the clock
   inside the write's transaction.
2. A job's release outlives its loop's cancellation, bounded by the
   pool's busy timeout plus five seconds (every release, its miss
   logged) and scoped to the stamp its run wrote; the run's record does
   not; the expiry covers a crash, a release that did not land within
   its bound, and a shutdown's release that did not land before the pool
   closed; the lost-lease WARN carries its error.
3. The lease-exclusivity test lands with this change and states the
   lease's law; the two-handle construction is not a standing pin.
