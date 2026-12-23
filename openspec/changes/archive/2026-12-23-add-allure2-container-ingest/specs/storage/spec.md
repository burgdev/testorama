# storage Specification (delta)

## ADDED Requirements

### Requirement: Result fixtures are stored by source uuid

`test_results` SHALL carry `source_uuid` (the result file's own `uuid`
field; empty for a file without one and for every non-Allure-2 format)
under a partial index on (testrun_id, source_uuid). The table
`result_containers` SHALL hold one row per landed container version per
child: the child uuid, the container's identity (wire uuid, else file
name), the registry file name and version, the `befores` and `afters`
entries as written (through the compressed-content codec), unique per
(testrun_id, filename, child_uuid), indexed by (testrun_id, child_uuid),
cascading with its testrun. An empty child string SHALL land no row; a
child named twice SHALL land one row. The result's `steps_json` SHALL stay
the result file's own bytes. No backfill of `source_uuid` SHALL run.

#### Scenario: The column and the table
- **WHEN** a result file carrying a uuid and a container naming it land
- **THEN** the result row carries the uuid, one result_containers row
  stands for the child, and the result's steps_json equals its file's
  steps

#### Scenario: Replacement and the run's purge
- **WHEN** a changed container replaces its rows, and when the testrun
  is purged
- **THEN** the identity's earlier rows are gone at the replacement, and
  every row of the run is gone at the purge

#### Scenario: An empty child pairs with nothing
- **WHEN** a container's children carry an empty string beside a real uuid,
  in a run holding a result without a uuid
- **THEN** the empty child lands no row, the uuid-less result gains no
  fixture, and the real child pairs

#### Scenario: No backfill
- **WHEN** the migration runs over rows ingested before it
- **THEN** their source_uuid stays empty and their stored containers
  pair with nothing
