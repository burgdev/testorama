# web-ui-reports Specification

## Purpose

The embedded Allure report viewer: tree, tabs, meta, history and attachments — the run-scoped results surface and its URL and selection laws.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `report-surface` — 28 requirements — the report page anatomy, tabs, selection and URL laws
- `reports` — 10 requirements — the embedded Allure viewer and its contracts
- `report-grouping` — 3 requirements — grouping tabs from settings and remembered choices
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

Below the wide tier, a test result opened while the run-summary sheet
is open (`#summary`, the Overview button's destination) SHALL keep its
selection and SHALL add exactly one history entry: the selection's own
push, whose canonical hash drops the summary segment. No further
navigation SHALL be issued on the selection's behalf from the
selection's state (a write decided before the route has moved reads
the previous hash and supersedes the push). Browser Back from that
detail SHALL return to the run-summary sheet on its own `#summary`
entry, a second Back SHALL land on the bare report, and no two
adjacent history entries SHALL carry the same report URL. A route
hash that carries both a result id and the summary segment (a
hand-made link; no write of the report produces it) SHALL settle, by
a replace, on the selection's canonical hash.

A tab's pick (the hash's `pick` segment, of either kind: the Defects
tab's row or the Attachments tab's) SHALL be its own history entry at
every tier: a pick PUSHES, from every open path; stepping it (the
Defects tab's pager, the arrow keys in its sheet and in its wide pane)
SHALL REPLACE the entry, so a walk of rows leaves Back on the list (the
Attachments tab has no step); dismissing it (the sheet's Back, Escape
and backdrop, the pane's close verb, the picked Attachments row's own
toggle, the Overview verb from 1024, the header back's pop) SHALL
REPLACE the segment away. Below 1024, over a pick kept under another
tab, the Overview verb is no dismissal: it PUSHES the run-summary
sheet's own entry and the pick is dropped with it (the summary segment
never shares a hash with a pick); browser Back from the run-summary
sheet returns to that tab with the pick standing unshown. A test opened
from the picked row's tests list SHALL push its selection with the pick
kept beside it, and browser Back from that test SHALL return to the
picked row's detail, inside the report. A pick
made while a test is open SHALL replace (the open test keeps the detail
location until it closes; no entry that Back would pop to an identical
view). A pick that changes because the picked row itself changed (a
suggestion confirmed into its fresh defect, a merge's survivor) SHALL
replace.

THE WIDE PANE's TITLED KEYS ACT FROM THE PANE: while the Defects tab's
detail owns the wide plane (a pick stands and no test is open), the pane's
keydown SHALL answer the keys its bar's titles promise from inside the pane
(the registry's own posture): ← and → SHALL step the pick, replacing, never
in a field or a tab strip (those own their arrows); Escape SHALL run the
close ladder the close verb runs (the full-width state first, then the
pick's dismissal), and an Escape a layer above consumed SHALL never reach
it; Shift+F SHALL toggle the detail's full width. THE SHEET's STEP NEVER
CLOSES THE SHEET: below 1024 a step (the arrows from the sheet's frame,
the pager's verbs) SHALL keep the sheet's layer (one layer across the step,
no leave and enter motion) and the focus where the step found it.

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

#### Scenario: A selection under the run-summary sheet keeps the selection

- **WHEN** below the wide tier the run-summary sheet is open on
  `#summary` and a leaf of the tree is picked
- **THEN** the route settles on `#<resultId>`, the sheet shows that
  test's detail, and the selection stands (no replace follows the
  push)

#### Scenario: Back from a detail under the sheet reopens the overview sheet

- **WHEN** a test was picked under the run-summary sheet and browser
  Back is pressed once, then once more
- **THEN** the first Back shows `#summary` with the sheet labelled
  "Run overview", and the second shows the empty hash with the sheet
  closed; each Back moves

#### Scenario: A hand-made link carrying both settles on the selection

- **WHEN** the report is opened on a hand-made `#<resultId>&summary`
  link
- **THEN** the route settles on `#<resultId>` by a replace (the
  history's length unchanged by the fold) and the sheet shows that
  test's detail

#### Scenario: Back from a picked row returns to the list

- **WHEN** a row of the Defects tab is picked, at any tier, and browser
  Back is pressed
- **THEN** the pick's detail closes and the tab's list shows where it
  was, the hash back to `#tab=defects`; browser Forward re-opens the
  pick

#### Scenario: Stepping the pick never piles entries

- **WHEN** a row is picked and the pick's pager steps twice before
  browser Back is pressed
- **THEN** Back lands on the list, not on an intermediate row

#### Scenario: The pick's dismissal is not a navigation

- **WHEN** the pick's detail is dismissed by its close affordance (the
  sheet's Back row or Escape below 1024, the pane's close verb, the
  Overview verb or the report header's `(< back)` from 1024)
- **THEN** the history's length is unchanged and browser Back never
  re-opens the dismissed pick

#### Scenario: A pick under an open test adds no entry

- **WHEN** a test is open and the viewer picks another row
- **THEN** the history's length is unchanged, the open test keeps the
  detail location, and the picked row's detail shows once the test
  closes

#### Scenario: Back from a test under the sheet returns to the pick

- **WHEN** below the wide tier a test was opened from the picked row's
  tests list and browser Back is pressed once, then once more
- **THEN** the first Back shows the picked row's sheet with its tests
  list on `#tab=defects&pick=<id>`, and the second shows `#tab=defects`
  with the sheet closed; each Back moves

#### Scenario: The pane's titled keys act from the pane

- **WHEN** a Defects tab row is picked at the wide tier, focus rests on
  the pane's bar and →, then ←, Escape and Shift+F are pressed in turn
- **THEN** → steps to the next row and ← back (the hash replaced each
  time), Shift+F toggles the detail's full width, and Escape closes the
  full-width state first and the pick by its second press; an arrow
  inside the detail's own field or tab strip moves no pick; the
  test-selected pane keeps its own pager law

#### Scenario: A step keeps the sheet open

- **WHEN** a Defects tab row is picked below the wide tier, focus rests
  inside the sheet and the pager steps three times (the arrows, then the
  Next verb)
- **THEN** each step replaces the pick, the sheet's layer is one across
  the three steps (no leave and enter motion) and focus stays where the
  step found it

#### Scenario: Back from an attachments pick returns to the list

- **WHEN** an Attachments tab row is picked, at any tier, and browser Back
  is pressed
- **THEN** the preview closes and the tab's list shows where it was, the
  hash back to `#tab=attachments`; browser Forward re-opens it

### Requirement: Selection hash writes preserve the URL query
Every navigation that writes or clears the report's selection hash SHALL
preserve the current URL query, except the keys that belong to the test shown:
the open tab, the fullscreen rung and any key a requirement gives to the test
alone. Selecting, stepping to and dismissing a test SHALL drop those. The write
paths cover select, step, dismiss, the detail's history-dot deep link, and the
history-tab run links; the last two open the same test in another run and SHALL
keep the open tab. A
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

#### Scenario: A history link keeps the tab

- **WHEN** the reader is on History and follows a row to the same test in
  another run
- **THEN** that run's report opens the test on History

### Requirement: The report tree's styles stay live

Every style rule the report tree ships SHALL render: an SFC's style
block ends at its first closing tag (a literal end tag inside a CSS
comment still closes it), so no rule SHALL sit past the block. The
reveal animation of the rows an expanded branch brings (opacity + 2px rise,
instant under prefers-reduced-motion), the load-more row and its link-styled
button, the reduced-motion chevron, and the leaf markers (flaky in the amber
unstable family) SHALL live inside the scoped block of the component that
renders them — verified by a source-scan spec plus DOM presence
of the consuming elements.

The reveal SHALL play only for rows that the reader's own expand brings, and
only once. A row that the scroll, a filter or a live update mounts SHALL
appear without motion.

#### Scenario: The revived styles stay inside the block

- **WHEN** the tree's row SFC is parsed
- **THEN** exactly one style block exists and nothing but whitespace
  follows its close
- **AND** the reveal's rule, the load-more rules, both
  reduced-motion rules, and the leaf-marker rules are inside the block of the
  component that renders their elements

#### Scenario: The features render

- **WHEN** an expanded branch with a capped level and a flaky leaf is
  rendered
- **THEN** the branch's child rows, the load-more row with its
  "showing N of M: load more" button, and the flaky leaf marker all
  exist in the DOM

#### Scenario: A row mounted by the scroll does not animate

- **WHEN** the reader expands a branch and then scrolls new rows into the
  window
- **THEN** the branch's rows revealed once, and no row the scroll mounted
  runs an animation

### Requirement: Per-run history collapse

The History tab SHALL show at most one entry per testrun (the latest
attempt of the case in that run), with the retry count as a marker
and the current run's entry identified; per-attempt detail remains in
the Retries tab. The collapsed set is the default view, and each
run's earlier attempts SHALL be expandable in place (the attempt-count
marker toggles them).
The latest attempt of a run SHALL be one rule's, whatever order the rows
arrive in: the attempt with the greatest start time, ties by the greater
sequence (the start-time rule, the case page's strip's own). A run's
earlier attempts SHALL stand newest first by the same rule, and the
entry's representative SHALL feed every reader of the entry: its status,
its chips and the client filter's match.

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

#### Scenario: The wire answers the older attempt first

- **WHEN** a run's two attempts arrive with the older first
- **THEN** the entry's status, chips and filter match are the newer
  attempt's, and the earlier attempt stands under the entry; the entry
  taking the first row reds the pin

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
each own the pane).

#### Scenario: The tree only under Tests

- **WHEN** the viewer picks Meta, Defects or Attachments
- **THEN** the results tree and the filter cluster are not rendered;
  the tab's content fills the pane's height below the strip

#### Scenario: The Tests rename

- **WHEN** the report renders
- **THEN** the first tab reads Tests (not Summary)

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

#### Scenario: The Links section prints the server's label
- **WHEN** the report status carries `links` whose entries read `{label, url}` (declared `report.links` entries, rendered templates and the repository links)
- **THEN** each safe entry renders an anchor whose text is its label beside the icon, an entry whose URL fails the safe-href helper renders its label as inert text, and the client reads `label`, the key the server sends (never `name`)

### Requirement: The Defects tab is the run-scoped triage master-detail

The Defects tab SHALL be a run-scoped master-detail with no picker: its
left plane carries the defects-context structured filter
(status/category/testcase/testrun) scoped `testrun==<this run>`, this
run's defect rows and its pending suggestions as one flat list, and its
detail is the report's one detail location (the right plane from 1024,
the sheet below: `web-ui-defects`, "The run page carries a Defects
tab"). Clicking a test of the picked row's tests in THIS run SHALL open
the report's own detail under the #rid push law with the pick kept
beside it; the master-detail SHALL never demand a close-first gesture
to change rows (the picked row's detail returns when the open test
closes). An open test SHALL keep the detail location until it closes.
With no row picked and no open test the wide plane shows the run overview.

THE AUTO-PICK IS THE WIDE PANE'S OWN: when the tab's rows land with no
pick in the URL and the report is at the wide tier, the first row of
the unified list SHALL be the pane's content (view state: nothing is
written to the URL and no history entry is added); below the wide tier
nothing SHALL be picked by default, and a flip away from the wide tier
SHALL drop the auto-pick (a URL pick stays).

THE HAND-OFF: a pick whose row left the tab's feeds when they land (the
defect feed after its filter, the queue feed after a confirm or a
dismiss) SHALL hand itself, by a replace, to the first row of the
unified list, or clear honestly by a replace when none remain. A pick
SHALL be handed on only when its row left the feeds: a picked
suggestion that the queue feed still lists SHALL stay picked when the
defect feed re-lands.

#### Scenario: A test opens right, the list stays

- **WHEN** a test of the picked row's tests is clicked
- **THEN** its detail opens in the right plane (the URL gains its #rid
  hash and keeps the pick) while the left plane still lists the row's
  tests, the open test's row marked selected

#### Scenario: A pick under an open test waits for the test

- **WHEN** a test is open and the viewer picks another row
- **THEN** the pick is written by a replace, the open test keeps the
  detail location, and the picked row's detail shows when the test
  closes

#### Scenario: The wide pane opens alive

- **WHEN** the tab's rows land at the wide tier and the URL carries no
  pick
- **THEN** the first row of the unified list is the pane's content,
  banded, and the URL is not written

#### Scenario: The hand-off

- **WHEN** the picked row leaves the tab's feeds
- **THEN** the pick hands itself by a replace to the first row of the
  unified list; with no row left it clears by a replace

#### Scenario: A picked suggestion survives a refetch

- **WHEN** a suggestion row is picked and the defect feed re-lands with
  the queue feed still listing that suggestion
- **THEN** the pick stays on it

#### Scenario: The suggestions ride the tab

- **WHEN** the registry queue carries a merge candidate whose
  defectId is one of this run's defects
- **THEN** the Defects tab lists it below the test list, marked as a
  suggestion with its occurrence count

### Requirement: The Attachments tab is the globals master-detail

The Attachments tab's left plane SHALL list ONLY the run's global
attachments (the detail envelope's globals section: blob attachments
plus stdout/stderr captures) and the Global errors fold, full height;
clicking an attachment SHALL show it in the report's ONE detail
location (the shared AttachmentChip in the expanded pane posture): the
right plane preview from 1024, the detail sheet below (the primitive the
test details and the Defects tab's pick use: a dialog labelled "Attachment
preview" whose Back row reads "Attachments", no title, the list mounted
under the overlay). Per-result attachment fan-outs SHALL NOT run for this
tab. The tab SHALL open with no row picked at any tier (no auto-pick). THE
PICK IS URL STATE AT EVERY TIER, of one kind: the hash's `pick` segment
carrying the artifact's wire id (a bare id: the kind is the id's own
grammar, "The report's tab rides the URL hash"). Every reader of the pick
SHALL judge its kind, and a tab SHALL read its own kind's pick alone: the
Defects tab's hand-off, auto-pick and close never act on an attachments
pick, and the Attachments tab never bands or shows a `dfc_`/`sug_` id. A
pick of this kind whose row the landed globals do not name (a re-land with
the section
absent, a retention tombstone) SHALL clear by a replace, the hash's other
segments kept, judged only once the run's detail envelope has landed for
this run.

#### Scenario: Clicking a global attachment previews it right

- **WHEN** a global attachment is clicked on the Attachments tab
- **THEN** the right plane renders that attachment's preview (the
  same classification and viewers the detail's chips use), the
  left row carries its selected state and the hash reads
  `#tab=attachments&pick=<id>`

#### Scenario: A picked row opens the sheet below the wide tier

- **WHEN** a global attachment row is tapped at 390 with touch, or
  opened by Enter, below 1024
- **THEN** the detail sheet opens over the mounted list, labelled
  "Attachment preview" with no title, its Back row reading
  "Attachments", carrying the expanded preview; Back, Escape and the
  backdrop close it through the URL and focus returns to the row

#### Scenario: The tab opens unbanded

- **WHEN** the report opens on `#tab=attachments` at any tier
- **THEN** no row is banded, no sheet opens and the plane shows the
  tab's own unpicked payload at wide

#### Scenario: A shareable attachments pick

- **WHEN** the report is opened at `#tab=attachments&pick=<id>` naming
  a listed row, at any tier
- **THEN** the row is banded and its preview is open (the plane from
  1024, the sheet below); an attachments pick naming no row of the landed
  globals clears by a replace and the report renders beneath it

#### Scenario: The pick composes and is kept

- **WHEN** an attachments pick stands and another tab is clicked, or
  the picked row is clicked again, or the Overview verb fires below
  the wide tier from another tab
- **THEN** the tab click keeps the pick unshown (its preview returns
  with the tab), the second click drops it by a replace, and the
  Overview push drops it with the summary segment; the Defects tab's
  entry under such a pick still auto-picks its first row at wide and
  closing that auto-pick leaves the hash untouched

#### Scenario: The chip's island verbs are named and take the floor by the pointer

- **WHEN** a global attachment's preview is open in the detail sheet at 390 or 820 with touch on, or on the wide plane at 1024 with touch on, in either theme
- **THEN** every island verb of the chip (the rendered or source switch, the syntax toggle, fullscreen, download) carries an accessible name (its `aria-label` and `title` through the island's props, the text its wrapper used to carry) and hits at least 44 by 44, and axe over the sheet or the chip reports no `button-name` failure; at 1440 with a mouse the verbs stay 24 by 24; on the tip no verb carried a name (axe `button-name` critical: two for a text attachment, three for a CSV or HTML one) and at 820 and 1024 with touch on they hit 24 by 24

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

### Requirement: The report's tab rides the URL hash

The active run-summary tab SHALL live in the URL hash, never in
session storage; the per-project `tor.report.paneTab` pick SHALL NOT
be read or written. The hash grammar SHALL extend the existing
`#<resultId>` selection law with `&`-joined segments (result ids are
`encodeURIComponent`-escaped, so `&` and `=` never collide):

- `#<rid>` — that result selected, Tests active (the legacy deep
  link, unchanged: every existing share link keeps its meaning)
- `#tab=<key>` — that tab active, nothing selected
- `#<rid>&tab=<key>` — both facts (a test opened from a non-Tests
  tab keeps the tab beside the selection)
- `pick=<id>` — a tab-local picked row, its KIND the id's own grammar
  (a defect's `dfc_…` or a suggestion's `sug_…` is the Defects tab's
  pick; a run artifact's bare id is the Attachments tab's): so
  `#tab=defects&pick=<id>` and `#tab=attachments&pick=<id>` are
  shareable picks, and a pick segment with no tab segment reads on its
  kind's tab

An unknown `tab` value SHALL fall back to the no-param default. A tab
interaction (click or the strip's arrow keys) SHALL push a history
entry carrying the explicit `tab=` segment (even for Tests — an
explicit pick must outrank the fresh-run default); with a result open
the rid SHALL ride beside the tab segment. Dismissing a selection
SHALL keep the hash's own tab segment (or none) — a dismissal never
pins the fresh-run default into the URL.

The canonical order of the segments SHALL be the result id, `tab`,
`pick`, then `summary`. A pick write SHALL carry its own tab
(`tab=defects` or `tab=attachments`) and SHALL drop the summary segment
(a pick takes the run-summary sheet over, as a selection does). Selection and tab writes SHALL keep the
pick the hash carries: neither is a dismissal of the pick, and the
selection's canonical hash keeps it. A malformed or unknown `pick`
value SHALL read as absent, and the report SHALL render beneath it. A
route hash that carries a pick without the tab segment, or a pick of
either kind beside the summary segment (a hand-made link; no write of
the report produces it) SHALL settle, by a replace, on the same facts
in the canonical order: the pick's own `tab=<key>` and `pick=<id>`, the
summary segment dropped.

#### Scenario: Opening a run with no tab hash

- **WHEN** the report opens on a run with results and the URL carries
  no `tab=` segment
- **THEN** Tests is the active tab, regardless of any tab an earlier
  visit may have left in the session store

#### Scenario: A shareable tab link

- **WHEN** the report is opened at `#tab=defects`
- **THEN** the Defects tab is active and the hash stays in the URL

#### Scenario: The tab back law

- **WHEN** the viewer clicks a second tab and presses browser Back
- **THEN** the previous tab is active again inside the report — the
  tab click pushed a history entry, Back popped it

#### Scenario: Both facts in one hash

- **WHEN** a test is opened from the Defects tab's test list and the
  URL is shared and re-opened
- **THEN** the report restores the Defects tab AND the selected test

#### Scenario: The fresh-run Meta law under the hash

- **WHEN** a run with zero results opens and the URL carries no
  `tab=` segment
- **THEN** Meta is the active tab and the hash is NOT written (the
  auto-pick is the no-param default, never a navigation); when
  results land, the default returns to Tests exactly once — unless
  the viewer picked a tab (the `tab=` segment outranks the law, so
  an explicit Tests pick stays Tests)

#### Scenario: A shareable pick link

- **WHEN** the report is opened at `#tab=defects&pick=<id>` naming a
  row of the tab
- **THEN** the Defects tab is active and that row's detail is open (the
  right pane from 1024, the sheet below), the row banded; a bare
  artifact id in the segment reads on the Attachments tab alike

#### Scenario: A pick without its tab segment reads on its kind's tab

- **WHEN** the report is opened at `#pick=<id>` with no `tab=` segment
- **THEN** the route settles, by a replace, on `#tab=attachments&pick=<id>`
  for a run artifact's bare id (the Attachments tab active, its preview
  open) and on `#tab=defects&pick=<id>` for a `dfc_` or `sug_` id

#### Scenario: The pick composes with a selection and a tab switch

- **WHEN** a pick stands and a test is opened, or another tab is
  clicked
