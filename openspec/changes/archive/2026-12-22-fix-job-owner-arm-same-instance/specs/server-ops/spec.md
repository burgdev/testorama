# server-ops Specification (delta)

## MODIFIED Requirements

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
  re-ensured loop's first `RunOnce` answers skipped while the removed
  run's `RunOnce` is still in flight (the registry's in-flight set), and
  the new claim lands only after that `RunOnce` has returned — the
  disposed run's release attempted first — re-claiming by the owner arm
  when the release did not land, with a stamp of its own
- **THEN** from the new claim on, the row keeps the new run's stamp —
  it never reads `0` while the new run is in flight; the zero-read
  window OPENS at the new claim: when the disposed run's release lands
  (the default, nothing holds the lock), the row lawfully reads `0` in
  the release-to-claim gap — a reader's zero of an unclaimed row — and
  a late release zeroing a live run's lease stays closed by the
  run-scoped compare — pinned by REPLAY, the ordering leaving no late
  release to stage: once the new run is in flight, the test itself
  releases with the disposed run's last stamp (`(*db.DB).ReleaseJob`,
  the same registry's instance) and the row keeps the new run's stamp;
  the compare dropped from `ReleaseJob` (the owner alone) zeroes the
  new lease and the new run aborts at its next beat on a false lease
  lost — red; the new run is still in flight past its next
  beats, its renewals advancing; the job's next pass runs at the loop's
  next tick once the disposed run has left (a delay of at most the old
  run's remaining step plus its bounded release — up to
  `jobReleaseTimeout` — on top of the loop's own cadence); the
  in-flight set removed lets the re-ensured loop's first pass reclaim
  at once by the owner arm while the disposed run lingers — two runs
  of one job on one instance — red (both dialects: SQLite, and
  Postgres through `startPG`)
  (`fix-job-owner-arm-same-instance`, `RunOnce`; the scenario re-cut
  from `fix-job-lease-lifetime`'s at-once reclaim, which the in-flight
  set removes)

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

## ADDED Requirements

### Requirement: A registry runs one run of a job at a time

The jobs registry SHALL keep a registry-local set of the job names whose
runs are in flight: `(*Registry).RunOnce` (`internal/ops/jobs.go`),
called on a name already running in THIS registry — whatever the caller
(the loop's tick, the remote import's enqueue goroutine beside its
`EnsureJob` loop, the scheduled fire's goroutine, an embedder's manual
`RunOnce`) — SHALL answer the skipped summary (`{"job": name,
"outcome": "skipped"}`, the claim-refused path's own shape, not an
error) and attempt NO claim: the jobs row is untouched (its `runs`
counter unadvanced, its lease not re-stamped), no `job.run` audit row
and no `job.finished` event are written. The check SHALL come BEFORE the
claim, and the check and the entry SHALL be ONE atomic step under the
registry's lock: one critical section — lock, check, mark, unlock — in
which a name either enters the set or the call reports `skipped` (the
name is marked in the same critical section that finds it absent — no
window between finding it absent and marking it), so of two `RunOnce`
calls of one name racing on one registry — a direct goroutine and a
tick within a microsecond, an embedder's manual call beside a tick —
one enters and the other answers the skipped summary. The name SHALL
leave the set when `RunOnce` returns (a deferred removal on every
return path — completion, the lost-lease abort, a failed claim, a
panic's unwind), so the next tick after a run's exit claims and runs
the job as before. The claim's
steal predicate SHALL stay unchanged — the owner arm
(`OR jobs.owner = excluded.owner`, `(*db.DB).ClaimJob`,
`internal/db/jobs.go`) remains LAWFUL for its own case: the registry
re-claiming its own lease once no run of its is in flight (a run that
ended without its release landing — a crashed goroutine's live lease
taken back at the next tick, not waited out the TTL plus the margin).
A dead process's lease SHALL remain the expiry's plus the steal margin
(a restarted process is a NEW instance id; the owner arm never matches
it), and two registries over one database SHALL keep the lease's law
unchanged: a live lease of another worker is refused at the claim (the
skip), an expired one is stolen past the margin. The remote import's
two callers on one instance SHALL never overlap: while the enqueue
goroutine's run is in flight, the loop's ticks answer skipped; a
reader's history shows one run — one `job.run` audit row, one
`job.finished` event, the imported rows of one pass.

#### Scenario: One instance, one run — the tick skips while the direct run is in flight

- **WHEN** a job is ensured with an interval (`EnsureJob`) and a direct
  goroutine's `RunOnce` runs it, the run's steps outlasting the interval
  (the remote import running past its one-hour window), and the loop's
  tick fires its own `RunOnce` while the direct run is inside its step
  with its context live — on SQLite and on Postgres (`startPG`)
- **THEN** the tick's `RunOnce` answers the skipped summary and writes
  nothing: the row's `runs` counter counts ONE claim, exactly one run
  is in flight at any instant (an overlap ledger counts the entries and
  exits), the shared import state's write sequence is one run's, and the
  imported rows a reader counts are one run's; the in-flight set removed
  reds every one of those facts (two runs in flight, `runs=2`, the
  interleaved tear, twice the rows) — red; the check moved AFTER the
  claim reds the row's `runs` counter alone (the claim's write landed on
  a refusal: the counter advanced, the lease re-stamped) — red
  (`fix-job-owner-arm-same-instance`, `RunOnce`, pinned from
  `internal/ops` on both dialects)

#### Scenario: The entry is atomic — two racing callers of one name

- **WHEN** two `RunOnce` calls of one job name on one registry are
  released together at the entry itself (one barrier: the direct
  goroutine and a tick, an embedder's manual call beside a tick — both
  arrive within a microsecond), the job's step slow enough that both
  runs would be in flight if both passed
- **THEN** exactly one call enters the set and runs the job; the other
  answers the skipped summary in the same critical section and writes
  nothing — the row's `runs` counter counts ONE claim, one run in
  flight at any instant; the atomic step split into a check-then-act
  shape — the check in one critical section, the mark in a second, the
  window between them widened (a test-time edit) — lets both racing
  calls pass and both claim (two runs of one job on one instance,
  `runs=2`) — red
  (`fix-job-owner-arm-same-instance`, `RunOnce`, pinned from
  `internal/ops` on SQLite — the set is registry-local, dialect-blind)

#### Scenario: After the run exits, the next tick runs

- **WHEN** the same job's run has returned (its `RunOnce` completed) and
  the loop's next tick fires
- **THEN** the tick's `RunOnce` claims and runs the job — a second,
  sequential run (the skip binds only while a run is in flight), the
  row's `runs` counter advancing by exactly one per run; the deferred
  removal dropped from `RunOnce` leaves the name in the set forever —
  every later tick answers skipped and the job never runs again — red
  (`fix-job-owner-arm-same-instance`, `RunOnce`)

#### Scenario: The owner arm's lawful case — the same registry's self-heal after its own unreleased lease

- **WHEN** a registry's run has ended with its release made to miss
  (the write lock held by another handle past the shrunk bound — the
  logged miss), the row still carrying that registry's LIVE lease
  stamp, and the same registry's next `RunOnce` claims — on SQLite and
  on Postgres (`startPG`); beside it, a second registry over the same
  database ticks against the live lease and, once the lease is past
  expiry plus the margin, claims and runs (the lease's law unchanged)
- **THEN** the same registry's claim re-claims its own lease AT ONCE by
  the owner arm and the job runs again — no TTL-plus-margin of dead
  time — while the second registry's tick against the live lease was
  refused (skipped) and its post-expiry claim lands by the expired arm;
  the owner arm removed from the claim's WHERE (a test-time edit of
  `ClaimJob`'s predicate) leaves the registry's own unreleased lease
  refusing its own next claim until the lease expires past the margin —
  the self-heal waits — red; the second registry's legs stay green
  under it (the expired arm's law)
  (`fix-job-owner-arm-same-instance`, `ClaimJob`, `RunOnce`)

#### Scenario: The remote import's history is single

- **WHEN** the remote import's enqueue path runs — `EnsureJob` with its
  one-hour interval, the off-request goroutine's `RunOnce`, the
  removal — and the import outlasts the interval so the loop's ticks
  fire while the goroutine's run is in flight
- **THEN** exactly one `job.run` audit row and one `job.finished` event
  exist for the job, and the import's state is written by one run (the
  status route reads a coherent state); the in-flight set removed
  doubles the history (two audit rows, two events, twice the imported
  rows, the torn state) — red
  (`fix-job-owner-arm-same-instance`, `RunOnce`, `recordRun`)
