# ui-shell Specification

## ADDED Requirements

### Requirement: Deep-linked test detail at every tier

The system SHALL open a single test's detail (the mobile sheet on compact
tiers, the panel on wide) when a URL selects that test, on every viewport
tier.

#### Scenario: Mobile deep link opens the test

- **WHEN** a 390px viewport loads a report URL selecting one test
- **THEN** that test's detail is visible (the sheet), with its History and
  Retries tabs reachable

### Requirement: The last-runs strip fits and identifies

The system SHALL keep the last-runs strip within its pane, always show the
current run, and label every cell with run-identifying text.

#### Scenario: Newest run visible on overflow

- **WHEN** the pane cannot fit all strip cells
- **THEN** the current run's cell remains visible and no horizontal
  overflow escapes the pane
