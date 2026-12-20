# server-ops Specification (delta)

## MODIFIED Requirements

### Requirement: Server.Close settles the planes it owns
`Server.Close` SHALL end every background plane the server owns, and
SHALL NOT return, past a stated bound, before the planes that write to
the database have settled. EVERY plane the server starts ends when the
server's own lifecycle is done (`Close`), and a plane that takes a
caller's context (`Options.JobsCtx`, `TriageCtx` or `TrackerCtx`) ALSO
ends when that context is done, whichever comes first. The planes on
the server's own lifecycle ALONE, which take no caller's context: the
tus completion pool and the live manager. The planes that end on
`Close` AND on a caller's context: the plugin plane (its audit drainer,
its generation drainer, its watchers and the generation's host and
processes) and the analytics forward loop (both on `JobsCtx`), the jobs
registry (with the
remote-imports plane and the job lanes it parents; `JobsCtx`), the
triage consumer (`TriageCtx`) and the tracker plane (`TrackerCtx`). NO
plane keeps a caller-owned lifetime past
`Close`; the derivation is ONE helper, the same for every plane that
takes a caller's context, and `Close` never cancels the caller's own
context (a caller that reused it for a second server keeps it). The
planes that write to the database are THREE, and only these three, and
they are the ones `Close` waits for: the tus pool (at most
`tusCloseWait`, 5 s), then the plugin plane's teardown (every buffered
lifecycle audit row written, every reported detector describe booked,
the host stopped) and the analytics forward loop together for at most
10 s, so a `Close` that waits on both takes at most 15 s (5 s + 10 s);
past a bound it logs that the plane did not settle and proceeds. The
jobs registry, the triage consumer and the tracker plane end at their
next tick on the ended context, and `Close` does not wait for them (a
pass caught mid-flight returns at its first query; its release is
attempted under a context of its own and `Close` does not wait for it: a
release that lands hands the job over at once, one that does not leaves
the lease to expire and the next boot re-runs it); `Close`
releases every derived lifecycle, so a closed server holds nothing. A
server that is never closed keeps its process-exit semantics. A config
reload that arrives after `Close` has begun, or is in flight when it
begins, SHALL start no plugin host, spawn no process and attach no
generation: the rebuild checks the lifecycle under its mutex after
the previous generation's reap and before anything is written or
spawned.

#### Scenario: A closed server leaves no plane behind
- **WHEN** a server is built and then closed (with or without a
  caller-supplied `JobsCtx`, `TriageCtx` or `TrackerCtx`)
