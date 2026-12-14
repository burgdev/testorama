## ADDED Requirements

### Requirement: Per-run upload content dedup

The direct upload path SHALL skip a result file whose content hash
already landed in the same testrun (counted as deduped in the
response), and SHALL land files with new content normally.

#### Scenario: Uploading the same directory twice

- **WHEN** the same report directory uploads twice to the same
  testrun
- **THEN** the second upload imports 0 results and reports every
  file as deduped; the run keeps exactly one result set

#### Scenario: A real retry still lands

- **WHEN** a result file carries changed content (different status,
  timing, or message) for a case already in the run
- **THEN** it lands as a new result and renders as a retry

### Requirement: The duplicate collapse repair

A repair command SHALL collapse content-identical result rows within
each run (keeping the earliest per identity), recompute the affected
aggregates, and offer a dry-run mode.

#### Scenario: Repairing a multiplied run

- **WHEN** the repair runs on a run with 2698 rows of which most are
  content-identical re-landings
- **THEN** the run collapses to its true result set and history
  shows one entry per real attempt per run
