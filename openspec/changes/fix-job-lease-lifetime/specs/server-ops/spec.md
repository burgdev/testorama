# server-ops Specification (delta)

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
value is read — at the write, never before it.
The claim's statement — the `INSERT … ON CONFLICT … WHERE jobs.lease_until
<= ? OR jobs.owner = excluded.owner` steal predicate — and `db.JobStealMargin`
with its cap at a quarter of the TTL are unchanged.

#### Scenario: A claim that waits for the pool writes a live lease

- **WHEN** the write pool's only connection (`SetMaxOpenConns(1)`,
  `openSQLite`) is held by the test for longer than the TTL while a
  worker claims with the real clock, and is then released
- **THEN** the claim returns claimed, and the row's `lease_until` read
  after the return is ahead of the real clock by at least half the TTL:
  the lease is live at the commit; the same claim with its clock read
  BEFORE the transaction (the order the product had: sampled at the call,
  before the write paid the pool's lazy first connection) writes a
  `lease_until` in the past by the wait minus the TTL — red
  (`fix-job-lease-lifetime`, `internal/db` `ClaimJob`, pinned from
  `internal/ops`)

#### Scenario: A claim that waits for the write lock writes a live lease

- **WHEN** a second handle over the same database file (the replica
  shape: two serves, or `job run` on cron beside the server) holds the
  database's write lock for longer than the TTL while the first handle
  claims, and releases it
- **THEN** the claim returns claimed with a `lease_until` live at the
  commit as above; a cure that only TAKES the connection before reading
  the clock and executes without a transaction leaves this lease in the
  past — the lock's wait falls after the reading — while the pool-wait
  scenario stays green under it: the two legs together tell "inside the
  transaction" from "after the connection" — red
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
under a context DETACHED from the loop's cancellation and bounded by a
stated timeout, so that the release lands although the loop's context is
already cancelled: the handover to the next worker is the release's, not
the expiry's. The removal SHALL still abort the run through the loop's
context (the run's context stays the loop's child). The lease's expiry plus the steal margin SHALL remain what
covers a worker that crashed mid-run — never a removal's or a shutdown's
handover. The run's record (`FinishJob`, the `job.finished` event and the
`job.run` audit row of `recordRun`) keeps the loop's context and its
best-effort contract: this change moves the lease's write alone.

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
