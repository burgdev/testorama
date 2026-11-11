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

### Requirement: Uploading state word

The TUI SHALL render the uploading state word for a warm-leased live
run everywhere it renders a run's lifecycle word (runs table life
column, run detail chips): `uploading` (the live accent), not `live`.

#### Scenario: The TUI word for a leased run

- **WHEN** a live run carries a warm upload lease
- **THEN** the runs table life column and the detail chips read
  uploading with the pulsing dot grammar