- **THEN** the hash keeps the pick beside the new fact
  (`#<rid>&tab=defects&pick=<id>`, `#tab=<key>&pick=<id>`); under the
  other tab the pick stands unshown (no sheet below 1024, the plane back
  to its own payload at wide: a test, the overview or the Attachments
  tab's preview) and its detail returns with the pick's tab

#### Scenario: A hand-edited pick never breaks the report

- **WHEN** the hash carries an undecodable `pick` value, or an id no
  row of the tab has
- **THEN** the report renders: the first reads as no pick, the second
  is handed on or cleared when the pick's tab's rows land ("The Defects
  tab is the run-scoped triage master-detail", "The Attachments tab is
  the globals master-detail")

### Requirement: The report surfaces show shape-matched loading skeletons

Every report fetch that can blank-pause SHALL render a shape-matched
skeleton (quiet rows on the pane surface, opacity shimmer, static
under reduced motion, never a spinner-only pause): the Defects tab's
defects feed and occurrence walk, the tests tree's and flat list's
first load, the Meta tab while the run detail is in flight, the
Attachments tab while the globals envelope is in flight, the test
detail's document fetch, from the moment the address names a test, the run
overview while the run is unread, and a defect while its detail is unread. A
skeleton shows only while its surface is
empty (a refresh or live settle never blanks loaded rows).

Below the wide tier the tests pane's body waits for the run's own read before it shows
(openspec improve-web-performance, R10): the attention card a failed run stands above the
tree has a height no earlier read can know, and a skeleton that stood would move when the
card lands. The tree's and the flat list's skeletons show from the run's answer; the blank
window is the run's read alone. The attention card's list holds its room from the run's
answer, as many rows as the counters say, until it lands.

#### Scenario: The defects feed skeleton

- **WHEN** the Defects tab opens and the defects feed has not landed
- **THEN** the picker and the test list area render skeleton rows,
  and the feed's landing replaces them with the picker's options

#### Scenario: The occurrence walk skeleton

- **WHEN** a defect is picked and its occurrence walk is in flight
- **THEN** the test list area renders test-row-shaped skeletons until
  the walk lands

#### Scenario: The document fetch skeleton

- **WHEN** a test is opened and its document is in flight
- **THEN** the right pane renders a detail-shaped skeleton (heading,
  status chips, section blocks) until the document lands

#### Scenario: A test named by the address

- **WHEN** a report opens on an address that names a test, and the results have not
  answered
- **THEN** the detail's skeleton stands from the first frame until the document lands, and
  the words "resolving result…" never do

#### Scenario: A defect opens on a slow line

- **WHEN** a defect opens at 390 and its detail is held back
- **THEN** a detail-shaped skeleton stands under the bar and the pager shows no "0 defects"

### Requirement: Selecting a testrun opens the report directly
The app SHALL route every testrun-open action (runs lists, dashboards,
defect provenance, case history) to the two-panel report at
`/projects/{p}/testruns/{id}/report/`. The `#<result-hash>` SHALL be
the report's selection semantic: selecting a test updates the hash
without history spam, and hash changes (SPA pushes, back/forward,
typed URLs) update the selection. The bare `/testruns/{id}/report/`
SPA route SHALL NOT exist; SPA visits there (and at
`/testruns/{id}/report/testorama/`) SHALL redirect onto the
project-scoped report URL preserving the hash, with the old
`?layout=single#rid` mapping onto the chrome-free external page. The
server's `/testruns/{id}/report/awesome/` viewer and its data files
stay untouched. A `#<result-hash>` that reaches the page by a
same-document navigation right after the page's first load — on either
URL form of the report — SHALL select exactly as a typed URL does: that
result is the selection once the report has opened, a later hash change
reapplies it, and no navigation that lands before the report has opened
SHALL lose the hash.

#### Scenario: Run open
- **WHEN** a user opens a testrun from any list
- **THEN** the two-panel report renders immediately (no overview
  interstitial); the URL is `/projects/{p}/testruns/{id}/report/` with
  `#<result-hash>` when a result is selected

#### Scenario: Same-run hash push
- **WHEN** an in-report link pushes a new hash on the same run (a
  history dot, a same-run history row)
- **THEN** the selection follows the new hash

#### Scenario: Legacy deep link
- **WHEN** `/testruns/{id}/report/` (or `/report/testorama/`) is opened
  in the app shell
- **THEN** it redirects to `/projects/{p}/testruns/{id}/report/`,
  preserving the `#<result-hash>`; `?layout=single#rid` redirects to
  the external page

#### Scenario: A fragment deep link right after the page's first load
- **WHEN** the report's flat URL has just loaded, the app shell is
  visible, and a same-document fragment navigation onto the same URL with
  `#<result-hash>` lands before the page's own redirect onto the
  space-scoped report has settled
- **THEN** the report opens at its space-scoped URL with the hash
  preserved and that result selected (its detail and tabs visible), with
  no further navigation or reload

### Requirement: Two-panel layout with left-only header
The report SHALL render exactly two panels. Only the left panel SHALL
carry a header (navigation collapsed into it, Allure nav style: the
back verb, zen, and a 3-dot menu; the theme toggle on the bare mount
alone, where no app shell carries it); no
header shall span both panels. The right panel SHALL be full-height
test details with prev/next and an `n / total` counter at the top
right, or the run overview when nothing is selected.

THE WAY TO THE OVERVIEW STANDS ONCE. The back verb SHALL keep naming the
place one level up. From 1024 up the head's separate Overview verb SHALL
render only while the right pane shows something else and the back verb
does not read "Overview" (a picked defect or attachment, or a test opened
over one); it SHALL be absent while the overview is shown and while the
back verb itself leads there. When its own press removes it, focus SHALL
move to the back verb. Below 1024 the verb SHALL always render: there it
opens the run-summary sheet and nothing else does.

#### Scenario: Header scope
- **WHEN** the report renders
- **THEN** the app shell's topbar never spans the report's panels (the
  route is bare; the report owns its viewport)

#### Scenario: One Overview from 1024 up
- **WHEN** the report renders at 1440 with nothing selected, then with a
  test selected from the tree
- **THEN** first no Overview verb renders in the left head and the right
  pane's heading reads "Overview"; then the back verb reads "Overview" and
  no second verb of that name stands beside it

#### Scenario: A picked defect keeps the direct way
- **WHEN** a row of the Defects tab is picked at 1440 and the Overview verb
  is pressed
- **THEN** the overview shows, the verb is gone, and focus is on the back
  verb

#### Scenario: The phone keeps its verb
- **WHEN** the report renders at 390 with nothing selected
- **THEN** the Overview verb renders and opens the run-summary sheet

### Requirement: Left panel stack
The left panel SHALL render, top to bottom: collapsible run-summary
sections (test summary, global infos, result, defects, attachments) —
Testorama's beyond-Allure addition; a full-width search/filter bar
with tag chips inside the bar (never loose chips outside it); quick
filters Retry, Flaky, and a Transition dropdown; the status-count row
(Total, Failed, Broken, Passed, Skipped) as toggles; order-by
defaulting to test run order; and the tree with a hierarchy-selection
dropdown (reading grouping_options when that capability lands, else
the API's fixed groupers plus any label key).

#### Scenario: Filter composition
- **WHEN** a status toggle, Retry, or Flaky is active
- **THEN** the tree refetches with the composed server-side filter and
  the flat browse set filters identically

#### Scenario: Search and tags
- **WHEN** the search bar carries words or `key:value` tokens
- **THEN** the left panel switches to the flat match list; tag tokens
  render as removable chips inside the bar

### Requirement: Tree initial expansion
The tree SHALL open level 1 on load, and when the run has a failed or
broken result it SHALL auto-open down to the first failure, whichever of
the run's reads answers first: the tree SHALL decide from the counts its own
levels carry, never from the run's detail.
User-opened branches SHALL survive filter changes.

#### Scenario: First failure
- **WHEN** a run with failures opens
- **THEN** the tree shows the failing path expanded down to the first
  failed/broken leaf, with nothing selected

#### Scenario: The run's detail answers last
- **WHEN** a run with failures opens and its detail answers after the tree's first level
- **THEN** the tree stands open down to the first failed or broken leaf at its first
  paint; deciding from the run's detail reds the cell (level 1 alone, for good)

#### Scenario: A run without failures
- **WHEN** a run without a failed or broken result opens
- **THEN** level 1 is open and nothing below it

### Requirement: Hide via 3-dot menu with confirmation
The report's 3-dot menu SHALL hold Hide (never delete), hiding SHALL
always require an explicit confirmation dialog, and on success the app
SHALL navigate to the Test runs list (never the hidden run's own
detail page) via history replacement so Back cannot return to the
hidden report.

#### Scenario: Hide flow
- **WHEN** Hide is confirmed from the report
- **THEN** the run is hidden, and the app lands on the project's Test
  runs list with Back not returning to the hidden report

### Requirement: History opens the same test
History entries (the History tab's rows and the status dots) SHALL
open the exact same test (its result id) in the target run's report —
never just the run's page. Same-run entries update the current
selection's hash.

#### Scenario: History deep-link
- **WHEN** a history entry for another run is clicked
- **THEN** the target run's report opens with that exact test selected

### Requirement: Full-size dialog, external view, open in Allure
Full-size SHALL open a centered, max-width dialog rendering only the
selected test's details. Open-external SHALL render one test's details
on a chrome-free standalone route (`…/report/external/{resultId}`).
Open-in-Allure SHALL target the vendored awesome viewer, and the
viewer SHALL be served with the brand tokens kept in sync with the
app's brand layer.

#### Scenario: External page
- **WHEN** an external link is opened
- **THEN** the page renders only that test's details — no app chrome,
  no report panels — with a link back to the full report

### Requirement: Report styles namespace
The SPA SHALL no longer resolve a style view at `/testruns/{id}/report/`; the server namespace SHALL stay and SPA visits SHALL redirect per the URL law. <!-- synthesized in sync-openspec-specs: normative lead — the archived body carries no SHALL/MUST -->
Modified from openspec/specs/ui-refactor/spec.md: the SPA no longer
resolves a style view at `/testruns/{id}/report/` — the server
namespace (testorama default, awesome, artifact negotiation) stays,
and SPA visits redirect per the URL law above. The `#rid` hash
semantics move to the project-scoped report route;
`?layout=single#rid` is superseded by the external page.

#### Scenario: Style routing
- **WHEN** `/report/awesome/` is opened
- **THEN** the vendored app renders as before; the testorama style and
  base path boot the SPA shell and redirect onto the project-scoped
  report

### Requirement: Error body renders inside the test body
A result's error SHALL render inside the Test body section as its final numbered row.
- **WHEN** a failed/broken result's detail renders and the result
  carries an error (message or trace)
- **THEN** the error renders INSIDE the Test body section as the FINAL
  numbered step row — after any steps — counted in the section counter
  (matching awesome's `__test-error__` body item), with the message's
  first line as the row title and the traceback standing open beneath
- **AND** the body section and the error item are OPEN by default; the
  step rows beside it follow the step default (a passed step starts
  closed, the path to a failure starts open), exactly as the vendored
  awesome report renders the same data

#### Scenario: Failed test with steps

- **WHEN** a failed result has steps (incl. attachment steps)
- **THEN** the Test body counter counts the section's own rows (its
  first-level steps, its attachments and the error, never a nested row)
  and the error row carries the last index

#### Scenario: Stepless failure

- **WHEN** a failed result has no steps
- **THEN** the error row is the only body item, numbered 1, and the
  counter reads 1

### Requirement: Detail tabs honesty and meta tabs
The test detail SHALL lead with the test's results and SHALL hold everything
that describes the test in one tab of its own. The tab set SHALL be, in this
order: Results (the default), Metadata, Defects, History, Matrix, Retries,
Metrics, Attachments, each with an icon (allureIcons, the Lucide fallback where
upstream lacks the concept) and its name in sentence case. A tab without
content SHALL be dimmed, native-disabled and aria-disabled, with per-tab
emptiness: History 0, Matrix 0 entries once its load lands, Retries 0, Metrics
no data, Attachments 0. Results, Metadata and Defects SHALL never be disabled: a
result always has a verdict and its IDs, and a test without a defect says so in
the Defects tab. A tab that empties while active SHALL fall back to Results.

The open tab SHALL ride the query as `?tab=<key>`, written by a replace; the
default SHALL be absent from the URL, and a key the detail does not know (the
retired `summary` included) SHALL read as the default. Selecting another test
from inside the report SHALL start it on Results: the tab of the test left
behind SHALL NOT follow. A URL that names both a test and a tab SHALL open that
test on that tab. On a page that shows two details side by side the open tab
SHALL be each detail's own state, neither read from the URL nor written to it:
the `tab` such a page carries belongs to its way back to the report.

#### Scenario: Empty tabs dim and never take focus

- **WHEN** a result carries no retries, metrics, or attachments
- **THEN** those tabs render disabled + aria-disabled and receive no
  keyboard focus

#### Scenario: A link to Defects holds while its count loads

- **WHEN** a URL carrying a test and `?tab=defects` is opened and the test has no
  defect
- **THEN** the detail opens on Defects and stays there, with its empty state

#### Scenario: Default tab

- **WHEN** a result is selected
- **THEN** the detail opens on Results with the error block first, and the URL
  carries no `tab`

#### Scenario: Metadata is second and never empty

- **WHEN** a result carries no tag, label, link, description or environment
- **THEN** the second tab reads Metadata, is enabled, and shows the result's
  IDs

#### Scenario: The tab stays with its test

- **WHEN** the reader is on one test's History tab and selects another test
  from the tree, by the pager or by the arrow keys
- **THEN** the other test opens on Results and the URL carries no `tab`; after
  a pick from the tree (an entry of its own) browser Back shows the first
  test on its History tab again

#### Scenario: A shared tab link

- **WHEN** a URL carrying a test and `?tab=metadata` is opened in a new tab
- **THEN** the test opens on Metadata

### Requirement: Severity and tags treatment
Severity SHALL render as a plain icon + bold-text row (icon-only color, per severity, through intent tokens) with tag chips given breathing room. <!-- synthesized in sync-openspec-specs: normative lead + scenario — the archived body carries no SHALL/MUST -->
- **WHEN** the detail header renders a severity
- **THEN** severity renders as a plain icon + bold-text row (no chip
  box), mirroring awesome's measured treatment: ONLY the icon carries a
  color, per severity, through intent tokens (blocker=danger,
  critical=warning, normal=icon-secondary, minor=primary,
  trivial=success) — never a status hue and never a dedicated severity
  ramp
- **AND** tag chips render with breathing room (8px gaps)

#### Scenario: Severity row mirrors awesome
- **WHEN** the detail header renders a severity
- **THEN** severity renders as a plain icon + bold text with only the icon colored per severity through intent tokens, never a status hue or a dedicated severity ramp
- **AND** tag chips render with 8px gaps

### Requirement: Report height fits its pane box under the shell
The report's height SHALL be its content box under the shell, owning the whole viewport only when bare. <!-- synthesized in sync-openspec-specs: normative lead — the archived body carries no SHALL/MUST -->
- **WHEN** the two-panel report renders inside the app shell (nav on,
  the default)
- **THEN** the report's height is its CONTENT box (`.content.uncapped`:
  zero padding, no scrolling of its own) — `.rp` height ≤ the content
  pane's client height at 1920px AND 2560px viewports, asserted by
  journey measurement, and the content pane never grows a scrollbar;
  the report's own columns are the scroll surfaces (per-pane law)
- **WHEN** the report renders bare (`?nav=0`)
- **THEN** the report owns the whole viewport (`100dvh`)

#### Scenario: Shell on — the report fits the content box

- **WHEN** `/projects/{p}/testruns/{id}/report` opens at 1920 or 2560px
- **THEN** `.rp`'s rendered height ≤ `main.content`'s clientHeight and
  `main.content` shows no overflow (scrollHeight ≤ clientHeight)

#### Scenario: Bare keeps the viewport

- **WHEN** the report URL carries `?nav=0`
- **THEN** `.rp` renders at `100dvh` — no shell, no content box

### Requirement: Draggable split bounds are pane-relative
The tree-pane split bounds SHALL be computed against the report pane box, never `window.innerWidth`. <!-- synthesized in sync-openspec-specs: normative lead — the archived body carries no SHALL/MUST -->
- **WHEN** the divider drag or keyboard resize moves the tree pane
- **THEN** the bounds are computed against the report PANE (the `.rp`
  box, live-measured via ResizeObserver — never `window.innerWidth`):
  minimum 300px, maximum min(60% of the pane, pane − 360px detail
  floor)
- **AND** double-click reset FORGETS the stored width (the
  localStorage key is removed) so the default stays live and follows
  the pane across viewports

#### Scenario: Detail floor on a narrow pane

- **WHEN** the pane is 800px wide and the drag targets beyond the max
- **THEN** the tree clamps at 440px (60% would allow 480, the 360px
  detail floor binds)

#### Scenario: Reset forgets

- **WHEN** a stored width exists and the divider is double-clicked
- **THEN** the default split applies and the stored key is gone — a
  later pane resize moves the default with it

### Requirement: Tag/label popup toggle semantics
An open tag or label popup SHALL close when its anchor chip is clicked again, on outside pointerdown, or on Escape. <!-- synthesized in sync-openspec-specs: normative lead — the archived body carries no SHALL/MUST -->
- **WHEN** a tag or label popup is open and its ANCHOR chip is clicked
  again
- **THEN** the popup CLOSES (toggle) — the anchor's pointerdown is
  exempt from the outside-close path, so the close-then-reopen flicker
  is impossible by mouse
- **AND** a pointerdown outside the popup and its anchor closes the
  popup; Escape closes it and returns focus to the chip

#### Scenario: Click the same chip twice

- **WHEN** a chip opens its popup and the same chip is clicked again
- **THEN** the popup is closed and stays closed (no reopen)

### Requirement: Embedded Allure viewer
The system SHALL serve a vendored, pinned Allure 3 Awesome shell at a per-test run route and
synthesize every data file it fetches from storage/DB, with no report build step anywhere.

PINNED SHALL MEAN THE MATCHING RELEASE: the vendored report is the Allure
Report release that ships the `@allurereport/web-components` version the
web app depends on (`web/package.json`, which the pin reads) — today
3.34.1. It is taken as the WHOLE, unpruned static build that release
publishes for the Awesome viewer, verbatim. The release's packaging is the
release's to change and the vendoring follows it, recorded in
`VENDORED.md`: since 3.16.1 the viewer is no longer published as
`@allurereport/web-awesome`; it ships inside `@allurereport/plugin-awesome`
(at 3.34.1 as `dist/static/report.tar`: the `web-awesome` package's
`dist/multi` contents, packed by the plugin's own build). The version
lives in ONE place (`VendoredVersion` in `internal/reports/vendor.go`),
echoed by `VENDORED.md`, the recorded fetch contract and the shell's
`allureReportOptions.allureVersion`; a re-vendor moves all four together.

THE SHELL MIRRORS THE RELEASE'S OWN SHELL. `ShellHTML` produces the shell
the vendored release's CLI writes — `@allurereport/core-api`'s loader
markup, loader styles, favicon and base-URL script, and the options
object with the release's keys in the release's order — with exactly
these recorded deviations and no others: no analytics tags; the
`brand.css` stylesheet link in the head; the per-request CSP nonce on
every inline script; the `window.allure` shim omitted (no viewer bundle
reads it); and a reduced-motion guard on the loader's spinner (the
release's styles carry none; hard rule 8 binds the shell we serve); and a
start-up guard before the bundle, the shell's own `window.open` and
`document.open` wrapper by which the embedded report opens no popup; and the
trace notice beside the guard, its style element, its closed dialog and its
script, which keeps the keyboard from the viewer while the notice is open;
and an attachment fetch guard after the notice's script, the
shell's own `window.fetch` wrapper by which an error answer on the mount's
attachment path never becomes a file, ours and never the release's.
The shell's content-security policy admits what the release's own bytes need
and nothing from the network. font-src admits data: fonts (the house
baseline — the 3.34.1 build carries its fonts as data URIs, and a font is
bytes already inside the bundle: it cannot run script, fetch or read the
page). The policy refuses on purpose the inline scripts of the HTML
attachment preview (a sandboxed srcdoc document inherits this policy), a
recorded difference.

THE BRAND BINDING IS ORDER-INDEPENDENT. The viewer's brand stylesheet
(`internal/reports/assets/brand.css`) binds the app's palette and type
stack into the viewer so that it wins whatever order the viewer's own
styles arrive in — linked before 3.34.1, injected at run time and
appended to the head AFTER `brand.css` since — in the standalone mount
(`/testruns/{id}/report/awesome/`, which has no wrapper) and in the
wrapped one alike: every rule of it that meets a package rule at equal
specificity — its theme blocks, its chip seam rules and its tree status
bar rule — selects with a specificity above the package's own, never by
being later. The rules left at the package's specificity are a recorded
list. Its VALUES stay the synced copy of `web/src/styles/brand.css` (the
sync law); its selectors are the mount's own.

THE EMBEDDED REPORT SHALL NOT, BY AN ACTION OF ITS OWN, HAND AN
ATTACHMENT'S BYTES TO A PAGE OUTSIDE THE INSTANCE'S ORIGIN. To that end
every shell that boots the viewer — the served mount's and the offline
export's `index.html` alike — carries a guard on the shell's own
`window.open`, and on `document.open`, written before the viewer's bundle.
An open whose destination is empty or names the host
`trace.playwright.dev` returns null. THE GUARD READS WHAT THE CALL NAMES.
The destination is converted to a string once: an absent destination and an
empty string value are refused alike — a boxed empty string is empty — and
a conversion that throws throws to the caller as the browser's own open
would, and nothing opens either way. The host is compared after
normalization, the case folded and the trailing dots stripped — a
percent-encoded dot among them — so that `trace.playwright.dev.` spells
the host `trace.playwright.dev`. `document.open` is read by the same rule
when it is called with three or more arguments — a URL, a window name and
the window features open a window — and is the browser's own with fewer.
Every other open, every link and every download of the viewer is untouched.
The Playwright trace opener, which on a click would open
`trace.playwright.dev` in a new window and hand it a trace attachment's
blob, is refused by it. THE REFUSED ACTION SHALL SHOW A NOTICE OF
TESTORAMA'S OWN, and never the viewer's advice. The notice states that the
trace stays on the instance because the hosted viewer is not opened. It
names the alternative, download the attachment and open it with Playwright's
trace viewer locally, and offers the row's own download. The viewer's
popup-blocked dialog, whose advice cannot succeed under the guard, is not
shown while the notice is and is closed with it. The app shell keeps its
own policy.

#### Scenario: Open embedded report
- **WHEN** a user opens the Report tab of a test run that has results
- **THEN** the vendored Awesome viewer renders inside the app with correct widgets, test
  cases, attachments, and synthesized history per the project's policy

#### Scenario: The vendored version is the app's components version
- **WHEN** the web app's `@allurereport/web-components` version
  (`web/package.json`) and the vendored pin (`VendoredVersion`) are read
- **THEN** the two strings are equal, and `VENDORED.md`, the recorded
  fetch contract and the shell's `allureVersion` name the same string; a
  components update landed without the re-vendor reds this pin (the
  monorepo's one-version law makes the two strings equal today; a release
  numbered differently from its components re-rules this pin, never
  loosens it)

#### Scenario: The shell equals the release's shell outside the recorded deviations
- **WHEN** the synthesized shell of the fixture testrun is compared with
  the shell the matching `allure` CLI writes for the same results (the
  reference report's `index.html`), the nonce attributes, the `brand.css`
  link, the reduced-motion block and the start-up guard's script REQUIRED
  PRESENT in ours, then
  removed, together with the trace notice's style, dialog and script and
  the attachment fetch guard's script, and the analytics block and the
  `window.allure` shim REQUIRED
  PRESENT in the CLI's, then removed, the title text and the options
  values treated as per-run values
- **THEN** the two are byte-equal elsewhere — whitespace, case and
  indentation mirrored, never normalized — and the options object carries
  the release's keys in the release's order; with the loader, the
  base-URL script or a key changed and not re-copied, or a recorded
  deviation missing from the shell that should carry it, the comparison
  fails

#### Scenario: The brand binding survives the viewer's injected styles
- **WHEN** the standalone Awesome mount of the fixture testrun loads in
  a real browser, in the light and in the dark theme, and computed
  values are read on the viewer's root, on a failed status chip and on
  the tree status bar
- **THEN** `--font-family` resolves to the app's type stack, the canvas
  and the primary-intent slots resolve to the app's palette for the
  theme, the failed chip paints the tinted pair
  (`--color-status-failed-bg-subtle` under `--color-status-failed-text`),
  and the tree status bar's computed font-size is 12px; with the brand
  stylesheet restored to the package's own specificity the package's
  values win and the read fails

#### Scenario: The trace action opens no popup
- **WHEN** a reader clicks the Playwright trace action of an attachment
  typed `application/vnd.allure.playwright-trace` in the Awesome mount
- **THEN** no popup opens, no request leaves the instance's origin, and the
  notice of Testorama's own shows in place of the viewer's dialog

#### Scenario: The guard reads what the call names
- **WHEN** a script in the Awesome mount's own document first reads the
  open live — a same-origin `window.open` and a three-argument
  `document.open` to a same-origin URL each return a window and open a
  popup; then opens `https://trace.playwright.dev./` and
  `https://trace.playwright.dev%2e/` by `window.open`, and
  `foo://TRACE.PLAYWRIGHT.DEV./`, an opaque host the URL parser leaves in
  its case; opens a boxed empty string (`new String("")`), an empty array
  and an absent destination — `undefined`, then `null` — the same way, and
  a destination whose conversion throws; calls `document.open` with three
  arguments — the host, then an empty string, each with a window name and
  the features — and with four; and, in a same-origin window it opened from
  the mount to the mount's own document, in which a three-argument
  `document.open` to the host returns null, calls `document.open()` with no
  argument
- **THEN** each of the refused calls returns null, opens no window and
  leaves no request off the instance's origin, the throwing one throwing to
  the caller, and the last hands the document back and lands a write; with
  the normalization removed the dotted host opens, with the lower-casing
  removed the upper-case opaque host opens, with the empty test back on the
  raw value the boxed string opens, with the absent destination converted
  like any value a blank window opens, with the `document.open` wrap removed
  or keyed on three exactly the window-open form opens, and with the wrap
  keyed on every call the last returns null (each red)

#### Scenario: The refused action shows the notice of Testorama's own
- **WHEN** a reader clicks the Playwright trace action of an attachment
  typed `application/vnd.allure.playwright-trace` in the Awesome mount
- **THEN** the notice of Testorama's own shows: a modal alert dialog named
  by its title "This trace stays on the instance" and described by its text
  and its command (the text: Testorama keeps attachments on this instance
  and does not open the hosted Playwright trace viewer; download the file
  and open it with Playwright's trace viewer; the command:
  `npx playwright show-trace <file>`), with a "Download trace" button and
  a "Close" button; for a missed trace attachment (its file pruned) the
  title reads "This trace is no longer on the instance", the text "The
  attachment was pruned from this instance by retention, so there is no
  file to download or open.", the command and the primary are hidden,
  Close alone holds the focus, and the description names the text alone;
  the vendored popup-blocked dialog is in no reader's way, its overlay
  hidden before the first paint and absent from the accessibility tree;
  the notice's primary control holds the focus; Escape, the Close button
  and a tap on the backdrop each close it and the focus is back on the
  action, the same element — after a click that moves no focus, once with
  the document focused and once with another control focused, it still
  lands in the notice at the show and comes back to the action, never to
  the control that held it — and Tab never leaves the notice; a click
  inside the notice that is not one of its buttons closes nothing; the
  vendored dialog is gone and the page's scroll is free; the action refused again
  shows the notice again; with the notice's script removed no notice shows
  and the vendored dialog is visible, with the hide removed the vendored
  overlay is visible behind the notice, with the footer reversed the focus
  lands on the Close button, with the standing copy shown for a missed row
  the no-download copy is not read, with the trigger's memory removed the
  click that moves no focus returns the focus nowhere, with the explicit
  return removed it is not returned on that leg, and with the vendored
  close removed the vendored dialog is back on the page after the notice
  closes, and with the backdrop read as any click on the dialog a click
  inside the notice closes it (each red)

#### Scenario: The notice answers no other action
- **WHEN** a reader uses the attachment row's own download action, expands
  a text attachment or an image attachment (the viewer's own attachment
  modal opens), follows a result's issue link, presses Escape on the
  document with no notice open, or a script in the mount's document calls
  a refused `window.open` (the empty destination, the host)
- **THEN** no notice shows; the viewer's own attachment modal is visible
  and closes as before; the download starts and the link opens as before;
  with the notice keyed on the viewer's modal instead of its blocked
  dialog the text attachment's modal is answered by the notice, and with
  the notice wired to the guard's refusal a script's refused open raises
  it (each red)

#### Scenario: The notice downloads by its button alone and carries the house laws
- **WHEN** the notice is open and the reader presses "Download trace", or
  closes it by Escape, the Close button or the backdrop; and when it is
  opened from the keyboard, under `prefers-reduced-motion: reduce`, in the
  dark theme, and on a coarse pointer
- **THEN** "Download trace" starts the row's own download (the download the
  standing cell reads) and no close without it starts one; the focused
  control wears the house ring (one pixel of the focus-ring slot at a two
  pixel offset); under the preference the entrance is an 80ms fade that
  moves nothing (200ms, a 0.98 scale and a 4px rise otherwise); the
  surface, the primary and the type read the brand binding's slots; every
  text pair reads at least 4.5:1; each button's hit area is 44 pixels tall
  on a coarse pointer; the accessibility tree carries one alert dialog and
  the notice passes axe; with the download armed at every close an Escape
  starts a download, with the ring dropped the keyboard focus is
  invisible, with the reduced-motion re-step dropped the entrance moves
  under the preference, and with a raw surface the dark surface is not the
  binding's (each red)

#### Scenario: The shell carries the notice, its tokens and its wording
- **WHEN** the served shell and the export's `index.html` are read, the
  vendored entry bundle is searched for the four hooks the notice reads
  (`attachment-modal`, `pw-trace-popup-blocked`,
  `attachment-download-button`, `test-result-attachment` — the row the
  download is found in), each as its own attribute
  (`"data-testid":"<id>"`, never a substring), the notice's style is
  compared with `web/src/styles/tokens.css`, and the `<dialog>` element's
  markup alone is searched
- **THEN** the style element, the closed dialog and the nonce'd script are
  there, the script after the guard's and before the bundle's; the four
  hooks are in the bundle; every `--tor-*` line of the notice's style is a
  declaration of that file; the `<dialog>`'s text names the instance, the
  hosted viewer, the download and `show-trace`, and a case-insensitive
  search for popup, retry, blocked, allow and `trace.playwright.dev` finds
  nothing in it — never the whole shell; with a part dropped the mirror
  comparison fails, with a token line edited the sync fails, with the
  advice written into the dialog's text the wording fails, and at a
  re-vendor that drops a hook the hook's search fails (each red)

#### Scenario: The two-argument classic form is the browser's own
- **WHEN** a script in a same-origin window the mount opened to the
  mount's own document, in which a three-argument `document.open` to
  the host has returned null, calls `document.open('', 'replace')` —
  the classic form with two arguments, an empty first argument
- **THEN** the call hands the document back (the return is the
  document, never null), a write lands, no window opens and no request
  leaves the instance's origin; with the wrap keyed on two or more
  arguments the call returns null (red) — a mis-key the standing legs
  cannot see, as they call `document.open` with no argument or with
  three or four (`fix-test-mechanics-batch-9`,
  `web/tests/journey/awesome-trace-opener.e2e.ts`)

### Requirement: Golden fetch contract
Each vendored Awesome build SHALL be covered by a recorded fetch-contract fixture; the
synthesizer SHALL satisfy every recorded path/shape, CI-enforced on every re-vendor.

THE RECORDING IS RE-MADE PER VENDORED RELEASE, against the matching
`allure` CLI, never an older one. (1) THE FETCH SET IS RECORDED: a
headless click-through of the newly vendored build over a real report
the matching CLI generated from the fixture results, every fetched path
recorded with its testrun-specific segments normalized. (2) THE
RECORDING IS SAME-ORIGIN AND NAMES ITS HOSTS: it contains same-origin
paths only, and the release's bytes are searched for third-party hosts
too — a fetch host reds, a link or handoff target is recorded by name
with its reason (`trace.playwright.dev`, the Playwright trace opener, is
the first), and any host outside the recorded list reds. (3) THE DATA
CONTRACT IS CHECKED: the reference report the matching CLI writes over
the frozen conformance corpus, our synthesized files compared with it
shape by shape under the documented deviation list. (4) THE BUILD'S
SHELL DEPENDENCIES ARE READ: the manifest's `main.js` resolves and
serves (a `main.css` serves when the manifest carries one; its absence
is not an error), and the loader element's id and the `<base>` the
bundle resolves against are those the bundle reads. (5) THE SHELL'S
OPTIONS CARRY THE RELEASE'S KEYS. A data path the viewer fetches that
Testorama has no data for is answered in the release's own shape with no
entries — the resolution-categories widget from 3.16.1 (`{"groups":[]}`,
and the reader sees what the CLI's own no-resolutions report shows: no
Resolutions surface, no error) and the metrics widget, which the viewer
fetches on every load (the release's keys with no entries: no Metrics
surface mounts and no 404 is logged) — or, where the release has no
shape to answer in, recorded as deliberately absent with its reason and
left to the viewer's own tolerated 404; recorded either way, never
silently.

#### Scenario: Re-vendor with a synthesizer gap
- **WHEN** a new Awesome build fetches a data file the synthesizer does not produce — nor records as deliberately absent with its reason
- **THEN** the golden contract test fails before release

#### Scenario: The recording carries a fetch outside the origin
- **WHEN** a vendored build requests an analytics, font or script host,
  a recording names any path that is not same-origin, or the vendored
  bytes name a host the fixture does not record
- **THEN** the contract test fails on the recording before release,
  naming the path or the host

#### Scenario: The synthesizer drifts from the matching CLI's reference
- **WHEN** the reference report is regenerated by the matching `allure`
  CLI and a synthesized file differs from it outside the documented
  deviation list
- **THEN** the conformance test fails naming the file and the key, and
  a deliberate difference is added to the list with its reason

#### Scenario: The widgets Testorama has no data for answer empty
- **WHEN** the viewer fetches `widgets/resolution-categories.json` and
  `widgets/metrics.json` on a testrun without resolutions or metrics
- **THEN** each answers 200 in the release's shape with no entries
  (`{"groups":[]}`; `{"current":[],"history":[]}`), no Resolutions or
  Metrics surface mounts, and no 404 is logged for either

### Requirement: Link-only mode
The system SHALL support link-only mode pointing at externally hosted reports (incl.
allure2 CLI builds); embedded and link modes coexist per project.

#### Scenario: Allure 2 report via link
- **WHEN** a project sets report.mode=link with a report_url to an allure2 build
- **THEN** the test run links out and nothing is synthesized

### Requirement: Custom label hierarchies

Users SHALL create custom grouping hierarchies from label KEYS (the
user's wording: 'label.platform > label.subplatform'), multi-level
(2-5 levels), each with a name and optionally an icon. The level
picker SHALL offer autocomplete from the project's EXISTING label keys
(the label registry). Nested unknown-level skipping applies per level
(a result missing a mid-level key attaches to its nearest known
ancestor, per the existing law). Custom hierarchies appear in the
grouping dropdown alongside the built-ins and persist per project.

#### Scenario: building a custom hierarchy
- **WHEN** a user opens the custom-grouping editor and types 'plat'
- **THEN** the level-1 picker autocompletes from the project's label registry (e.g. platform); adding level 2 offers the remaining keys (e.g. subplatform); the hierarchy gets a name, an optional icon, and appears in the grouping dropdown

#### Scenario: mixed-level results
- **WHEN** a custom hierarchy label.platform > label.subplatform renders a result with only platform
- **THEN** the result attaches under its platform node at the level it has (no unknown-subplatform node)

### Requirement: Detail meta anatomy (supersedes v2's meta tabs)
The Results tab SHALL show, in this order: the error block (when the result
carries an error), the stages Set up, Test body and Tear down, and the
Parameters section. It SHALL show no tags, labels, links, description or
environment, and nothing that is not this result's outcome SHALL
stand between the header and the first stage. The run-over-run strip ("Last N
runs") SHALL stand at the top of the History tab, no longer above the header;
the header's row of previous statuses stays.

The header SHALL keep the full name row with its copy control, the test's name,
its status, the previous statuses, the severity, the flaky mark and the
duration. Parameters SHALL be a collapsible section, open by default, with
show-more over 8 rows, rendered only when non-empty.

#### Scenario: Results hold no metadata
- **WHEN** a failed result with tags, labels, links, a description, parameters
  and steps renders on Results
- **THEN** the error block comes first, then the stages, then Parameters, and
  no tag, label, link, description or environment is on the tab

#### Scenario: The strip moved into History
- **WHEN** a result with prior runs is opened
- **THEN** no "Last N runs" strip stands above the header, and the History tab
  shows the strip above its list

#### Scenario: Parameters fold
- **WHEN** a result carries more than 8 parameters
- **THEN** the section is open after the stages, with 8 rows and a show-more
  control; a result without parameters renders no section

### Requirement: List-view tabs
The report's left pane SHALL offer Summary/Infos/Defects/Attachments
tabs (icons + counts; no result tab), replacing v2's run-summary
collapsibles.

#### Scenario: tabs with counts
- **WHEN** the report left pane renders with a run carrying 2 defects and 4 attachments
- **THEN** the tabs show Defects (2) and Attachments (4); Summary is default

### Requirement: Traceback clipping and title actions
Tracebacks over the clip length SHALL render clipped with an expanding
"..." row; download + fullscreen SHALL sit on the error-block title
(inline variant keeps the in-body controls); a wrap toggle SHALL
indicate its pressed state.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Long traceback clips with actions on the title
- **WHEN** a traceback renders over the clip length
- **THEN** it renders clipped with an expanding "..." row, download + fullscreen sit on the error-block title (inline variant keeps the in-body controls), and the wrap toggle indicates its pressed state

### Requirement: History mode power
History SHALL show dates (absolute, relative tooltip); a filter input
SHALL evaluate CLIENT-SIDE over the loaded attempts using the shared
token parser (extracted to lib/), composing AND with the status RSQL;
labels+properties per attempt SHALL come from the history API (backend
delta, hidden-scoped); a picker over the UNION of keys across runs
SHALL choose the rendered subset; chosen LABELS also render as quick
filter chips; the picker choice persists (pinia + the user-pref plane).

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: History filter evaluates client-side
- **WHEN** history mode renders with attempts loaded and the user types in the filter input
- **THEN** the filter evaluates client-side over the loaded attempts through the shared token parser, composing AND with the status RSQL
- **AND** dates show absolute with a relative tooltip; labels+properties come from the history API (hidden-scoped); the picker chooses the rendered subset over the union of keys

### Requirement: Run context in nav
The breadcrumb SHALL reflect the report; a RunSwitcher dropdown
(standalone component, role/exclude props) SHALL list runs with status
+ labels + a quick filter (keyboard-complete).

THE SWITCHER'S PANEL STAYS IN THE VIEWPORT. The switcher's popover
SHALL carry the popover engine's `shiftIntoView` (design-system's Law
L38: the shift `measureShift` reads lands on the follower's wrapper):
its panel is a fixed-width card (the viewport's width less the two
gutters at the phone tiers), and the follower's own `flip` mirrors
`bottom-start` to `bottom-end` for a trigger right of the viewport's
centre, laying the panel's right edge on the trigger's and its left
edge past the viewport (measured before this change at 390: the panel
from -92 to 282, the live word at -24), or centres the panel on the
trigger short of the gutter, or keeps the start for a trigger left of
centre and runs the right edge past it. With the switcher open at a
phone viewport the panel's box SHALL lie wholly inside the viewport at
the house's 8px gutter, every row reading whole, on every mount of the
component (the shell's trail, the bare mount's trail, the compare
page's selectors), whichever placement the follower picked, and the
page SHALL NOT grow wider than its viewport. The host passes the prop
and reaches for neither the card nor the wrapper.

THE ACTIVE ROW's QUIET WORDS READ THE SECONDARY TEXT TIER. On the
switcher's option row under the pointer or the keyboard cursor
(`.rs-opt.active`: the same control-hover fill composited over the panel
as the live word's) the time text (`.rs-when`, the relative time, on
every row, a live testrun's or a finished one's), the compare base mark
(`.rs-mark-base`) and the hidden mark (`.rs-mark-hidden`) SHALL read
`--color-text-secondary`, never `--color-text-muted`: the muted-on-fill
law (design-system's L21) at sites its scanner cannot see, the row's
fill arriving through a `:class` binding. Measured with the contrast
gate's math on the row's composite, each of the three on the active row
SHALL measure at least 4.5:1 in BOTH themes (measured after this change:
4.57:1 dark and 6.37:1 light on the page's 8-bit composite, 4.56 and
6.37 by the gate's unrounded one; on the muted token the dark pair read
3.67:1 before this change and the light one 4.74:1). The plain rows'
time text and marks keep the muted token (6.04:1 light and 6.35:1 dark
on the panel's overlay), the rule SHALL name the token and never a
literal, and the row's fill, the title, the chips and the "this run"
mark are unchanged.

THE PANEL IS A DIALOG, THE LIST IS THE LISTBOX, AN OPTION IS NAMED BY
ITS ROW. The switcher's popover SHALL mount the popover engine's
`dialog` kind: its panel (the engine's `role="dialog"`, named by the
engine's `label`) holds the quick filter, the list and the footer and
SHALL NOT carry the `listbox` role (a listbox owns options and their
groups alone: with the role on the panel the filter, the inner list and
the scope button were its unallowed children); the `listbox` role SHALL
sit on the inner list alone, under its own accessible name, the list
the filter's `aria-controls` names, and the trigger's `aria-haspopup`
SHALL read `dialog`. By the popover keyboard contract (design-system's
"The popover keyboard contract") a Tab from the trigger while the panel
is open SHALL enter the panel, its first tabbable control: the `dialog`
kind's arm, where the `listbox` kind left the trigger's Tab to the
browser (every open moves focus into the panel, so a reader reaches
that state only by a focus put back on the trigger). Every option SHALL
be named by its content alone, the words its row shows in the row's
order (the status word, the live word when the testrun is live, the
title, the relative time, the counts' summary, the label chips and the
marks), space-joined by the engine, and SHALL carry neither `aria-label`
nor `aria-labelledby`: the name the rows carried (the title and the
status) left out the time, the counts, the chips and the marks the row
shows (WCAG 2.5.3, Label in Name). The dots stay hidden from the name
and the tooltips (the whole title, the absolute time) stay outside it.

THE CURSOR BELONGS TO A TESTRUN, NEVER TO A POSITION. The switcher's
keyboard cursor (the option `aria-activedescendant` names, the one row
under the active class) SHALL be held by a testrun: the open SHALL hand
it the current testrun (the component's `current` prop: the report's
run, the compare page's base or current run), and whenever the listed
rows change (a quick filter typed or cleared, at once or a letter at a
time; the scope toggled; a page landing; the rows re-queried) the
cursor SHALL rest on the testrun it rested on while that testrun is
still listed, at that testrun's place in the new list, and on the FIRST
listed testrun (the first match) once it has left the list; Enter SHALL
open the testrun under the cursor and SHALL stay quiet on the current
testrun. With no rows the cursor SHALL rest nowhere (no
`aria-activedescendant`, no selected option) and the testrun it rested
on SHALL be remembered, so that one filter text rests the cursor on one
testrun by every road (typed straight, or through a state that matched
nothing). Before this change the cursor was an index: after a filter it
rested on another testrun and Enter opened it (measured on the tip in
Chromium over every current testrun of the demo seed by five filters in
the report's trail switcher and the compare page's Base and Current
selectors, 105 cells: the current testrun still listed and the cursor
on an older one in 3, the current testrun gone and the cursor on a
later match in 14; and in 4 of the 7 cells of a dedicated world); the
scope toggle parked it on the newest testrun (95 of the 105 cells;
Enter opened the newest testrun in 19 of 21); and one filter text
rested it on two testruns by two roads.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Breadcrumb and RunSwitcher carry the run context
- **WHEN** the report renders under the shell
- **THEN** the breadcrumb reflects the report and the RunSwitcher dropdown lists runs with status + labels + a quick filter, keyboard-complete

#### Scenario: The switcher's panel lies inside the phone's viewport at the gutter

- **WHEN** a report opens under the shell at a 390px viewport and at a
  360px viewport, in the light and in the dark theme, and the trail's run
  switcher opens by its trigger on a short-titled testrun (the follower
  flips to `bottom-end`) and once on a long-titled one (the placement the
  follower picks follows the trigger's width), a frame sampler reading the
  wrapper, the panel and the document from before each open through the
  panel's own Esc; and once each at 390 the compare page's Base and
  Current selectors and the bare mount's (`?nav=0`) trail's switcher open
  alike
- **THEN** in every frame with a width the wrapper's box and the panel's
  box inside it lie wholly inside the viewport at the 8px gutter (the
  left edge at or right of 8, the right edge at or left of the viewport's
  width less 8, within half a pixel; the width read from the context,
  never `window.innerWidth`), the first placed frame included and every
  closing frame alike, every row reads whole, and
  `document.documentElement.scrollWidth` equals that width; with the
  prop dropped from the switcher's popover the panel reads from -92 at
  390 and the journey fails

#### Scenario: The switcher's measure in the unit tier

- **WHEN** the switcher mounts with the popover engine and opens, the
  panel's box stubbed to the finding's (from -92 to 282 on a 390 room)
  and once to a right edge past the viewport (the engine's standing box,
  from 100 to 474), where nothing lays out
- **THEN** the follower's wrapper carries `100px 0` for the finding's
  box and `-92px 0` for the other, the panel carries no translate of its
  own, and the popover the switcher renders reads `shiftIntoView` true;
  with the prop dropped the wrapper carries no shift and the popover
  reads the prop false

#### Scenario: The time text on the active row in the dark theme

- **WHEN** the run switcher's list opens, in the dark theme (the cursor
  parks on the current testrun's row: with the panel open it is the
  first row the reader sees, never a transient hover)
- **THEN** the active row's time text's computed colour is the dark
  theme's `--color-text-secondary` (`rgb(184, 194, 193)`), and that
  colour on the row's hover composite over the panel measures 4.57:1
  (4.56:1 by the gate's unrounded math); in the light theme the same
  rule reads `rgb(70, 81, 79)` and measures 6.37:1, where the muted
  token read 4.74:1 before this change; on a plain row the time text
  keeps the muted token (6.04:1 light and 6.35:1 dark on the panel's
  overlay)

#### Scenario: The gate measures the active row's quiet words

- **WHEN** the contrast gate's walk runs with the active row's time
  text, compare base mark and hidden mark among its sites (the rule that
  reaches each word on the active row, its ink on the hover fill
  composited over the panel's overlay, per theme)
- **THEN** each measures at least 4.5:1 in both themes (dark 4.56 and
  light 6.37 on the gate's unrounded composite; 4.57 and 6.37 on the
  page's), the source law finds each active-row selector naming
  `--color-text-secondary` and never a literal, and each plain rule
  still naming the muted token; before this change that walk measured
  the muted token on the same composite at 3.67:1 in the dark theme;
  with the active row's declaration dropped all three measure 3.67:1
  again, and with one selector dropped its own word does

#### Scenario: The open panel's roles in the unit tier

- **WHEN** the switcher mounts with the popover engine and opens, where
  nothing lays out
- **THEN** the panel carries `role="dialog"` and its name, the trigger's
  `aria-haspopup` reads `dialog`, exactly one `listbox` sits under the
  panel (the inner list, carrying its name, its id the filter's
  `aria-controls`), and no option carries `aria-label` or
  `aria-labelledby`; with focus put on the trigger while the panel is
  open, a Tab on it is intercepted and focus lands on the quick filter;
  with the `listbox` kind mounted again the panel carries that role,
  the trigger reads `listbox`, two listboxes sit under the panel and the
  Tab is left alone

#### Scenario: An option is named by its row

- **WHEN** the list renders its rows in a real browser (a live
  testrun's among them, a row carrying a label chip, the cursor on the
  current testrun's row) and the engine's accessible name is read for
  every option, the active one's included
- **THEN** each name is its row's words in the row's order,
  space-joined (the status word, the live word, the title, the relative
  time, the counts' summary, the chips and the marks the row shows);
  with the old name (the title and the status) put back on the options
  an option is no longer found by its row's words

#### Scenario: The open panel under axe

- **WHEN** the switcher's list opens in a 390px viewport with touch, in
  the light and in the dark theme, and axe scans the panel at every
  impact level: at open, with a quick filter that matches nothing, and
  with the scope toggled to every run of the project
- **THEN** `aria-required-children`, `label-content-name-mismatch` and
  `color-contrast` read zero over the panel (the dark active row's time
  text was the review's one contrast finding); with the `listbox` kind
  mounted again the scan reports the critical `aria-required-children`
  on the panel, and with the old name put back on the options it
  reports the serious `label-content-name-mismatch`

#### Scenario: A quick filter keeps the cursor on its testrun

- **WHEN** the switcher is open over every testrun of the project with
  the cursor on the current testrun (not the first row) and a quick
  filter that keeps the current testrun and removes a row above it is
  typed, at once and a letter at a time, in the unit tier and in a real
  browser on the report's trail switcher
- **THEN** the cursor rests on the current testrun at its place in the
  narrowed list (`aria-activedescendant` names its option, alone under
  `aria-selected`), and Enter emits nothing and leaves the page where it
  is; with the index kept (the law before this change) the cursor rests
  on the older testrun at the old index and Enter opens it (measured on
  the tip: the report of the demo seed's `live-run-44`, "live" typed,
  the cursor on `live-run-43` at index 2 while the current testrun sits
  at index 1, Enter opening `live-run-43`)

#### Scenario: The compare page's two selectors keep the cursor on their testrun

- **WHEN** on the compare page the Base selector (its testrun the base,
  the current testrun's row left out) and the Current selector (its
  testrun the current one, the base's row left out) open over every
  testrun with the cursor on their own testrun, not the first row, and a
  quick filter removes a row above it
- **THEN** the cursor rests on the base's row and on the current
  testrun's row at their new places, and Enter leaves the `base` query
  parameter and the page's testrun as they were; with the index kept the
  Base selector's Enter moves the base to the older testrun at the old
  index and the Current selector's Enter opens the compare page of the
  older testrun (measured on the tip: the base `Kept six` was moved to
  `Kept five`; the Current selector opened `Kept two`'s compare page)

#### Scenario: A quick filter that leaves the cursor's testrun out rests it on the first match

- **WHEN** a quick filter removes the testrun under the cursor while
  three or more testruns stay listed
- **THEN** the cursor rests on the first listed testrun and Enter opens
  it; with the index kept it rests on the testrun at the old index (the
  last match where the list shrank to that length) and Enter opens that
  one (measured on the tip: the report of `live-run-44`, "nightly" typed,
  the cursor on `Nightly regression #1`, the third match)

#### Scenario: The cursor's testrun, not the page's

- **WHEN** the reader walks the cursor off the current testrun onto a
  listed testrun and types a quick filter that keeps that testrun; and
  once the walk is onto the FIRST row and the filter removes that row
- **THEN** the cursor rests on the walked testrun at its new place and
  Enter opens it (the current testrun's place is not preferred); with
  the index kept past the narrowed list's end and the current testrun
  re-found (the law before this change) the cursor jumps back onto the
  current testrun (measured on the tip: the walk onto `Cursor kept one`,
  "kept" typed, the cursor on `Cursor kept three`); and after the walk
  onto the first row the cursor rests on the first match, never back on
  the current testrun wherever it sits (a fallback that re-finds the
  page's testrun first rests it there: red)

#### Scenario: One filter text, one road

- **WHEN** the same filter text reaches the list by two roads (typed
  straight; typed through a state that matched nothing, a typo corrected
  a letter at a time) and is then cleared
- **THEN** the cursor rests on the same testrun by both roads, the one
  it rested on before the filter, and clearing the filter rests it where
  it rested before the filter was typed, at that testrun's place in the
  whole list; on the tip the straight road rested it on `Cursor kept two`
  and the road through nothing on `Cursor kept three` (measured); a
  cursor forgotten when the list empties takes the second road to
  another testrun than the first (red)

#### Scenario: The scope toggle parks the cursor on the current testrun

- **WHEN** the switcher opens on the current testrun's own lineage (one
  row: one testrun per project and external ref) and the scope is
  toggled to every testrun of the project, the current testrun's detail
  known to the component or not
- **THEN** the cursor rests on the current testrun at its place among
  every testrun and Enter emits nothing; with the index kept it rests on
  the newest testrun (index 0) and Enter opens it (measured on the tip:
  Enter opened the newest testrun's report in 19 of 21 cells over the
  three panels, the two others the current testrun itself being the
  newest)

#### Scenario: The open parks the cursor on the current testrun

- **WHEN** the switcher opens cold onto a list of several testruns with
  the current testrun not the first row: the scope remembered off and
  the rows dropped under it, the current testrun's detail known; or no
  ref scope and no detail with a current testrun named (the compare
  page's guidance-row Base selector)
- **THEN** the cursor rests on the current testrun at its place; with
  the index set against the one-row list the detail merge shows while
  the rows load (the law before this change) it rests on the newest
  testrun; with the open's hand of the current testrun dropped and the
  detail unknown it rests on the first row (red)

#### Scenario: The cursor's law in the unit tier

- **WHEN** the switcher mounts alone over a list of five testruns (every
  row its own ref: one testrun per project and external ref) with the
  current testrun third, the road to every testrun walked as the journey
  walks it (the scope toggle, a close through the engine's exit fade, a
  reopen)
- **THEN** a `mousemove` on a row hands that testrun the cursor and
  ArrowDown, End and Home read from it (a cursor left written as an
  index in the template moves for nothing: the pointer's cell reds),
  and after every filter, clear, empty state and toggle exactly one
  option is selected and `aria-activedescendant` names a listed option,
  or none with no rows; with every list change resting the cursor on
  the first row (a candidate not taken) the kept-testrun, the
  walked-testrun, the empty-road, the toggle and the cold-open cells
  red

### Requirement: Live ordering and flat view
Order changes SHALL re-sort the tree live (no parent close/open); flat
rows SHALL show the full-ID subtitle; retries SHALL collapse to the
last attempt (start-time rule) with a retry icon+count (Allure-verified
anatomy).

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Order change re-sorts without collapsing
- **WHEN** the user changes the ordering while the tree is open
- **THEN** the tree re-sorts live with no parent close/open, flat rows show the full-ID subtitle, and retries collapse to the last attempt (start-time rule) with a retry icon+count

### Requirement: Grouping tabs come from settings
The hierarchy dropdown's grouping tabs SHALL come from the project's
`grouping_options` setting — an ordered subset of
`suites | behaviors | packages` (Files is no longer part of the
vocabulary; the custom-label entry SHALL always remain) — rendered
exactly as configured, in order. The Flat list mode SHALL always be
offered and pinned first (a display mode, never a setting entry,
never hide-able). An EMPTY `grouping_options` SHALL be the stored
hide-all: only Flat (and the custom-label entry) renders. Only an
ABSENT setting SHALL answer the default — Suites plus the always-on
Flat.

*(Evolved by add-report-refinements item 9 — the user's law, verbatim:
"Flat must be selectable; drop Files from the dropdown; the hierarchy
grouping is CONFIGURED IN SETTINGS (grouping by level):
flat/package/behaviour/suites are the default set, every entry
hide-able (and hide-all), only Flat + Suites visible by default; keep
the custom-label option; REMEMBER the user's last choice (e.g. always
show Flat after they enabled it)." Available-vs-visible are two
concepts: the setting governs what EXISTS; Flat and the default
visibility govern what RENDERS.)*

#### Scenario: Settings-driven tab list

- **WHEN** a project sets `grouping_options` to `["behaviors","suites"]`
- **THEN** the report tree and run-detail tree offer exactly Behaviors
  and Suites tabs, in that order, and no other grouping tabs render

#### Scenario: Default is Flat + Suites visible

- **WHEN** the setting is absent
- **THEN** the hierarchy dropdown offers exactly the Flat entry and one
  grouping tab: Suites

#### Scenario: Hide-all

- **WHEN** the setting is present but empty (`[]`)
- **THEN** the dropdown offers only the Flat entry (plus custom label);
  no grouping tab renders

#### Scenario: Files is not a tab

- **WHEN** the setting names `files`
- **THEN** the settings write is refused — `files` is no longer in the
  accepted list (`suites | behaviors | packages`)

#### Scenario: Invalid values refused honestly

- **WHEN** the setting names an unknown grouper or contains duplicates
- **THEN** the settings write is refused with the accepted-grouper list

### Requirement: Remembered grouping choice
The user's last explicit grouping choice SHALL be remembered durably
per user AND per project (the user-pref plane, `grouping_last`) — a
tab, Flat, or a custom label — and SHALL restore as the opening
choice. A remembered choice the settings no longer offer SHALL fall
back to the first visible grouping; the project's default group_by
SHALL apply only when no remembered choice exists. The session mirror
SHALL win over the stored preference when the two disagree (a failed
preference write must not strand a stale choice).

#### Scenario: Durable remember-last

- **WHEN** a user picks Flat (or any offered grouping) and later opens
  the report in a fresh session
- **THEN** the report opens with the remembered choice for that project

#### Scenario: Hidden-remembered fallback

- **WHEN** the remembered tab was hidden from the project's settings
- **THEN** the report opens with the first visible grouping (never the
  project default) for that project

### Requirement: Unknown levels never render
Tree building SHALL drop parent levels whose label is unknown or absent
— matching the vendored Allure report's tree builder — instead of
synthesizing "unknown" nodes.

#### Scenario: Missing intermediate label

- **WHEN** a result carries labels for a deeper level but not an
  intermediate one of the active grouping (e.g. Behaviors with a story
  but no feature)
- **THEN** no node named "unknown" (any casing) is produced and the
  result attaches to its nearest known ancestor

#### Scenario: Pinned across groupers

- **WHEN** the conformance fixture with missing intermediate labels runs
- **THEN** zero unknown-named nodes exist in every grouping kind

#### Scenario: Mixed same-level trees

- **WHEN** one run mixes results that carry suite labels with results
  that carry none
- **THEN** the suite folder and the bare results render at the SAME
  level (the Allure builder's root holds groups and leaves side by
  side) — no wrapper is synthesized around either

### Requirement: The run-summary sheet's trend carries no legend at the compact tier

The run overview's Trend chart SHALL render no legend at the compact
tier (640px and below, `lib/viewport`): inside the sheet's trend body
the five verdict words wrap and the second row paints over the plot's
top y-axis label (390, both themes). Above the compact tier the legend
SHALL render as before. The x-axis labels SHALL be unchanged at every
tier. The chart SHALL be re-mounted when the viewport tier changes, so
a legend already drawn cannot outlive the option that dropped it.

#### Scenario: At 390

- **WHEN** the run-summary sheet opens at 390 in either theme
- **THEN** no legend renders above the plot and the top y-axis label
  is unobstructed

#### Scenario: At 820 and 1440

- **WHEN** the overview renders at 820 (the sheet) and at 1440 (the
  pane), in either theme
- **THEN** the five-word legend renders on one row as before this
  change, and the x-axis label reads as before

#### Scenario: A window narrowed across 640 with the sheet open

- **WHEN** the viewport moves from the narrow tier to the compact tier
  while the sheet is open
- **THEN** the trend re-mounts without its legend

### Requirement: The Defects tab's empty state speaks of this test run

The report's Defects tab SHALL carry, when it is empty with no chip,
search, structured filter, category or override active, a copy that
is true of THIS test run, given by the report (the registry lane's
host): "No defects in this test run" as the title, with the hint
"No failures in this test run." when nothing in the run failed or
broke (the run's counters decide; no defects request is made), and
"None of its failures is linked to a defect." when the run has
failures and the tab's rows (that run's defect rows and its open
suggestions) are empty. Under a
chip, a search, a filter, a category or the override toggle the tab
SHALL keep the registry's own filtered-miss copy. The tab's footer
link to Defects SHALL stay the act the empty state points to.

#### Scenario: A clean test run

- **WHEN** a finished test run with no failed and no broken result
  renders its Defects tab
- **THEN** the empty state reads "No defects in this test run" and
  "No failures in this test run.", and no defects request was made

#### Scenario: Failures, none linked to a defect

- **WHEN** a test run with failures renders its Defects tab and the
  run's defect rows and open suggestions are both empty
- **THEN** the empty state reads "No defects in this test run" and
  "None of its failures is linked to a defect."

#### Scenario: A filter or a search keeps the registry's miss copy

- **WHEN** the Defects tab carries a search or a filter that matches
  no row
- **THEN** the empty state is the registry's own filtered miss ("No
  matching rows"), never the run's copy

#### Scenario: The Defects page keeps the registry's copy

- **WHEN** the Defects page renders an empty registry with nothing
  active
- **THEN** its empty state reads "No defects yet", unchanged

### Requirement: Stage headers toggle their section, and the subtree tri-state rides its own control

The composed test detail's stage headers (Set up, Test body, Tear down) SHALL
be boolean toggles: one activation closes the section and one opens it,
for every stage and every stage shape (leaf-only, expandable roots only,
nested). A header SHALL NOT drive its stage's subtree tri-state. A stage
with at least one expandable node (a root row or a branch) SHALL render
beside its header exactly one separate ghost icon button that cycles the
stage's subtree (all, the first level and none, on through the cycle; the stage counts as
closed while none of its roots is open; on
a stage whose expandable nodes are all roots, all and none) and SHALL
never close the section (activated on a closed section, it opens it and applies its act, so the act is seen); a leaf-only stage, one with none, SHALL
render none. With the shared fixtures hidden, the guard SHALL read the
visible rows: a stage whose every expandable node is hidden SHALL render
none, and the ghost's act SHALL still reach every node. Opening
or closing a section SHALL write nothing to the per-result step store: the
store (each step's open state and the tri-state's memory) SHALL survive a
close and reopen and a switch to another result and back, and SHALL NOT be
written to local storage. The ghost SHALL be a sibling of the header,
never inside it; a native button with an accessible name that states its
act and the stage; its glyph SHALL name the act it performs next; its hit
area SHALL meet the 24 px floor on fine pointers and the 44 px floor on coarse ones. The stage defaults SHALL
stay as ruled (Set up and Tear down collapsed, the Test body open, the
first failure opening its stage), and a selection change SHALL still reset
the three section flags.

#### Scenario: A leaf-only Set up closes and reopens

- **WHEN** a result's Set up holds two leaf steps (no step with content)
  and the reader activates the Set up header three times
- **THEN** the section is closed at the start, open with its two leaf
  rows after the first activation, closed with no body after the second,
  and open again after the third

#### Scenario: Tear down is symmetric

- **WHEN** the reader activates a leaf-only Tear down header three times
- **THEN** the section alternates open, closed, open, exactly as Set up

#### Scenario: A leaf-only Test body closes and reopens

- **WHEN** the Test body's only step carries parameters and nothing else
  (a leaf: its parameters read inline on its row), and the reader
  activates the Test body header twice
- **THEN** the section, open at the start, is closed after the first
  activation and open again after the second

#### Scenario: A nested stage closes on the first activation

- **WHEN** a stage open at the start holds a root with an expandable
  child and the reader activates its header once, then once more
- **THEN** the section is closed after the first activation (the body is
  gone) and open again after the second; no shape needs a third or
  fourth activation to close

#### Scenario: The ghost renders only for a stage with an expandable node

- **WHEN** one stage has no expandable node, another's are all roots,
  and a third holds a root with an expandable child
- **THEN** the leaf-only stage renders no subtree control, the other two
  render exactly one each, beside their headers, while the section is
  open and while it is closed; on the stage of roots only, all
  passed and untouched, the ghost's first activation opens every root
  row and its second closes them

#### Scenario: The ghost on a closed section shows its act

- **WHEN** a nested stage's section is closed and the reader activates its ghost
- **THEN** the section opens with the ghost's named act applied, and a further
  activation cycles the subtree with the section still open

#### Scenario: The ghost cycles the subtree without closing the section

- **WHEN** the section of a nested stage is open, a failed step's nested path
  open by default beside a closed passed step with a child, and the reader
  activates the ghost twice
- **THEN** the whole subtree is open after the first activation and the
  first level only after the second, while the header's expanded state
  stays true; on a stage whose steps all passed (every root closed) the
  first activation opens the first level and the second the whole
  subtree; further activations continue the cycle with the section
  still open

#### Scenario: The close keeps the reader's place

- **WHEN** the reader opens a nested row by its own caret, closes the
  stage by its header and opens it again
- **THEN** the nested row is open again: the close wrote nothing to the
  store

#### Scenario: The store survives a result switch

- **WHEN** the reader toggles steps and the ghost on one result, selects
  another result and returns
- **THEN** the stage's section is back at its default, its steps are at
  the reader's place once opened, the ghost's cycle continues where it
  stood, and nothing was written to local storage

#### Scenario: The ghost is a sibling of the header

- **WHEN** a nested stage renders
- **THEN** the ghost is a child of the header row, never of the header
  button, and the header button holds no interactive descendant

#### Scenario: An untouched stage opens on the store's default

- **WHEN** a result's Test body fails first and its Tear down holds a
  nested step that fails too (the Tear down starts collapsed), and the
  reader opens Tear down by its header
- **THEN** the failed nested path is open and its passed siblings are
  closed, the state a stage opened by the first-failure rule shows

#### Scenario: The ghost's glyph names the next act

- **WHEN** the ghost's next act is to open the whole subtree, or to
  close it, or to show the first level only
- **THEN** its glyph is the double chevron down, the double chevron up,
  or the single chevron in the act's direction (down when it opens the
  roots, up when it closes the nested rows) respectively, and it changes
  after each activation (on a stage whose expandable nodes are all roots, the single chevron down opens them and the single chevron up closes them); its name reads the act and the stage ("Collapse
  all steps in Test body")

#### Scenario: The stage defaults are unchanged

- **WHEN** a result opens with no failure in its setup or teardown, or
  with its first failed or broken step in Set up
- **THEN** Set up and Tear down start collapsed and the Test body open
  in the first case, and Set up starts expanded in the second, as
  before this change

### Requirement: The summary ring paints every verdict about the centre

The shared summary ring (`StatusDonut`) SHALL draw each of its slices
about the centre of its own box, where the centre figure stands: the
run overview's Run totals card and the case overview's Case health card
wear it. Each
slice's path SHALL be translated to the svg's centre, the same point the
reveal sweep's circle and the empty ring are drawn about. The element
that references the reveal mask SHALL carry no transform of its own. For
any verdict mix the painted slices SHALL tile the full circle once,
clockwise from 12 o'clock, smallest count first and, among equal
counts, in the oracle's status order (failed, broken, passed, skipped,
unknown), separated by the oracle's pad alone. A status with a zero count SHALL paint no slice and
SHALL leave neither a sliver nor an extra separation between its
neighbours. A mix with exactly one non-zero status SHALL paint one
seam-less full ring. A mix with no results SHALL paint the neutral empty
ring and no slice. The reveal mask SHALL be complete at rest (its sweep
dash no shorter than the sweep circle's circumference, its rest offset
zero) and its region SHALL be the whole svg box in user units wherever
the ring is drawn; and under `prefers-reduced-motion: reduce` the ring
SHALL land complete on the first frame after mount.

#### Scenario: The 6 / 2 / 1 / 1 run paints four slices about the centre

- **WHEN** the ring is mounted with passed 6, failed 2, broken 1 and
  skipped 1, at rest
- **THEN** four slices paint, in order from 12 o'clock clockwise:
  broken, skipped, failed, passed; every slice's path lies about the
  svg's centre; the four spans plus the three pads and the seam across
  12 o'clock tile the full circle; no part of the ring falls outside the
  svg's box

#### Scenario: A tie across passed follows the oracle's order

- **WHEN** the ring is mounted with passed 3, failed 3, broken 1 and
  skipped 0, at rest
- **THEN** three slices paint, in order from 12 o'clock clockwise:
  broken, failed, passed: failed takes the middle span and passed the
  last, as the vendored Awesome report's own ring lays the same counts;
  each slice's path string equals the oracle's for its status
#### Scenario: A zero segment leaves no sliver

- **WHEN** the ring is mounted with passed 3, failed 1, broken 0 and
  skipped 0
- **THEN** exactly two slices paint (failed, then passed), their one
  separation is the pad, and the two spans plus the two separations tile
  the full circle; no third path exists

#### Scenario: One status is one full ring

- **WHEN** the ring is mounted with passed 5 and every other count 0
- **THEN** one path paints a complete ring with no seam and no pad

#### Scenario: No results paint the empty ring

- **WHEN** the ring is mounted with every count 0
- **THEN** the neutral ring paints about the centre, no slice path
  exists, and the centre reads the empty value

#### Scenario: The mask is complete at rest

- **WHEN** the mounted ring has finished its draw
- **THEN** the sweep's dash array is at least the sweep circle's
  circumference and its dash offset is zero, so the mask hides no part
  of the ring; removing the mask changes no painted pixel
- **AND** the mask's units are `userSpaceOnUse` and its region spans the
  whole svg box: x and y at the box's origin, its width and height the
  box's side, so a region cut in any direction would hide that part of
  the ring

#### Scenario: Reduced motion lands complete on the first frame

- **WHEN** the ring mounts under `prefers-reduced-motion: reduce`
- **THEN** the first painted frame after mount shows the complete ring,
  with no draw sweep; with no preference the sweep draws once over the
  draw token and completes

### Requirement: The ring's accessible sentence names every painted count

A caller's sentence for the summary ring's accessible name SHALL name,
with its count, every status the ring paints, so that the counts it
names sum to the population the ring summarizes. The case overview's
Case health ring SHALL name the unknown count whenever the loaded
window carries cases of unknown status; a window with no such cases
SHALL carry no unknown clause (its sentence names passed, failed,
broken and skipped, as today). The run overview's Run totals sentence
SHALL name every status its ring is passed.

#### Scenario: A window with cases of unknown status

- **WHEN** the case overview is mounted over a loaded window of N cases
  of which k carry no known status (unknown), k greater than zero
- **THEN** the ring's accessible name carries `k unknown` beside the
  passed, failed, broken and skipped counts, each with its count, and
  the counts it names sum to N, the window's size

#### Scenario: A window with no unknown cases

- **WHEN** every case in the loaded window carries a known status
- **THEN** the ring's accessible name is the sentence the case overview
  carries today: the four counts and no unknown clause

### Requirement: The report tree's selection clears with its detail

The report tree SHALL hold no selection once the report is left with
no selected test result by any close path (the "Close selection"
button, the Overview verb, the sheet's Back, Escape or backdrop, the
honest Back's first level, or a route hash that carries no result id):
no row SHALL carry `aria-selected="true"` or the selected fill, and no
group row the ancestor tint. The tree's roving tab stop SHALL then follow its
own rule (the last-focused row, else the first root). Selecting a result
after that SHALL select it as before.

The tree's selection state (the selected result id, the selected path
and the ancestor set in `ResultsTreeSidebar.vue`) SHALL have one writer
(`select`) and SHALL follow the view's selected result id through one
prop: an id naming a leaf in a loaded level is selected (without
emitting `select` back to the view), an empty, unresolved or unloaded
id clears the three, the sidebar's plain `load()` clears through the
same seam and every level landing re-projects. Unbound (the compare
view), the sidebar keeps its click-only selection.

#### Scenario: Close selection clears the row

- **WHEN** a test is selected in the tree and "Close selection" is
  pressed
- **THEN** no tree row is `aria-selected="true"`, none wears the
  selected fill, no group row wears the ancestor tint, and the hash is
  empty

#### Scenario: Back clears the row

- **WHEN** a test is selected and browser Back returns to the empty
  hash
- **THEN** the tree holds no selection; browser Forward selects that
  row again

#### Scenario: A selection from outside the tree moves the row

- **WHEN** a test's row is selected and prev/next, a search hit or a
  defect's test row opens another result the loaded tree holds
- **THEN** that row alone is `aria-selected="true"`; a result no loaded
  leaf carries leaves the tree unselected

#### Scenario: The Overview verb and the sheet's Back clear the row

- **WHEN** a test is selected and the head's verb reading "Overview" is
  pressed (the back verb, or the separate verb where it renders), or on a
  phone the detail sheet is dismissed by its Back, Escape or the
  backdrop
- **THEN** the tree holds no selection

#### Scenario: A hand-made link with no result id selects nothing

- **WHEN** the report is opened on a hash that carries no result id
- **THEN** no tree row is selected

#### Scenario: Selecting again works

- **WHEN** the selection was cleared and a leaf is selected again
- **THEN** that leaf alone is `aria-selected="true"`, its ancestors wear
  the ancestor tint, and the detail opens

### Requirement: The traceback viewer's controls meet the coarse floor

On a coarse pointer the traceback viewer's own controls SHALL have a
hit area of at least 44 px in each direction, drawn by the button
element itself: the vendored viewer's copy, download, fullscreen and
syntax buttons (`TracebackView.vue`; the block variant's copy, download
and fullscreen sit on the error-block title, `ResultErrorBlock.vue`),
and the Wrap toggle. Their visual size SHALL be unchanged, and on a fine
pointer nothing SHALL change.

#### Scenario: A tap beside a vendored button reaches it

- **WHEN** the traceback viewer renders at 390 with touch on and the
  reader taps the extended area beside its download button
- **THEN** the download runs; the button still paints at its 24 px size

#### Scenario: Desktop is untouched

- **WHEN** the traceback viewer renders at 1440 with a fine pointer
- **THEN** the controls keep their boxes and their visual baseline
  passes

### Requirement: A live word reads the accent text pair

A live word SHALL paint with `--color-intent-primary-text`: the report head's
"live now" label (`TestRunReportView.vue`, `.rp-live`, the sub row's lifecycle item,
rendered while the testrun's `lifecycle` is `live`), the run switcher's word
(`RunSwitcher.vue`, `.rs-live`, in the popover's option rows for a live testrun) and
the test run card's pill (`TestRunCard.vue`, `.livetag`, "live" or "uploading"). The
token is the accent text pair (teal in the light theme, spring in the dark theme)
that the runs table's live word and the toolbar's live toggle already read; no live
word SHALL paint with the live dot's pulse colour (`--tor-live-pulse`) nor with a
literal, and no style block under `web/src` SHALL name the pulse token as its
`color` property (the backgrounds and shadows of the dots and the pulse ring keep
it). Measured with the contrast gate's math on each word's own surface token (the
`.rp-head` rule's background, the popover panel's, the card's), every word-on-surface
pair SHALL measure at least 4.5:1 in BOTH themes (measured after this change by the gate's
math on the bound hexes: the head 8.28:1 light and 7.45:1 dark, the switcher 8.32 and 6.76, the card
7.91 and 8.21). The dots SHALL keep the pulse colour, their size and their
reduced-motion law; each word's size, weight and copy, the head's height, the card's
box and the popover's row SHALL NOT change.
THE ACTIVE ROW's WORD READS THE ACTIVE TEXT TOKEN. On the switcher's option row under the
pointer or the keyboard cursor (`.rs-opt.active`: the row the cursor parks on at the open, the
current testrun's, a control-hover fill composited over the panel) the live word SHALL read
`--color-nav-item-text-active` instead, the token the grouping picker's picked row already
reads on its hover pair (fix-group-by-picker-a11y). Measured with the contrast gate's math on
the row's composite (the hover fill over the panel's overlay), the word on the active row
SHALL measure at least 4.5:1 in BOTH themes (measured after this change: 4.62:1 dark and
6.52:1 light on the page's composite, 4.61 and 6.53 by the gate's unrounded one; the light
hex the accent token's own; on the accent token the dark pair read 3.91:1 before this
change). The plain rows' three pairs, the row's fill, the
dots and every token sheet are unchanged. The sub row's anatomy stays the design
system's ("The report head carries the run id on its sub row at an unchanged
height"): this requirement adds the words' ink, not their place.

#### Scenario: The report head's word in the light theme

- **WHEN** the report of a testrun whose `lifecycle` is `live` renders in the light
  theme
- **THEN** the sub row reads "live now" with its dot, the word's computed colour is
  the light theme's `--color-intent-primary-text`, and that colour on the head's
  surface measures 8.28:1

#### Scenario: The run switcher's word in the light theme

- **WHEN** the run switcher's list opens on a project with a live testrun, in the
  light theme
- **THEN** the live testrun's option row reads "live" with its dot after its status
  label, the word's computed colour is the light theme's
  `--color-intent-primary-text`, and that colour on the popover panel's surface
  measures 8.32:1

#### Scenario: The test run card's word in the light theme

- **WHEN** the runs page renders in its card view with a live testrun, in the light
  theme
- **THEN** the live card's head reads "live" (or "uploading" while it uploads) with
  its dot, the word's computed colour is the light theme's
  `--color-intent-primary-text`, and that colour on the card's surface measures
  7.91:1

#### Scenario: The dark theme keeps its spring words

- **WHEN** the same three surfaces render in the dark theme (the switcher's
  list read on a plain option row: its active row is read by the two scenarios
  below)
- **THEN** each word's computed colour is the dark theme's
  `--color-intent-primary-text` (the spring hex the pulse colour resolves to), and
  the pairs on the three surfaces measure 7.45:1, 6.76:1 and 8.21:1

#### Scenario: The gate reads the rules, not a list

- **WHEN** any one of the three rules takes the pulse token again, or a literal, or
  the surface under a word moves, or a new rule anywhere under `web/src` paints a
  word with the pulse token
- **THEN** the contrast gate's live-word walk fails: that site's light pair by
  measurement under 4.5:1, a literal by finding no token to resolve, a moved
  surface measured on its new pair (red when that pair is under 4.5:1 or unmeasurable:
  the pin follows the surface, never a hard-coded one); and its source law fails on the
  pulse token wherever it paints a word

#### Scenario: The switcher's active row in the dark theme

- **WHEN** the run switcher's list opens on a project with a live
  testrun, in the dark theme (the cursor parks on the current testrun's
  row: on a live report's scoped list it is the first pair the reader
  sees, the resting state of an open list, never a transient hover)
- **THEN** the active row's word reads "live" with its dot, its computed
  colour is the dark theme's `--color-nav-item-text-active`
  (`rgb(67, 217, 157)`), and that colour on the row's hover composite over
  the panel measures 4.62:1 (4.61:1 by the gate's unrounded math); in the
  light theme the same rule leaves the word's computed colour and its
  6.52:1 unchanged

#### Scenario: The gate measures the active row's pair

- **WHEN** the contrast gate's live-word walk runs with the active
  row's pair among its sites (the rule that reaches the word on the
  active row, its ink on the hover fill composited over the panel's
  overlay, per theme)
- **THEN** both themes measure at least 4.5:1 (dark 4.61 and light 6.53 on
  the gate's unrounded composite; 4.62 and 6.52 on the page's), the source
  law finds the active row's rule naming
  `--color-nav-item-text-active` and never the pulse token nor a
  literal, and the plain row's rule still naming the accent text token;
  before this change that walk measured the accent token on the same
  composite at 3.91:1 in the dark theme, and with the active row's rule
  dropped it measures 3.91:1 again

#### Scenario: The cell on a live testrun

- **WHEN** the visual suite runs on the demo seed, which carries live testruns
- **THEN** a key view shoots the report of a live testrun at 1440 in both themes with
  the dot masked and the word in the frame, and the report's finished cell is unchanged

### Requirement: A quiet word on the report's filled rows reads the secondary text tier

A quiet word of the report SHALL read `--color-text-secondary` on a
row whose fill arrives at rest through a state class bound in `:class`,
and, for the fact line and the report view's `.rp-dim` words, on the
same rows under the pointer or focused by the
keyboard (`:hover`, `:focus-visible`: parts of each step-up
rule, the master's ruling beside the law, whose grammar reads at-rest
fills alone), and `--color-text-muted` on a plain row: the
muted-on-fill law (design-system's L21) applied where its landed
scanner cannot see. The plain rule SHALL keep the muted token (licensed
on the surface), the step-up SHALL name the token and never a literal,
and the words SHALL be these:

- the report view's `.rp-dim` words (`TestRunReportView.vue`): a tag's
  or a failure message's count on the active item of the Tags menu
  beside the Tests tab's filter bar (`.rp-pop-item.active`: the item
  paints the accent text, the count steps), a global attachment's or
  capture's size on the selected row of the Attachments tab
  (`.rp-global-row.sel`), and a test's time in the Defects tab's "Tests
  in this test run" list on the open test's row (`.rp-dt-row.sel`);
- the Defects tab's per-test defect surface (`ResultDefectsTab.vue`):
  the fact line (`.rdt-line2`: the state, the occurrences, the category
  and the updated time) on the expanded defect's row (`.rdt-row.sel`),
  its words (`.rdt-fact`) keeping the secondary tier they already read
  there;
- the milestone picker's option meta (`MilestoneCombobox.vue`,
  `.mst-opt-meta`: the source or the occurrences) on the cursor's row
  (`.mst-opt.hi`: the row the pointer last entered or the keyboard's
  cursor, lit at rest until the cursor moves).

Measured with the contrast gate's math on each site's own composite
(the fill over the surface the row paints on), each word's secondary
tier SHALL measure at least 4.5:1 in BOTH themes. On the tip before
this change the milestone picker's meta read 3.67:1 in the dark theme
under the muted tier (the one pair under AA) and 4.56:1 under the
secondary one, the light theme 4.74:1 and 6.37:1; the accent fills read
4.98:1 and up under the muted tier and 6.29:1 and up under the
secondary one (there the step is the law's licence, as the audit's
thirteen and the grouping picker's picked row were).

#### Scenario: The milestone picker's cursor row in the dark theme

- **WHEN** the milestone picker opens on the report head, in the dark
  theme, and the pointer enters an option and leaves it (or the
  keyboard's cursor parks on one)
- **THEN** that option's meta reads the dark theme's
  `--color-text-secondary` (`rgb(184, 194, 193)`) and measures at least
  4.5:1 on the row's hover fill over the panel's overlay (4.56:1 by the
  gate's unrounded math), where the muted token read 3.67:1 before
  this change; the other options' meta keeps the muted token
  (`rgb(162, 175, 174)`); in the light theme the same rule reads
  `rgb(70, 81, 79)` and measures 6.37:1

#### Scenario: The report's quiet words step on their filled rows

- **WHEN** the Tags menu stands open with a tag added (its item active),
  the Attachments tab has a selected row, the Defects tab's tests list
  has an open test, and the per-test defect surface an expanded defect
- **THEN** on each the quiet word (the count, the size, the time, the
  fact line) reads `--color-text-secondary` in the theme's value, and
  its plain rows keep the muted token; the fact line's words read the
  secondary tier they read before this change (no pixel of theirs
  moves), and every word keeps its place, size and weight

#### Scenario: The gate measures the stepped words and reads the source law

- **WHEN** the contrast gate's walk runs with these sites among its
  list (the rule that reaches each word on its filled row, its ink on
  the fill composited over the row's surface, per theme)
- **THEN** each measures at least 4.5:1 in both themes and none is
  skipped; the source law finds each step-up selector (the hover and
  keyboard-focus parts included) naming
  `--color-text-secondary` and never a literal, and each plain rule
  still naming the muted token; with the milestone picker's step-up
  dropped its dark pair measures 3.67:1 again, and with any other
  step-up dropped its source-law pin fails while its number reads the
  muted tier at 4.98:1 and up (on the accent fills the source law is
  the gate, not the number)

### Requirement: The Defects tab's id prefix steps on the row's fills

The Defects tab's id prefix SHALL step to `--color-text-secondary` on
the row's three fills: in `ResultDefectsTab.vue` the id mounted on a
defect's row and on the suggestion's row (`.rdt-idc`) steps through ONE
rule whose parts stand in this order, `.rdt-row:hover .tor-eid`,
`.rdt-row:focus-visible .tor-eid`, `.rdt-row.sel .tor-eid`
(design-system: "An entity id's prefix steps on every fill that reaches
it"), at least 4.5:1 in each theme: 6.07:1 light and 5.62:1 dark on the
hover and the keyboard-focus fill over `.rp-right`, 6.69 and 7.75 on the
selected fill (the muted tier read 4.52, 4.52, 4.98 and 6.24: over AA
by a hair, muted on a fill against the law's letter). `.rdt-idc` SHALL
keep its `font-size` (the report scale's recorded exception for ids)
and declare no `color` (the root's tier is the primitive's). At rest
the prefix stays muted: 5.75:1 light and 7.72:1 dark.

#### Scenario: Hovered, keyboard-focused and selected

- **WHEN** a defect's row of the Defects tab is hovered on a fine
  pointer, focused by the keyboard, or selected (expanded), in either
  theme
- **THEN** the row's id prefix reads `--color-text-secondary` on that
  fill (about 6.07:1 light and 5.62:1 dark on the first two, 6.69 and
  7.75 on the third), and with the pointer away and nothing selected it
  reads `--color-text-muted` as before

#### Scenario: The gate measures the three fills

- **WHEN** `statusContrast.spec.ts` runs its sites list for the id's
  prefix
- **THEN** the three parts are each measured over `.rp-right`'s surface
  (the hover and the focus on the control hover fill, the selected row
  on the accent fill) at least 4.5:1 in both themes, the shape cell
  reads the three parts in their order, and with a part dropped its
  cell and the shape cell fail

### Requirement: ECharts attachment error alerts name the reader's available roads

`AttachmentChip.vue` SHALL append the house's precedent sentence
`Source code and download remain available.` (sentence case, no em
dash) to both pre-existing ECharts error alert messages (`Invalid JSON
in echarts attachment: …` in `loadText` and `Invalid chart option` on
both inline and fullscreen `<VChart>` `@error` handlers) whenever
`effectiveKind` resolves to `'echarts'`, `hasRenderedView` is true,
and both the `Source code` toggle and `Download` action remain
available in that state. Both alerts SHALL wrap cleanly with no
horizontal clipping or viewport overflow at 390 and 1440 in light and
dark themes across inline and fullscreen surfaces.

#### Scenario: Malformed JSON in a declared ECharts attachment names both roads

- **WHEN** a reader expands or opens fullscreen a declared
  `application/vnd.echarts+json` (`*.echarts.json`) attachment whose
  body fails `JSON.parse` with a non-`RangeError` error
- **THEN** `AttachmentChip` renders the `role="alert"` message
  `Invalid JSON in echarts attachment: <parse message>. Source code and download remain available.`
  with clean wrapping and no clipping at 390 and 1440 in light and dark
  themes, while both `Source code` (rendering raw bytes in
  `CodeViewer`) and `Download` remain available in the row and
  fullscreen header

#### Scenario: Chart render error names both roads for declared and shape-probed charts

- **WHEN** an inline or fullscreen `<VChart>` inside `AttachmentChip`
  emits `error` for either a declared ECharts attachment or a
  shape-probed `application/json` attachment
- **THEN** `AttachmentChip` renders the `role="alert"` message
  `Invalid chart option. Source code and download remain available.`
  (sentence case, no em dash) while `effectiveKind` remains `'echarts'`,
  `hasRenderedView` remains true, and both `Source code` and `Download`
  remain available in the row and fullscreen header

### Requirement: The vendored viewer's licence inventory
Every third-party library embedded in the vendored viewer's bytes SHALL be a
row of a checked-in inventory: name, version, licence identifier, copyright
line or the statement that none is stated, source, and a presence marker the
bundle carries. That inventory SHALL be the single source of two generated
files: `VENDORED.md`'s licence table, and a notice the binary serves on
every viewer mount as text/plain and the offline export writes beside the
shell. The notice SHALL carry for every row its full licence text (the
package's own licence file at the recorded version; else the repository's
text for that identifier, named as such) and, where the release ships one,
its `*.LICENSE.txt` beside it, vendored byte-equal. The rows' versions SHALL
be read from the release tag's lockfile, the tar carrying no dependency
metadata; a library the lockfile lists only through another package's
published bundle (`dagre` inside `dagre-d3-es`, `langium` inside
`@mermaid-js/parser`) SHALL name its carrier and version, and its own version
as the carrier's bytes state it or the statement that they state none. An
owner-admitted dual-licensed library SHALL be written under its arm with the
ruling's date, its version, the statement that it is distributed unmodified
and where its source lives. The contract check SHALL red on three facts: a
changed tree (file count, byte total or entry-bundle sha256 against the
inventory's record), a listed library whose presence marker the bytes no
longer carry, and a copyleft family string (the Eclipse Public License and
elkjs's `org.eclipse.elk`, the GNU General Public, Affero and Lesser Public
Licenses) the inventory does not name. The same check SHALL run under `just
security licenses` as the license gate's third leg.

#### Scenario: The mermaid feature's libraries are inventoried
- **WHEN** the vendored tree carries the `attachment-mermaid` feature chunks
  (elkjs under `EPL-2.0 OR GPL-3.0-or-later`; mermaid, cytoscape, dagre and
  KaTeX under MIT; none with a notice file of its own in the release)
- **THEN** the notice names each with its version, copyright line, source
  and licence text, elkjs under the EPL-2.0 arm of the owner's ruling of
  2026-12-16 as distributed unmodified; with one row removed the check
  fails on that library's missing presence marker (elkjs: org.eclipse.elk)

#### Scenario: The notice files stay beside their bundles
- **WHEN** the vendored tree is compared with the release's static build
  file by file
- **THEN** every *.LICENSE.txt of the release is present byte-equal, and a
  re-vendor that changes the tree's file count, byte total or entry bundle
  reds until the inventory is re-made

#### Scenario: The vendored tree's notice reaches a reader
- **WHEN** the served viewer mount is asked for the vendored tree's notice
- **THEN** it answers 200 as text/plain with elkjs's entry (0.9.3, the
  EPL-2.0 arm, "distributed unmodified", the Eclipse Public License text)
  and the mermaid feature's MIT libraries with their copyright lines, and
  the offline export carries the same file

### Requirement: The report head's repository chip

The report's left-pane head SHALL show the run's commit as a chip in
the fact line when, and only when, the test run detail's `links` carry
the `commit` link the project's repository built WITH its `value` (a
deployment template of that name wins the link and carries none: then
no chip, its link stays in the Links section): the value's first
seven characters in mono, an external link bound through the safe-href
helper under the build chip's rule, its accessible name `Commit
<value>` (a bare hash is no accessible name), its `title` naming the
whole value and the repository's host.
A detail without a `commit` link SHALL show no chip (a sha without a
destination is a property row on the Meta tab, never a head fact), and
a link whose URL fails the helper SHALL render no anchor. The chip and
the build chip SHALL ride the ONE fact line as rich items of
`TorMetaLine`, ahead of the string facts and in the order build, commit,
so the primitive's separator law stands between them and the facts.

#### Scenario: The chip is the commit link
- **WHEN** the detail carries `links: [{name: "commit", url: "https://git.example.com/team/tool/-/commit/7edf5920", value: "7edf5920", ...}]`
- **THEN** the fact line renders one anchor whose text is `7edf5920`'s first seven characters, whose `href` is the URL, whose accessible name is `Commit 7edf5920`, and whose `title` names the whole value

#### Scenario: No link, no chip
- **WHEN** the detail carries no `commit` link, a `commit` link without a `value` (a deployment template's), or one whose URL fails the safe-href helper
- **THEN** no chip renders, whatever the run's properties carry

#### Scenario: One fact line, one separator law
- **WHEN** a run carries `build.order` with a safe `build.url` and a `commit` link
- **THEN** both chips render inside the ONE `TorMetaLine`, build before commit, each followed by the primitive's own separator before the next fact

### Requirement: The viewer mounts read the browser session
Every report viewer mount SHALL authenticate a browser through the
`__Host-session` cookie when no header token rides the request — the
run's report root (`GET /testruns/{testRun}/report`), its paths
(`GET /testruns/{testRun}/report/{path...}`), a result's report
(`GET /testruns/{testRun}/results/{result}/report` and its paths),
and the bare attachment shell
(`GET /testruns/{testRun}/attachments/{hash}`) — by the ONE shared
resolver the auth middleware uses (the security capability's `Cookie
sessions for the browser`): the session store only, the principal
marked `ViaCookie`, the header lanes untouched. The mounts stay
GET-only: a state-changing method on a mount is refused by the router's
method law exactly as today (405), so the cookie-authenticated origin
gate never has a surface there and the cookie lane stays read-only.

The 401 the mounts answer for a missing or dead credential SHALL carry a
`correlation_id` field in the body (a fresh id per refusal, the same id
shape a 5xx mints, logged with the refusal's audit row), and the SPA
quotes that id whole as sent, never one it invents.

Tenant scoping is unchanged and stays where it is: the session principal
rides the same project gates as every other principal
(`viewerProjectGate` after the run lookup: `AllowedProject`, the org
gate, then the per-project scope; `viewerRunVisible` for the
standing-filter boundary). A principal that may not read the run's
project gets the same byte-identical no-leak 404 as any other lane; a
principal that may read the project but lacks `testRuns:read` gets the
session lane's 403 wording (ask an admin for a role with read access).
An attachment served by hash keeps its content type and
`Content-Disposition` unchanged.

#### Scenario: The browser path with only the cookie
- **WHEN** a user logs in (password, or OIDC through the loopback IdP
  fixture), then opens a run's report, its data paths and an attachment
  with only the `__Host-session` cookie
- **THEN** every mount answers 200 for a run the session's principal may
  read; with the viewer's cookie lane removed, each answers 401 `missing
  API key` and the pin fails

#### Scenario: Refused where the principal may not read
- **WHEN** the cookie's principal may not read the run's project
- **THEN** the mount answers the no-leak 404, and with read access to the
  project but no `testRuns:read` in it, the session lane's 403; both by
  kind, byte-identical to the header-token lanes' answers

#### Scenario: The 401 names a correlation id
- **WHEN** a mount refuses a request whose cookie does not resolve
- **THEN** the body carries `correlation_id`, and the SPA state that
  follows quotes that same id

### Requirement: Missing attachments follow the registry
Report synthesis SHALL mark an attachment missed from the blobs ledger and
issue no storage request: a flagged ledger row is missed; a tombstoned
reference whose hash has no ledger row (the sweep dropped it with the
object) is missed; a tombstoned reference whose row stands, and every live
reference with an unflagged or absent row, is not — but a live attachment
whose row names a member of a flagged pack is missed, and a tombstoned
packed attachment is missed from its tombstone. A storage error is never
a miss. The memoized snapshot's stamp SHALL move when the run's flagged set
changes, when the run's flagged-pack set changes, and when a reference of
the run is tombstoned. The live attachment read SHALL stay the honest answer
of the moment: it reads the object and answers by the cause of the
failure. An object the storage does not have (its not-found), a frame
the store's decoder rejects at the open (`storage.ErrCorrupt`) and a
hash the testrun carries no attachment of SHALL answer the placeholder,
404 `report-attachment-unavailable`, byte-identical to the standing one
(their flags are untouched: a blob key's not-found or rejected frame
flags the ledger row by the reader's law, a pack's failure flags the pack
by the pack law).
A storage that did not answer SHALL answer the one error writer's read
verdict, 503 `storage-slow` with `Retry-After` the gate's wait rounded
up (`Cache-Control: no-store`, no ETag), and SHALL flag nothing: the
attachment stays present in the next synthesis. Its kind is the
storage's own verdict after the retries (`storage.ErrSlow`: a timeout, a
5xx, a connection error, a dry retry bucket; on a `get` or a packed
member's ranged read alike; a read never meets the write gate's
refusal). An object the cold root would have to answer for, while that
root is unset, unmounted or refusing, SHALL answer 503
`storage-cold-unavailable` without `Retry-After` (capability storage, "A
request the cold root cannot serve answers its own 503") and SHALL flag
nothing: the attachment stays present in the next synthesis. Any other
error (a pack of a format this build does not read,
a client-class answer or a disk error of the hot root, a failed index
read) SHALL be the error writer's own answer, the opaque 500 with its
correlation id, and SHALL flag nothing. A read whose request ended
before the store answered (the caller left) SHALL write nothing and log
nothing at WARN or ERROR. No kind SHALL be told from another by its
text: the route reads the typed errors (`errors.Is` against the
sentinels; the writer's own `storage.IsVerdict`), never a message.

#### Scenario: Synthesis makes no storage call
- **WHEN** a testrun with attachments is synthesized, freshly or after a
  memoized build
- **THEN** the object store receives no request from the synthesis; a
  restored per-attachment probe reds the pin

#### Scenario: A flagged attachment is missed
- **WHEN** an attachment's ledger row is flagged missing
- **THEN** the attachment carries `missed` in the data files and the report
  status is partial

#### Scenario: A swept attachment turns to the placeholder when its bytes die
- **WHEN** an attachment row is tombstoned by retention and its blob is
  still alive
- **THEN** the attachment is not missed; when the sweep deletes the blob
  and drops the ledger row, it is missed

#### Scenario: The memo follows the flag
- **WHEN** a row of the run's attachments is flagged, or its flag is
  cleared, after the snapshot was cached
- **THEN** the next fetch rebuilds, and the attachment's `missed` follows
  the ledger

#### Scenario: An object removed behind the ledger's back
- **WHEN** an object is removed from storage without the ledger knowing it
- **THEN** the data files still list the attachment until a read or the
  sweep flags the row, and the live read answers not-streamed from the
  first attempt

#### Scenario: A packed attachment of a flagged pack is missed
- **WHEN** a live attachment's row names a member of a pack whose
  `raw_packs.missing_at` is set
- **THEN** the attachment carries `missed` in the data files and the report
  status is partial, and no request is spent on the pack

#### Scenario: The memo follows the tombstone
- **WHEN** a reference of the run is tombstoned after the snapshot was
  cached
- **THEN** the next fetch rebuilds, and a tombstoned packed attachment
  carries `missed` with no read of its bytes and no sweep between; with
  the run's tombstones dropped from the stamp the cached snapshot's word
  stands and the attachment reads present (red)

#### Scenario: A read the storage did not answer is the 503, never the placeholder
- **WHEN** an attachment's read through the server's store answers the
  storage's slow verdict after its retries (a `get`, or a packed
  member's ranged read), on the app plane's mount, the API's
  result-scoped attachment route or the user-content plane
- **THEN** the answer is 503 `storage-slow` with `Retry-After`, the one
  error writer's read envelope (`Cache-Control: no-store`, no ETag), no
  ERROR line is logged, the ledger row stays unflagged and the next
  synthesis lists the attachment present; with the kinds collapsed
  back into the placeholder the cell reds on the status, and with the
  reader flagging the row on a verdict it reds on the flag (red)

#### Scenario: A corrupt object at the open keeps the placeholder
- **WHEN** an attachment's stored frame is rejected by the store's
  decoder at the open (`storage.ErrCorrupt`)
- **THEN** the answer is the placeholder 404, byte-identical to the
  not-found's; with the corrupt kind moved to the 503 or to the 500 the
  cell reds (red)

#### Scenario: Another error is the error writer's own answer
- **WHEN** the read fails by any other error (a pack of a format this
  build does not read), or the request ended before the store answered
- **THEN** the first answers the opaque 500 with its correlation id and
  one ERROR line and flags nothing; the second writes nothing and logs
  nothing at WARN or ERROR; with the fold restored the first reds on
  the status, and with a departure answered through the error writer
  the second reds on its ERROR line (red)

#### Scenario: The app's attachment views say the server's words by kind
- **WHEN** the app's attachment chip is answered the 503 and, separately,
  the placeholder (the server's own envelopes)
- **THEN** the chip's line is its standing one over the server's message
  by kind ("Failed to load attachment: " and the 503's words naming the
  storage that did not answer; the placeholder's words for the absent
  object), never a literal; the embedded report's download meets the
  same table (its notice is the fetch guard's, where that guard has
  landed); with the chip's line replaced by a literal the cell reds
  (red)

#### Scenario: The app's attachment view while the cold storage is away
- **WHEN** a reader opens an attachment on the composed report and its read
  answers 503 `storage-cold-unavailable`
- **THEN** the view reads "Failed to load attachment: the cold storage that
  holds older files is not available right now; the request was not served"
  as an alert and offers Retry, and Retry shows the file once the storage is
  back; with the line made a literal, or Retry hidden for a 503, the cell reds

### Requirement: The detail carries a test's fixtures where the Allure report does

The result document (`setup`, `teardown`) SHALL carry a result's set-up
and tear-down stages from its containers, and the composed detail's Set
up and Tear down groups and the vendored viewer's data SHALL render them:
each fixture node carrying its name, its status (an absent or
unrecognized status rendered unknown), its steps, its attachments as
children of the steps that own them, its own timing (no duration when it
has no stop), its statusDetails and, when it carries them, its `error`
(message and trace: the key the vendored viewer's fixture mapper reads,
the oracle's own node shape). A fixture's attachments SHALL surface
under their fixture alone: never folded into the Test body and never in
the document's top-level attachments array; the composed detail's
Attachments tab SHALL list them with the origin of their stage. The
shared-fixture census SHALL count container fixtures as it counts carrier
stages. The parity oracle SHALL be the committed Allure report over the
committed allure-pytest corpus, compared by the conformance test, its
remaining differences recorded.

#### Scenario: The composed detail of a container-fed test
- **WHEN** a test's container carries a before and an after, each with a
  step and an attachment
- **THEN** Set up and Tear down list the fixtures with their statuses,
  steps and attachment children, the fixture rows show their own
  durations, and a failed fixture opens its stage by the first-failure
  rule

#### Scenario: The vendored viewer's data
- **WHEN** the vendored mount's data/test-results file of that test is
  read
- **THEN** its setup and teardown arrays carry the same fixtures, with
  durations where the fixtures have stops

#### Scenario: Parity with the reference
- **WHEN** the committed corpus is ingested and its passed test's
  document is compared with the reference report's record
- **THEN** setup and teardown carry the same entries in the same order
  (two befores, three afters), the failed test's groups are empty on
  both sides, and the recorded differences are the node shape and the
  stop-less fixture's absent duration

#### Scenario: A fixture's attachment stays under its fixture
- **WHEN** a fixture's attachment is linked
- **THEN** it appears as the child of its step in its stage group and in
  the Attachments tab with its stage's origin, and neither in the Test
  body's fold nor in the top-level attachments array

#### Scenario: A late container refreshes the document
- **WHEN** the document of a result was fetched and its container lands
  afterwards
- **THEN** the next fetch carries the fixtures (the run's stamp moved with
  the container's rows)

### Requirement: The embedded report never saves an error answer as an attachment's file

The shell SHALL carry an attachment fetch guard on every document that
boots the viewer: a wrapper on the shell's own `window.fetch`, written
before the viewer's bundle (the eighth recorded deviation, after the trace
notice's script), nonce'd where the shell carries a nonce and bare in the
offline export's `index.html`. THE GUARD READS WHAT THE CALL NAMES: the
request's URL, resolved against the document's base URL, is in scope when
its protocol is `http:` or `https:`, its origin is the document's and its
pathname ends in `/data/attachments/<one segment>`; the query is not read.
An answer that is ok SHALL pass untouched, its body never read by the
guard. An answer that is not ok on the scoped path SHALL be refused: the
guard SHALL NOT hand the response to the caller (the vendored download
reads no status and would save an error body as the attachment's file),
SHALL tell the shell's notice by an event on the document
(`tor:attachment-refused`, carrying whether the answer was the storage's
not-found, the status and the file name), and SHALL reject with a marked
error; the shell SHALL consume its own marked rejection (the
`unhandledrejection` event's default prevented for the mark alone), so the
page carries no uncaught error of the shell's. Every other request SHALL
be the browser's own fetch. THE SERVER SHALL NOT CHANGE: the refused read
is a read through the server's store and flags the row as any read does
(the `storage` requirement "A registered-but-absent blob is flagged, never
probed for"); the API lists the attachment missed on the next read, and
the report's row follows the data files at the page's next fetch of them.
THE NOTICE on the refusal SHALL be the standing trace notice in a new
state: a modal alertdialog named by its title and described by its text
alone, the command and the primary hidden, Close the one control and
holding the focus; for the storage's not-found answer (the one envelope
for a file removed from the storage and for a storage that did not answer
alike: the guard cannot tell them apart) the title "This attachment is
not available right now" and the text "The instance's storage did not
give this attachment's file: it was removed, or the storage did not
answer. Nothing was saved. Reload the page and try again. If the file was
removed, the report then shows it as not found; for a finished test run
this can take up to five minutes. To get it back, upload it again, or ask
the test run's owner to upload it."; for any other answer
that is not ok the title "This attachment could not be loaded" and the
text "Nothing was saved. Try again; if it still fails, ask the test run's
owner for the file."; each of the two texts SHALL end in a whole sentence
(no elided infinitive) and carry no parenthetical;
the focus SHALL return to the element the refused action was pressed on;
the viewer's own attachment modal SHALL be neither hidden nor closed by
the notice; the standing and the missed copies SHALL NOT show for a
refusal; a refusal that arrives while the notice is open or closing SHALL
show nothing again; CLOSING LASTS until the shell has heard the dialog's
`close` event, which follows the dialog's leaving the screen (a hidden
notice still marked `is-closing` is closing), so a script that raises one
refusal after another waits for that mark to be lifted. THE COPY IS A RECORDED DIFFERENCE FROM THE ORACLE
(parity's ruling): the vendored report saves a 404's body as the
attachment's file under a vanished object, and Testorama's storage can
outlive its data under the lazy law, so the shell refuses the vendored
path and says what happened in Testorama's own words.

#### Scenario: A download answered not-found saves no file and shows the notice
- **WHEN** a reader, inside the window (an attachment removed from the
  storage behind the ledger's back, still listed present by the report's
  data), presses the row's own download of an attachment of ANY type in
  the Awesome mount
- **THEN** no file is saved (the `download` event never fires), the notice
  shows in its refused state: named by the refused title, described by the
  text alone, the standing, missed and failed copies and the command and
  the primary hidden, Close alone holding the focus, one alert dialog in
  the accessibility tree, axe clean; Close returns the focus to the same
  download button and no vendored modal is in the mount; the API lists the
  attachment missed after that read and the run's other removed attachment
  not; with the guard's script removed a file is saved with the envelope's
  bytes (red), with the scope narrowed to the trace's road the text
  attachment's file is saved (red), with the refused copy edited or the
  standing copy shown the wording legs fail (red), and with the shell's
  consumption removed the page carries an uncaught error (red)

#### Scenario: The notice's own primary road reaches the refused copy
- **WHEN** the row of a trace attachment inside the window offers the trace
  action, the reader presses it (the standing notice, its standing copy
  and "Download trace"), and presses "Download trace"
- **THEN** the notice closes, the row's download is pressed for the reader,
  no file is saved, and the notice shows again in its refused state;
  Escape closes it and the focus is on the row's download button the
  notice's script pressed; the API lists the trace attachment missed; with
  the notice not re-shown, or re-shown in its standing copy, red

#### Scenario: The vendored attachment modal stays under the refused notice
- **WHEN** inside the window the reader expands the attachment's row (the
  viewer's own attachment modal opens and its preview's read is refused),
  closes the notice by its Close button, presses that modal's own download
  (refused again), closes the notice by its Close button a second time,
  presses the modal's download a third time, presses Escape, and presses
  Escape again
- **THEN** the notice shows above the vendored modal with the overlay
  carrying no inline style; after the first Close the vendored modal is
  still open with its own "Failed to load attachment" state and the focus
  on the expand button; after the second refusal and its Close the modal
  is still open and the focus on that download button; after the first
  Escape the notice alone is closed, the modal still open and the focus on
  that download button; after the second Escape the vendored modal is
  closed, the scroll lock is released and the result stays on the screen;
  no file is saved; with the refused show hiding or closing the vendored
  modal red, and with the first Escape reaching the modal red

#### Scenario: The refusal's answer that is not the storage's not-found shows the failed copy
- **WHEN** the mount's attachment path answers a status that is not ok and
  not the `report-attachment-unavailable` envelope (a routed 500 on the
  attachment's URL)
- **THEN** no file is saved and the notice shows its failed copy: the
  failed title and text, the refused copy hidden, Close focused; with
  every refusal shown in the refused copy red

#### Scenario: A refusal after a closed notice shows its own state
- **WHEN** the refused notice is raised by the storage's not-found answer,
  closed by its Close button, and, once it is hidden and its `is-closing`
  mark is lifted, raised again by a routed 500, at 1440 and at 390
- **THEN** each show is the notice of its own answer (the refused class
  without the failed one, then both) with that state's text read whole;
  with the `close` event heard late and the mark not awaited the second
  notice never shows (red), and with the second answer left the storage's
  not-found the failed class never shows (red)

#### Scenario: The guard reads what the call names
- **WHEN** a script in the Awesome mount's document fetches through the
  shell's `window.fetch`, inside the window: the removed attachment's URL
  without the `?attachment` query; a `data:` URL; the mount's synthesized
  data files under a name that does not exist; a URL whose pathname
  carries `data/attachments/` with a segment after the file
- **THEN** only the first is refused (the notice shows, and the guard's
  list carries its 404 by name): the `data:` URL is out of scope (the
  served mount's CSP, `connect-src 'self'`, refuses it before any answer:
  a rejected promise the cell's script catches; no notice, no line in the
  guard's list), and the other two pass with their own 404 and no notice
  (the browser's own fetch, untouched); with the scope keyed on the query
  the first passes (red), with the scope keyed on a substring of the
  pathname the last is refused (red)

#### Scenario: The refused read is the lawful flag
- **WHEN** the guard refuses the storage's not-found answer for an
  attachment whose ledger row is unflagged
- **THEN** the server has flagged the row before that answer left
  (`blobstore.Reader`), the API lists the attachment missed on its next
  read, the report's row shows it as not found at the page's next fetch of
  the data files (a finished run's files are served `private,
  max-age=300`), and no server byte, route or envelope changed with this
  requirement; with the reader's not-found flag removed the API still
  lists the attachment present (red)

#### Scenario: The shell carries the guard and its notice state
- **WHEN** the served shell and the export's `index.html` are read, and the
  `<dialog>` element's markup alone is searched
- **THEN** the guard's script is there exactly once, by its marker, after
  the notice's script and before the bundle's tag, carrying the document's
  nonce when it has one and none when it has none; its body names the
  fetch it wraps, the path it scopes, the ok test, the storage's envelope,
  the event's name and the consumed rejection, and names neither the open
  guard's predicate (the host beside `window.open`) nor the notice's
  marker nor a script's closing tag; the notice's script carries the
  event's name too; the mirror comparison strips the guard's script
  REQUIRED PRESENT; the `<dialog>`'s markup carries the four new strings
  verbatim and the standing four, and the banned list finds nothing in
  it; the nonce is on six inline scripts and the shell carries seven
  script tags; with the guard dropped, late, unnonce'd, its event's name
  drifted, or a copy edited, each red

### Requirement: Keep forever in the report's actions menu
The report's 3-dot menu SHALL offer the retention pin beside the Hide item,
gated by the caller's principal: "Keep forever" on an unpinned run (one click,
no dialog — granting the sweep's protection needs no confirmation) and "Stop
keeping forever…" on a pinned run (an explicit confirmation dialog whose copy
names the consequence: cleanup can delete what is past its keep time, and sooner over quota). The
menu item's label SHALL carry the state (the Hide item's own grammar — no
checkbox, no pressed state), and the dialog SHALL be the primitive's (the
hide family's shape: transient, a title question, a body naming that
deletion and the way back, Cancel and the action button). Both
verbs SHALL post the run's pin and unpin routes with a reason naming the
surface, answer a toast on success (the pin naming the exemption, the unpin
naming the next cleanup), and refetch the run; an error renders through the
house error path. The control SHALL render only for a principal whose own
profile carries `testruns:write` on the run's project (admins and the
auth=none anonymous-admin inherit; the server's 403 stays the final word on
every click) — hidden, never disabled, for a reader without it. The pinned
state SHALL show on the report's sub row as a pinned tag (the pin glyph and
the word "pinned", a title sentence naming the exemption and the quota law)
in the hidden tag's own form, ungated. The report's live consumer SHALL treat
the run's pin and unpin events as a refresh of the run.

#### Scenario: Pin is one click and the state shows
- **WHEN** a principal with the run write scope opens an unpinned run's menu and picks Keep forever
- **THEN** the POST fires with the reason, the toast names the exemption, the refetched run's sub row shows the pinned tag, and the menu item reads Stop keeping forever… on reopen; an item that ignores the run's pinned state, a hard-coded label, reds the cell

#### Scenario: Unpin confirms and names the cleanup
- **WHEN** the same principal picks Stop keeping forever… on a pinned run
- **THEN** the confirmation dialog opens with the title question and the body naming what cleanup can delete, Cancel leaves the run pinned, and confirming posts the unpin, toasts that the next cleanup includes the run and clears the tag; a one-click unpin with no dialog reds the cell

#### Scenario: The permission's two states
- **WHEN** the same report renders for a principal whose profile carries the run write scope on the project, and for one whose does not
- **THEN** the menu offers the item to the first and not the second (hidden, never disabled), and the sub row's tag shows for both (the state is data, not an action); an ungated item reds the cell

#### Scenario: An open view follows the pin events
- **WHEN** another principal pins or unpins the run while its report is open
- **THEN** the run's pin or unpin event on the stream refreshes the report, and the tag and the item's label follow without a manual reload; a consumer that ignores the events reds the cell

### Requirement: A shell notice owns the keyboard while it is open

No keydown SHALL reach the vendored viewer while a notice of the embedded
report's shell is open, in any of its states (the standing, the missed, the
refused and the failed copy) and until its exit has ended: none of the
viewer's shortcuts acts behind the notice. The shell SHALL do this in one place for
every state, by the notice's own open state and never by a list of keys. It
SHALL prevent no key's default action, so the notice's keys are the
platform's: Escape closes the notice; Tab and Shift+Tab move between its
controls and never reach the page; Enter and Space press the focused button;
the browser's own keys stay the browser's. Escape SHALL close the notice
alone: a modal of the viewer's own beneath it stays, and hears the next
Escape. When the notice has closed, the viewer's shortcuts SHALL act as
before. THE SHIELD FOLLOWS THE ORACLE'S OWN RULE (parity's ruling): the
vendored viewer switches its shortcuts off while its own attachment modal is
open and cannot know the shell's dialog; it is part of the trace notice's
recorded deviation, never one more.

#### Scenario: No shortcut of the viewer acts behind the refused notice
- **WHEN** the refused notice is open, over a result and over the tree, and
  the reader presses the viewer's keys: the shortcuts panel's, the
  search's, the layout's, the panes', the tabs', the next and the previous
  result's, the tree's
- **THEN** a keydown counter on the document stays at zero, and the route,
  the tab, the layout, the tree's current row and the shortcuts panel do
  not move; with the shield removed, kept to Escape, or put on the document
  with a plain stop of the propagation, the panel opens and the tab
  changes (each red)

#### Scenario: The notice's own keys work on every surface
- **WHEN** the refused notice is open, over a result and over the tree, and
  the reader presses Escape, or Enter or Space on the focused Close, or
  Tab and Shift+Tab
- **THEN** each of the first three closes the notice and opens nothing, the
  focus back on the element the refused action was pressed on while that
  element is on the page, and Tab reaches no element of the page; with the
  shield removed Enter over the tree opens a result and leaves the notice
  open (red), and with the shield preventing the default no key closes the
  notice (red)

#### Scenario: The standing notice keeps the keyboard until its exit ends
- **WHEN** the standing notice is closed by Escape and, before its exit has
  ended, the reader presses Escape again, or another tab's key
- **THEN** the reader is still on the same result and tab; Enter on "Download
  trace" starts the one download; with the shield lifted when the close
  begins, or kept to the refused state, the reader is thrown out of the
  result or onto another tab (each red)

#### Scenario: The viewer's shortcuts return with the close
- **WHEN** the reader presses the shortcuts panel's key before any notice,
  and again after a notice has closed
- **THEN** the panel opens both times; with the shield never lifted the
  second press opens nothing (red)

#### Scenario: The shell carries one shield
- **WHEN** the served shell's and the export's notice script is read, and
  the vendored files are searched for key listeners
- **THEN** the script carries exactly one keydown listener, on the window,
  in the capture phase, reading the dialog's open state and stopping the
  immediate propagation, and the vendored files register no `keyup` and no
  `keypress` listener by `addEventListener`; with the listener dropped,
  doubled or moved to the document red, and at a re-vendor that hears
  another key event the search reds

### Requirement: The report's two panes state one run
The report's overview pane SHALL take the run's facts (the start time,
the duration, the totals, the environment and the executor)
from the same read of the test run as the left pane's head, so the two panes
never differ: not after a switch to another run, and not while a live run
moves. On a switch the overview, the left head and the report's other readers of the
run (the Meta tab, the milestone control, the actions menu's Keep forever and Hide
verbs, the live state, the external report's card, entry and links) SHALL never
show the previous run under the new run's address; until the new run is read
the overview shows its loading state, the left head's title is the new
run's short id with no verdict, no lifecycle word and no live dot, the Meta tab names
no property of the former run, and the actions menu offers no Keep forever, Hide or
Unhide verb. A
switch whose read fails shows the
error state, never the former run.
The trend SHALL be read again for the new run.

The report SHALL state one time for a run, named for what it is: "started" and
the run's start in both panes. A run without a start (no result carried a time)
SHALL read "created" and the time the server registered it in both panes, never
"started" and never "uploaded". Where that time differs from the start, the
overview's time SHALL carry it in its title ("created …"); it is not printed as
a second time.

#### Scenario: Start and upload differ
- **WHEN** a run started on Oct 21 is uploaded on Dec 3 and its report opens
- **THEN** both panes read "started" for Oct 21, the left head's date in its
  title, and no visible text names Dec 3; printing the upload time in the
  overview reds the cell

#### Scenario: A run without a start
- **WHEN** the report of a run with no results opens
- **THEN** both panes read "created" with the same time and neither says
  "started" or "uploaded"

#### Scenario: The switch to another run
- **WHEN** the overview of a failed run is open and the reader opens a passed
  run through a bar of the trend or through the run switcher
- **THEN** the overview's start time, duration and totals are the passed
  run's, as is the left head; reading the run only when the overview mounts
  reds the cell

#### Scenario: The new run's read is held
- **WHEN** the report of a failed run is open and the reader switches to
  another run whose read is held back
- **THEN** the left head's title is `RUN-` and the new run's last 7
  characters, no verdict, lifecycle word or live dot stands in the head, the Meta
  tab names no property of the former run, the actions menu offers no Keep forever,
  Hide or Unhide verb, no external report's card stands, and the overview
  shows its loading state; a reader taking the former run
  until the answer reds the cell

#### Scenario: A live run moves
- **WHEN** the report of a live run without results is open on its overview and
  a failed result arrives
- **THEN** without a reload the left head changes to "failed" and the
  overview's totals count the result

### Requirement: The report's pager counts tests, never attempts
The report's pager SHALL walk and count the tests the left pane lists, one per
test case, each at the place of its last attempt in the active order. An
earlier attempt SHALL have no place of its own: while one is open the pager
reads its test's position, and Previous and Next step from there. The total
SHALL be the number of tests under the active filter. When the page holds only
a part of the run, the total without a filter SHALL be the run's own count of
tests. With a filter the total SHALL be the exact number when every result the
filter selects is loaded, and else the number loaded so far followed by "+"
("4 / 312+"), which says at least that many.

#### Scenario: A run with a retry
- **WHEN** a run of 10 tests holds 11 attempts, its tests stand in one
  ungrouped list, and the reader opens the rows one after the other
- **THEN** the pager reads "1 / 10" to "10 / 10", each position equal to the
  number printed on the row; walking the attempts reds the cell ("5 / 11" on
  row 4)

#### Scenario: An earlier attempt is open
- **WHEN** the reader opens the earlier attempt of the test on row 3 from its
  Retries tab
- **THEN** the pager reads "3 / 10" and Next opens the test on row 4

#### Scenario: More results than the page loads
- **WHEN** a run holds 4,000 tests and the page has loaded 500 results
- **THEN** without a filter the total reads 4,000, and under a filter whose
  results are not all loaded it ends in "+"; printing the loaded number as the
  total reds the cell

### Requirement: The Metadata tab holds what describes the test
The Metadata tab SHALL hold, whole and in this order, each part rendered only
when it has content: Tags; Description; Labels; Links; Identity; Environment.
No part SHALL be cut behind a show-more control, because nothing stands below
that the reader came for.

- Labels SHALL be ordered severity, owner, layer, then epic, feature, story,
  then the suite levels, then the other names alphabetically. The label kinds
  an operator hides SHALL stay hidden; tags SHALL appear under Tags alone. The
  severity SHALL also stay in the header.
- The description SHALL be the result's own when the document carries one;
  otherwise the test case's, read when the tab is first shown and marked "From
  the test case". A test case without a description SHALL render no part and
  no error; a failed read SHALL say so in the part, with Retry.
- Links SHALL carry the glyph of their type (issue, test case, other).
- Identity SHALL show the full name with its copy control (the header keeps its
  own), the suite path, and
  the result, test case and test run IDs under the ID display law.

The tag and label popups (filter, copy) SHALL work here as they did before.
Every value SHALL wrap inside the pane at every width.

#### Scenario: Everything is found again
- **WHEN** a result with 5 tags, 14 visible labels, 3 links and a description
  is opened on Metadata
- **THEN** every tag, label and link and the whole description are on the tab
  with no further activation, severity, owner and layer first among the labels

#### Scenario: The test case's description stands in
- **WHEN** the result's document carries no description and its test case has
  one
- **THEN** nothing is requested while the reader is on Results; on the first
  visit of Metadata the description renders with "From the test case"

#### Scenario: The description's read fails
- **WHEN** the read of the test case's description answers 503
- **THEN** the part names the failure with Retry, and the rest of the tab
  stands; a 404 renders no part at all

#### Scenario: A long full name on a phone
- **WHEN** a result with a full name of 120 characters without a space is
  opened on Metadata at 390
- **THEN** the name wraps inside the pane, its copy control is reachable, and
  the page does not scroll sideways

#### Scenario: A description's fullscreen link
- **WHEN** a URL carrying the description's fullscreen rung is opened
- **THEN** the description opens fullscreen, and closing it leaves the reader
  on Metadata

### Requirement: The detail tab strip follows the tab keyboard pattern
The detail's tab strip SHALL be the shared pane strip, one tab stop in all:
Left and Right move to the previous and next enabled tab and open it, wrapping
at the ends; Home and End go to the first and last enabled tab; a disabled tab
SHALL be skipped. Each tab SHALL name the panel it controls and each panel its
tab, with ids unique on a page that mounts two details. While the focus is in
the strip the arrows SHALL NOT step to another test. A strip wider than the
pane SHALL scroll inside itself, show that there is more, and keep the open tab
in view; below 1024 it SHALL NOT widen the page.

#### Scenario: Arrow keys skip a disabled tab
- **WHEN** History is open, Matrix is disabled, Retries is not, and the reader
  presses Right with the focus in the strip
- **THEN** Retries opens and holds the focus, and the selected test is the same

#### Scenario: One tab stop
- **WHEN** the reader tabs forward from the open tab
- **THEN** the focus leaves the strip for the panel

#### Scenario: Two details on one page
- **WHEN** the compare page shows two details side by side and the reader
  presses End in the right one's strip
- **THEN** only the right detail changes its tab, the URL's `tab` stays as it
  came, and no id on the page is used twice

#### Scenario: A linked tab on a phone
- **WHEN** a URL naming the Attachments tab opens at 390
- **THEN** the Attachments tab is inside the visible part of the strip and the
  page does not scroll sideways

### Requirement: The test case page puts results before metadata
The test case page SHALL follow the detail's law: its first tab, Test runs,
SHALL lead with the case's results, told once: after the defects of the latest
failure, where there is one, stands one section, Runs. Its description and
promoted labels SHALL stand in a tab named Metadata, second in the strip, addressed as
`?tab=metadata`. Everything the description card does (edit, pin, reset to
latest) SHALL work there. The other tabs SHALL keep their order.

#### Scenario: The landing tab shows results first
- **WHEN** a test case with a description and runs is opened
- **THEN** Test runs is open, no description or label stands above the runs,
  and Metadata is the second tab

#### Scenario: The description is edited in its new place
- **WHEN** a reader with the permission edits the description on Metadata
- **THEN** the edit is saved and pinned as before, and the reader stays on
  Metadata

### Requirement: The report's menu is reachable with an external report link

The report head SHALL hold no external report link. A run whose report
status is embedded and carries a `url` SHALL offer "External report" in the
report's 3-dot menu at every width; a run without one SHALL offer no such
entry. The entry SHALL open the address in a new tab without an opener. An
address the safe-href helper refuses SHALL leave the entry visible and
disabled. The link mode's own card is unchanged.

The menu's trigger SHALL lie inside the left pane and take a click at its
centre at 390, 1024, 1440 and 1920, with and without an external link, and
in every state of the head (nothing selected, a test selected, a defect or
an attachment picked).

#### Scenario: The menu takes the click

- **WHEN** a finished run with an external report link opens at 1024, at
  1440 and at 1920, and the centre of the 3-dot trigger is clicked
- **THEN** the menu opens each time and lists Hide run and External report

#### Scenario: A refused address

- **WHEN** the run's external report address is `javascript:alert(1)`
- **THEN** the entry External report is visible and disabled, and no anchor
  in the document carries that address

### Requirement: The report names its run once

The report's two panes together SHALL show the run's title once, as the
left head's h1, and the run's verdict word once, as the left head's chip.
The run overview SHALL lead with a level-2 heading "Overview" whose meta
line reads "started" with the run's absolute start time, then its duration, and
its cards' headings SHALL be level 3. In the run-summary sheet, whose own bar already
reads "Overview", the overview SHALL render the meta line without a second
heading. The run switcher, in the app shell's top bar or on the bare mount's trail,
is the trail's current item, not the report's, and is unchanged.

The left head's fact line SHALL say when the run started in relative form
alone ("started 1h ago"), the absolute time in that fact's title. A run without
a start SHALL read "created" for "started" in both places. The build
and commit chips, the external reference and the duration SHALL stay on the
line in their order.

#### Scenario: One title, one verdict

- **WHEN** a failed run opens at 1440 with nothing selected
- **THEN** the run's title renders once and the word "failed" as a verdict
  once inside the report, both in the left pane, and the right pane's
  heading reads "Overview"

#### Scenario: The exact time is still on the screen

- **WHEN** the same overview renders
- **THEN** its meta line reads the start's date and time and the duration,
  and the left fact line reads the relative start on one line

#### Scenario: The sheet says Overview once

- **WHEN** the run-summary sheet opens at 390
- **THEN** one visible "Overview" titles it, followed by the start time and
  the duration

### Requirement: A finished run shows no connection dot

The report head SHALL show no connection dot for a run that is not live (its
lifecycle is finished or closed) while the live connection is healthy or
still being made. When the connection is lost the dot and its sentence SHALL
show as before, for every run. A live run SHALL show its dot in every state. A run that finishes
while its report is open SHALL lose the dot without a reload, and the report
SHALL go on following the stream.

#### Scenario: Finished and connected

- **WHEN** a finished run's report is open and the connection is healthy
- **THEN** no dot and no word "live" renders in the head

#### Scenario: Finished and disconnected

- **WHEN** the stream is lost while a finished run's report is open
- **THEN** the head shows the muted dot named "Live updates paused, retrying"

#### Scenario: A run finishes under the reader

- **WHEN** a live run's report is open and the run finishes
- **THEN** the dot leaves the head, and a later pin of the run by another
  principal still shows its tag without a reload

### Requirement: The run overview names what failed

When a run has failed or broken tests, its overview SHALL lead with a card
"Needs attention", first in the grid and across its full width. This is A
RECORDED DIFFERENCE FROM ALLURE, whose overview names no test. The card SHALL
say how many of the run's tests it speaks of ("3 of 10 tests") and list the final attempts
whose status is failed or broken, in run order: the report's default order,
asked of the server by name. The list SHALL be read with the session's
`show=hidden` when the report carries it, and while a run is live it SHALL
follow the run's counts. The report's default order SHALL stay run order. A run without failed or broken tests SHALL show no
card and no empty sentence in its place.

Each row SHALL be one link holding the status glyph the tree uses, the
test's name on one line, and under it the first non-empty line of its error
message on one line, both cut with an ellipsis. The message SHALL render as
text: no markup, no terminal colour codes. A test without a message SHALL
show its name alone. The link's accessible name SHALL hold the status word
and the test's name.

Opening a row SHALL select that test exactly as the tree does: one history
entry, the report's tab and the session flags kept, and Back returns to the
overview.

The card SHALL show five rows. With more, a control "Show all (N)" SHALL
open the rest in place, up to fifty; beyond fifty the card SHALL say so and
name the Failures filter as the full list. The card's count and the run
totals SHALL agree. When the list cannot be read, the card SHALL say so and
offer Retry, and the rest of the overview SHALL render. When the list
is read and answers no row while the run's counters show failures, the card
SHALL say that the failed tests are not listed and SHALL NOT keep its loading
line.

#### Scenario: The failures are named first

- **WHEN** a run of 12 tests with 7 failed or broken opens at 1440
- **THEN** the first card reads "Needs attention" and "7 of 12 tests", five
  rows show in run order with their first error line, and "Show all (7)"
  opens the other two in place

#### Scenario: A row opens its test

- **WHEN** a row is activated by click or by Enter and browser Back is then
  pressed
- **THEN** that test's detail opens, its row selected where the tree has it
  loaded, and Back shows the overview again

#### Scenario: Nothing failed

- **WHEN** a run whose tests all passed or were skipped opens
- **THEN** no "Needs attention" card renders and Run totals comes first

#### Scenario: A hostile message

- **WHEN** a failed test's message starts with a blank line, then a line of
  HTML inside terminal colour codes
- **THEN** the row shows that second line as plain text, without the codes,
  and adds no element to the page

#### Scenario: The list cannot be read

- **WHEN** the request for the failed tests answers 503
- **THEN** the card shows the failure with Retry, and Run totals and Trend
  render

### Requirement: Below 1024 the failures stand above the tests

The Tests tab SHALL below 1024 lead with the list of the requirement "The run
overview names what failed", above the filter and inside the tab's own
scroll, showing three rows and "Show all (N)" when there are more. It SHALL be
hidden while any filter, search or quick filter is active. It SHALL select nothing by itself. The
run-summary sheet SHALL NOT repeat it. Each row's touch target SHALL be at
least 44 px high. The filter SHALL keep its sticky place once the list has
scrolled away.

#### Scenario: A phone reader sees the failure first

- **WHEN** a failed run opens at 390x844
- **THEN** the first failing test's name and its error line lie above the
  filter and inside the first screen, with no test selected

#### Scenario: A filter takes the room back

- **WHEN** the reader taps the failed status chip
- **THEN** the list leaves and the filtered tests start under the filter;
  clearing the filter brings it back

### Requirement: Compare with previous run in the report's actions menu

The report's 3-dot menu SHALL lead with "Compare with previous run" at every
width and for every run it renders on. It SHALL open the run compare page of
this run without a `base`, so that the server's default base applies, and
SHALL carry the session flags along. It SHALL push one history entry: Back
returns to the report.

When the run has no eligible earlier run, the compare page SHALL say in
plain words that there is no earlier finished run on this branch to compare
with, whatever other branches hold, and SHALL offer the base picker beside the
sentence. It SHALL NOT print setting keys
or query parameters.

#### Scenario: Two clicks from the run

- **WHEN** a run with an earlier finished run on its branch is open and the
  menu's first entry is chosen
- **THEN** the run compare page opens with that earlier run as its base,
  marked as the default base, and Back returns to the report

#### Scenario: The first run of a branch

- **WHEN** the same entry is chosen on a run with no earlier finished run on
  its branch, in a project that holds earlier runs on another
- **THEN** the page reads "No earlier finished run on this branch to compare
  with. Pick a base run.", the base picker is offered, and neither
  `report.history` nor `?base=` is printed

### Requirement: The report's controls leave the tests their room

From 1024 up, the report's Tests tab SHALL keep the hierarchy selector, its
level buttons and the order trigger on one row whenever the selector's name
and the level buttons fit the pane; when they do not fit, the level buttons
SHALL wrap as they do today, and the selector's name SHALL NOT be cut to
avoid it. No control SHALL be removed. The quick filters
SHALL keep their words at every width, and from 1024 up on a fine pointer
they SHALL wrap when they do not fit: they never scroll and never fade there.

For a run whose title, sub row and fact line take one line each and whose
hierarchy is Suites, the first row of the tree SHALL start no lower than
410 px from the top of the window at 1024x900 and at 1440x900.

#### Scenario: The first test's place

- **WHEN** the parity run `ci-nightly#1` opens at 1440x900 and at 1024x900
- **THEN** the first row of the tree starts at or above 410 px, and the
  hierarchy selector reads "Suites" whole

#### Scenario: Every quick filter is still there

- **WHEN** the same report renders at 1024 and at 1440 with a fine pointer
- **THEN** Failures, Retry, Flaky, Defect and Transition each show their word,
  each lie inside the pane and take a click, and the row neither scrolls nor
  fades

### Requirement: Steps start closed unless they lead to a failure
A step row SHALL start open when the step failed or broke, or when a step below
it did; every other step SHALL start closed, at every level. One default SHALL
serve the row, its first activation and the stage's subtree control: the first
activation of a row SHALL always change what is shown.

A step SHALL be expandable when it holds a child step, an attachment or an
error of its own; its body SHALL show them in the document's order, its
parameters above them. A step with parameters alone SHALL be a leaf with its
parameters inline. A step's own error SHALL be readable at the step, whether
or not it has children. A step row SHALL show, beside its step count,
attachment count and duration, how many of the steps below it did not pass, by
status, each with its status glyph and never by colour alone.

A section's counter SHALL count its own rows, and its rows, attachments
included, SHALL be numbered from 1.

#### Scenario: The first activation acts
- **WHEN** the reader activates an untouched passed root step that has a child
- **THEN** the step opens, and the next activation closes it

#### Scenario: The path to a failure is open
- **WHEN** a passed step, then a failed step whose second child holds the
  failing step, render untouched
- **THEN** the failing step is visible without an activation, and the passed
  step and the passed siblings on the way are closed

#### Scenario: A step with only an attachment
- **WHEN** a passed step carries one screenshot and no child step
- **THEN** its row is closed and expandable, and opening it shows the
  attachment's row

#### Scenario: A leaf fixture's error
- **WHEN** a Set up fixture without steps failed with a message
- **THEN** its message is readable at its row without leaving the stage

#### Scenario: The counter counts rows
- **WHEN** a Test body holds 5 first-level steps, 9 nested ones, 2 attachments
  of the result and an error
- **THEN** its counter reads 8 and the error is row 8

### Requirement: A step has a link
A step SHALL be addressable: the query `?step=<stepId>` beside the selected
test. Opening such a URL SHALL show Results, open the step's stage and every
step above it, scroll the row into view and mark it. An id the result does not
carry SHALL be ignored and removed by a replace, with no error. A step row
SHALL offer "Copy link to this step" on hover and on keyboard focus, on fine
pointers. The link SHALL be offered and read in the report and on the external
page, not in a comparison. Selecting another test or another tab SHALL remove
it from the URL. Opening by a link SHALL write nothing to the reader's
remembered step state except the rows it opened.

#### Scenario: A link to a nested step
- **WHEN** a URL naming a passed step two levels inside Tear down is opened
- **THEN** Results shows, Tear down and both parents are open, and the row is
  inside the viewport and marked

#### Scenario: A stale step id
- **WHEN** the id names no step of the result
- **THEN** the detail opens as it would without it, and the URL loses `step`

#### Scenario: The link does not follow
- **WHEN** the reader arrives by a step link and selects another test
- **THEN** the URL carries no `step`

### Requirement: Attachments stay where they were taken
An attachment that belongs to a step SHALL be shown in that step and nowhere
else on Results. The result's own attachments SHALL be rows of the Test body
after its last step and before the error. An attachment the document repeats
at the end of the body although a step already carries it, by the same id and
the same name, SHALL be shown once, at the step.

Two attachments of one name and different contents SHALL each open their own
file: a step's attachment link SHALL name the file the step's own ref names. A
ref whose file has not arrived SHALL carry no link, never another file of the
same name. A fixture's attachments SHALL be left out of the Test body's rows by
the files the fixture's own refs name: a note of the result's own under a
fixture's name, of other contents, SHALL be a row of the Test body. A run
ingested before its refs kept their files is a known limit: there a step's
attachment of a name the result holds twice carries the first row of that name,
and the Test body lists no attachment under a fixture's name.
A second known limit: after a file is replaced under its ref, a ref of the
same name whose own file has not arrived may open the replaced file.

The Attachments tab SHALL list every attachment of the result once per place,
in run order: Set up, Test body in step order, the result's own, Tear down.
When the list has more than one origin it SHALL be headed by origin. Two
attachments with the same bytes and different names SHALL both be listed.

Opening an attachment fullscreen SHALL set the `fs` key of the URL and change
nothing else: not the tab beneath, no other key, not the selected test. Closing
it by Escape, by its close control, by a click outside its dialog or by browser
Back SHALL give the `fs` key back the state it had before the opening, change no
other key, and return the reader to the same tab, the same open rows and the
same place, with the focus on the control that opened it. An
attachment, a traceback or a description opened inside the result's full-size
view SHALL lie over that view, and each way of closing it SHALL return the
reader to the full-size view at the same place. A URL with an attachment's
fullscreen rung, opened cold, SHALL open the attachment over the Attachments
tab with its row in view.

#### Scenario: One screenshot, one row
- **WHEN** a nested step carries a screenshot and the document repeats it at
  the end of the body
- **THEN** Results shows it once, in its step

#### Scenario: Fullscreen from a step keeps the place
- **WHEN** the reader opens a step's image fullscreen from Results and closes
  it by Escape, then again by the close control, then again by browser Back
- **THEN** each time Results is still the open tab, the step is open and its
  row is where it was, and the URL never carried `tab=attachments`

#### Scenario: Opening writes one key
- **WHEN** the reader opens a step's attachment from a URL that carries other
  keys, and closes it
- **THEN** while it is open the URL differs by `fs` alone, and afterwards it is
  the URL the reader had

#### Scenario: From the full-size result
- **WHEN** the reader opens an attachment inside the result's full-size view and
  closes it by Escape, then again by the close control, then again by Back
- **THEN** each time the full-size view is still open, on the same tab and at
  the same scroll

#### Scenario: The pane beneath the full-size view stays out
- **WHEN** the reader opens Set up in the full-size view alone and opens its
  step's attachment there, and then the result's description
- **THEN** each time the URL differs by `fs` alone and the pane beneath adds no
  dialog of its own

#### Scenario: A shared fullscreen link
- **WHEN** a URL with an attachment's fullscreen rung is opened cold and the
  fullscreen is closed
- **THEN** the reader is on Attachments with that attachment's row in view

#### Scenario: The tab's order
- **WHEN** a result has an attachment in Set up, two in steps, one of its own
  and one in Tear down
- **THEN** the tab lists them in that order under the headings Set up, Test
  body, Test result and Tear down

#### Scenario: Two files under one name
- **WHEN** a result has a note of its own and a step carries a note of the same
  name, of other contents
- **THEN** the step's chip opens the step's file and the result's own row the
  result's file

#### Scenario: Two steps, one name
- **WHEN** two steps each carry a note of one name, of other contents
- **THEN** each step's chip opens its own file, and the Attachments tab lists
  both, once each, in step order

#### Scenario: A file that has not arrived
- **WHEN** two steps each name a file under one name and only the first step's file has arrived
- **THEN** the first step's chip opens its file and the second step carries no chip

#### Scenario: A fixture's note and the result's
- **WHEN** a fixture carries a note and the result has one of the same name, of
  other contents
- **THEN** the fixture's node opens the fixture's file, and the result's note is
  a row of the Test body and opens the result's file

#### Scenario: A run from before
- **WHEN** a run's rows keep no file for their refs and a name is held twice
- **THEN** the step carries the first row of that name: the known limit

### Requirement: Attachment previews cost nothing until opened and recover
No attachment's bytes SHALL be requested before its row is opened, in a step
or on the Attachments tab. An image comparison
(`application/vnd.allure.image.diff`) SHALL open as a two-way comparison built
from the package's own component, with the raw file still downloadable; a
comparison that cannot be read as one SHALL say so and offer the download.

A failed read SHALL show the server's message with Retry; Retry, and closing
and reopening the row, SHALL each ask again. The placeholder for bytes that no
longer exist SHALL offer no Retry. The words of both stay those of the
requirement "Missing attachments follow the registry".

#### Scenario: Nothing is fetched on arrival
- **WHEN** a result with an image inside an open failed step is opened
- **THEN** no attachment request is made until the image's row is opened

#### Scenario: An image comparison
- **WHEN** an `application/vnd.allure.image.diff` attachment is opened
- **THEN** the expected and the actual image are shown with the difference,
  switchable by keyboard; a malformed one says it cannot be shown and
  downloads

#### Scenario: The storage comes back
- **WHEN** an attachment's read answered 503 and the reader activates Retry
  after the storage recovered
- **THEN** the attachment shows

#### Scenario: Bytes that are gone
- **WHEN** the read answers the 404 placeholder
- **THEN** the message stands with no Retry

### Requirement: An attachment opens on its own page
Every attachment of a result that is present SHALL offer "Open in a new tab" (a
file of the test run itself SHALL NOT: the page serves results alone): the bare page
`/testruns/{run}/attachments/{hash}`, which SHALL show an image, a video or
text and SHALL offer every other kind as a download. An HTML document SHALL
keep the page's standing treatment: the sandboxed frame with every script
blocked, whatever the chip's setting allows. A failed read SHALL show the
shared error state with Retry; absent bytes SHALL say so.

#### Scenario: A screenshot in its own tab
- **WHEN** the reader activates "Open in a new tab" on an image
- **THEN** a new tab shows the image, and the report is as it was

#### Scenario: A log in its own tab
- **WHEN** the page opens a text attachment
- **THEN** the text is readable on the page and downloadable

#### Scenario: Uploaded HTML
- **WHEN** the page opens an HTML attachment that carries a script
- **THEN** it renders in the sandboxed frame and the script does not run

### Requirement: Keeping a run forever is said in the verb's own words
The words around "Keep forever" SHALL use the verb and the word "cleanup", and
SHALL NOT say "retention sweep", "ladder", "tier" or "TTL". Keeping a run SHALL
answer "Kept forever: cleanup will skip this run". Ending it SHALL answer "No
longer kept forever: the next cleanup includes this run". The confirmation SHALL
still name the consequence, a deletion, and the way back. The pinned tag of the
report and the pinned chip of the runs list SHALL carry one tooltip, "Kept
forever: cleanup skips this run. Its files still count toward the quota.", and
keep the word "pinned".

#### Scenario: A run is kept
- **WHEN** a reader with the right picks Keep forever
- **THEN** the toast reads "Kept forever: cleanup will skip this run" and the
  pinned tag's tooltip is the same sentence the runs list's chip carries; the
  quota half dropped in either place reds the cell

#### Scenario: Keeping it ends
- **WHEN** the reader picks Stop keeping forever…
- **THEN** the dialog reads "Cleanup can delete this run's data once it is past
  its keep time, or sooner if storage is over quota. Choose Keep forever again to
  protect it."; a dialog that does not name the deletion reds the cell

### Requirement: The embedded report's summary ring is the release's

The synthesized pie chart file of an embedded Allure report SHALL carry, for any
counts, the slices the vendored release's own CLI writes for them: the same statuses and counts in the same order, and the same
path strings. The slices SHALL together paint one ring, clockwise from 12
o'clock, smallest count first and equal counts in status order (failed, broken,
passed, skipped, unknown), with the centre left free. The served mounts and the
offline export SHALL carry the same file.

#### Scenario: A testrun with four statuses

- **WHEN** the embedded report opens at 1440 pixels, in light and in dark, for a
  testrun with 2 failed, 1 broken, 5 passed and 1 skipped result
- **THEN** the ring paints broken, skipped, failed and passed clockwise from 12
  o'clock, over 38.5, 38.5, 77.5 and 195.5 degrees at the middle of the band,
  each within 1 degree
- **AND** the gaps sum to 10 degrees within 1, no slice covers another, nothing
  is painted inside the hole, and the centre reads "62.5%"

#### Scenario: The CLI's reference report

- **WHEN** the pie chart files synthesized for the conformance corpus are
  compared with the reference report the matching CLI wrote
- **THEN** every slice's status, count and path string and the percentage are
  equal, and no deviation is recorded for the ring's geometry

#### Scenario: One status, or none

- **WHEN** every counted result has the same status
- **THEN** one slice paints the full ring without a gap
- **AND** with no counted result the file carries the release's one empty slice
  and a percentage of 0

### Requirement: A status icon in the embedded report shows its glyph in both themes

A status icon of the embedded Allure report SHALL paint its glyph on its disc in
the light and in the dark theme. Every token of ours that the viewer's brand
stylesheet reads in a theme without a fallback SHALL be declared for that theme.

#### Scenario: A failed test in the dark theme

- **WHEN** the embedded report opens in the dark theme for a testrun with a
  failed result
- **THEN** the failed row's icon, and a failed step's icon in the test's body,
  show a near-white cross on the red disc, as in the light theme

#### Scenario: A token declared for one theme only

- **WHEN** a theme block of the viewer's brand stylesheet reads one of our tokens
  without a fallback, and neither that block nor the shared root block declares it
- **THEN** the stylesheet's check fails and names the token and the theme

### Requirement: A corrected embedded report reaches a returning reader

A browser that holds an earlier version's files of an embedded report SHALL get
the corrected ones after an upgrade without clearing its cache. The shell SHALL
link the brand stylesheet by a URL that changes with the stylesheet's content.
The ETag of the synthesized files SHALL change when the synthesizer writes other
bytes for the same testrun.

#### Scenario: The stylesheet changed between two versions

- **WHEN** a reader opened a report before an upgrade that changed the brand
  stylesheet, and opens the same report again after it
- **THEN** the shell names another stylesheet URL and the browser fetches it

#### Scenario: The synthesizer changed between two versions

- **WHEN** a client asks for a synthesized file with the ETag of a version whose
  synthesizer wrote other bytes for the same testrun
- **THEN** the answer is 200 with the corrected file, not 304

### Requirement: An attachment opens in a dialog where the window has room
In a window 1024 px wide or wider an attachment opened fullscreen SHALL be a
modal dialog over the report: 90 % of the window's width and 80 % of its height,
at least 320 px tall or the window's height where that is less, centred, with
the dimmed report visible around it. In a narrower window it SHALL fill the
window. A resize across that width SHALL change the form alone. The other
fullscreen artifacts SHALL keep the whole window at every width.

The dialog SHALL be named by the file's name and show its size; a removed file
has none to show. Its header SHALL
stay in view while the file scrolls, and SHALL offer, in this order and where
each applies: the switch between preview and source, the syntax switch, "Open in
a new tab", Download, Maximize, Close. "Open in a new tab" SHALL be the row's own
link, to the attachment's bare page in a new browser tab; a file of the test run
itself has no such page and SHALL NOT offer it.

Maximize SHALL give the dialog the whole window and become Restore. It SHALL be
offered only where the dialog form is, SHALL NOT be written to the URL, and SHALL
be forgotten when the dialog closes.

A click outside the dialog SHALL close it, but not when the press began inside.
Escape, the focus on opening and closing, and the background SHALL follow the
layer stack's law. Every control of the header, Close included, SHALL have a hit
area of at least 44 by 44 px under a coarse pointer.

#### Scenario: The dialog at the breakpoint
- **WHEN** an attachment is opened fullscreen at 1440, at 1024 and at 1023
- **THEN** the first two show a dialog with the report around it, and the third
  fills the window

#### Scenario: A phone
- **WHEN** an attachment is opened fullscreen at 390 with touch
- **THEN** it fills the window, offers no Maximize, and every control of its
  header takes a tap over 44 by 44 px

#### Scenario: The raw file in the browser
- **WHEN** the reader activates "Open in a new tab" in the dialog's header
- **THEN** a new browser tab shows the attachment's bare page, and the dialog is
  open as it was

#### Scenario: Maximize
- **WHEN** the reader maximizes the dialog, closes it and opens it again
- **THEN** it filled the window, the URL did not change with it, and it opens in
  its first size

#### Scenario: A selection dragged outside
- **WHEN** the reader presses on the file's text, drags past the dialog's edge
  and releases
- **THEN** the dialog stays open; a press and release outside closes it

### Requirement: A file has one view in its row and in its dialog
An attachment SHALL show the same view in its row and fullscreen, for every kind
and on both sides of its switch; only the room differs. The preview SHALL be the
view it opens with. Markdown SHALL be rendered, and its source shown as text. A
comma-separated file SHALL be a table split on commas and a tab-separated one a
table split on tabs, each with its source as text; a table that is cut SHALL say
so in both places. A file of type `application/xml` SHALL be shown as inert text
with syntax colours. The source of Markdown SHALL offer the syntax switch.

A switch, between preview and source or of the syntax colours, SHALL be offered
only when its two sides differ: a language the highlighter does not have, or
draws in the text's own colour as it does CSV, SHALL offer no syntax switch. A file without content
SHALL say "This file is empty." and offer no switch. A kind without a preview
that a URL opens fullscreen SHALL say so and offer the download. An attachment
whose file was removed from the storage SHALL say so there, and SHALL offer
neither the download nor the new tab. No state SHALL show a loading note after
its read has ended, or where there is none.

A file taller than its space SHALL open at its first line, and every line SHALL
be reachable by scrolling.

#### Scenario: Markdown fullscreen
- **WHEN** the reader opens a Markdown file fullscreen and activates "Source
  code", then "Rendered view"
- **THEN** it opens rendered, with its headings and lists, then shows its source,
  then is rendered again

#### Scenario: A tab-separated file
- **WHEN** a `text/tab-separated-values` file with two columns is opened in its
  row and fullscreen
- **THEN** both show a table of two columns

#### Scenario: A long log
- **WHEN** a log of 200 lines is opened fullscreen
- **THEN** its first line is visible, and scrolling to the end shows its last

#### Scenario: A language without colours
- **WHEN** a YAML file is opened, then the source of a CSV, and then a Python
  file
- **THEN** the first two show their text and offer no syntax switch, and the
  third offers one that changes its colours

#### Scenario: An empty file
- **WHEN** an empty text file is opened in its row and fullscreen
- **THEN** both say "This file is empty." and neither shows a loading note

#### Scenario: A link to a file without a preview
- **WHEN** a URL whose fullscreen rung names a ZIP file of the result is opened
- **THEN** the dialog says that there is no preview and offers the download

#### Scenario: A link to a file that was removed
- **WHEN** a URL whose fullscreen rung names an attachment the result marks as
  missed is opened
- **THEN** the dialog says that the file was removed, shows no loading note, and
  its header offers neither Download nor "Open in a new tab"

### Requirement: A JSON attachment reads formatted
A JSON attachment that is not a chart SHALL open formatted, two spaces for each
level, with syntax colours, in its row and fullscreen; the switch SHALL show the
file's own text. The formatting SHALL change white space outside strings and
nothing else: every number, string and key SHALL stand as the file writes it,
in the file's order, repeated keys included.

A file that is not valid JSON, one whose formatted text is the text it has
(line ends and white space after the last value aside), and one whose formatted
text would pass 2 MiB SHALL show their own text without a
switch and without an error. The download and the bare page SHALL give the file
as it is.

#### Scenario: JSON on one line
- **WHEN** a JSON file of one line is opened fullscreen
- **THEN** each member stands on its own line, indented by its level, and "Source
  code" shows the one line

#### Scenario: Values as written
- **WHEN** the file holds `12345678901234567890`, `1.0` and one key twice
- **THEN** the formatted view shows that number digit for digit, `1.0`, and both
  members

#### Scenario: A file that is cut off
- **WHEN** a file named `.json` ends in the middle of an object
- **THEN** its text is shown as it is, with no switch and no error

#### Scenario: A file that is formatted already
- **WHEN** a JSON file of two spaces a level ends in a newline, and another has
  Windows line ends
- **THEN** each shows its text and offers no switch

#### Scenario: A hostile nesting
- **WHEN** a file under the inline cap nests arrays so deep that its indentation
  would pass the bound
- **THEN** its own text is shown and the page stays responsive

### Requirement: The result view reads no serious accessibility finding

What draws a test SHALL read no serious and no critical axe finding: a test
opened in the report, its external page and the test case page, on any tab, at
1440 and 390, in both themes.

The markdown editor's hidden file input SHALL be named "Attach files" and SHALL
stand outside the Tab order, at every mount that takes files; the visible Attach
button SHALL stay the one keyboard and pointer path to the file picker. An editor
that takes no files (the description's) SHALL hold no file input.

A control whose accessible name is not its own text SHALL hold the words it
shows in that name (WCAG 2.5.3, Label in Name):

- a last-runs cell's name SHALL start with the cell's label, followed by "this
  run" where the cell is the viewed run, and then say the run, the status, the
  time, the duration and the retries; its hover title SHALL be unchanged;
- a History row's count toggle SHALL be named from its shown count ("×2")
  followed by its sentence; its title and `aria-expanded` SHALL be unchanged;
- the report's back verb SHALL hold its shown word in its name: where the
  sentence of its title does not hold the word, the name SHALL be the word, a
  colon and the sentence; the title SHALL be unchanged.

The status mark of a History row, of an earlier attempt and of a Retries row
SHALL be an image named by the status word.

No control of the view SHALL stand inside another. On the Defects tab a
suggestion row's Confirm SHALL be a sibling of the row's button, next in the
focus order after it and before the expanded detail; pressing it SHALL NOT open
or close the row. Pointing at Confirm SHALL keep the row's hover fill and its
stepped text. The error item's head SHALL stay one button with no focusable
element inside it.

These names, roles and places SHALL move no pixel.

#### Scenario: A last-runs cell is found by what it shows

- **WHEN** the strip draws the viewed run and an earlier one
- **THEN** each cell's name starts with its label, the viewed run's with its
  label and "this run", and each name holds the status

#### Scenario: The count toggle is found by its count

- **WHEN** a History row holds two attempts of one run
- **THEN** its toggle's name starts with "×2" and reads "Show" when closed and
  "Hide" when open

#### Scenario: A status mark has a role that takes a name

- **WHEN** History with an open run, and Retries, are drawn
- **THEN** every status mark is an image named by its status, and axe reads no
  `aria-prohibited-attr`

#### Scenario: Confirm is not inside the row

- **WHEN** the Defects tab draws a pending suggestion
- **THEN** no focusable element stands inside the row's button, Confirm follows
  the row in the focus order, and pressing Confirm sends the confirm and leaves
  the row closed

#### Scenario: The back verb over a picked defect

- **WHEN** a test is open over a defect of the Defects tab, so the verb reads
  "Defects" and its title "Back to the defect details"
- **THEN** its name reads "Defects: Back to the defect details", and where the
  sentence holds the word ("Back to test runs") the name is the sentence

#### Scenario: The view under axe

- **WHEN** a failed test with a history, retries and a pending suggestion is read
  by axe on Results, History, Retries and Defects, and its external page and its
  test case page are read, at 1440 and 390, in both themes
- **THEN** no serious and no critical finding stands in the test's detail, the
  report's back verb or the test case page

#### Scenario: The composer under axe
- **WHEN** the Comments tab of a test case is read by axe with its composer
  drawn
- **THEN** no `label` finding stands, and Tab goes from Attach to the next
  visible control without a stop on the file input

#### Scenario: The description editor under axe
- **WHEN** the description editor is open on Metadata
- **THEN** no `label` finding stands and the editor holds no file input

### Requirement: The test case page tells its history once
The Test runs tab of a test case SHALL hold one history: a section named "Runs"
with the count of the case's runs, headed by the last-runs strip and followed by
the list, newest first. No other chart, strip or list of the same runs SHALL
stand on the tab.

The list SHALL show one row per run: the run's latest attempt by the strip's own
rule, with its status, the run's name as a link to that test in the report, the
failure's first line, the duration and the age. The age of a row and of an opened
attempt SHALL carry that attempt's absolute date and time, as the hover title and
as hidden text that a screen reader reads after the age. A run with earlier attempts SHALL
carry the count toggle of the report's History ("×2"), closed by default, which
opens those attempts in place, each a link to itself.

The strip SHALL stand from two runs up. With one run the row alone says it.

With no run to show, the tab SHALL hold one empty state, "No runs to show" with
"Its runs were removed or are hidden. A new result brings the history back.", and
the header SHALL state no duration.

#### Scenario: A deep history with retries
- **WHEN** a case with 14 runs and 16 attempts is opened at 1440 and at 390
- **THEN** the tab has one "Runs" section with 14 rows, the strip above them, two
  rows with "×2", and no "Runs over time" and no "History"

#### Scenario: The attempts of a retried run
- **WHEN** the reader presses "×2" on a run that failed and then passed
- **THEN** the failed attempt opens under the row with its message and links to
  that attempt, and pressing again closes it

#### Scenario: A run keeps its date
- **WHEN** a row or an opened attempt is read, also for a run older than the
  strip's cells
- **THEN** its age holds the absolute date and time in its title and in its text

#### Scenario: One run
- **WHEN** a case with one run is opened
- **THEN** its row stands under "Runs" and there is no strip

#### Scenario: No run is left
- **WHEN** a case whose runs were removed or hidden is opened
- **THEN** one empty state says so, and the header holds no p50 and no p95

### Requirement: A test case has one run count
The count of a test case's runs SHALL be the number of runs, never of attempts,
and one number SHALL feed every place that shows it: the badge of the Test runs
tab and the badge of the Runs heading. The header's facts SHALL NOT repeat it.
Where the page has read every attempt of the history, it SHALL be the number of runs
read. Where it has not, it SHALL be the case's own count from the server, or the
number of runs read where that is larger or the case's own read failed.

Where the list holds fewer runs than the count, a line under it SHALL say so:
"The newest 80 of 240 runs."

#### Scenario: Retries do not raise the count
- **WHEN** a case has 14 runs and 16 attempts
- **THEN** both badges read 14, and the header's facts hold no count

#### Scenario: More runs than the page reads
- **WHEN** the case has 240 runs and the page read the attempts of the newest 80
- **THEN** both badges read 240 and the line under the list reads "The newest 80
  of 240 runs."

#### Scenario: Retention removed the older runs
- **WHEN** the case's own count still says 14 and its whole history is 3 runs
- **THEN** both badges read 3 and no line stands under the list

### Requirement: The test case page names the case at its first paint
The page SHALL ask for the case, its history and its mutes at the same time, and
SHALL draw its header when all three have answered. The header's title SHALL be
the case's name, else its full name, else the name of its newest result, else its
short id (`CASE-` and the last 7 characters). The last of the facts SHALL be the
case's full name, else its stable key, else (the read of the case failed) the full
name of its newest result. A full id SHALL NOT be shown as the
title or among the facts at any moment. Until then the page SHALL show no title, and
after a move to another case in place it SHALL NOT show the last case's name or
runs. A second read of the same case SHALL keep the page drawn. A failed read of the case or of the mutes
SHALL leave the history standing; the comment count SHALL hold nothing back.

#### Scenario: A slow line
- **WHEN** every read is held back by 300 ms
- **THEN** the first title drawn is the case's name, and the full id is never
  drawn

#### Scenario: From one case to another in place
- **WHEN** the reader follows a link to another case and its reads are held back
- **THEN** neither the first case's name nor its runs stand under the new address

#### Scenario: The case's own read fails
- **WHEN** the history answers and the read of the case fails
- **THEN** the title is the name of the newest result, the last fact is that
  result's full name (never the mute's reason) and the runs are listed

### Requirement: The latest failure's defects take one line when there are none
Where the latest failure has no defect, the section on the test case page SHALL
read "No defect linked yet." and nothing more, and the verb SHALL read "Attach a
defect", there and on the result's Defects tab, and so SHALL it read until the links
have answered or where their read failed, without the sentence. With one defect or
more the verb SHALL read "Attach another defect". The section's heading, the confirm that names
the run and the role that sees the verb SHALL be unchanged.

#### Scenario: No defect yet
- **WHEN** a case with a failing run and no defect link is opened by a reader who
  may triage
- **THEN** the heading names the run, the line reads "No defect linked yet." and
  the verb "Attach a defect"

#### Scenario: One defect
- **WHEN** a defect is attached
- **THEN** the verb reads "Attach another defect"

### Requirement: The test case page's runs answer a finger
On a coarse pointer each run link, attempt link, count toggle and attach verb SHALL
answer over at least 44 px of height, measured where the tap lands. A run's name
SHALL NOT be cut while its row's failure message has room to give.

#### Scenario: Taps at 390
- **WHEN** the page is swept with `elementFromPoint` at 390 with a coarse pointer
  and one run's attempts open
- **THEN** each run link, attempt link, count toggle and attach verb answers over
  44 px or more, and no two of them overlap

### Requirement: The held report opens whole and names its reference once

Below 1024 the tests pane SHALL show nothing while the run's read is held, and
the first frame that shows it SHALL show the tree open to the first failure,
whole; the report head's fact line SHALL carry the run's external reference
only when the run has a title that differs from it.

#### Scenario: the run's read held at 390

- **WHEN** the report opens at 390 and the run's read is held
- **THEN** nothing in the tests pane is visible
- **AND** when the read answers, the first frame that shows the pane shows the
  whole opened tree, with no shorter paint before it

#### Scenario: the reference differs from the title

- **WHEN** a run has a title that differs from its external reference
- **THEN** the fact line's first fact after the chips is the reference,
  with its full text in its title

#### Scenario: the reference is the title

- **WHEN** a run's external reference equals its title, or the run has no title
- **THEN** the fact line carries no reference fact

### Requirement: The flat list covers its pane after it is picked

The rows a picked flat list mounts SHALL cover the part of the list the pane
shows, at any place of the pane's scroll, and SHALL stay a bounded window of
the list, once the grouping menu has handed the focus back to its button.

#### Scenario: scrolled to the middle, the end and the top

- **WHEN** the report of a 500 case run shows the flat list, the grouping
  button holds the focus again, and the pane is scrolled to half its way, to
  its end and to its top
- **THEN** two frames after each scroll the mounted rows cover the list's part
  of the pane with no gap wider than 1 px
- **AND** fewer than 100 rows are mounted

### Requirement: The report tree mounts a window of rows

The report's tests tree SHALL mount only the rows near the scrollport,
whatever the size of the run, with spacers that keep the scrollbar true to
every open row. The flat list on the same tab SHALL do the same. Both SHALL
use the house windowing helper that the test cases list and the runs list
already use.

The windowed tree SHALL look and read as the whole tree did: the same rows,
order, indents, leaf numbers, chevrons, markers and "showing N of M: load
more" rows, at the same heights. Each mounted row SHALL carry its level, its
position among its siblings and the number of its siblings to assistive
technology, counted over the loaded level and never over the mounted rows.
The browser's own find reaches the mounted rows only, as on the test cases
list: a ruled difference from the vendored report, whose cost on a large run is
every row in the page. The report's filter field finds the others.

The keyboard SHALL walk the rows of the tree, not the rows of the window:
Up and Down move to the next open row and bring it into view, and Down on the
last row and Up on the first one wrap as they do today. The row that holds
the focus SHALL stay mounted while it is out of view. A selection made
outside the tree (the pager, a link, Back) changes no scroll position beyond
what it changes today.

#### Scenario: The 10,000 result run

- **WHEN** the report of a run with 10,000 results (the scale family) or of the
  600 result run (the journey gate) arrives with its tree opened to the first
  failure
- **THEN** fewer than 100 tree rows are mounted, and the tree's own height, its
  spacers with it, equals the sum of all open rows; rendering every open row again reds the cell

#### Scenario: The window follows the scroll

- **WHEN** the reader scrolls the tree to its middle and to its end
- **THEN** the mounted rows cover the scrollport with no gap at either place

#### Scenario: What stands above the tree changes its height

- **WHEN** at 390 the list of failed tests above the tree arrives, is opened by
  "Show all", or leaves for a filter, and the reader then scrolls
- **THEN** the mounted rows cover the scrollport; a window that keeps the tree's
  old place in the scroller reds the cell

#### Scenario: The keyboard passes the window's edge

- **WHEN** the focus is on the last mounted row and the reader presses Down
  thirty times
- **THEN** the focus stands thirty rows further in the tree's own order and
  the row is in view; walking the mounted rows only wraps to the top and reds
  the cell

#### Scenario: The focused row scrolls out of view

- **WHEN** a row holds the focus and the wheel scrolls it out of the window
- **THEN** the focus stays on that row, and Down moves to its neighbour

#### Scenario: A screen reader's position

- **WHEN** a leaf in the middle of a level of 200 loaded leaves is mounted
- **THEN** its position and set size read against the 200; counting the
  mounted rows reds the cell

#### Scenario: A live wave under a scrolled tree

- **WHEN** a live run adds results while the reader is scrolled down
- **THEN** the row at the top of the scrollport stays the same row at the same
  place, and fewer than 100 rows are mounted

### Requirement: A search never mounts the tree behind it

The tree that a search or another filter hides SHALL keep a bounded number of
rows mounted, and closing the filter SHALL show the tree at the place it had.

#### Scenario: A filter is typed and cleared on a large run

- **WHEN** the reader commits a filter on the 600 result run (the journey gate)
  or the 10,000 result run (the scale family) and clears it
- **THEN** at no moment are 100 or more tree rows mounted, and the tree
  returns at its former scroll position; the helper's old answer for a hidden
  list (mount everything) reds the cell

### Requirement: The report's first load carries only what the arrival shows

The report SHALL load the chart engine, the markdown renderer and the
Defects tab's views when something on the page needs them, not with the
route. A test's attachment that is not a chart SHALL load no chart code, and a
test without a description in markdown SHALL load no markdown renderer. The
same holds for the test case page and its metric history.

A part that loads late SHALL hold its place: the box it will fill has its
height, or its shape-matched skeleton, before the code arrives, so the late
part moves nothing. A part whose code cannot be fetched SHALL show the
section's own error with Retry, as a failed read does.

A Markdown document's held box keeps its source text's shape; its landing may
move what stands under it by the difference between the source's and the drawn
document's height, once — the frame's 150 px first stand is gone. A box the
host sizes, like the chart's, moves nothing.

#### Scenario: A test without a chart

- **WHEN** a report opens on a test that has no chart and no markdown
- **THEN** no chart engine and no markdown renderer is among the files the
  page asked for; a static import of either reds the cell

#### Scenario: A chart attachment is opened

- **WHEN** the reader opens an attachment that is a chart
- **THEN** the chart engine is asked for once, the chart draws as before, and
  the rows under it do not move when it does

#### Scenario: The code cannot be fetched

- **WHEN** the request for a late part fails
- **THEN** its section says so and offers Retry, and the rest of the report
  stays usable

### Requirement: The search index is fetched when something reads it

The report SHALL ask for the run's search index only when the reader opens
the tag menu or a filter on a label is active, and at most once for a run
until its results change. Until the index has arrived the tag menu SHALL say
that it is loading, never that the run has no tags, and a label filter SHALL
show the rows the server returned for it, never an empty list. When the index
cannot be fetched the menu SHALL say so and offer Retry.

A report's arrival SHALL still meet a report mount that refuses the session:
after its first paint the page SHALL make one small read of the mount, whatever
the address holds, and one more when the reader switches to another run, and a refusal there SHALL be handled as every refusal of the
mount is ("A refused session shows the state, never a second redirect"). Any
other failure of this read SHALL show nothing. The refused state's Retry SHALL
repeat it.

#### Scenario: An arrival without a filter

- **WHEN** a report opens without a filter in the address
- **THEN** no request for the search index is made, and one small read of the
  report mount is, after the first paint; the fetch on arrival reds the cell

#### Scenario: The tag menu opens

- **WHEN** the reader opens the tag menu
- **THEN** one request for the search index is made, the menu shows that it is
  loading and then the tags; a second opening makes no request

#### Scenario: A label filter is committed

- **WHEN** the reader commits a filter that names a label, the tag menu never
  having been opened
- **THEN** the index is asked for once, the rows the server returned for the
  filter are shown while it is on its way, and they match the filter once it
  has arrived

#### Scenario: The report mount refuses a live session

- **WHEN** the session is live, the report mount answers 401, and the reader
  arrived through the single sign-on return, on an address without a filter
- **THEN** the refused-session state replaces the page with the refusal's
  correlation id, though nothing asked for the index, and Retry against the
  same mount shows it again; without the small read the report stays and the
  cell reds

### Requirement: A History row holds its words
Nothing in a row of the report's History tab SHALL stand past the row's right
edge: defect chips that do not fit on one line SHALL wrap inside the row. The
row's run label, "this testrun" or the testrun's name, SHALL never be squeezed
so that its words stack letter by letter: a row with defect chips that is too
narrow for one line SHALL move its later items to the next, and a long run name
SHALL wrap beside the row's status icon, never on a line under it. Under a
coarse pointer every control of the row SHALL keep its 44 px.

#### Scenario: Three chips and the count on a phone
- **WHEN** a row carries four defects at 390 under a coarse pointer
- **THEN** nothing stands past the row's right edge; with the chips not wrapping
  the pin fails, and with no room between two chip lines the tap-floor pin fails

#### Scenario: The current run's row on a narrow pane
- **WHEN** that row is shown at 820 under a coarse pointer
- **THEN** "this testrun" is one line inside its own box; with the row not
  wrapping, or with the label's basis left at zero, the pin fails

#### Scenario: A run name longer than the pane
- **WHEN** a row with defect chips names a run longer than its pane at 820
- **THEN** the name wraps beside the status icon; with the label's width not
  bounded the pin fails

### Requirement: The run overview's cards wait each for their own read

The run overview SHALL draw its title, its verdict, its times and its totals as soon as the
run is known. The trend SHALL hold back its own card alone, which shows a skeleton of its
height. After a switch to another run no trend of the former run SHALL stand.

#### Scenario: The trend is slow
- **WHEN** a report opens, the run has answered and the trend's read is held back
- **THEN** the verdict and the totals stand and the trend's card waits; gating the whole
  overview on the trend reds the cell

### Requirement: The failed tests hold their place on a phone

Below 1024, from the run's answer until the failed tests arrive, their section SHALL have
the height of its rows to come: one two-line placeholder row for each failed or broken test
the run counts, three at most, and the place of "Show all" where the run counts more.

#### Scenario: The failed tests arrive
- **WHEN** a run with 7 failed tests, each with an error line, opens at 390 and the read of the failed tests is held
  back
- **THEN** three placeholder rows stand, and the tree under them does not move by more than
  2 px when the tests land; the one-line note reds the cell

### Requirement: The report tree asks only for levels its parent lists

The report tree SHALL ask for a group's level only after the fresh answer
of that group's parent lists the group, whenever it re-reads its levels (a
filter change, a live wave, a remount). A group the filter dropped SHALL NOT
be requested. Where the parent's answer failed, or was cut at the level's cap, the rows a live wave still holds for that parent stand in for it.

#### Scenario: A filter drops an open group

- **WHEN** groups are open at two depths and a filter drops one at each
- **THEN** no request names a dropped group, and the groups that remain
  stay open with their rows re-read

### Requirement: The report's Defects tab states what its feeds read
The report's Defects tab SHALL state only what its two feeds (the run's
defect rows and its open suggestions) said for the run of the address.
The pager over an open defect or suggestion SHALL wait for both feeds:
until both feeds have landed or failed for this run its text SHALL be
empty with its place held, and its Previous and Next verbs SHALL take no
action. A failed feed SHALL never read as an empty tab: with no row landed
the tab shows the error state with Retry, which asks the feeds again; with
rows landed they stay, and one note under the list names the failure with
Retry. Rows read under a former search or filter SHALL NOT stay under a new
one whose read failed. A filter the server refuses is no failed feed: its
refusal stands in the filter bar and the tab stays up. The empty copy ("No
defects in this test run") SHALL stand only
when both feeds answered and the tab's rows are empty.

#### Scenario: The pager waits for the queue
- **WHEN** the run's defect rows have answered and its open suggestions
  are still being read
- **THEN** the pager shows no number and Next does nothing; when the
  queue answers the pager reads the whole list ("1 / 5" for one defect
  and four suggestions); the pager counting the half-read list reds the
  cell

#### Scenario: A feed fails with nothing landed
- **WHEN** the run's defect rows answer 500 and its open suggestions
  answer empty
- **THEN** the tab shows the error state with Retry and no "No defects in
  this test run"; Retry asks the feeds again and the rows land; the
  failed read drawn as the empty copy reds the cell

#### Scenario: A feed fails under landed rows
- **WHEN** the run's defect rows land one row and its open suggestions
  answer 500
- **THEN** the row stands with one note naming the failure and a Retry, no
  "none" sentence, and the pager reads the landed list ("1 / 1"); the note
  left out reds the cell, and a pager held empty under the failure reds it

### Requirement: The case page names a run's latest attempt by one rule
The case page SHALL pick a run's latest attempt by the start-time rule,
the rule its strip already uses: the attempt with the greatest start time,
ties by the greater sequence; the wire's order SHALL never decide it. The
header's status fallback, its title and identity fallbacks, and the defect
line's target (the case's newest failed or broken attempt by the same
rule, the newest testrun first) SHALL all follow it, so the header, the
defect line and the rows cannot disagree about a run.

#### Scenario: The wire answers the older attempt first
- **WHEN** a run's two attempts both failed (the older broke, the newer
  failed on an assertion, so their statuses differ), a defect sits on the
  newer one, and the history arrives with the older attempt first
- **THEN** the header's chip is the newer attempt's status, the defect
  line names the newer attempt's defect and its testrun, and its verb
  targets the newer attempt's result, never "No defect linked yet"; any
  of the readers taking the wire's first row reds the pin

#### Scenario: The case's own read failed
- **WHEN** the case's read fails and the history arrives with the older
  attempt first
- **THEN** the title and the identity fall back to the newer attempt's
  name; the first row taken reds the pin

### Requirement: A report tree with no row says so in the reader's words

Where the root of the report tree answers with no row, the tree SHALL show no row of an earlier
answer and one note: under a filter, "No results match: clear a filter or the search.", the flat
list's own words; with no filter, "No results in this test run." The note SHALL speak of the read that answered: while a read under another filter is out, it keeps the words of the standing answer. No text of the server's error
SHALL stand for it. An empty answer under a filter, brought by the filter's change or by a live wave, SHALL
NOT close the groups the reader has open: when a later filter lists them again they SHALL stand open
with their rows re-read. Over a tree with no row no level button SHALL read as open, and a press on one SHALL forget no group the reader has opened. A live wave that answers with rows SHALL prune the open groups as before. A
root whose read FAILED SHALL keep its alert, and no note SHALL stand beside it.

#### Scenario: Flaky on a clean run

- **WHEN** the reader opens a group of a run of 8 passed results and presses Flaky, at 1440 and
  at 390
- **THEN** the tree shows no row and the note "No results match: clear a filter or the search.",
  no alert stands and no request of the page answers 400 or more; the earlier rows kept red the cell

#### Scenario: The way back

- **WHEN** the reader then takes Flaky off
- **THEN** the 8 results return and the group the reader opened stands open; the open set pruned by
  the empty answer reds the cell

#### Scenario: A wave while the filter matches nothing

- **WHEN** a live wave re-reads the tree while Flaky matches nothing, and the reader then takes Flaky off
- **THEN** the group the reader opened stands open; the skip kept to the filter's change alone reds the test

#### Scenario: A run with no result

- **WHEN** the reader opens the Tests tab of a run with no result, with no filter (such a run arrives on Meta)
- **THEN** the tree reads "No results in this test run." and shows no alert

### Requirement: A wrapped History title answers a finger

A History row's run link SHALL answer a finger over at least 44 px at its
middle when its title wraps under a coarse pointer from 641 px, wherever the
title breaks.

#### Scenario: A short last line

- **WHEN** a run title stands on three lines and the last is one short word
- **THEN** the link answers at least 44 px; as an inline box it answers one
  line and the cell reds

