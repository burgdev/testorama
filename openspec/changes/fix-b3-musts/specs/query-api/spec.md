## ADDED Requirements

### Requirement: Numeric property filters use a write-time projection

Numeric comparisons on properties SHALL read a maintained DOUBLE
PRECISION projection written at ingest, not a query-time cast; junk
text SHALL never surface as an opaque 500 (Postgres) or silently
match 0 (SQLite). Untyped property equality remains string
comparison; ordering operators use the projection.

#### Scenario: Ordering by a property with junk text present

- **WHEN** a project holds results whose property value is junk text
  and the filter orders by that property
- **THEN** both dialects return the same rows with no 500 and no
  silent zero-matching

### Requirement: The compile conformance matrix

Every field kind × operator pair SHALL compile and execute on both
dialects, with property-scoped text operators (~=) and =isnull=
defined as key-absent semantics; a pair that cannot compile SHALL
fail with a 400 naming the field and operator, never a 500.

#### Scenario: A text operator on a property field

- **WHEN** a filter applies ~= to a property key
- **THEN** the response is either the matched rows or a 400 naming
  the operator and field — never a 500 from broken SQL

### Requirement: Transform plugins run outside the write transaction

The transform plugin chain SHALL execute before the SQLite write
transaction begins; a slow or failing transform SHALL NOT hold or
re-enter the write lock, and a fail-closed transform SHALL store
nothing.

#### Scenario: A slow transform during concurrent writes

- **WHEN** a transform sleeps while other results land concurrently
- **THEN** the other writes complete without blocking on the
  transform

### Requirement: The blob ledger has one owner

The blob ledger SHALL be mutated only through its owning seam, and
the reconcile SHALL count all three referrer tables (results,
run_artifacts, and the third). A blob referenced only by
run_artifacts SHALL keep its ledger row.

#### Scenario: An artifact-only reference

- **WHEN** a sweep pass encounters a blob referenced solely by a
  run_artifacts row
- **THEN** the blob's ledger row survives the reconcile
