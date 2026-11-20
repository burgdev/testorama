# case-layer Specification

## Purpose
TBD - created by archiving change add-case-layer. Update Purpose after archive.
## Requirements

### Requirement: Case aggregates
The system SHALL maintain per-case aggregates (flaky%, duration p50/p95, last_seen,
status-change history) updated incrementally on ingest and test run finish, per the spec-01
flaky definition.

#### Scenario: Flaky percentage
- **WHEN** a case shows differing retry statuses in 3 of its last 30 test runs
- **THEN** its flaky% reflects 10% under the trailing-window definition


### Requirement: Reconcile drift guard
A nightly reconcile SHALL recompute aggregates and report drift; unexplained drift raises
a warning rather than silently rewriting history.

#### Scenario: Incremental drift
- **WHEN** incremental maintenance diverges from recompute beyond epsilon
- **THEN** the reconcile job reports the drift and emits a warning metric
