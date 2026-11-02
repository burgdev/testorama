# tui-dashboard Specification

## Purpose
TBD - created by archiving change add-tui-dashboard. Update Purpose after archive.
## Requirements
### Requirement: Terminal dashboard client
A TUI client SHALL render test runs, results, case history, and the triage queue from the
public API, stream live test run updates over SSE, and honor NO_COLOR and terminal
capabilities.

#### Scenario: Live test run in a terminal
- **WHEN** a user runs the dashboard and opens a live test run
- **THEN** results stream into the view as they arrive, with the shared status colors,
  and the view recovers cleanly after a reconnect

