## ADDED Requirements

### Requirement: Unit-test subsumption trim

The server suite SHALL drop non-server unit tests whose every
assertion an integration test already exercises end-to-end, and SHALL
keep unit tests that pin assertions no integration test pins or that
test pure functions without integration reachability.

Rationale (owner ruling, verbatim): "1a, do unit drops" — option 1a
accepts 578 server ITs as the floor; the unit-trim pass is the
remaining half of the original "integration tests should cover most"
ruling.

#### Scenario: A unit test fully covered by an IT

- **WHEN** a non-server unit test's assertions all appear in an
  integration test exercising the same code path end-to-end
- **THEN** the unit test is dropped and the drop table records the
  subsuming IT

#### Scenario: A unit test pinning an un-covered assertion

- **WHEN** a unit test asserts an edge case no integration test
  exercises
- **THEN** the unit test is kept

#### Scenario: Coverage floor

- **WHEN** the trim completes
- **THEN** Tier 2 coverage remains at or above the 79.9% bar
