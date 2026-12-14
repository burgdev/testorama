# triage-defects Specification

## ADDED Requirements

### Requirement: The defects registry filters structurally

The defects registry SHALL carry both the text search and the
structured filter (the unified TorFilter), including a test-run
dimension listing only one run's defects.

#### Scenario: Only defects from one test run

- **WHEN** the owner filters the registry to a specific testrun
- **THEN** only defects with occurrences in that run are listed

### Requirement: The run page carries a Defects tab

The test run page SHALL show a Defects tab listing only the defects
related to that run.

#### Scenario: Opening a test run

- **WHEN** the owner opens a test run and picks the Defects tab
- **THEN** the tab lists that run's defects and no others

### Requirement: Filter popups never clip behind the rail

Quick-filter popups on the defects surface SHALL render above the
navigation rail at every viewport tier.

#### Scenario: The Category popup opens

- **WHEN** the owner opens the Category quick filter
- **THEN** the popup is fully visible, overlapping the rail, never
  clipped by it
