## ADDED Requirements

### Requirement: The terminal's pass rate is rounded down

A pass rate the terminal UI prints SHALL be rounded down to its one decimal,
never to the nearest, so that it reads 100 only when every test passed. It
SHALL read the same as the web's dashboard tile for the same run.

#### Scenario: One test short of 2,000
- **WHEN** a dashboard's "pass rate" tile holds a run that passed 1,999 of 2,000
  tests
- **THEN** the terminal reads "99.9%"; a run that passed every test reads
  "100.0%"; rounding to the nearest reds the cell
