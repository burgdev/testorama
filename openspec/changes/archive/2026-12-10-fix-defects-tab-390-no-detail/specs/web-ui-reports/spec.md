# web-ui-reports Specification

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

The Defects tab's pick (the hash's `pick` segment) SHALL be its own
history entry at every tier: a pick PUSHES, from every open path;
stepping it (the pager's previous and next, the arrow keys in the
sheet) SHALL REPLACE the entry, so a walk of rows leaves Back on the
list; dismissing it (the sheet's Back, Escape and backdrop, the pane's
close verb, the Overview verb from 1024, the header back's pop) SHALL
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
- `pick=<id>` — the Defects tab's picked row (a defect's or a
  suggestion's wire id): that tab's own fact, so
  `#tab=defects&pick=<id>` is a shareable pick, and a pick segment with
  no tab segment reads on the Defects tab

An unknown `tab` value SHALL fall back to the no-param default. A tab
interaction (click or the strip's arrow keys) SHALL push a history
entry carrying the explicit `tab=` segment (even for Tests — an
explicit pick must outrank the fresh-run default); with a result open
the rid SHALL ride beside the tab segment. Dismissing a selection
SHALL keep the hash's own tab segment (or none) — a dismissal never
pins the fresh-run default into the URL.

The canonical order of the segments SHALL be the result id, `tab`,
`pick`, then `summary`. A pick write SHALL carry `tab=defects` and
SHALL drop the summary segment (a pick takes the run-summary sheet
over, as a selection does). Selection and tab writes SHALL keep the
pick the hash carries: neither is a dismissal of the pick, and the
selection's canonical hash keeps it. A malformed or unknown `pick`
value SHALL read as absent, and the report SHALL render beneath it. A
route hash that carries a pick without the tab segment, or the Defects
tab's pick beside the summary segment (a hand-made link; no write of
the report produces it) SHALL settle, by a replace, on the same facts
in the canonical order: `tab=defects&pick=<id>`, the summary segment
dropped.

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
  right pane from 1024, the sheet below), the row banded

#### Scenario: The pick composes with a selection and a tab switch

- **WHEN** a pick stands and a test is opened, or another tab is
  clicked
- **THEN** the hash keeps the pick beside the new fact
  (`#<rid>&tab=defects&pick=<id>`, `#tab=<key>&pick=<id>`); under the
  other tab the pick stands unshown (no sheet below 1024, the plane back
  to its own payload at wide: a test, the overview or the Attachments
  tab's preview) and its detail returns with the Defects tab

#### Scenario: A hand-edited pick never breaks the report

- **WHEN** the hash carries an undecodable `pick` value, or an id no
  row of the tab has
- **THEN** the report renders: the first reads as no pick, the second
  is handed on or cleared when the tab's rows land ("The Defects tab is
  the run-scoped triage master-detail")
