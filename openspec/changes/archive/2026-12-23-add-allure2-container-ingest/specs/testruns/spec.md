# testruns Specification (delta)

## ADDED Requirements

### Requirement: A result's set-up and tear-down are its containers' fixtures

A result's set-up and tear-down stages SHALL be the union of the stages
its own file carries (the staged carrier's beforeStages and afterStages)
and the fixtures of every container paired to that attempt, ordered by
start with ties and untimed stages in document order (the file's own
first). The result's status, start, stop, duration and body SHALL be its
file's own: nothing SHALL be derived from a fixture, and a failed fixture
SHALL be shown with its own status while the result's status stays as
written. The pairing unit SHALL be the attempt, never the case.

#### Scenario: Both sources in one group
- **WHEN** a result file carries a beforeStage starting at 1800 and two
  paired containers carry befores starting at 1900 and 1850
- **THEN** Set up lists them in the order 1800, 1850, 1900, and Test body
  stays the file's own steps

#### Scenario: A failed fixture leaves the result's status alone
- **WHEN** a paired before is failed with a statusDetails and the result
  file says passed
- **THEN** the result stays passed with its own message, and the fixture
  shows failed with its message

#### Scenario: The durations
- **WHEN** a result's befores ran from 1900 to 1990 and the result from
  2000 to 2500
- **THEN** the result's duration is 500 and the fixture's is 90
