# Proposal: fix-job-owner-arm-same-instance

<change type="fix-job-owner-arm-same-instance" scope="server-ops, internal/ops">One defect of one arm — the jobs registry's claim predicate (`(*db.DB).ClaimJob`, `internal/db/jobs.go`: `OR jobs.owner = excluded.owner`) lets a registry re-claim its own LIVE lease, so a second concurrent `RunOnce` of the same job on ONE instance runs beside the first (the remote import's loop tick beside its direct goroutine's run; a disposed run beside its re-ensured loop) — reproduced by probe on both dialects (two runs in flight, the row's runs counter at 2, twice the imported rows, one import state torn by interleaved writes); cured by a registry-local in-flight set (`RunOnce` answers `skipped`, no claim at all, while a name is running in THIS registry), the owner arm KEPT for its lawful case (the registry's own ended run whose release did not land — the self-heal at once, not TTL + margin later), the false "the loop only re-claims after a crash" comments corrected in both enqueue routes, the disposed-run re-ensure ruled SKIP (the job starts at the next tick once the old run has left — a delay of at most one step plus the old run's bounded release on top of the loop's own cadence), yesterday's disposed-run scenario rewritten to the cured ordering, every acceptance pinned by behaviour with ITS named mutants on both dialects where the claim runs</change>

## Why

THE FINDING: Opus's alpha.4 train confirmation
(`_work/briefs/train-confirmation-alpha4-opus.md`, Q1, the whole
section), PRE-EXISTING and queued — carried in its own words:

> **Q1 (queue, PRE-EXISTING, not this train): the owner arm runs two
> runs of one job on one instance.** `ClaimJob`'s `OR jobs.owner =
> excluded.owner` lets the same registry reclaim its own LIVE lease.
> Where it bites: the remote import, scheduled and direct
> (`internal/server/routes_schedules.go` and
> `routes_remoteimport.go`). They pair `EnsureJob(Interval: time.Hour)`
> with a goroutine's direct `RunOnce`. An import running past one hour
> is started AGAIN by its own loop's tick, on the same closure and
> `importState`, while the first run's context is live. The comment
> "the loop only re-claims after a crash" is false on one instance.
> The disposed-run case (`internal/live/volume.go` remove/re-ensure) is
> the same arm, named in the landed design's D3. Direction: a
> registry-local in-flight set, so `RunOnce` on a name already running
> in THIS registry reports `skipped`; correct the comment.

THE READING, made mine and REPRODUCED (the probe:
`internal/ops/jobs_ownerarm_probe_test.go`, this lane's evidence, run
on main; logs `~/.tmp-ci/job-owner-arm-logs/01-` and `02-`):

- The owner column is the REGISTRY's instance id —
  `RegistryOptions.InstanceID`, a ULID minted once per registry
  (`ids.New()` when unset, `NewRegistry`), the same value for every
  job of that registry. The arm is therefore registry-wide: ANY two
  concurrent `RunOnce` calls for one name on one registry overlap, not
  just the loop's tick beside a direct run.
- The loop's own ticks are serial (`loop` runs `RunOnce` to completion
  inside its one goroutine): the overlap needs a SECOND caller, and
  the product has three — the remote import's enqueue goroutine
  (`routes_remoteimport.go`'s off-request `go func` → `RunOnce` then
  `RemoveJob`), the scheduled fire's goroutine (the same shape in
  `routes_schedules.go`), and `RunScheduleTick` (whose doc already
  promises "a tick while the background loop holds the lease answers
  {outcome: skipped}" — a promise the owner arm breaks on one
  instance).
- Probe facts, SQLite leg (`01-probe-main.log`): max runs in flight at
  one instant **2**; the jobs row `runs=2` (two claims landed);
  `rows a reader counts for ONE remote import: 18 (one run imports 9)`
  — twice the rows; the one shared import state's write sequence
  `[run1:fetch run2:fetch run1:parse run2:parse run1:ingest
  run2:ingest]` — the tear; run 2 entered while run 1's context was
  live: true. Postgres leg (`02-probe-main-postgres.log`, Docker
  `startPG`): the same overlap, `runs=2`, 15 rows (the second run's
  last step aborted at the removal), the same interleaved tear. The
  probe passes ON MAIN by reproducing the defect; the change's pins
  assert the inverse and red on the uncured tree.
- THE LEDGER'S OWN READING (`TestEnsureJobLeaseExclusive`,
  `exclLedger.overlaps`): the same-instance re-claim is NOT a lawful
  steal. For a pair (the earlier run `a`, the later `b`), `a`'s entry
  read the row naming its own worker (not the dispossessed class), and
  the lapse `b.claimClock − a.leaseUntil` is NEGATIVE (the lease is
  live, TTL ahead) — under the margin, the class the ledger calls
  UNLAWFUL. But the ledger's test builds TWO REGISTRIES (different
  instance ids): the same-owner re-claim is the one construction its
  ledger never names, and the DB predicate explicitly allows it. The
  law must say it is unlawful — and the cure makes it structurally
  unreachable (no claim at all while a run of this registry is in
  flight), not merely detectable after the fact.

## What Changes

1. **The in-flight set** (`internal/ops/jobs.go`): `Registry` gains a
   registry-local set of job names in flight; `RunOnce` checks it
   BEFORE the claim — a name present answers the skipped summary
   (`{"job": name, "outcome": "skipped"}`, the claim-refused path's
   own shape) and writes nothing; the name enters before the claim and
   leaves when `RunOnce` returns (a deferred delete on every path —
   completion, abort, error, a panic's unwind), so the next tick after
   a run's exit claims and runs as before.
2. **The owner arm kept** (`internal/db/jobs.go` UNTOUCHED): the
   predicate's arm is lawful for the registry's own ended run whose
   release did not land (a crashed goroutine's live lease taken back
   at the next tick — the self-heal, not TTL + margin of dead time);
   a dead process is the expiry's plus the steal margin (a restarted
   process is a NEW instance id; the arm never matches it). Pinned.
3. **The comments corrected** (`routes_remoteimport.go`,
   `routes_schedules.go`): the false "the loop only re-claims after a
   crash" line (one per file) states the cured truth — the tick skips
   while the enqueue run is in flight, the re-claim lands only after
   that run has ended.
4. **The disposed-run re-ensure ruled SKIP** (not wait): a step blind
   to its context is unbounded in time; the family never pins a
   goroutine on an unbounded wait (the release's own bound is the
   precedent). The re-ensured job's boot pass answers skipped while
   the disposed run's `RunOnce` is still in flight; the job starts at
   the loop's next tick once the old run has left — a delay of at most
   the old run's remaining step plus its bounded release (up to
   `jobReleaseTimeout`) on top of the loop's own cadence.
5. **The delta** (`openspec/changes/…/specs/server-ops/spec.md`): one
   MODIFIED requirement (scenario-level spans only — the release
   requirement's disposed-run scenario rewritten to the cured
   ordering; its letter untouched) and one ADDED requirement (the
   registry's in-flight law, with its scenarios). Yesterday's
   scenario said "the new loop's claim reclaims at once by the owner
   arm" — under the cure that reclaim lands only after the disposed
   run's `RunOnce` has returned, so the release attempt ALWAYS
   precedes the new claim: the scenario's construction and its red
   line are re-cut; the run-scoped compare stays in the code
   (yesterday's law — its red kept by the pin's replay, §6 of the design).

## Impact

- **Zone**: `internal/ops/jobs.go`, `internal/ops/jobs_test.go` (the
  pins; the Postgres legs in `gc_postgres_test.go` or `jobs_test.go`,
  the implementer's file choice — `startPG` is package-shared), the
  two comment lines in `internal/server/routes_remoteimport.go` and
  `routes_schedules.go`, the change's own files. Nothing else:
  `internal/db/jobs.go` untouched (the arm stays; the
  owner-arm-removed mutant is a test-time edit), `internal/live/
  volume.go` untouched (its comments stay true under the ruling), an
  empty diff under `web/`.
- **The screen**: no pixel moves; a reader sees the DEFECT'S own
  disappearance — one run where two appeared (the import's status
  coherent, one `job.run` audit row and one `job.finished` event per
  import, the row's `runs` counter advancing once). Under A18 (the
  screen decides) and Opus's ruling no screen renders the cell (the
  import status is an API cell: no `web/src` surface names it), so the
  UI review is NOT owed: the code review alone, the logged pair its
  record (§7 of the design; the second review's finding, the master's
  ruling).
- **No migration** (hard rule 4): the set is in-memory; the schema,
  the claim's SQL, `ReleaseJob`, the heartbeat and the release bound
  are byte-identical.
- **Screened by**: the probe (red on main by design, the inverse pins
  green), the vocabulary gate, `dev typos`, `openspec validate
  --strict`, the rooted assembler's `--check --root`.
