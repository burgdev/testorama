# Proposal: fix-job-lease-lifetime

<change type="fix-job-lease-lifetime" scope="server-ops, internal/db, internal/ops, test-strategy">Two product facts of one surface — the jobs registry's leases (`internal/db/jobs.go`, `internal/ops/jobs.go`) — ruled in one change (A16): a lease can be BORN EXPIRED because its writers stamp it from a clock read before the write's waits (the pool's lazy first connection, the database's write lock), and a removed job's release write rides the cancelled loop's context, so the handover waits for the lease's expiry; each reproduced by construction, each cured by a ruled shape and pinned by behaviour with named mutants; and the lease-exclusivity test that surfaced them (`TestEnsureJobLeaseExclusive`, CI's `lease not exclusive: a=1 b=1`) lands HERE as the third item — its assertion states the lease's law under a lawful steal — because its handover step IS the second fact's observable (A4: the spec states what that pin proves; its mechanics are the implementer's); after the round-1 fix: the release is run-scoped (its stamp compare), its bound the pool's own busy timeout with its miss logged, the stop paths said in the standing requirement "Server.Close settles the planes it owns" (MODIFIED), the Postgres leg owed, the lost-lease WARN's error folded</change>

## Why

THE SEED: the eleventh test-mechanics batch's returned item, kept whole
in its proposal (`fix-test-mechanics-batch-11`, on `main` at `23ba454c`,
"Returned: the seed of fix-job-lease-exclusive-test"), names THE TWO
PRODUCT FACTS, carried verbatim:

- **"A lease born expired**: `db.ClaimJob` stamps `lease_until` from a
  clock sampled BEFORE its write; the write pool opens its connection
  lazily (`MaxOpenConns(1)`, the lock-taking `auto_vacuum` pragma among
  its first statements): a first write landing 1.3 s late (the lane's
  `impl/51-item2-cell-x20.log`, 1 of 20 under `-race`) writes a lease
  already 0.9 s in the past under a 400 ms TTL — the challenger's next
  tick steals it lawfully, the dispossessed run aborts at its first
  heartbeat. Benign at the two-minute default; biting every short-TTL
  lease test on a cold pool. `HeartbeatJob`'s owner arm heals even a dead
  lease (`WHERE … owner = ? AND lease_until > 0`), and a renewal write
  stalled past the TTL stamps one already in the past — the same fact's
  other face. A SHARED warm-up in `openOpsDB` is the test-side shape;
  whether `ClaimJob` should sample its clock after the write is a product
  ruling."
- **"The release write on the cancelled loop's context**: `RemoveJob`
  cancels the job's loop context and the `ReleaseJob` write `RunOnce`
  then makes fails on it — the handover is by the lease's EXPIRY
  (513–526 ms measured; ≈1.05 s under a drifted lease), `RemoveJob`'s
  doc allowing either outcome. A product ruling (a fresh context for the
  release, or the expiry kept and said)."

THE READINGS beside them: the runner-flakes probe
(`readings-runner-flakes-1220.md`): **"the assert at jobs_test.go:696
fires when `aRuns+bRuns != 1` after the 200 ms exclusivity window: CI saw
`a=1 b=1` — BOTH registries ran the job once. The claim path is atomic (…
), so exclusivity can only break by a legitimate STEAL"**; **"NOT
reproduced locally: 950 race iterations incl. the two-loop contention
leg, all green — the CI-side scheduling stall stays a CI-only reading"**.
The batch's code review (prereview, O4): **"`db.ClaimJob` stamps
`lease_until` from a clock sampled before its write: a lease born expired
under a write slower than its TTL (3c). Benign at the product's 2-minute
default, biting every short-TTL lease test on a cold pool."** Its spec
review, round 2 (F1): **"`RemoveJob` cancels the job's loop context (…
), the loop passes that same ctx to `RunOnce`, and `RunOnce`'s release
write `_ = r.d.ReleaseJob(ctx, …)` rides the CANCELLED context and fails
— as do its event and audit writes (the `context canceled` ERRORs in
every run)"**.

