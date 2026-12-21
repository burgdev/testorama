# analytics Specification (delta)

## MODIFIED Requirements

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

#### Scenario: The no-promoted-key day slice rolls on both dialects
- **WHEN** a project's day slice rolls with NO promoted key on SQLite and
  on Postgres
- **THEN** both dialects answer the day's buckets with identical rows (the
  '' value bucket included), and the GROUP BY names an expression, never
  a bare constant: the '' restored as a grouping term reds the Postgres
  leg alone (SQLSTATE 42601) while SQLite stays green — a constant is a
  lawful, grouping-inert term there. The Postgres leg runs on Docker in
  CI and never skips on the dialect

#### Scenario: The promoted-key slice groups by the value expression on both dialects
- **WHEN** a promoted key is set and the day slice rolls on either dialect
- **THEN** the GROUP BY names the capped value expression, and both
  dialects answer identical bucket rows for the same world; a grouping
  term that drops the expression, or a bind argument that replaces it,
  reds the leg on both

#### Scenario: The e2e job's day counts read back on Postgres
- **WHEN** the Postgres end-to-end job ingests testruns and runs the
  rollup job (the one-shot command; the hourly tick never fires inside
  the job's window)
- **THEN** the job's log carries no day-slice failure, and the counts of
  every UTC day the job's uploads touched read back equal to the
  ingested world (the '' milestone bucket, no promoted key set) — on a
  tree where the rollup fails per project the
  job still exits green with empty analytics_daily, so the read-back is
  the pin's load-bearing half
