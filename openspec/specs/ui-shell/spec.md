# ui-shell Specification

## Purpose
TBD - created by archiving change add-ui-shell. Update Purpose after archive.
## Requirements
### Requirement: Live test run view
The UI SHALL show a test run's live progress (counters, arriving results, known-failure
badges) over SSE with automatic polling fallback, pausable by the user.

#### Scenario: Watching a live run
- **WHEN** results stream into a live test run while a user watches
- **THEN** the grid updates in real time without manual refresh, and survives reconnects

### Requirement: Filterable test run list
The test run list SHALL support RSQL chip filtering (suggestions from /query/suggest),
group-by with top-N, sortable configured columns, saved/favorite filters, and URL-state
deep links.

#### Scenario: Shareable filtered view
- **WHEN** a user filters, groups, and copies the URL
- **THEN** opening that URL restores the same view

