# web-ui-defects Specification

## MODIFIED Requirements

### Requirement: The run page carries a Defects tab

The test run page SHALL show a Defects tab listing only the defects
related to that run: a master-detail whose left plane carries the
defects-context structured filter (status/category/testcase/testrun)
scoped `testrun==<this run>`, the run's defect rows, and the
merge-candidate suggestions into this run's defects; selecting a
defect shows all tests with that defect in this run in the right
plane. Each row keeps an open-the-defect-page affordance.

THE DETAIL IS THE REPORT'S ONE DETAIL LOCATION AT EVERY TIER (the
Workspace law, `design-system`: the right pane is a sheet below 1024;
the owner, 2026-11-19: "Defect details needs to be at the same
location the test details are"): from 1024 the pick's detail is the
right plane; below 1024 it is the detail SHEET over the list, opened by
a fresh pick from every open path (a tap, a click, the keyboard's
Enter on the row's open verb), by a URL that carries the pick (a share
link, a reload), and by no other event. The pick SHALL be
URL state at every tier (the hash's `pick` segment, "The report's tab
rides the URL hash"): on the Defects tab the sheet is open exactly
while the URL carries the pick; a pick kept under another tab stands
unshown, and its detail returns with the tab. The sheet SHALL carry the
wide plane's payload whole: the
tests with the picked defect in this run above the picked row's own
defect view, in its sheet posture (its bar drops: the sheet's header
carries Back reading "Defects", no title, and the pick's pager cluster:
the position, previous, next and the open-standalone verb). The list
under the overlay SHALL stay mounted.

#### Scenario: Opening a test run

- **WHEN** the owner opens a test run and picks the Defects tab
- **THEN** the tab lists that run's defects and no others, with the
  structured filter scoped to the run

#### Scenario: The structured filter narrows within the run

- **WHEN** the viewer adds `status==known` on the tab's filter
- **THEN** the tab's defect rows narrow to this run's defects with
  that status (the run scope stays ANDed)

#### Scenario: A row tapped on a phone opens the sheet

- **WHEN** the report renders at 390 with touch on the Defects tab and
  the viewer taps a defect row or a suggestion row
- **THEN** the detail sheet opens over the list, a dialog labelled
  "Defect details" whose Back reads "Defects"; the tests of this run
  list above the row's defect view; the URL carries
  `#tab=defects&pick=<the row's id>`; the list is still mounted under
  the overlay

#### Scenario: The keyboard's path at 390

- **WHEN** the viewer moves focus to a row's open verb at 390 and
  presses Enter
- **THEN** the sheet opens as on a tap; Escape or the Back row closes
  it through the URL and focus returns to that row's open verb

#### Scenario: The tab opens unbanded on a phone

- **WHEN** the Defects tab opens below 1024 with no pick in the URL
- **THEN** no row is banded and no sheet is open: the list is the page

#### Scenario: From 1024 the pane, as before

- **WHEN** a row is picked at 1024 or wider
- **THEN** the pick's detail opens in the right plane, its payload and
  bar unchanged, and the URL carries the pick

#### Scenario: A test of the list, and Back

- **WHEN** below 1024 the viewer taps a test in the sheet's tests list
  and presses browser Back
- **THEN** the sheet shows that test's detail (its Back reading
  "Defects") on `#<resultId>&tab=defects&pick=<id>`, and Back returns
  to the picked row's sheet with its tests list
