## ADDED Requirements

### Requirement: Terminal dashboard client
A TUI client SHALL render launches, results, case history, and the triage queue from the
public API, stream live launch updates over SSE, and honor NO_COLOR and terminal
capabilities.

#### Scenario: Live launch in a terminal
- **WHEN** a user runs the dashboard and opens a live launch
- **THEN** results stream into the view as they arrive, with the shared status colors,
  and the view recovers cleanly after a reconnect
