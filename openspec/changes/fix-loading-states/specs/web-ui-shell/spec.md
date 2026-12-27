## ADDED Requirements

### Requirement: A page states nothing it has not read

Until a read has answered for the first time, no page SHALL show a number, a status pill
with a number, a pager total or a sentence such as "none" or "No projects yet" that
stands for what the read holds. This SHALL hold for the count lines and tabs of Test runs, Test
cases, Defects, Milestones, Projects, Manage dashboards and a space, for the status pills
of Test cases and the report, for the overview beside Test cases, for the pager over an
open defect, for the chips of the comparisons and for the project select of Settings. A
status pill that waits SHALL keep its icon and SHALL say that it is loading; it SHALL NOT
take a click.

A first read that fails SHALL show the error state, never a zero. A number that sums
several reads SHALL wait for all of them: a space's counter bar SHALL stand only when the
latest run of every member was read. A later read of the same thing SHALL leave what
stands until it answers.

#### Scenario: Test cases on a slow line
- **WHEN** Test cases opens at 390 or 1440 and its first read is held back
- **THEN** no "0 test cases" and no pill with a number is on the page, and the overview
  does not say "No cases in this window yet."; passing the count while the list loads
  reds the cell

#### Scenario: A list that is empty
- **WHEN** the first read answers with nothing
- **THEN** the count line reads "0 milestones" and the empty state stands

#### Scenario: A space with one slow member
- **WHEN** the latest run of one of a space's projects is held back
- **THEN** no counter bar stands; when it answers the bar shows the whole sum; a bar over
  the members read so far reds the cell

#### Scenario: Settings before the projects are read
- **WHEN** Settings opens at the project scope and the project list is held back
- **THEN** the select does not say "No projects yet"; with an empty list it does

### Requirement: A list's head stands from the first frame

Test runs, Test cases, Defects, Milestones, Projects and Manage dashboards SHALL draw
their title, their verbs and their filter bar before the list has answered, and the
filter SHALL take input. The count line's place SHALL be held at its own height, so the
first row SHALL stand where the placeholder's first row stood, within 2 px.

#### Scenario: Defects on a slow line
- **WHEN** Defects opens and its first reads are held back
- **THEN** "Defects", its verbs and its filter are on the page over a placeholder of rows;
  the placeholder in place of the whole lane reds the cell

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
