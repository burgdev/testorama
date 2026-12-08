# web-ui-shell Specification (delta)

## ADDED Requirements

### Requirement: Navigation landmarks are named apart

Every navigation landmark that renders beside another SHALL carry a name of its own: the shell's trail SHALL read "Breadcrumb", the side navigation and the bottom bar SHALL read "Primary" (one of them per tier), and the defect detail's crumb row (`DefectHeader.vue`, `nav.dhead-crumb`) SHALL read "Defect location", a name that duplicates no visible link text and the shell's trail's name. An axe scan of a page under `landmark-unique` alone SHALL report no violation, whatever the rule's impact (it is moderate: the gate's serious-and-critical reading never sees it).

#### Scenario: The defect detail at the wide tier

- **WHEN** a defect's detail renders as the split pane at 1440 (the registry's
  selection or the report's Defects tab), in the light theme
- **THEN** the page carries `nav.crumbs` named "Breadcrumb" and `nav.dhead-crumb` named
  "Defect location", the two names are non-empty and differ, and an axe scan of the
  whole page under `landmark-unique` reports zero violations; `a11y-known.json` gains
  no entry

#### Scenario: The same name back reds the cell

- **WHEN** the crumb row's `aria-label` is restored to "Breadcrumb", or dropped
- **THEN** the a11y gate's landmarks cell fails: the two names coincide (the rule fires
  naming both navs) or one reads empty

### Requirement: A group's expand toggle names the rows it shows

On the grouped Test runs list every group's expand toggle SHALL carry `aria-controls`
listing the ids of exactly the rows it renders while the group is open
(`TestRunGroupedList.vue`'s `ghead-toggle`, the grid and the compact list alike), and
SHALL carry no `aria-controls` while the group is closed or while none of its rows
renders (loading, empty, failed). Every listed id SHALL resolve to a rendered row of that group, and each
row's id SHALL read `grows-<key>-<run id>` with a key that is safe inside an id and
inside a space-joined reference list: the reserved empty key verbatim (`grows--<run id>`),
every other key percent-encoded as a whole (`encodeURIComponent`: a value with a space,
"release 1.0", or the level separator can never split into two references). `aria-expanded`
SHALL keep carrying the state alone.
The registry's group rows (`RegistryLane.vue`'s `groupControls`) are the form's
precedent and are unchanged.

#### Scenario: An expanded leaf names its rows

- **WHEN** the list groups by `PLATFORM` and the `linux` head's toggle is activated
- **THEN** the toggle reads `aria-expanded="true"`, its `aria-controls` lists exactly the
  ids of the rows rendered under the head (`grows-linux-<run id>` each, space-joined),
  and every listed id resolves to a row carrying that run

#### Scenario: A value with a space names its rows too

- **WHEN** the list groups by `PLATFORM` then `BRANCH` and the `linux › release 1.0`
  head's toggle is activated
- **THEN** its rows carry `grows-linux%1Frelease%201.0-<run id>` each, the toggle's
  `aria-controls` lists exactly those ids, and every token of the list resolves to a
  rendered row; the raw key back in a row id splits the reference into two tokens that
  resolve to nothing, and the pin reds naming the toggle

#### Scenario: A closed toggle claims nothing

- **WHEN** a head is closed, open with its rows not yet answered, answered with no rows, or a band head whose children are heads
- **THEN** its toggle reads `aria-expanded="false"` (or "true" while loading) and carries
  no `aria-controls`

#### Scenario: The dangling reference back reds the pin

- **WHEN** a toggle's `aria-controls` is restored to `grows-<group key>` (the id no
  element carries), or lists a row that is not rendered, or is set (even empty) while
  its group is closed or answered with no rows
- **THEN** the unit pin fails naming the toggle, in the grid and in the compact list

### Requirement: A nav item's badge reads one grammar on every nav surface

A nav item's new-items badge SHALL read the same grammar on both nav surfaces: the
link's accessible name SHALL be the label, the badge's shown form, then the words
("Test runs 1: 1 new test run"), its hover title the words only ("Test runs, 1 new test
run"): on the expanded rail with the count chip beside the label, on the bottom bar with
the mini DOT in the tab's icon slot and no count chip. Visiting the surface SHALL clear
the name, the title and the badge to the label alone. The navigation journey
(`web/tests/journey/nav.e2e.ts`) is this law's pin on both surfaces, green on a fresh
seed; a journey that reads a retired grammar is a red journey on a sound tree.

#### Scenario: The expanded rail's badge leg

- **WHEN** a run lands in the project after the baseline stamp and the rail rescopes
  to it on the expanded rail
- **THEN** the Test runs link reads the name `/^Test runs (\d+): \1 new test runs?$/`
  (the shown form is the count under the cap, so the two numbers agree), the title
  `/^Test runs, \d+ new test runs?$/`, and the chip beside the label shows the shown
  count alone; visiting Test runs clears the chip, the name and the title to
  "Test runs"

#### Scenario: The bottom bar's badge leg at 390

- **WHEN** the same run lands and the bar rescopes to the project at 390
- **THEN** the Test runs tab reads the same name and title, the mini DOT sits in its
  icon slot, and the bar carries no count chip

#### Scenario: The retired grammar back reds the legs

- **WHEN** the words-only form is restored as the name, or the shown forms are put in
  the title, or the bar's tab renders the chip instead of the mini dot
- **THEN** the leg's own assertion fails (the name, the title, the dot)
