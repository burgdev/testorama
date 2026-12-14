# ui-shell Specification

## ADDED Requirements

### Requirement: The defect surfaces in the corrected shape

The test detail's Defects tab SHALL be compact (collapsed defect and
suggestion lists, no run history); the test's history rows SHALL carry
the defect badge (the DFC short id, the reusable tooltip); and the
run's Defects tab SHALL mirror the main defects view (the flat
filterable list, the full detail with the run-scoped tests list).

#### Scenario: The history badge

- **WHEN** a history row's testrun result carried a defect
- **THEN** the row shows the bug icon + DFC-2S4RW67 badge and the
  tooltip carries the full state

#### Scenario: The run tab list

- **WHEN** the reader opens a testrun's Defects tab
- **THEN** the flat list shows the run's defects and suggestions with
  the main view's filters, and the detail pane lists the tests in this
  testrun
