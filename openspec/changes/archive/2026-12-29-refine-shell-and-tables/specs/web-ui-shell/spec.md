## MODIFIED Requirements

### Requirement: A nav item's badge reads one grammar on every nav surface

A nav item's new-items badge SHALL read the same grammar on both nav surfaces: the
link's accessible name SHALL be the label, the badge's shown form, then the words
("Test runs 1: 1 new test run"), its hover title the words only ("Test runs, 1 new test
run"): on the expanded rail with the count chip beside the label, on the bottom bar with
the mini DOT in the tab's icon slot and no count chip. On a page without a project in its
address (Projects, a space, Storage, Settings, Preferences) the title of each of the five
project entries SHALL also name the project it opens, after the label ("Test runs · demo,
1 new test run"; without a badge "Test runs · demo"); the accessible name SHALL stay as
above. Visiting the surface SHALL clear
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

#### Scenario: The title names the project away from it

- **WHEN** a reader leaves the project `demo` for Storage
- **THEN** the Test runs entry's title starts with "Test runs · demo" on the rail at both
  widths and on the bottom bar, its accessible name holds no project, and back inside
  `demo` the title is the label and the badge's words alone

### Requirement: The nav rail's expanded layout (owner round 2026-11-09)

The navigation rail SHALL stand its brand row and every nav row on one grid in
both states: each icon slot's inline-start edge `--tor-nav-slot-inset` (16 px)
from the rail's border, so opening or closing the rail moves no glyph. Every nav
row (main items, tail items) SHALL read icon first, then the label, then the
badge chip beside the label: the label left-aligned and cut with an ellipsis on
its right, never wrapped. Two later owner words supersede the grammar this
requirement first recorded: "Testorama should be left aligned in normal mode"
(2026-11-16, openspec fix-nav-selectors) for the brand row, and "Why is normal
left navbar text right oriented? Should be left." (2026-11-10, openspec
fix-owner-round-nav-html) for the rows. Icons SHALL render at the ladder's `l`
rung (20 px, `--tor-icon-l`) in both states and labels at the 16 px type token
(`--tor-text-md`). The mini rail (56 px) shows its icons alone on the same grid,
with dot badges and no chip.

#### Scenario: One grid in both states

- **WHEN** the rail renders expanded and then mini
- **THEN** each icon's inline-start edge stands 16 px from the rail's border in
  both, and each expanded nav row reads `[icon][label][badge chip]` with the
  label left-aligned

#### Scenario: Icon and text sizes in normal mode

- **WHEN** the rail renders expanded
- **THEN** nav icons render at 20 px and labels at `--tor-text-md` (16 px); in
  mini the icons stay 20 px and no label shows

## ADDED Requirements

### Requirement: The shell acts on one project

The shell SHALL act on one and the same project in its five project entries, their badges,
the `g` keys, the links to Settings and a Settings page without a project in its address:
the address's project; else, on Settings, its `project` query; else the project remembered
in this browser, while the listing still holds it; else the first listed. A badge SHALL
show only a count read for that project: on a switch the project counts SHALL clear until
the new answer, an answer for another project SHALL be dropped, and a failed read SHALL
never leave another project's count up. The storage badge is the instance's and SHALL not
clear.

#### Scenario: Storage after a visit to the second project

- **WHEN** a reader leaves `demo`, which is not the first project listed, for Storage
- **THEN** the five entries link into `demo`, the badge request names `demo`, the Defects
  badge shows `demo`'s counts, and `g` then `d` opens `demo`'s Defects

#### Scenario: Settings follows its own pick

- **WHEN** Settings opens with `?project=mobile`, and then without a project
- **THEN** the first shows `mobile` in the entries, the badges and the page; the second
  edits the project the entries link into

#### Scenario: A late answer for the project just left

- **WHEN** the counts of the previous project arrive after the switch, or the new
  project's read fails
- **THEN** no badge shows the previous project's number

### Requirement: The rail names the project its entries open

On a page without a project in its address the expanded rail SHALL show the name of the
project its five entries open, in one line of text above them: at `--tor-text-min`, muted,
cut with an ellipsis, the whole name in its title. The line SHALL be no control and no
heading, SHALL show a listed name and never a raw id, SHALL hold its room without text
while the listing is unread, and SHALL be absent when there is no project. On a page with
a project in its address there SHALL be no line. The line SHALL move the entries by at
most 16 px, so that a press at an entry's place on a project's page meets the same entry.
The line SHALL stand above the list, outside it. The collapsed rail and the bottom bar
SHALL show no line and move no entry. The rail's list of the five entries, expanded or
collapsed, SHALL take the project as its accessible name on those pages; the bottom bar
holds its four tabs without a list, and there the project is named on arrival, by the
page's title and the breadcrumb's select. The highlighted entry SHALL be the page's own;
an entry of a project the page is not about SHALL never be highlighted.

#### Scenario: The five pages at 1440

- **WHEN** a reader leaves `demo` for Projects, a space, Storage, Settings or Preferences
- **THEN** the rail reads "demo" above Dashboards; Storage, Settings and Preferences
  highlight their own entry, and Projects and a space highlight none

#### Scenario: Inside a project

- **WHEN** the reader opens `demo`'s Test runs
- **THEN** the rail shows no project line and the breadcrumb's select names `demo`

#### Scenario: The collapsed rail and the phone

- **WHEN** Storage opens at 820 and at 390 after a visit to `demo`
- **THEN** at 820 each entry stands where it stands inside `demo` and the list's
  accessible name is "demo"; at 390 each tab stands where it stands inside `demo`, and
  Test runs opened from the bar lands on `demo`'s list, its title reading
  "Test runs · demo · Testorama"

### Requirement: A long list is one tab stop

Test runs, Test cases and Defects SHALL each be one tab stop, flat, grouped or as a tree,
at every tier, a test run report's Defects tab (the same list) included. Tab SHALL enter
at the row last focused, else at the first. The row last focused SHALL be kept in memory
for the visit, per list; a reload starts at the first row. When the list does not show that
row, Tab SHALL enter at its group's head, else at the first row. The up and down arrows SHALL
move the focus to the neighbouring row, group head or note control, Home and End to the
ends; a target outside the mounted window SHALL be mounted, scrolled to and focused, and
at an end the key SHALL do nothing. On a group's head the right arrow SHALL open it and
the left arrow close it; on a row the two SHALL do nothing (left and right page an open
detail from the detail's own pane, as before). The stop SHALL be the row's own open
control (the run's link in Test runs at both tiers, the title in Test cases and Defects,
the toggle on a group's head, the one control of a group's note row: "Show n more", "Show
all n in this group", Retry); the row itself SHALL be no stop. The focus ring SHALL be the
control's own: round the row where the control lies over it, round the link, the title or
the toggle elsewhere. A key press on a note's control SHALL put the focus on the first run it
brought; while the read runs the focus SHALL wait on the group's head, and a read that
brings no run SHALL give it to the note's control, else to the group's last shown run,
never to the page. Other controls of a row SHALL be tab stops on the current row
only; on the Defects page the checkbox SHALL be none, `x` and Shift+X selecting from the
row; in a test run report's Defects tab, which has no such keys, the checkbox SHALL be a
stop on the current row. No hit area SHALL shrink and nothing at rest SHALL move.

#### Scenario: Through the list by Tab

- **WHEN** a reader tabs into Test runs with 18 rows and presses Tab again
- **THEN** the focus passes one run's link and then leaves the list

#### Scenario: Past the mounted rows

- **WHEN** the focus is on the first test case of a windowed list and the reader presses
  the down arrow 40 times, and then End
- **THEN** the focus stands on the 41st row, and then on the last

#### Scenario: Back to the list

- **WHEN** a reader opens a run from its row by Enter and goes back
- **THEN** Tab enters the list at that run, or at the head of its group when the group has
  come back closed

#### Scenario: A link stays a link

- **WHEN** the reader presses Ctrl+Enter on a focused run, at 1440 or at 390
- **THEN** the run opens in a new tab

#### Scenario: Selecting a defect

- **WHEN** the focus is on a defect's title on the Defects page and the reader presses `x`
- **THEN** its checkbox is checked, and Tab does not stop at the checkbox

#### Scenario: Selecting a defect in a test run's report

- **WHEN** the reader tabs into the list of a test run report's Defects tab, and presses
  Tab and then Space
- **THEN** the checkbox of the current row takes the focus and is checked, and no other
  row's checkbox is a stop

#### Scenario: The control in a group's foot

- **WHEN** a group holds more runs than it shows, and the reader presses the down arrow on
  its last shown run, and then Enter
- **THEN** the arrow puts the focus on "Show n more", Enter shows the next runs, and the
  focus stands on the first of them
