# performance Specification

## ADDED Requirements

### Requirement: The scale surfaces are measured

The generator-backed audit SHALL measure the hot surfaces (ingest,
report detail, defects, lists, dashboards, compare, GC) at the
4000/10000/series shapes, publishing numbers with budgets and filing
out-of-budget findings.

#### Scenario: The report detail at 4000 results

- **WHEN** the audit probe opens a 4000-result run's report
- **THEN** the measured wire and query times land in the published
  table with a pass/file verdict
