# web-ui-reports delta

## MODIFIED Requirements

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

### Requirement: The report's two panes state one run
The report's overview pane SHALL take the run's facts (the start time,
the duration, the totals, the environment and the executor)
from the same read of the test run as the left pane's head, so the two panes
never differ: not after a switch to another run, and not while a live run
moves. On a switch the overview SHALL never show the previous run's facts under
the new run's address; until the new run is read it shows its loading state.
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

#### Scenario: A live run moves
- **WHEN** the report of a live run without results is open on its overview and
  a failed result arrives
- **THEN** without a reload the left head changes to "failed" and the
  overview's totals count the result

## ADDED Requirements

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
