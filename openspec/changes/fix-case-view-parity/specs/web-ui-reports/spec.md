# web-ui-reports Specification

## ADDED Requirements

### Requirement: The case view shares the run view's shell

The testcase master-detail view SHALL use the run report view's
splitter component, pane behavior, empty-selection overview, left
row anatomy, and filter bar patterns, differing only in the data
fields appropriate to cases.

#### Scenario: Same splitter, same overview

- **WHEN** the cases list renders beside an empty selection
- **THEN** the split divider, pane collapse, and overview state
  match the run report view's components and CSS, and the left
  rows use the run view's row anatomy
