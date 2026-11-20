# ui-complete Specification

## Purpose
TBD - created by archiving change add-ui-complete. Update Purpose after archive.
## Requirements

### Requirement: Operational UI surfaces
The web UI SHALL theme all controls (no native select popovers), open a
single-test report view from result rows (right pane/dialog, synthesized
per-result dataset, no viewer fork), list result attachments, perform triage
actions, and show case history — closing the read-only gaps of the shell.

#### Scenario: Test click opens its report
- **WHEN** a user clicks a result row in test run detail
- **THEN** a right pane (dialog on narrow screens) renders the embedded
  report for exactly that test — steps, attachments, retry chain — without
  the suite-selection view, and the URL deep-links back to it

#### Scenario: Themed grouping popover
- **WHEN** the grouping dropdown opens in dark theme
- **THEN** the popover follows the app theme (no OS-default white panel)


### Requirement: Uploading state in the runs list

The runs grid (table + card) SHALL render the live grammar for leased runs:
the pulsing dot + `uploading`, replacing both the bare `live` word and
the `ended?` guess on those rows; the `ended?` inconsistency flag
remains only for live rows with NO warm lease and a stale recorded end
time, and the run's duration keeps ticking while uploading.

#### Scenario: A leased run in the grid

- **WHEN** a live run carries a warm upload lease
- **THEN** its grid row renders the pulsing dot + uploading instead of
  the bare live word, and the ended? flag stays suppressed
