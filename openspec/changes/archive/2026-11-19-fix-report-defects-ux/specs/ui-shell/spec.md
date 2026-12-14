# ui-shell Specification

## ADDED Requirements

### Requirement: The report tree loads without shifting

The tests tree SHALL render once loaded (no visible reflow), with an
open-to-level control beside the hierarchy picker that expands to the
chosen level and marks contained levels active.

#### Scenario: Open to Suites

- **WHEN** the reader clicks the Suites level button
- **THEN** the tree expands to that level and the contained level
  buttons (e.g. Parent, Suite) show active

### Requirement: Tab and collapse state persist in the report

Tab switches SHALL preserve the tree and Meta panes' state (no
rerender, collapse memory) while the report stays open.

#### Scenario: Meta and back

- **WHEN** the reader switches to Meta, collapses sections, returns to
  Tests
- **THEN** the tree renders identically to before the switch

### Requirement: The test view carries the defect surface

The test view SHALL show the same defect master-detail as the defects
view (suggestions clickable with their tests, inline confirm and issue
actions), list the selected test's run history on the left, and mark
defect status (muted/confirmed/suggestion) as an icon in tree rows
with quick-filter access.

#### Scenario: A suggestion confirmed in place

- **WHEN** the reader opens a test's Defects tab and confirms a
  suggestion
- **THEN** the defect updates in place without leaving the test, the
  status icon updates, and no full reload occurs

## MODIFIED Requirements

### Requirement: Filter tokens and quick filters agree

Quick-filter selections SHALL insert real filter tokens; value pickers
SHALL prefill current values; tokens SHALL be inline-editable;
overflow pills SHALL only appear when space genuinely lacks; OR groups
SHALL match the union of their terms.

#### Scenario: The OR group

- **WHEN** the filter is name ~ a or name ~ b
- **THEN** results match either term