Their reading here: two product defects of ONE surface, found by one
test's work, and that test's own redesign — three items, one change
(A16). THE PARENT: `23ba454c` (`main`). THE LOGS: under
`/home/tobias/.tmp-ci/job-lease-logs/` (every number below names its
file; the probes' sources under `probes/`). THE BOX: the clone
`/home/tobias/.tmp-ci/job-lease-spec` on `fix-job-lease-lifetime`; every
test through `./devtool test '<Focus>' './<pkg>'` (the recipe's
`compile-slot.sh`, `-race`) with `TMPDIR=~/.tmp-ci` and go-1.27 first on
`PATH`; the probes untracked files, deleted after, their sources kept;
every mutant a byte-restored edit of a product file
(`00-sha256-before.txt`, `sha256sum -c` OK after each); the shared
worktree read only; no server, no port.

## Fact 1 — a lease can be born expired: reproduced, ruled

### The mechanism (symbols)

`(*Registry).RunOnce` calls `r.d.ClaimJob(ctx, name, r.instance, r.leaseTTL,
r.now())`: the clock is sampled at the CALL, and `(*db.DB).ClaimJob`
derives `nowMs`, `leaseUntil := now.Add(ttl)` and `stealAt` from that
value BEFORE `d.Write.ExecContext` runs the statement. On SQLite the
write pool is lazy (`openSQLite`, `internal/db/db.go`: `sql.Open` opens
nothing; `SetMaxOpenConns(1)`; the DSN's `auto_vacuum(INCREMENTAL)`
pragma takes the write lock at the connection's open), so the FIRST write
through the pool pays the connection — its pragmas, its journal mode —
inside the claim's `ExecContext`; a claim that meets another writer pays
the lock wait (`busy_timeout`, 30 s) there too. Whatever the write waits,
the stamp does not move: a wait longer than the TTL commits a
`lease_until` already in the past. `(*db.DB).HeartbeatJob` has the same
order (the renewal's clock at the call, its write after): a renewal
stalled past the TTL stamps a dead lease on a LIVE holder. The standing
DB-level test knew: `TestClaimJobLeaseExclusivityAndSteal`'s comment —
"the write pool's first statement opens its connection inside the first
claim (130 to 200 ms under the race detector), so a lease stamped with a
wall reading taken before that call is born expired under a 50 ms TTL" —
and pins the claim as "arithmetic over the timestamps it is given",
which is the constraint any cure must keep.

### What a reader sees

A job claimed and at once stolen: the challenger's next tick finds
`lease_until <= now − margin` (true of a past stamp), steals lawfully,
and its run begins; the first run is still in flight — it began on a
lease that was gone before its commit — until its first heartbeat finds
the row naming another owner, logs `WARN job lease lost — aborting run`
and aborts. Both counters read 1: CI's `lease not exclusive: a=1 b=1`
AFTER the lease-lost warning — the born-expired lease is a REPRODUCED
source of CI's own two lines in CI's own order, beside the recorded
stall. In the product (TTL 2 minutes) the measured 1.3 s is benign; the
invariant is not.

### Reproduced (`01-probe-main.log`, `02-probeA-cold-pool-x60.log`)

- BY CONSTRUCTION, deterministically (3/3 legs, every run): a claim given
  the real clock whose write WAITS 3 s under a 1.2 s TTL returns with
  `lease_until` **1.872 s in the past** when the wait is for the pool's
  only connection (B: the connection held by the probe, then released),
  and **1.887 s in the past** when the wait is for the database's write
  lock held by a second handle over the same file (B2: the replica
  shape). The renewal: a `HeartbeatJob` that waits 3 s for the pool stamps
  a lease **1.851 s in the past** on main (`08-probeD-main-renewal.log`).
- THE MEASURED INSTANCE, as evidence (never the oracle): 60 cold pools
  under `-race`, the first write 40–122 ms, none born expired at a 400 ms
  TTL on this box (`02-`); the lane's 1.308 s was 1 of 20 on a colder
  moment (`impl/51-`), the code review's 200 runs read 88–152 ms. The
  construction is the cold pool's mechanism made deterministic.

### Ruling 1 — the lease is measured from its write, inside its transaction

The two writers of the lease — `ClaimJob` and `HeartbeatJob` — read the
clock INSIDE the write's transaction: `d.Write.BeginTx` first (it pays the
pool's connection, and on SQLite's write pool takes the database's write
lock at `BEGIN IMMEDIATE`), THEN `now()`, then the unchanged statement,
then the commit. The clock's seam stays the injected one
(`RegistryOptions.Now`), passed as the function it already is: a test
still decides every timestamp, and what moves is only WHEN the value is
read. The shapes REFUSED, with their reasons (design §3): the clock read
after the CONNECTION but outside a transaction (pays the pool, not the
lock: the lock-wait leg reds under it — `05-`, born expired by 1.954 s);
the lease re-stamped by a renewal after the commit (a dead-lease window
one write wide, a second statement per claim, and the claim reporting
itself held before the stamp is live); a warm-up of the pool at its first
use (moves the 1.3 s from the first write to `db.Open` — taxing every
read-only opener — and still leaves a lock wait to stale the stamp).

The pin, by behaviour: a claim or a renewal whose write waits longer than
the TTL writes a lease LIVE at the commit (`lease_until` ahead of the real
clock by at least half the TTL at the first read after the return) —
three legs: the pool's connection, the write lock, the renewal. Its
mutants, each red at its leg: **M1-a the clock read before the
transaction** (the product's former order): red on both claim legs
(`06-`: −1.903 s, −1.981 s); **M1-b the connection taken, no
transaction**: green on the pool leg, red on the lock leg (`05-`) — the
two legs together are what tell the ruled shape from the weaker one;
**M1-c the renewal's clock read before its transaction**: red on the
renewal leg (main's own order, `08-`).

## Fact 2 — the release write rides the cancelled loop's context: reproduced, ruled

### The mechanism (symbols)

`(*Registry).EnsureJob` gives each dynamic job a child context
(`jctx, cancel := context.WithCancel(ctx)`) and `(*Registry).loop` runs
`runOnceLogged(jctx, …)` → `RunOnce(jctx, …)`. `(*Registry).RemoveJob`
cancels that context and returns. The run, a child of `jctx`, returns at
once; then `RunOnce` makes its closing writes on the SAME cancelled
context: `_ = r.d.FinishJob(ctx, …)`, `_ = r.d.ReleaseJob(ctx, name,
r.instance)` and `recordRun(ctx, …)`. The release fails with
`context canceled` (its error is discarded, never logged); the record's
two failures ARE logged (`job: event write failed`, `job: audit write
failed`). The lease the holder last renewed stays on the row until it
expires, and the next worker may claim only at `lease_until + margin`:
`RemoveJob`'s doc — "the DB lease expires or is released by RunOnce" —
allowed either outcome. On the serve's shutdown the same line runs under
the serve's cancelled context: a run mid-shutdown leaves its lease to
expire for the next process (a different instance id).

### What a reader sees

The handover after a removal is the EXPIRY's, not the release's: measured
on main 5/5 (`01-probe-main.log`) — `RemoveJob` returns at once, the run
exits at once, `lease_until` NEVER reads 0, and the second registry's run
begins **408–411 ms** after the removal (TTL 400 ms, margin 100 ms: the
expiry plus the margin from the last beat); two ERROR lines name the
cancelled context. In the product: up to TTL + margin (2.5 minutes at the
defaults) for another replica to take a removed job over. (The SAME
registry re-ensuring the job never waited: its claim's
`OR jobs.owner = excluded.owner` arm reclaims at once.)

### Reproduced and cured by probe

- ON MAIN (`01-`, 5/5): as above.
- THE CURE (`03-probeC-cure2-detached-release.log`, 5/5): the release
  lands **3 ms** after `RemoveJob`; `lease_until` reads 0; the second
  registry's run begins **19–40 ms** after it (its next 40 ms tick); the
  run still exits at 0 ms — the removal still aborts it.

### Ruling 2 — the release outlives the loop's cancellation, bounded; the record does not move

`RunOnce` releases the lease under a context DETACHED from the loop's
cancellation and bounded — the family's shape already in this package
(the one-shot pass's advisory unlock, `internal/ops/oneshot.go`:
`context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)`; the
MCP session store's detached writes, PR #56): its values kept, its
cancellation dropped, its life bounded so a hung pool cannot pin the
loop's goroutine. The release stays synchronous in the loop's goroutine
(ordered before the record, and a fact a test can read the moment
`RunOnce` returns). THE BOUND IS THE POOL's OWN (the fix round's D2): the
write pool's busy timeout — `busy_timeout(30000)` in `openSQLite`'s DSN,
raised to 30 s for cross-process batches — plus the family's five
seconds: no wait the pool would itself pay is cut on the normal path
(SQLite gives up at 30 s and the error is logged), and a hung pool still
cannot pin the goroutine (35 s); a package variable, so a test can
shrink it. The bound binds EVERY release — a completed run's as much as a
removed one's or a shutdown's (conditioning it on the loop's cancellation
would be a check-then-act race that reopens the cancelled case), and its
miss is LOGGED, never discarded as the discarded error of fact 2 was: one
Warn in the zone, `job lease release failed: the expiry covers the
handover`, the job, the error — probed under a 200 ms bound against the
write lock held by a second handle: the Warn at 202 ms, the stamp intact,
the driver honouring the deadline inside its busy wait
(`fixround/12-probeF-bound-logged.log`). THE RELEASE IS RUN-SCOPED (D3):
the cure's own interleaving — the SAME registry removes a job and
re-ensures it while the removed run lingers inside a slow step; the new
loop's claim reclaims at once by the owner arm; the disposed run's
detached release then zeroes the NEW run's lease, which aborts at its
next beat on a false `job lease lost` (the review's I-4; on main the
same interleaving is harmless only because the release never lands) —
so `ReleaseJob` compares the stamp the run last wrote: the claim returns
the stamp it wrote, each renewal returns its stamp, the run keeps the
latest, and the release zeroes only that stamp (`… AND lease_until = ?`,
no migration); a release that matches no row is not a failure. Proven
by byte-restored edit: under the compare 5/5 green — run 2 reclaims
11–12 ms after `RemoveJob` with a stamp of its own and keeps it across
≈100 reads over three beats, its renewals advancing (`fixround/10-`);
the compare removed, 5/5 red — `read 0: true`, run 2 aborted on the
false WARN (`fixround/11-`); on Postgres the same leg green
(`fixround/15-`). (The compare is by VALUE: two stamps written in the
same millisecond would collide — that needs a renewal, a removal and a
reclaim inside one millisecond, which no product path reaches; said.)
THE STOP PATHS, SAID (D1): the release is ATTEMPTED on every stop path —
a removal's, a completion's, the serve's shutdown's — and `Close` does
not wait for it: a release that lands hands the job over at once, one
that does not (a lock held past the bound, a pool closed first) leaves
the lease to expire and the next boot re-runs it; the standing
requirement "Server.Close settles the planes it owns" says so now (its
parenthetical replaced, the delta MODIFIES it). Q3, FOLDED (one line,
the same surface): the lost-lease WARN carries the renewal's error, so
a failed write and a lost lease read apart in the log.

What does NOT move, said: the run's record — `FinishJob`, the
`job.finished` event and the `job.run` audit row — keeps the loop's
context and its best-effort contract. Detaching it would change what
operators SEE after every removal and shutdown (rows and events for an
aborted run, under today's outcome label `error`, which is the wrong word
for an abort) — a ruling of its own, returned by name below. The two
`context canceled` ERROR lines after a removal therefore remain, known.

The pin, by behaviour: **P2** the release lands although the loop's
context is cancelled the moment the call returns — `lease_until` reads 0
(a state the expiry never writes) within a wait whose quiet time is the
release's measured latency; **P3** the removal still aborts the run — its
return within a bound shorter than a beat, the removal taken right after
a renewal so the next tick is a whole beat away. Their mutants, each red
at its pin: **M2-a the cancelled context threaded through the release**
(main's line on the cured tree): P2 red 5/5, 404–412 ms by expiry
(`10-`); **M2-b the release dropped**: P2 red (the same fact); **M2-c the
run detached with the release**: reds P3 — the reviewer's own P3 probe,
the removal right after an observed renewal, read the run returning
297 ms after the removal against a half-beat bound of 150 ms while P2
stayed green (the record's `14-mutant-M2c-p3.log`); my earlier probe
had measured the same linger (`09-`): the two pins are needed together.
**P5** a disposed run's late release does not zero the new run's lease
(D3; its mutant **M5**, the compare removed, red 5/5); **P6** a release
that cannot land within its bound is logged and the expiry covers the
handover (D2; its mutant **M6**, the Warn dropped, red).

## Item 3 — the lease-exclusivity test lands here (A16; A4's division)

`TestEnsureJobLeaseExclusive` on main asserts the first holder always
wins (`aRuns+bRuns != 1` after a fixed window, then the row's owner must
be the FIRST holder); a lawful steal reds it — by a stalled heartbeat
(CI's recorded reading) or by a born-expired lease (fact 1: a reproduced
source of the same two lines). The seed decided what the test MEANS — a
steal preserves the LEASE's law, not the first holder's victory — built
the two-phase body and its ledger, and named its mutants; three spec
rounds and two fix rounds then left two mechanics defects open (D2, D3)
and an edge (R1), and the item was returned to the queue.

RULED: it lands HERE. The reasons: (1) A16 — one surface, one law, one
symptom: the test's CI red has fact 1 as a reproduced source and the
stall as a recorded one, and its handover step IS fact 2's observable —
the seed's body says "the handover is by expiry, and the body says so"
in its comment and waits for the expiry; after ruling 2 that sentence is
false, so a separate change would land a body this change must edit, or
write it after against an unknown product; (2) A4 — what stalled the
seed was its record ruling MECHANICS in the spec; here the spec states
what the pin proves and which mutants red, and the body's mechanics (the
ledger, `readWindow`, D2's proven cure, D3, R1) are the implementer's,
the seed's body their starting point, checked in the code review; (3) one
lane, one code review (the product's tier, sonnet, covers the test too),
one landing, one CI red cured the sooner.

THE PIN, P4 — what it proves (the `test-strategy` delta's scenario, in
the standing requirement "No oracle waits on a transient state"): green
UNDER a lawful steal, stating the lease's law — no run BEGINS while
another's lease is live (for every pair in flight at one instant the
later run's entry, by its own registry's clock, is at or past the earlier
run's `lease_until` plus the margin: the comparison the claim itself
makes), every dispossessed run ENDS (its exit waited for as a fact),
exactly one run in flight with the row naming it; two phases — the plain
contention with both clocks real (the window the defect's opportunity,
never the oracle: a lawful steal read inside it is logged as the load
event it is, the count agreeing with the steals read), then a steal
FORCED through the challenger's injected clock past the TTL and the
margin; the handover after `RemoveJob` by the release (ruling 2), awaited
as that fact. ITS MUTANTS (the seed's M2 set, renamed M4 here to keep
this change's letters by pin): **M4-a a lease handed to both** (the
claim's guard dropped) reds phase 1 at the law, deterministically, no
rig; **M4-b the first holder always wins** (the standing assertion
restored) reds after phase 2 with CI's own line; **M4-c the lost-lease
abort removed** reds at the dispossessed run's exit.

The seed's findings are the implementer's map (design §6): D2 (phase 2's
waited fact is the forced steal itself — one overlap more than the
window read — never "the challenger has entered"; proven 5/5, `23-probeC-`),
D3 (the law read once more over the whole ledger at the close — restored),
R1 (the count and the row re-read when they disagree), and two
observations. Q1 RULED: the two-handle stalled-heartbeat construction is
NOT a standing pin here — its stall is timing-shaped (a 550 ms hold
against a steal due at ≈500 ms: 50 ms of slack, a CI flake candidate of
the very class this lineage cures), and the law it would exercise at the
margin's edge is L1's, which the forced steal states exactly; it stays
the evidence rig (source kept in the seed's logs; the code review may run
it once on the cured tree) and is returned to the queue by name.

## What changes

- `internal/db/jobs.go`: `ClaimJob` and `HeartbeatJob` take the clock as
  the function the registry already holds (`now func() time.Time`), open
  the write's transaction first and read the clock inside it; their
  statements are unchanged; each RETURNS the stamp it wrote (the fix
  round's D3: the value its run's release compares); `ReleaseJob` takes
  that stamp and its statement gains `AND lease_until = ?` — the release
  is run-scoped, no migration; their doc comments say the order and why.
- `internal/db/db.go`: the write pool's busy timeout, today the literal
  `busy_timeout(30000)` in `openSQLite`'s DSN, becomes a named exported
  constant (`SQLiteBusyTimeout`) that the DSN is built from, so the
  release's bound derives from it and the two cannot drift (D2).
- `internal/ops/jobs.go`: `RunOnce` passes `r.now` to both writers, keeps
  the latest stamp the run wrote and passes it to the release; the
  release rides a context detached from the loop's cancellation and
  bounded by `db.SQLiteBusyTimeout` plus five seconds (a package variable,
  tests shrink it), the bound binding EVERY release; a release whose
  write fails within its bound is logged — one Warn in the zone,
  `job lease release failed: the expiry covers the handover`, the job,
  the error (D2); the lost-lease WARN carries the renewal's error, so a
  failed write and a lost lease read apart (Q3, one line); `RemoveJob`'s
  and `ReleaseJob`'s docs say the release is ATTEMPTED on every stop path
  and `Close` does not wait for it (D1).
- The clock's callers in tests take a closure over the timestamp they
  gave, and the three-return shape (mechanics: `internal/ops/jobs_test.go`
  — twelve claim/renewal calls in five tests and two release calls,
  `internal/ops/gc_postgres_test.go` — four and one, `internal/db/db_test.go`
  — two; twenty-one in all); their pins do not change (the jobs family
  and the Postgres parity green under the full shape,
  `fixround/13-family-and-postgres-under-full-shape.log`, 16 tests).
- The pins P1 (three legs, both dialects where the fact holds), P2, P3,
  P5 (D3), P6 (D2) — new tests in `internal/ops`.
- `TestEnsureJobLeaseExclusive`'s body: the two-phase ledger body in place
  of the standing assertion; its handover step by the release.
- `server-ops` — one requirement MODIFIED ("Server.Close settles the
  planes it owns", carried whole, its shutdown parenthetical replaced:
  D1) and two ADDED (no standing requirement states the lease's law; the
  capability already owns the registry's "DB-leased" sentence in "The
  tick settles every fire from durable state"); `test-strategy` — "No
  oracle waits on a transient state" carried whole, one scenario appended
  (`fixround/build-deltas.py --check --root`: 0 lost words).

## What does NOT change

- The claim's statement and its steal predicate (`WHERE jobs.lease_until
  <= ? OR jobs.owner = excluded.owner`), `db.JobStealMargin` and its cap
  at TTL/4, `FinishJob`'s statement, `ListJobs`, the `jobs.runs` count
  (the claim's insert still increments it); `ReleaseJob`'s owner guard
  (its statement gains the stamp compare, said above).
- `beat = LeaseTTL/3`; the lost-lease abort (`cancel()` in the
  heartbeat); the run's context (`runCtx`, a child of the loop's — the
  removal and the shutdown still abort the run); `recordRun`'s contract
  and context; `EnsureJob`, `loop`, `runOnceLogged`, `RemoveJob`'s
  behaviour (cancel, unregister, return); `Registry.Start`.
- The product's defaults (TTL 2 minutes, margin 30 s); no migration; no
  web file; no handbook page (the three passages that mention the leases
  — `how-it-works.md` "runs in-process behind per-job database leases",
  `serverless.md` "per-job DB leases keep a mixed fleet from
  double-running a job", `kubernetes.md` "every pass claims a database
  lease under a heartbeat" — each still true).
- The standing lease tests' assertions (`TestClaimJobLeaseExclusivityAndSteal`,
  `TestClaimJobStealMargin`, `TestRegistryStealAfterWorkerDeath`,
  `TestHeartbeatLostAbortsRun`, `TestRunOnceRecordsAuditAndEvent`,
  `TestFinishJobOwnerGuard`): their callers' shape changes, their pins do
  not.
- No skip, no retry, no quarantine, no deleted test.

## The acceptance (A4: behaviour, never mechanics; design §7)

| Pin | Proves | Construction (the implementer's to build) | Mutants, red at the pin |
|---|---|---|---|
| P1-a | a claim that waits for the POOL writes a live lease | the write pool's connections held longer than the TTL, then released — SQLite's one, Postgres's eight (`startPG`); the read side warmed in the setup (N1) | M1-a (clock before the transaction) |
| P1-b | a claim that waits for the LOCK writes a live lease (SQLite's leg: `BEGIN IMMEDIATE` pays the lock; on Postgres the same construction reads the stated residual, not a pin) | a second handle over the file holds the write lock longer than the TTL, the claimant's write connection warmed first | M1-a; M1-b (connection, no transaction: THIS leg alone reds) |
| P1-c | a renewal that waits past the TTL writes a live lease | as P1-a, around `HeartbeatJob`, both dialects | M1-c (the renewal's clock before its transaction) |
| P2 | the release lands under a cancelled loop | two registries, the holder's `RemoveJob`, the row's `lease_until == 0` | M2-a (the cancelled context through the release); M2-b (the release dropped) |
| P3 | the removal still aborts the run | the removal right after a renewal, a long beat, a bound shorter than a beat | M2-c (the run detached with the release) |
| P5 | a disposed run's late release does not zero the new run's lease (D3) | the same registry removes and re-ensures while the removed run lingers in a step blind to its context; both dialects | M5 (the stamp compare removed from `ReleaseJob`) |
| P6 | a release that cannot land within its bound is logged, and the expiry covers the handover (D2) | the bound shrunk through its package variable; the write lock (the job's row on Postgres) held by another handle past it | M6 (the Warn dropped) |
| P4 | the exclusivity test states the lease's law under a lawful steal | the seed's two-phase body, the forced steal through the injected clock | M4-a (the guard dropped); M4-b (the first-holder assertion); M4-c (the abort removed) |

Every mutant a byte-restored edit — of a product file, or of the test's
own file for M4-b — its red recorded in the lane's logs (A9: the
reviewers re-run the risky ones).

## Queued (returned to the master, not absorbed)

- **The aborted run's record on the cancelled context** (product code):
  after a removal or a shutdown an aborted run writes no `job.finished`
  row and no `job.run` audit row — the storage spec's "every executed
  jobs-registry run SHALL write one job.finished event_outbox row" is
  unmet on that path — and logs two `context canceled` ERROR lines; its
  metric already counts it as `outcome="error"`, the wrong word for an
  abort. Whether it is recorded, and under which outcome, is a ruling of
  its own (the outcome vocabulary belongs with it).
- **The two-handle stalled-heartbeat construction as a standing pin**
  (Q1, ruled no above): its own test-mechanics item if the owner wants
  CI's stall in the tree, its pin made conditional (the hold released
  when the steal is observed, never after a fixed time).
- **A handbook clause on the shutdown's handover** (docs, A13): no page
  is false after this change; a clause is owed only if the owner wants
  one, and it must say the truth the standing requirement now states —
  "a pod's shutdown ATTEMPTS each running job's release under a context
  of its own; `Close` does not wait for it: a release that lands hands
  the job over at once, one that does not leaves the lease to expire and
  the next boot re-runs it" — never that the shutdown releases the
  leases (the fix round's D1).
- **The two-handle stalled-heartbeat construction as a standing pin**
  (Q1, ruled no above): its own test-mechanics item if the owner wants
  CI's stall in the tree, its pin made conditional (the hold released
  when the steal is observed, never after a fixed time).

## Owner Requirements Table

| # | The brief's ask (verbatim) | Absorption |
|---|---|---|
| 1 | "A LEASE CAN BE BORN EXPIRED on a cold write pool: `ClaimJob` samples the clock, then the write pays the pool's lazy first connection, its pragmas and its journal mode (measured 1.3 seconds), past the 400 ms lease. What does a reader see (a job claimed and at once stolen; a run that begins although its lease is gone)? Rule the cure's shape (the clock sampled inside the write's transaction; the lease measured from the commit; a warm-up on the pool's first use), its pin (a cold pool: the claim's lease is live at the commit) and its named mutants." | Reproduced by construction (three legs, `01-`, `08-`) and as the measured instance (60 cold pools, `02-`); the reader's view stated; the shape RULED — the clock inside the write's transaction, both writers — the two other shapes refused with reasons; the pin P1 in three legs (the cold pool's mechanism made deterministic); the mutants M1-a/b/c, each red at its leg (`05-`, `06-`, `08-`) |
| 2 | "THE RELEASE WRITE RIDES THE CANCELLED LOOP's CONTEXT: `RemoveJob` cancels the job's loop and the `ReleaseJob` write `RunOnce` then makes fails on it, so the handover waits for the lease's EXPIRY (about half a second, about a second under drift): the same family as the session store's detached writes (PR #56). Rule the cure (a fresh context for the release; or the expiry kept and SAID), its pin by BEHAVIOUR (the release lands although the loop's context is cancelled the moment the call returns) and its mutants (the cancelled context threaded through: red)." | Reproduced 5/5 (`01-`: 408–411 ms by expiry); the cure RULED — a detached, bounded, synchronous release, the family's shape; the record NOT detached, said and returned; the pin P2 by behaviour (`lease_until == 0`, a state the expiry never writes) and P3 (the removal still aborts the run); the mutants M2-a (red 5/5, `10-`), M2-b, M2-c (`09-`) |
| 3 | "The test `TestEnsureJobLeaseExclusive` and its standing law (the seed's two-phase body): this change RULES the product; the seed's test design lands here or in its own change: say which, with the reason (A16: like items in one change; a test is the implementer's mechanics, checked in the code review: the spec states what the pin proves)." | RULED: it lands HERE, with the three reasons; the pin P4 stated as what it proves (the `test-strategy` delta's scenario), its mutants M4-a/b/c; the seed's D2/D3/R1 the implementer's map; Q1 ruled (not a standing pin), returned by name |
| — | "The change folder (proposal, design at 400 lines or fewer, tasks, the delta: the standing capability for the jobs' leases under `openspec/specs/`: name it; a delta with scenarios only, or the nearest requirement carried whole with one scenario); every acceptance names a pin and ITS mutants; code by symbol; `openspec validate fix-job-lease-lifetime --strict`; the vocabulary gate over the files you wrote (never write the banned word: say "the banned word"); `./devtool typos`; what you could not decide. STOP there: never commit." | This folder; the design 400 lines or fewer; the capability NAMED — no standing requirement states the lease's law: `server-ops` gains two ADDED requirements (the nearest standing sentence quoted), `test-strategy`'s nearest requirement carried whole with one scenario (`20-carry-check-test-strategy.log`: identical, 0 lost words); each acceptance a pin and its mutants; the gates under the logs; the undecided named in design §8; never committed |

## The fix round (round 1, FIX-FIRST; the record `_work/briefs/spec-review-fix-job-lease-lifetime.round1-prereview-glm54.md`)

| Finding | The master's ruling | Where it landed |
|---|---|---|
| D1 | cure as the record directs: the MODIFIED standing requirement, the ADDED sentence, "attempted on every stop path", the handbook clause | the delta's `## MODIFIED Requirements` ("Server.Close settles the planes it owns", carried whole, the parenthetical replaced — the assembler's one declared span); the ADDED requirement's closing sentence; "Ruling 2"'s stop paths, "What changes", the design §5 and task 2.2 ("attempted"); the queued clause re-worded to the truth above |
| D2 | the bound from the pool's own busy timeout, binding every release, its miss logged | "Ruling 2", "What changes", "Production behaviour", the delta (the arithmetic and the Warn), the design §5, task 2.1; pin P6, mutant M6; probed (`fixround/12-`) |
| D3 | run-scoped: `ReleaseJob` compares the stamp the run last wrote; no migration; its pin and mutant in the acceptance | "Ruling 2", "What changes", the delta, the design §5, task 2.5; pin P5, mutant M5; proven (`fixround/10-`, `11-`, `15-`) |
| F1 | VERBATIM-TRIVIAL, applied exactly | the design §8 (`grep -n "not runnable on this box" design.md`: 1 before, 0 after), then amended under Q2 |
| Q1 | the implementer's; the design's parenthetical names the claim's own comparison | the design §6 |
| Q2 | the Postgres leg is owed; both dialects in the acceptance | the acceptance table, the delta's scenarios, the design §7/§8, task 4.1 (`startPG`); probed (`fixround/15-`: P1-a and P5 green on Postgres; P1-b's lock leg there reads the stated residual) |
| Q3 | the lost-lease WARN's error folded | "What changes", the design §5, task 2.1b |
| N1 | the implementer's (warm the read side in P1's setup) | the design §7, the delta's P1-a scenario |

## Spec deltas (the ruling)

- `server-ops` :: **"Server.Close settles the planes it owns"** — MODIFIED:
  carried whole, its shutdown parenthetical replaced (D1; the assembler's
  one declared span, 24 words → 52); **"A job lease is measured from its
  write"** and **"A job's release outlives its loop's cancellation"** —
  two requirements ADDED, three and five scenarios. No other standing
  requirement states the lease's law: the nearest sentences are
  `server-ops`'s "The scheduler SHALL run as one DB-leased jobs-registry
  job (`schedule.tick`), single-writer across worker processes" (the
  settle's requirement, whose subject is the tick) and the docs replica
  page's "each pass claims a database lease under a heartbeat" (a page's
  content, `docs`). The capability that owns the registry is `server-ops`
  ("the durable scheduling tick that fires existing job shapes"); a new
  top-level capability was refused (the 2026-11 topic organization merged
  the named ones).
- `test-strategy` :: **"No oracle waits on a transient state"** — the
  requirement carried whole, ONE scenario appended (item 3).

One requirement's letter is MODIFIED inside one declared span (its SHALL
unmoved); two are added.

## Impact

- **Zone**: `internal/db/jobs.go`; `internal/db/db.go` (one named
  constant for the busy timeout the DSN already carries); `internal/ops/jobs.go`;
  `internal/ops/jobs_test.go`; `internal/ops/gc_postgres_test.go`;
  `internal/db/db_test.go`; the change's own files under
  `openspec/changes/fix-job-lease-lifetime/`. A file's name is the lane's
  default, never a ruling: the pins and the mutants are.
- **Production behaviour**: a lease is never stamped from before its
  write's waits (the measured stall was benign at the default TTL; the
  invariant now holds at any TTL); a removed or shutting-down job's run
  releases its lease at once, so the next worker's claim no longer waits
  for the expiry plus the margin (up to 2.5 minutes at the defaults); the
  release's bound is the pool's busy timeout plus five seconds and binds
  EVERY release — a completed run's release that on main waited out a
  lock held 5–30 s and landed now still waits and lands (no wait the pool
  would pay is cut), and one that fails within its bound is logged once
  (`job lease release failed: the expiry covers the handover`, the job,
  the error) where it was silent; a disposed run's late release no longer
  dispossesses its own instance's newer run; the lost-lease WARN carries
  its error; two `context canceled` ERROR lines per removed run remain,
  known and returned.
- **Notes for the master, not this change's**: the Postgres leg is OWED
  (Q2) and runs in this lane (`startPG`, the box has docker): P1-a, P1-c,
  P5 and P6 are dialect-independent constructions; P1-b is SQLite's leg —
  on Postgres `BEGIN` takes no lock, so the claim's wait on another
  claimant's uncommitted row falls after the reading (the stated
  residual, measured `fixround/15-`: 1.8 s in the past after a 3 s wait
  under the cure), pinned nowhere; the whole-package runs
  (`internal/ops`, `internal/db`) are the quiet window's (A9); the seed's
  body is at `ee3671ef`, a commit that exists
  ONLY in the seed's clone (`~/.tmp-ci/test-mech-b11-spec`, branch
  `fix-test-mechanics-batch-11`) and is not reachable from a clone of
  `main` (`git cat-file -t ee3671ef` fails there): the implementer reads
  it from the seed's clone, or the master carries the object.

## The gates this change owes (evidence under the lane's logs)

The pins P1 (a, b, c), P2, P3, P5, P6 and P4 green under `-race`, in
`./devtool test '<pins>|Job|Lease|Claim|Heartbeat|Registry|Postgres' './internal/ops'`
(the standing family and the Postgres parity beside them) and
`./devtool test 'TestFinishJobOwnerGuard' './internal/db'`; every mutant
red at its pin, recorded (M1-a, M1-b, M1-c, M2-a, M2-b, M2-c, M4-a,
M4-b, M4-c, M5, M6); P4 repeated (`-count=50`) as evidence, never the
oracle; `dev lint` once at the end; `./devtool typos`; the vocabulary
gate; `openspec validate fix-job-lease-lifetime --strict`;
`fixround/build-deltas.py --check --root` — each recorded in
`tasks.md`.
