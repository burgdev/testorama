# UI completion: themed dropdowns, single-test report pane, attachments, triage actions, cases view

## Why

The UI shell landed its specced core (launches/detail/live/saved filters) but
user testing surfaced gaps: an unthemeable native <select>, no report view on
test click, no attachments, read-only triage, no cases view, no charts.

## What Changes

- **P0 Grouping dropdown**: replace native <select> (LaunchesView) with NSelect
  — popover follows the Naive theme provider (dark popover, themed selection).
- **P1 Single-test report view**: synthesizer emits per-result datasets
  (/report-viewer/{launch}/result/{id}/ — steps/attachments/suite context, one
  test) reusing the SnapshotFor cache discipline; UI opens it as a right pane
  (desktop) / dialog (narrow) from result rows — report view only, no test
  selection tree; golden fetch-contract extended for the per-result variant.
- **P2 Attachments + per-result surface**: results API gains the attachment
  list per result; detail view shows attachment chips (type icons, inline
  preview for images/text, download link) — closes the implementer-flagged gap.
- **P3 Triage actions**: confirm/dismiss suggestions, mute/unmute (with reason/
  until), defect state changes — the read-only window becomes operational.
- **P4 Cases view**: case list (flaky%/muted badges) + case detail (history
  timeline, statuses); first real chart via vue-echarts (status-over-time).
- Chart prefs + metrics views stay in add-metric-history slice 2 (not here).

## Capabilities

### New Capabilities
- `ui-complete`: operational UI surfaces (report-on-test, attachments, triage
  actions, cases) + themed controls
