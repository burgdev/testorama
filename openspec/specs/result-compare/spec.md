# result-compare Specification

## Purpose
TBD - created by archiving change add-result-compare. Update Purpose after archive.
## Requirements

### Requirement: Side-by-side result comparison

The UI MUST provide a compare view for any two results, rendering both
documents side by side with per-section diffs: status/duration header,
properties and parameters (changed values flagged), all three stage
groups aligned by step name with added/removed/status-changed steps
marked, error and trace side by side with identical-text detection,
attachments present on only one side flagged, and a metrics delta when
both sides carry the same series.

#### Scenario: Flaky investigation

- **WHEN** a user compares the latest failed result with the last
  passed result of the same case
- **THEN** differing steps, parameters, and errors are visually marked;
  identical sections are detected as identical

#### Scenario: Matrix comparison

- **WHEN** two param-sibling results of one run are compared
- **THEN** the differing parameters are highlighted and step-status
  differences are marked inline


### Requirement: Compare entry points

Compare MUST be reachable by: a "Compare with" picker on the detail
pane (history runs and param siblings offered; default pair latest vs
last-passed), and a deep-linkable compare route taking two result ids.
A two-row selection in a results list SHOULD offer a Compare action.

#### Scenario: Deep link

- **WHEN** /projects/{p}/compare?left=A&right=B is opened
- **THEN** the compare view renders for those two results directly
