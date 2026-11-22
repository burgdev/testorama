# web-ui-reports Specification

## ADDED Requirements

### Requirement: Result stages collapse with durations and shared-fixture marking

The result detail's step view SHALL make the setup/test-body/teardown
stages collapsible with per-stage durations (setup and teardown
collapsed by default), show per-step durations, mark fixture steps
whose timestamps show they were not re-run in this test (faded, with a
toggle), present the header duration as one clock-iconed row of three
faded/bold values (body-only on mobile), and show the full-name copy
chip as the subtitle per the Allure pattern.

#### Scenario: A class fixture re-listed per test

- **WHEN** a result's beforeStages carry a stage whose time window
  ends before the result's own start
- **THEN** the stage renders faded with the shared-fixture note, and
  the toggle hides it
