# Proposal: fix-job-lease-lifetime

<change type="fix-job-lease-lifetime" scope="server-ops, internal/db, internal/ops, test-strategy">Two product facts of one surface — the jobs registry's leases (`internal/db/jobs.go`, `internal/ops/jobs.go`) — ruled in one change (A16): a lease can be BORN EXPIRED because its writers stamp it from a clock read before the write's waits (the pool's lazy first connection, the database's write lock), and a removed job's release write rides the cancelled loop's context, so the handover waits for the lease's expiry; each reproduced by construction, each cured by a ruled shape and pinned by behaviour with named mutants; and the lease-exclusivity test that surfaced them (`TestEnsureJobLeaseExclusive`, CI's `lease not exclusive: a=1 b=1`) lands HERE as the third item — its assertion states the lease's law under a lawful steal — because its handover step IS the second fact's observable (A4: the spec states what that pin proves; its mechanics are the implementer's)</change>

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
cancellation and bounded by a stated timeout — the family's shape already
in this package (the one-shot pass's advisory unlock,
`internal/ops/oneshot.go`: `context.WithTimeout(context.WithoutCancel(ctx),
5*time.Second)`; the MCP session store's detached writes, PR #56): its
values kept, its cancellation dropped, its life bounded so a
hung pool cannot pin the loop's goroutine. The release stays synchronous
in the loop's goroutine (ordered before the record, and a fact a test can
read the moment `RunOnce` returns). `RemoveJob`'s doc says the one
outcome now. The expiry plus the margin stays what covers a worker that
CRASHED mid-run.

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
run detached with the release**: reds P3 by construction — the probe
carries no P3 yet and measured the linger it would catch: the run
returned at the heartbeat's next tick, not the removal's (`WARN job lease
lost` 10–17 ms after the removal, the tick's phase happening to fall
near; up to a beat — 40 s at the product's default — in general) while
P2 stayed green (`09-`): the two pins are needed together.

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
  statements are unchanged; their doc comments say the order and why.
- `internal/ops/jobs.go`: `RunOnce` passes `r.now` to both writers and
  releases the lease under a detached, bounded context; `RemoveJob`'s doc
  states the one outcome (released at once; expiry covers a crash).
- The clock's callers in tests take a closure over the timestamp they
  gave (mechanics: `internal/ops/jobs_test.go` — twelve calls in five
  tests, `internal/ops/gc_postgres_test.go` — four, `internal/db/db_test.go`
  — two; eighteen in all); their pins do not change (the jobs family green under both
  cures, `11-jobs-family-under-both-cures.log`, 14 tests).
- The pins P1 (three legs), P2, P3 — new tests in `internal/ops`.
- `TestEnsureJobLeaseExclusive`'s body: the two-phase ledger body in place
  of the standing assertion; its handover step by the release.
- The deltas: `server-ops` — two requirements ADDED (no standing
  requirement states the lease's law; the capability already owns the
  registry's "DB-leased" sentence in "The tick settles every fire from
  durable state"); `test-strategy` — "No oracle waits on a transient
  state" carried whole, one scenario appended.

## What does NOT change

- The claim's statement and its steal predicate (`WHERE jobs.lease_until
  <= ? OR jobs.owner = excluded.owner`), `db.JobStealMargin` and its cap
  at TTL/4, `ReleaseJob`'s and `FinishJob`'s statements, `ListJobs`, the
  `jobs.runs` count (the claim's insert still increments it).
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
| P1-a | a claim that waits for the POOL writes a live lease | the write pool's only connection held longer than the TTL, then released | M1-a (clock before the transaction) |
| P1-b | a claim that waits for the LOCK writes a live lease | a second handle over the file holds the write lock longer than the TTL | M1-a; M1-b (connection, no transaction: THIS leg alone reds) |
| P1-c | a renewal that waits past the TTL writes a live lease | as P1-a, around `HeartbeatJob` | M1-c (the renewal's clock before its transaction) |
| P2 | the release lands under a cancelled loop | two registries, the holder's `RemoveJob`, the row's `lease_until == 0` | M2-a (the cancelled context through the release); M2-b (the release dropped) |
| P3 | the removal still aborts the run | the removal right after a renewal, a long beat, a bound shorter than a beat | M2-c (the run detached with the release) |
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
- **A handbook clause on the shutdown's prompt handover** (docs, A13):
  no page is false after this change; a clause saying a pod's shutdown
  releases the leases its runs held would be an addition, a micro.
- **The heartbeat's lost-lease WARN carries no error** (an observation
  from the probes, `09-`): `RunOnce` logs `job lease lost — aborting run`
  whenever the renewal reports not-ok, a failed write included, without
  the error; "lost" and "could not renew" read alike in the log.

## Owner Requirements Table

| # | The brief's ask (verbatim) | Absorption |
|---|---|---|
| 1 | "A LEASE CAN BE BORN EXPIRED on a cold write pool: `ClaimJob` samples the clock, then the write pays the pool's lazy first connection, its pragmas and its journal mode (measured 1.3 seconds), past the 400 ms lease. What does a reader see (a job claimed and at once stolen; a run that begins although its lease is gone)? Rule the cure's shape (the clock sampled inside the write's transaction; the lease measured from the commit; a warm-up on the pool's first use), its pin (a cold pool: the claim's lease is live at the commit) and its named mutants." | Reproduced by construction (three legs, `01-`, `08-`) and as the measured instance (60 cold pools, `02-`); the reader's view stated; the shape RULED — the clock inside the write's transaction, both writers — the two other shapes refused with reasons; the pin P1 in three legs (the cold pool's mechanism made deterministic); the mutants M1-a/b/c, each red at its leg (`05-`, `06-`, `08-`) |
| 2 | "THE RELEASE WRITE RIDES THE CANCELLED LOOP's CONTEXT: `RemoveJob` cancels the job's loop and the `ReleaseJob` write `RunOnce` then makes fails on it, so the handover waits for the lease's EXPIRY (about half a second, about a second under drift): the same family as the session store's detached writes (PR #56). Rule the cure (a fresh context for the release; or the expiry kept and SAID), its pin by BEHAVIOUR (the release lands although the loop's context is cancelled the moment the call returns) and its mutants (the cancelled context threaded through: red)." | Reproduced 5/5 (`01-`: 408–411 ms by expiry); the cure RULED — a detached, bounded, synchronous release, the family's shape; the record NOT detached, said and returned; the pin P2 by behaviour (`lease_until == 0`, a state the expiry never writes) and P3 (the removal still aborts the run); the mutants M2-a (red 5/5, `10-`), M2-b, M2-c (`09-`) |
| 3 | "The test `TestEnsureJobLeaseExclusive` and its standing law (the seed's two-phase body): this change RULES the product; the seed's test design lands here or in its own change: say which, with the reason (A16: like items in one change; a test is the implementer's mechanics, checked in the code review: the spec states what the pin proves)." | RULED: it lands HERE, with the three reasons; the pin P4 stated as what it proves (the `test-strategy` delta's scenario), its mutants M4-a/b/c; the seed's D2/D3/R1 the implementer's map; Q1 ruled (not a standing pin), returned by name |
| — | "The change folder (proposal, design at 400 lines or fewer, tasks, the delta: the standing capability for the jobs' leases under `openspec/specs/`: name it; a delta with scenarios only, or the nearest requirement carried whole with one scenario); every acceptance names a pin and ITS mutants; code by symbol; `openspec validate fix-job-lease-lifetime --strict`; the vocabulary gate over the files you wrote (never write the banned word: say "the banned word"); `./devtool typos`; what you could not decide. STOP there: never commit." | This folder; the design 400 lines or fewer; the capability NAMED — no standing requirement states the lease's law: `server-ops` gains two ADDED requirements (the nearest standing sentence quoted), `test-strategy`'s nearest requirement carried whole with one scenario (`20-carry-check-test-strategy.log`: identical, 0 lost words); each acceptance a pin and its mutants; the gates under the logs; the undecided named in design §8; never committed |

## Spec deltas (the ruling)

- `server-ops` :: **"A job lease is measured from its write"** and **"A
  job's release outlives its loop's cancellation"** — two requirements
  ADDED, three and two scenarios. No standing requirement states the
  lease's law: the nearest sentences are `server-ops`'s "The scheduler
  SHALL run as one DB-leased jobs-registry job (`schedule.tick`),
  single-writer across worker processes" (the settle's requirement, whose
  subject is the tick) and the docs replica page's "each pass claims a
  database lease under a heartbeat" (a page's content, `docs`). The
  capability that owns the registry is `server-ops` ("the durable
  scheduling tick that fires existing job shapes"); a new top-level
  capability was refused (the 2026-11 topic organization merged the
  named ones).
- `test-strategy` :: **"No oracle waits on a transient state"** — the
  requirement carried whole, ONE scenario appended (item 3).

No requirement's letter changes; two are added.

## Impact

- **Zone**: `internal/db/jobs.go`; `internal/ops/jobs.go`;
  `internal/ops/jobs_test.go`; `internal/ops/gc_postgres_test.go`;
  `internal/db/db_test.go`; the change's own files under
  `openspec/changes/fix-job-lease-lifetime/`. A file's name is the lane's
  default, never a ruling: the pins and the mutants are.
- **Production behaviour**: a lease is never stamped from before its
  write's waits (the measured stall was benign at the default TTL; the
  invariant now holds at any TTL); a removed or shutting-down job's run
  releases its lease at once, so the next worker's claim no longer waits
  for the expiry plus the margin (up to 2.5 minutes at the defaults); two
  ERROR lines per removed run remain, known and returned.
- **Notes for the master, not this change's**: the Postgres leg of P1-b
  differs in construction (an uncommitted insert on the same name, not
  `BEGIN IMMEDIATE`) — the pin is ruled for SQLite, the dialect the
  single-writer pool is built around, and Postgres parity rides the
  existing `gc_postgres_test.go` callers where the box has docker; the
  whole-package runs (`internal/ops`, `internal/db`) are the quiet
  window's (A9); the seed's body is at `ee3671ef`, a commit that exists
  ONLY in the seed's clone (`~/.tmp-ci/test-mech-b11-spec`, branch
  `fix-test-mechanics-batch-11`) and is not reachable from a clone of
  `main` (`git cat-file -t ee3671ef` fails there): the implementer reads
  it from the seed's clone, or the master carries the object.

## The gates this change owes (evidence under the lane's logs)

The pins P1 (a, b, c), P2, P3 and P4 green under `-race`, in
`./devtool test '<pins>|Job|Lease|Claim|Heartbeat|Registry' './internal/ops'`
(the standing family beside them) and `./devtool test
'TestFinishJobOwnerGuard' './internal/db'`; every mutant red at its pin,
recorded (M1-a, M1-b, M1-c, M2-a, M2-b, M2-c, M4-a, M4-b, M4-c); P4
repeated (`-count=50`) as evidence, never the oracle; `dev lint` once at
the end; `./devtool typos`; the vocabulary gate;
`openspec validate fix-job-lease-lifetime --strict` — each recorded in
`tasks.md`.
