# run-verdict Specification

## Purpose
TBD - created by archiving change add-run-verdict-known-fails. Update Purpose after archive.

## Requirements

### Requirement: Defect-aware verdict derivation (single source of truth)
The testRun verdict SHALL be derived from the run's failing results and
their defect knowledge by one normative function: `passed` = zero
failing results (failed or broken — broken counts as a fail, skipped
and unknown-status results never count; an empty run finished honestly
derives passed); `unstable` = fails exist AND every fail links to an
OPEN defect; `failed` = at least one unknown fail (no link, or links
only to resolved/closed defects). Open defect state = new | known
(the triage plane's set); a fail is linked when a defect is attached to
the result (occurrence) or linked to its case.

#### Scenario: All fails known

- **WHEN** a finished run's every failing result links to an open defect
- **THEN** the run's verdict is `unstable` and `newFails` is 0

#### Scenario: One unknown fail

- **WHEN** one failing result links only to a fixed defect (or nothing)
- **THEN** the verdict is `failed` regardless of the other known fails


### Requirement: Snapshot at finish (history never rewrites)
At the lifecycle=finished transition — explicit finish, implicit batch finish, and heartbeat-timeout finish alike — the verdict AND the `knownFails` / `newFails` counters SHALL be
computed from the defect state at that exact moment, in the transition's transaction, and
stored. No later read, defect transition, or re-finish (idempotent) MAY rewrite the stored
values.

#### Scenario: Defect resolves after the finish

- **WHEN** a defect linked to a snapshotted fail transitions to
  fixed/verified/invalid after the run finished
- **THEN** the stored verdict and counters stay unchanged

#### Scenario: Straggler batch after the finish

- **WHEN** a batch lands on an already-finished run (only closed runs
  reject batches) and a snapshot fail's defect has since closed
- **THEN** the plain per-status counters refresh with the batch's
  results while the stored verdict and the knownFails/newFails split
  stay frozen at their finish-time values

#### Scenario: Idempotent re-finish

- **WHEN** an explicit finish is called on an already-finished run
- **THEN** no recompute happens and the stored snapshot is returned

### Requirement: Live knownFailsResolvedSince badge
Current reads (run list, run detail, report status) SHALL expose
`knownFailsResolvedSince`: the count of the run's fails that now link
only to defects closed AFTER the run's finish snapshot. It is computed
at read time and never stored or mutated into the snapshot; a defect
closed before the finish never counts.

#### Scenario: Badge counts post-finish resolutions

- **WHEN** a run finished unstable and one of its defects later fixes
- **THEN** reads report the stored `unstable` snapshot plus
  `knownFailsResolvedSince: 1`


### Requirement: Surfacing (rows, RSQL, SSE, report status)
Run list/detail rows SHALL carry the per-status counters plus
`knownFails` and `newFails`; the RSQL `verdict` field SHALL filter on
the presented vocabulary (`failed | unstable | passed`) with
`known_fails` / `new_fails` numeric fields; the SSE `testrun.finished`
event SHALL carry the snapshot verdict + counters; the report-status
JSON SHALL carry the same fields (verdict, knownFails, newFails,
knownFailsResolvedSince).

#### Scenario: RSQL verdict filter

- **WHEN** filtering `verdict==unstable`
- **THEN** exactly the runs whose snapshot has fails, all known, match

#### Scenario: Ordering by verdict sorts by severity

- **WHEN** listing runs with `order=verdict`
- **THEN** rows sort by severity — passed, then unstable, then failed
  (descending: failed first) — never by the accidental alphabetical
  order of the presented strings
