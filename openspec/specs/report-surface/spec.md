# report-surface Specification

## Purpose
TBD - created by archiving change fix-report-back-navigation. Update Purpose after archive.
## Requirements
### Requirement: The report's selection back law
Opening a test result SHALL push, from every open path (tree row, search hit,
failure-group drill-down), a browser history entry that
carries the `#<resultId>` hash; browser Back from an open test detail
SHALL deselect and return to the report's overview inside the report
(never navigate away from it), and browser Forward SHALL re-open the
detail. Rapid stepping between results (prev/next buttons and the
arrow keys) SHALL replace the current selection entry instead of
adding entries, so a walk of any length leaves Back landing on the
unselected report. Dismissing the selection (the `(< back)` button,
Overview, the close affordance) SHALL replace — a dismissal is not a
navigation.

#### Scenario: Back from a test detail returns to the overview

- **WHEN** a test is opened from the tree and browser Back is pressed
- **THEN** the report stays on screen with the selection cleared (the
  overview pane) and the URL hash empty

#### Scenario: Forward re-opens the detail

- **WHEN** Back has returned to the overview from an opened detail and
  browser Forward is pressed
- **THEN** the same result is selected again (the hash watcher's
  deep-link law)

#### Scenario: Stepping never piles entries

- **WHEN** a test is opened and the next/next stepping is used twice
  before browser Back is pressed
- **THEN** Back lands on the unselected report overview, not on an
  intermediate stepped selection

#### Scenario: The failure-group drill-down is its own entry

- **WHEN** a failure group is opened from the Failures quick filter (the retired tab) and browser
  Back is pressed
- **THEN** Back returns to the unselected report, not out of it

### Requirement: Selection hash writes preserve the URL query
Every navigation that writes or clears the report's selection hash SHALL
preserve the current URL query. The write paths cover select, step,
dismiss, the detail's history-dot deep link, and the history-tab run
links. A
`?nav=0` bare embed SHALL stay bare across selecting and dismissing a
test, and a `?show=hidden` deep link SHALL keep its flag for the
session (subsequent list refetches and fetch-by-id resolutions keep
querying with it).

#### Scenario: Bare embed stays bare

- **WHEN** the report is opened as `/report?nav=0` and a test is
  selected, then dismissed with the `(< back)` button
- **THEN** the URL keeps `?nav=0` throughout and the app shell never
  renders

#### Scenario: The maintainer deep link keeps its flag

- **WHEN** the report is opened as `/report?show=hidden#<rid>` and the
  selection changes
- **THEN** `?show=hidden` remains in the URL and later result fetches
  still carry it

### Requirement: The report tree's styles stay live

Every style rule the report tree ships SHALL render: an SFC's style
block ends at its first closing tag (a literal end tag inside a CSS
comment still closes it), so no rule SHALL sit past the block. The
children reveal animation (opacity + 2px rise, instant under
prefers-reduced-motion), the load-more row and its link-styled button,
the reduced-motion chevron, and the leaf markers (flaky in the amber
unstable family) SHALL live inside the scoped block of
`TreeNodeRow.vue` — verified by a source-scan spec plus DOM presence
of the consuming elements.

#### Scenario: The revived styles stay inside the block

- **WHEN** the tree row SFC is parsed
- **THEN** exactly one style block exists and nothing but whitespace
  follows its close
- **AND** the children reveal keyframes, the load-more rules, both
  reduced-motion rules, and the leaf-marker rules are inside it

#### Scenario: The features render

- **WHEN** an expanded branch with a capped level and a flaky leaf is
  rendered
- **THEN** the children container, the load-more row with its
  "showing N of M: load more" button, and the flaky leaf marker all
  exist in the DOM

### Requirement: Per-run history collapse

The History tab SHALL show at most one entry per testrun (the latest
attempt of the case in that run), with the retry count as a marker
and the current run's entry identified; per-attempt detail remains in
the Retries tab. The collapsed set is the default view, and each
run's earlier attempts SHALL be expandable in place (the attempt-count
marker toggles them).

#### Scenario: A retried case across two runs

- **WHEN** a case has 8 attempts in the current run and 3 in the
  prior run
- **THEN** the History tab lists 2 entries (one per run), each
  carrying its attempt count, and the tab badge reads the same count
  as the list

#### Scenario: The retries are sometimes of interest

- **WHEN** the viewer clicks a run entry's attempt-count marker
- **THEN** that run's earlier attempts expand inline under the entry
  (collapsed again by re-clicking the marker)

### Requirement: Per-variant matrix collapse with base highlight

The Matrix tab SHALL show one row per parameter combination (the
latest attempt), never a duplicate of the base combination, and the
base/current combination's row SHALL be visually highlighted as the
current version. The tab badge SHALL count the rendered rows.

#### Scenario: A two-value parameter with retries

- **WHEN** a case runs with fixation_light On and Off and the On
  combination has retries
- **THEN** the matrix shows exactly 2 rows, On highlighted as the
  current version (a visible marker + row emphasis, never color
  alone)

### Requirement: The columns menu anchored in view

The matrix columns picker SHALL anchor to its trigger and clamp
within the content area, never rendering under the navigation sidebar
or off-screen.

#### Scenario: Opening the columns menu near the left edge

- **WHEN** the viewer opens the columns menu at the table's left edge
- **THEN** the picker renders fully visible, anchored below its
  trigger, clear of the sidebar

