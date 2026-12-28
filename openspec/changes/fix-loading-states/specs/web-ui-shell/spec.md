## ADDED Requirements

### Requirement: A page states nothing it has not read

Until a read has answered for the first time, no page SHALL show a number, a status pill
with a number, a pager total or a sentence such as "none" or "No projects yet" that stands
for what the read holds. This SHALL hold for the count lines and tabs of Test runs, Test
cases, Defects, Milestones, Projects, Manage dashboards and a space, for the status pills of
Test cases and the report, for the overview beside Test cases, for the pager over an open
defect, for the chips of the comparisons and for the project and space selects of Settings
with the guidance under them. A status pill that waits SHALL keep its icon and SHALL say
that it is loading; it SHALL NOT take a click. The first read is the first of what the page
shows: after a switch to another project, no number and no row of the former project SHALL
stand while the new project is read. A retry of a failed first read is still before the
first answer.

A first read that fails SHALL show the error state, never a zero. A number that sums several
reads SHALL wait for all of them: a space's counter bar SHALL stand only when the latest run
of every member was read. A space's roll-up by verdict is no such sum: it counts each
project once its latest run is read and an unread one in no row ("A pass rate names the run
it comes from"). A later read of the same thing SHALL leave what stands until it answers.

#### Scenario: Test cases on a slow line
- **WHEN** Test cases opens at 390 or 1440 and its first read is held back
- **THEN** no "0 test cases" and no pill with a number is on the page, and the overview
  does not say "No cases in this window yet."; passing the count while the list loads
  reds the cell

#### Scenario: Another project is picked
- **WHEN** Test runs, Test cases, Defects or Milestones has answered and the reader switches
  to another project whose reads are held back
- **THEN** no number and no row of the former project is on the page, and the placeholder and
  the held count line stand; a state not keyed by project reds the cell

#### Scenario: A list that is empty
- **WHEN** the first read answers with nothing
- **THEN** the count line reads "0 milestones" and the empty state stands

#### Scenario: A space with one slow member
- **WHEN** the latest run of one of a space's projects is held back
- **THEN** no counter bar stands; when it answers the bar shows the whole sum; a bar over
  the members read so far reds the cell

#### Scenario: Settings before the projects are read
- **WHEN** Settings opens at the project scope and the project list is held back
- **THEN** neither the select nor the guidance under it says "No projects yet"; with an empty
  list both do; at the space scope the same holds of "No spaces visible"

### Requirement: A list's head stands from the first frame

Test runs, Test cases, Defects, Milestones, Projects and Manage dashboards SHALL draw
their title, their verbs and their filter bar before the list has answered, and the
filter SHALL take input. They SHALL stay when that read fails, the error state standing where
the rows would, and the count line's place SHALL stay held, empty, so nothing above the
error state moves. While the board list is unread, the dashboard tab strip above Manage
dashboards SHALL hold the height its tabs will give it. The count line's place SHALL be held at its own height, so the list's first
line (a row, or a group's heading where the list opens with one) SHALL stand where the
placeholder's first row stood, within 2 px. On Defects this is read on a project without
Custom patterns: that section takes its place above the rows when its own read answers, as
"The Custom patterns section closes with a rule and offers its create verb when empty" says.

#### Scenario: Defects on a slow line
- **WHEN** Defects opens and its first reads are held back
- **THEN** "Defects", its verbs and its filter are on the page over a placeholder of rows;
  the placeholder in place of the whole lane reds the cell

#### Scenario: Defects cannot be read
- **WHEN** Defects opens and its first reads answer 500
- **THEN** "Defects", its verbs and its filter stand over the error state with Retry, and no
  "0 defects"; the error state in place of the whole lane reds the cell

#### Scenario: The number lands
- **WHEN** the count arrives at 390
- **THEN** the list does not move; the count line left out while it loads reds the cell
  (26 px on Test runs)

### Requirement: A run is never named by its full id

The run switcher, the selectors of a comparison and the comparison's trail SHALL show, until
a run's name is known and when its read fails, the run's short id, `RUN-` and its last 7
characters, in their text and in their accessible name; the full id SHALL stand in the
title attribute only. The switcher SHALL show no status dot for a run it has not read.

#### Scenario: A report on a slow line
- **WHEN** a report opens and the run's detail is held back
- **THEN** the trail ends in `RUN-` and 7 characters without a dot, then in the run's name;
  the raw id reds the cell

## MODIFIED Requirements

### Requirement: One shell, one trail

The app shell's top-bar breadcrumb SHALL render on every app route.
The split views (report, compare, defects) carry no second in-pane
breadcrumb while the shell is present; their panes start below the
top bar. Run-scoped trail tails live IN the top bar: the report route
ends its trail in the run switcher (a control, the grammar of the
project and dashboard selects beside it), the compare route in a link
into the current run's report plus the Compare leaf. Bare mounts
(`?nav=0`, no shell) keep their in-pane trail — there it is the
surface's only navigation context — and a run switch from either
surface carries the route query along explicitly (a bare mount never
loses `nav=0`, a maintainer view never loses `show=hidden`).

The run titles for these tails come from an id-keyed `runContext`
store the report and compare views write on fetch and the shell reads:
a stale detail can never render under another run's URL, and until a run
is read, and after a failed fetch, the tail shows the run's short id,
`RUN-` and its last 7 characters, never the raw id.

#### Scenario: The report under the shell

- **WHEN** a user opens a test run's report route (no `?nav=0`)
- **THEN** the top bar reads Projects / [project select] / Test runs /
  [run switcher carrying the run's loaded title], and the report's left
  pane starts below it with no second breadcrumb

#### Scenario: The bare report mount

- **WHEN** the same report route carries `?nav=0` (no app shell)
- **THEN** the pane's own trail renders (Projects / project / run
  switcher) — the surface's only navigation context — and switching
  runs from it keeps the bare query

#### Scenario: An unknown run under the shell

- **WHEN** the run detail fetch fails on the report route
- **THEN** nothing is written to `runContext` and the shell's switcher
  trigger shows the run's short id, with the full id in a title attribute,
  never another run's title; the raw id reds the cell
