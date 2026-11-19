# storage Specification

## ADDED Requirements

### Requirement: Hot read paths are schema-optimized

The report loading, aggregation, defect, and dashboard read paths SHALL
be optimized at the schema level with planner-pinned evidence,
maintaining functionality and the millions-of-runs scale posture.

#### Scenario: The report tree at scale

- **WHEN** a run's report tree loads against a seeded scale fixture
- **THEN** the hot scans run on covering/partial indexes with no heap
  row-loads beyond the data itself, EXPLAIN-evidenced