- **THEN** the goroutines of its plugin plane and its tus pool are gone,
  by a goroutine dump, once `Close` has returned (bounded poll for the
  frames' last return), and the count is AT MOST the count before it
  was built (an earlier test's teardown may still be finishing)

#### Scenario: Close settles the plugin plane before the database closes
- **WHEN** the plugin plane has buffered audit rows or an unbooked
  detector describe and `Close` runs
- **THEN** the rows are written and the bookings made before `Close`
  returns, read immediately and without polling, so a database closed
  right after it loses none

#### Scenario: The caller's context still ends the plane
- **WHEN** a test cancels the `JobsCtx` it supplied and waits on
  `WaitPluginTeardown`
- **THEN** the plane settles as before, and a later `Close` returns
  without waiting on it

#### Scenario: A caller-supplied context ends on Close too
- **WHEN** a server is built with its own `JobsCtx`, `TriageCtx` or
  `TrackerCtx` and `Close` runs while the caller has not cancelled it
- **THEN** the jobs registry, the triage consumer and the tracker plane
  (whichever the context drives) end on the context `Close` derived
  from it, and the caller's context itself is NOT cancelled

#### Scenario: A wedged plane does not hang Close
- **WHEN** the plugin plane cannot settle within the bound
- **THEN** `Close` logs "plugins: plane did not settle at close;
  proceeding" and returns, the tus pool's precedent; the worst case is
  the 5 s tus wait plus the 10 s plane wait, 15 s

#### Scenario: A reload after Close starts nothing
- **WHEN** a config reload that would enable plugins arrives after
  `Close` was called, or is blocked reaping the previous generation
  when `Close` begins
- **THEN** no host is loaded, no process is spawned and no generation
  is attached, and the plane's teardown has not been undone

#### Scenario: Close is idempotent
- **WHEN** `Close` is called twice, or after the caller cancelled its
  context
- **THEN** the second call returns at once and nothing panics

## ADDED Requirements

### Requirement: A job lease is measured from its write

A job lease SHALL be measured from its write: the jobs registry's two
lease writers — the claim (`(*db.DB).ClaimJob`) and the renewal
(`(*db.DB).HeartbeatJob`, `internal/db/jobs.go`) — read their clock
INSIDE the write's transaction, after the write has paid the write
pool's connection and, on SQLite, the database's write lock (`BEGIN
IMMEDIATE` on the write pool's DSN, `openSQLite`, `internal/db/db.go`),
and stamp `lease_until` from that reading; a lease is never stamped from
a clock read before the write's waits. The clock stays the injected
seam (`RegistryOptions.Now`, passed through as the function it is): a
test still decides every timestamp, and what changes is only WHEN the
value is read — at the write, never before it. Each writer SHALL return
the stamp it wrote — the value its run's release later compares (the
requirement below). The claim's statement — the `INSERT … ON CONFLICT …
WHERE jobs.lease_until <= ? OR jobs.owner = excluded.owner` steal
predicate — and `db.JobStealMargin` with its cap at a quarter of the TTL
are unchanged. On Postgres `BEGIN` takes no lock: a claim's wait on
another claimant's uncommitted row falls after the reading (one
statement's duration — the stated residual, not a pin); the pool-wait
scenarios below hold on both dialects.

#### Scenario: A claim that waits for the pool writes a live lease

- **WHEN** the write pool's connections are held by the test for longer
  than the TTL while a worker claims with the real clock, and are then
  released — on SQLite its one write connection (`SetMaxOpenConns(1)`,
  `openSQLite`); on Postgres every connection of its pool of eight
  (`startPG`, the standing parity harness)
- **THEN** the claim returns claimed, and the row's `lease_until` read
  after the return is ahead of the real clock by at least half the TTL:
  the lease is live at the commit; the same claim with its clock read
  BEFORE the transaction (the order the product had: sampled at the call,
  before the write paid the pool's lazy first connection) writes a
  `lease_until` in the past by the wait minus the TTL — red; the read
  side is warmed in the pin's setup, so the reading measures the claim's
  residual alone
  (`fix-job-lease-lifetime`, `internal/db` `ClaimJob`, pinned from
  `internal/ops` on both dialects)

#### Scenario: A claim that waits for the write lock writes a live lease

- **WHEN** a second handle over the same SQLite file (the replica shape:
  two serves, or `job run` on cron beside the server) holds the
  database's write lock for longer than the TTL while the first handle
  claims — its own write connection warmed first, so the wait is the
  statement's — and releases it
- **THEN** the claim returns claimed with a `lease_until` live at the
  commit as above; a cure that only TAKES the connection before reading
  the clock and executes without a transaction leaves this lease in the
  past — the lock's wait falls after the reading — while the pool-wait
  scenario stays green under it: the two legs together tell "inside the
  transaction" from "after the connection" — red. This leg is SQLite's:
  `BEGIN IMMEDIATE` is what pays the lock; on Postgres the same
  construction reads the stated residual (measured: a lease 1.8 s in the
  past after a 3 s wait under a 1.2 s TTL, under the cure) and is not a
  pin
  (`fix-job-lease-lifetime`, the same pin's second leg)

#### Scenario: A renewal that waits past the TTL writes a live lease

- **WHEN** a holder renews (`HeartbeatJob`) while the write pool's only
  connection is held for longer than the TTL, and it is then released
- **THEN** the renewed `lease_until` is live at the commit as above — a
  renewal write stalled past the TTL no longer stamps a lease already in
  the past (the first fact's other face: a live holder dispossessed at
  the next tick by its own late renewal); the renewal's clock read before
  its transaction leaves the stamp in the past — red
  (`fix-job-lease-lifetime`, `HeartbeatJob`)

### Requirement: A job's release outlives its loop's cancellation

A job's release SHALL outlive its loop's cancellation: when a job's run
ends — by completing, by the removal's abort (`(*Registry).RemoveJob`,
which cancels the loop's context) or by the serve's shutdown (the
context `(*Registry).Start` was given) — `(*Registry).RunOnce`
(`internal/ops/jobs.go`) releases the lease (`(*db.DB).ReleaseJob`)
under a context DETACHED from the loop's cancellation, so that the
release lands although the loop's context is already cancelled. The
bound SHALL be the write pool's own busy timeout plus five seconds —
`db.SQLiteBusyTimeout`, the constant `openSQLite` puts into its DSN, plus
the family's number, a package variable in `internal/ops` so a test can
shrink it — and it binds EVERY release, a completed run's as much as a
removed one's or a shutdown's: it cuts no wait the pool would itself pay
(SQLite gives up at its busy timeout, and that error is logged), and a
hung pool still cannot pin the goroutine. A release whose write fails
within its bound SHALL be logged at Warn — `job lease release failed:
the expiry covers the handover`, the job, the error — and the expiry
covers that handover. The release SHALL be run-scoped: it zeroes the
lease only while the row still carries the stamp the run last wrote
(`… AND lease_until = ?` — the value the claim returned and each renewal
returned; no migration), so a disposed run's late release never zeroes a
newer run's lease, another worker's or the same instance's own; a
release that matches no row is not a failure. The removal SHALL still
abort the run through the loop's context (the run's context stays the
loop's child). The lease's expiry plus the steal margin SHALL remain what
covers a worker that crashed mid-run, a release that did not land within
its bound, and a shutdown's release that did not land before the pool
closed: wherever the release lands, the handover is its own. The run's
record (`FinishJob`, the `job.finished` event and the `job.run` audit row
of `recordRun`) keeps the loop's context and its best-effort contract:
this change moves the lease's write alone.

#### Scenario: The release lands under a cancelled loop

- **WHEN** a dynamically ensured job's run is in flight on one registry
  (`EnsureJob`), a second registry over the same database ticks for the
  same job, and the holder's `RemoveJob` is called
- **THEN** the run returns at once, and the row's `lease_until` reads `0`
  (released — a state the expiry never writes: an expired lease keeps its
  past stamp until another worker claims) within a wait whose quiet time
  is the release's measured latency, and the second registry's run begins
  at its next tick; the cancelled loop context threaded through the
  release (the product's former line) leaves the stamp in place and the
  handover waits for the expiry plus the margin — red; the release
  dropped altogether reds the same fact
  (`fix-job-lease-lifetime`, `RunOnce`, pinned from `internal/ops`)

#### Scenario: The removal still aborts the run

- **WHEN** the same removal is taken right after a renewal is observed on
  the row (so the next heartbeat tick is a whole beat away) under a TTL
  whose beat is long
- **THEN** the run has returned within a bound shorter than a beat: the
  abort is the removal's own, not the heartbeat's failure at its next
  tick; a cure that detaches the RUN's context with the release's lets
  the run linger until that tick (up to a beat — forty seconds at the
  product's default TTL) — red (`fix-job-lease-lifetime`, `RunOnce`)

#### Scenario: A disposed run's late release does not zero the new run's lease

- **WHEN** the same registry removes a job and re-ensures it while the
  removed run lingers inside a step that does not check its context: the
  new loop's claim reclaims at once by the owner arm with a stamp of its
  own, and the disposed run's release lands after it
- **THEN** the row keeps the new run's stamp — it never reads `0` — and
  the new run is still in flight past its next beats, its renewals
  advancing; the compare removed from the release (the owner alone)
  zeroes the new run's lease and the new run aborts at its next beat on
  a false `job lease lost — aborting run` — red (both dialects: SQLite,
  and Postgres through `startPG`)
  (`fix-job-lease-lifetime`, `ReleaseJob`, `RunOnce`)

#### Scenario: A release that cannot land within its bound is logged, and the expiry covers the handover

- **WHEN** a removed job's release meets the write lock held by another
  handle past the bound — the bound shrunk by the test through its
  package variable (on SQLite the database's write lock; on Postgres the
  job's row)
- **THEN** exactly one Warn is logged — `job lease release failed: the
  expiry covers the handover`, with the job and the error — at the bound,
  and the row's stamp is unchanged: the expiry covers that handover; the
  Warn dropped from the zone leaves the miss silent, an operator unable
  to tell a release from an expiry — red
  (`fix-job-lease-lifetime`, `RunOnce`)
