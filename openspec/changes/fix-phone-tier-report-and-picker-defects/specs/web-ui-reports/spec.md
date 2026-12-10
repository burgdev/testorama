# web-ui-reports Specification

## MODIFIED Requirements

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
