# report-surface Specification

## Purpose
TBD - created by archiving change fix-report-back-navigation. Update Purpose after archive.
## Requirements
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
`testrun==<this run>`, this run's defect rows, and BOTH suggestion
lanes: the merge-candidate **suggestions** into this run's defects (the
registry's queue feed, defectId-scoped) and THIS RUN'S PENDING
suggestions (the open fingerprint suggestions whose failures occurred in
this run — the registry's "suggested" state, scoped to the run: a run
with zero confirmed defects still lists them); selecting a defect SHALL
show all tests with that defect in THIS run in the right plane (the
defect's occurrences, joined with the loaded results), where a test
click opens the report's own detail under the #rid push law. Each
defect row keeps an open-the-defect-page affordance, and each pending
suggestion row keeps an open-the-suggestion's-surface affordance (the
registry deep link) plus the confirm tier law: a T0 row (single
occurrence, no merge candidate) confirms in place — the defect is
created, its failures attach, and the tab's rows update live; a tiered
row routes to the registry detail where the consequence strip lives.

The tab's copy SHALL answer the confirmed-vs-pending vocabulary
honestly: defects are confirmed entities, and a failing run's
unconfirmed failures pend as suggestions until a human confirms them.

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

#### Scenario: A failing run with zero confirmed defects lists its pending suggestions

- **WHEN** a run fails and none of its failures matched a confirmed
  defect (every failure fell to the fingerprint-miss tier)
- **THEN** the Defects tab lists the run's pending fingerprint
  suggestions with their per-run occurrence counts — never an empty
  tab over pending triage
- **AND** each row links to the suggestion's own surface (the
  registry's ?s= detail)

#### Scenario: The T0 confirm fires from the run's tab

- **WHEN** a pending suggestion with one occurrence and no merge
  candidate is confirmed on the Defects tab
- **THEN** the defect is created, its failure attaches, and the tab's
  confirmed-defect rows and pending rows update live (no manual
  reload)

#### Scenario: A tiered suggestion routes to the strip

- **WHEN** a pending suggestion is a merge candidate or carries more
  than one occurrence
- **THEN** its confirm verb routes to the registry detail where the
  consequence strip states the merge/attach consequence before it
  fires (one strip implementation, never two)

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

