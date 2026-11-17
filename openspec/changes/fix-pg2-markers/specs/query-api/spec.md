# query-api Specification — DELTA for fix-pg2-markers

## ADDED Requirements

### Requirement: Tree responses cache only on a complete invalidation clock

The grouped-tree response cache (keyed on the request shape plus the
run's outbox marker) SHALL bypass — never store nor serve — any tree
shape whose invalidation clock is incomplete:

- defect grouping (defect state changes emit project-scoped events;
  no run marker moves);
- custom grouping tokens (their levels resolve through project
  settings, which bump no marker);
- filters referencing a milestone ENTITY dimension — `testrun.milestone`
  (name/alias match, including the @current/@previous tokens) or
  `testrun.milestone.status` — because milestone renames, status flips
  and token shifts move no run marker.

Filters over `testrun.milestone.isnull` and `testrun.verdict` (and
every results-grammar field) stay cacheable: assignment changes emit
run-scoped events, and every verdict-writing transaction (ingest,
finish + gate, hide re-derive, repair, quota row deletes) moves the
marker. The consistency law: any committed transaction that changes a
run's classic-grouped tree shape moves the run's outbox marker.

#### Scenario: A milestone-entity filter never populates the cache

- **WHEN** a tree is requested with a filter on `testrun.milestone`
  or `testrun.milestone.status`
- **THEN** the response is a per-request compute — the cache neither
  stores nor serves the shape

#### Scenario: A milestone rename changes the filtered answer

- **WHEN** a milestone-filtered tree answered non-empty and the
  milestone is renamed (an entity-level change that moves no run
  marker)
- **THEN** the next filtered tree request reflects the rename (the
  name match no longer holds), because the shape was never cached
