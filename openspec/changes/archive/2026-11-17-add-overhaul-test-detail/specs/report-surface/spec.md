# report-surface Specification

## MODIFIED Requirements

### Requirement: The report's selection back law

Opening a test result SHALL push, from every open path (tree row,
search hit, a defect's test row in the Defects tab), a browser history
entry that carries the `#<resultId>` hash; browser Back from an open
test detail SHALL deselect and return to the report's overview inside
the report (never navigate away from it), and browser Forward SHALL
re-open the detail. Rapid stepping between results (prev/next buttons
and the arrow keys) SHALL replace the current selection entry instead
of adding entries, so a walk of any length leaves Back landing on the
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

#### Scenario: A defect's test row is its own entry

- **WHEN** a test is opened from the Defects tab's test list and
  browser Back is pressed
- **THEN** Back returns to the defect's test list inside the report,
  never out of the report

## ADDED Requirements

### Requirement: The report's tab sections own the full height

The report's left pane SHALL carry the strip **Tests** / **Meta** /
**Defects** / **Attachments**; the ACTIVE tab's content SHALL take the
full height below the strip (its own scroll), and the filter cluster
and the results tree SHALL render ONLY under Tests (the oracle's own
section anatomy: Results, Metadata, Global Attachments, Global Errors
each own the pane). The session-scoped tab pick SHALL migrate a stored
`summary` value to `tests`. The fresh-run Meta law (a resultless run
opens on Meta) keeps its existing behavior.

#### Scenario: The tree only under Tests

- **WHEN** the viewer picks Meta, Defects or Attachments
- **THEN** the results tree and the filter cluster are not rendered;
  the tab's content fills the pane's height below the strip

#### Scenario: The Tests rename

- **WHEN** the report renders
- **THEN** the first tab reads Tests (not Summary) and a session pick
  stored as summary opens Tests

### Requirement: The Failures tab is retired for the filter equivalent

The failures-by-reason tab SHALL NOT appear; the Tests tab's quick
row SHALL carry a **Failures** toggle that sets the failed+broken
status set (one gesture — the owner: "failures we can just filter
(and use flat view) which gives the same result") and switches the
flat per-case view on; untoggling returns to Total. The tags menu's
message-suggestion lane keeps its lazy failure-groups feed (fetch on
menu open; the not-mounted state stays honest on route-less servers).

#### Scenario: The one-gesture failures filter

- **WHEN** the viewer clicks Failures on the Tests tab
- **THEN** the status set is exactly {failed, broken}, the flat
  per-case list shows, and the Failed/Broken status buttons render
  their own on-states; clicking Failures again returns to Total

### Requirement: The Meta tab is the two-plane metadata surface

The Meta tab's left plane SHALL render the run's properties full
height in the MetadataSection anatomy, sectioned **Environments**
(env.*/environment.*, prefix-stripped), **Executor**
(executor.*/build.*), **Other** (the rest), plus the run's rendered
report links; the right plane shows the run overview (a #rid deep
link still wins — the URL's selection law).

#### Scenario: Environments and Executor, full height

- **WHEN** the Meta tab renders for a run carrying env.*, executor.*
  and other properties
- **THEN** the left plane lists the sections in order with their
  counters, scrolling its own height, and the right plane shows the
  overview

### Requirement: The Defects tab is the run-scoped triage master-detail

The Defects tab's left plane SHALL carry the defects-context
structured filter (status/category/testcase/testrun) scoped
`testrun==<this run>`, this run's defect rows, and the merge-candidate
**suggestions** into this run's defects (the registry's queue feed,
defectId-scoped); selecting a defect SHALL show all tests with that
defect in THIS run in the right plane (the defect's occurrences,
joined with the loaded results), where a test click opens the report's
own detail under the #rid push law. Each defect row keeps an
open-the-defect-page affordance.

#### Scenario: Selecting a defect shows its tests

- **WHEN** a defect is selected on the Defects tab and the run carries
  three of its occurrences
- **THEN** the right plane lists those three tests by name and
  clicking one opens its detail (the URL gains its #rid hash)

#### Scenario: The suggestions ride the tab

- **WHEN** the registry queue carries a merge candidate whose
  defectId is one of this run's defects
- **THEN** the Defects tab lists it under the defects, marked as a
  suggestion with its occurrence count

### Requirement: The Attachments tab is the globals master-detail

The Attachments tab's left plane SHALL list ONLY the run's global
attachments (the detail envelope's globals section: blob attachments
plus stdout/stderr captures) and the Global errors fold, full height;
clicking an attachment SHALL show it in the right plane preview (the
shared AttachmentChip in the expanded pane posture). Per-result
attachment fan-outs SHALL NOT run for this tab.

#### Scenario: Clicking a global attachment previews it right

- **WHEN** a global attachment is clicked on the Attachments tab
- **THEN** the right plane renders that attachment's preview (the
  same classification and viewers the detail's chips use) and the
  left row carries its selected state

### Requirement: The overview's trend bars are run links

The run overview's Trend chart SHALL bind the dashboard's run-link
interaction: each x position's bar carries the pointer cursor, a
click navigates to that run's report (named route, session flags
kept), and a visually-hidden anchor strip carries the same links for
keyboard/screen-reader users.

#### Scenario: Clicking a trend bar opens that run

- **WHEN** a trend bar of an older run is clicked in the overview's
  Trend card
- **THEN** the app navigates to that run's report URL (its
  testrunId), keeping ?nav=0/?show=hidden
