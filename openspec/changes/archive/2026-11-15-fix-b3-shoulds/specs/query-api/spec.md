# query-api Specification

## ADDED Requirements

### Requirement: Confirmed-numeric fields compare numerically

The system SHALL compare literals on confirmed-numeric fields (the field
registry's numeric kind, e.g. build_order) numerically and SHALL reject
non-finite or non-decimal literals with 400.

#### Scenario: Junk literal on a numeric field

- **WHEN** a filter compares build_order to a non-numeric literal
- **THEN** the response is 400 naming the field

### Requirement: The finisher reads heartbeat-sourced activity only

The system SHALL weigh only heartbeat-sourced property values in the
live-timeout heartbeat term, so a results-file property cannot pin a
run live forever.

#### Scenario: Far-future file-sourced heartbeat

- **WHEN** a live testrun carries a file-sourced _heartbeat_at in the
  far future
- **THEN** the run still times out once its real activity lapses
