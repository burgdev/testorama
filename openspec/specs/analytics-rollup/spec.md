# analytics-rollup Specification

## Purpose
TBD - created by archiving change add-analytics-foundations. Update Purpose after archive.
## Requirements

### Requirement: analytics_daily slice replace
`analytics_daily` SHALL aggregate project x UTC day x [optional promoted
property] x milestone_id with status/verdict counts, duration sums,
new/known fail counters and gate counters (`cnt_gate_runs` fed by a
non-empty per-run gate outcome, `cnt_gate_passed` by outcome 'passed').
milestone_id SHALL be a grouping key from day one; unassigned runs
aggregate to the '' bucket; runs without the promoted property aggregate
to the '' value bucket. Each (project, day, promoted key) slice SHALL be
replaced atomically (DELETE+INSERT in one transaction) as a pure function
of live, non-hidden testruns — re-runs never double, and promoted values
SHALL cap at 256 characters in the bucket key (Postgres btree entry
safety; longer values share a prefix bucket). The promoted-property
winner per run SHALL follow the precedence api > ci > executor >
transform:* > file with first-seen winning ties inside a tier.

#### Scenario: Unassigned runs roll into the NULL bucket
- **WHEN** a project's day contains one assigned and one unassigned run
- **THEN** the day's slice carries two milestone buckets: the milestone's
  id and the '' bucket — never a dropped run

#### Scenario: The slice is idempotent
- **WHEN** the same (project, day, key) slice rolls twice with no world
  change between
- **THEN** the second pass writes the same rows (replace, not append)


### Requirement: Late signals name their days
The incremental walks (run finishes, result writes) SHALL return the
affected (project, run-created-day) slices and the rollup SHALL recompute
them even outside the trailing window — a late batch on an 8-day-old run
re-rolls its own day. Hide/unhide/purge write no created_at anywhere and
SHALL stay the reconcile job's territory.

#### Scenario: The 8-day-old late batch
- **WHEN** results are re-uploaded into a finished run created 8 days ago
  (finished_at never moves)
- **THEN** the results walk names the run's created day and the rollup
  recomputes that day outside the trailing window


### Requirement: Watermarks only advance
Analytics watermark cursors SHALL advance only in keyset order — an
overlapping job pass and a manual CLI pass can never drag a cursor back;
equal positions are no-ops. Concurrent same-slice rollups on Postgres MAY
deadlock; the loser errors and the next idempotent pass heals.

#### Scenario: The stale writer cannot rewind
- **WHEN** an overlapping pass that walked an older chunk tries to write
  its watermark after a newer pass already advanced past it
- **THEN** the cursor keeps the newer position (the guarded upsert
  refuses the rewind)


### Requirement: Promoted-key switch re-rolls bounded history
Changing a project's promoted key SHALL kick a bounded backfill — every
day from the project's first run to today, oldest first, capped (~10
years); history past the cap waits for `job run analytics-reconcile`.

#### Scenario: The switch recomputes the new dimension
- **WHEN** the promoted key changes from '' to 'env'
- **THEN** existing day slices re-roll with the env value dimension and
  the ''-key slices are gone


### Requirement: The retention-tombstone interplay (delivered law)
Retention purges and the analytics surfaces SHALL interact one way: a
purged run's `milestone_cases` stamps are the milestone's surviving
memory — the fill never erases rows whose testrun_id sits in
`run_purge_tombstones`, only a live newer result may supersede them
through the upsert; the rollup instead reflects live truth — any named
day re-roll drops the purged run's contributions honestly (absence, not
zeros). Because the reconcile walk anchors at the earliest surviving
run's created_at, days entirely before that anchor keep their last-rolled
rows: the sealed prefix IS the post-retention history the rollup exists
to preserve. Non-tombstoned stale rows (a live run unassigned or hidden)
SHALL clear on the next fill.

#### Scenario: The purged run leaves the rollup, not the census
- **WHEN** a milestone's only run is retention-purged (tombstone + row
  delete) and the milestone re-fills and its day re-rolls
- **THEN** the case stamps survive every re-fill (the post-retention
  "what was in X" answer) while the day's slice loses the run's counts

#### Scenario: The sealed prefix keeps pre-anchor history
- **WHEN** retention has purged every run older than the earliest
  surviving run and reconcile passes
- **THEN** the older days' analytics_daily rows keep their last-rolled
  counts (the walk starts at the anchor; sealed days are memory, not
  staleness)

#### Scenario: Live evidence supersedes the memory
- **WHEN** a case with a tombstoned stamp receives a newer live result in
  an assigned run
- **THEN** the upsert replaces the stamp with the live final status
