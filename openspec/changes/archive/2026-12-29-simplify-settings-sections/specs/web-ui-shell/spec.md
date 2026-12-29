## ADDED Requirements

### Requirement: The section strips of Settings and Preferences follow the open section

Below 1024 Settings, and at 640 and below Preferences, SHALL draw their sections as one line that
scrolls sideways and never wraps. An edge of the strip SHALL fade only while more entries lie
behind it, by the shared `useScrollFades`, also when entries come or go after the strip is drawn. The open section's entry SHALL stand whole inside the
strip, clear of the fade, on arrival, after a pick, after a scope switch, and when the strip's
width or its entries change. Only the strip SHALL move, never the page, and it SHALL move at once,
without an animation. In these two strips an entry the keyboard focuses SHALL stand whole and
clear of the fade too, and a pointer's focus alone SHALL move nothing. The report's tab strip and
these two SHALL share one composable for it. The
entries SHALL stay navigation: buttons in Settings and links in Preferences, the open one marked
`aria-current="page"`, inside a named `nav`; they SHALL NOT take the tab role.

#### Scenario: The last section on a phone
- **WHEN** Server opens at Global, or Milestone sources at a project, at 390
- **THEN** its entry stands whole in the strip, the left edge fades and the right one does not,
  and the page has not scrolled; without the reveal the entry is off the screen and the cell reds

#### Scenario: The first section on a phone
- **WHEN** General opens at a project, or Spaces at Global, at 390
- **THEN** its entry stands at the strip's start, the right edge fades and the left one does not

#### Scenario: A tablet
- **WHEN** the last section of either scope is open at 820
- **THEN** the entries stand on one line and the open one is in view; wrapped lines red the cell

#### Scenario: Preferences on a phone
- **WHEN** Connection & data, and then Appearance, is open at 390
- **THEN** the open entry stands whole, and the edge that hides the others fades; at 641 and up
  Preferences keeps its column

#### Scenario: The account entries come late
- **WHEN** Preferences opens at 640 and the sign-in answers after the strip is drawn
- **THEN** the account entries join the strip and its right edge fades; a fade that watches only
  the entries of the first frame reds the cell

#### Scenario: The keyboard walks a strip
- **WHEN** Tab, and then Shift+Tab, goes through every entry of Settings' strip at 390 and 820,
  or of Preferences' at 390, with the first section open
- **THEN** each focused entry stands whole and clear of an edge that fades, and the page has not
  scrolled; a strip that leaves the scroll to the browser reds the cell

## MODIFIED Requirements

### Requirement: Standing axe cells for the review's four sites

The a11y gate (`web/tests/visual/a11y.vis.ts`) SHALL scan Milestones,
Settings › General in the project scope, Settings › Server in the
global scope, the builder in edit mode (at the tiers where it renders), and the side nav
on the Defects page (a cell scoped to the side-nav element, never to
`#main`). Each cell SHALL report zero serious or critical violations and
SHALL add no entry to the known list.

#### Scenario: The four sites are clean

- **WHEN** the a11y gate runs after this change
- **THEN** Milestones, Settings General, Settings Server, the builder and
  the Defects nav badge report zero serious or critical violations, and
  `a11y-known.json` gains no entry

#### Scenario: A regression on a site reds its cell

- **WHEN** the Milestones trigger's name, the file input's label, the
  builder item's role or the chip's pair is reverted
- **THEN** the site's cell fails naming the rule (`button-name`,
  `label`, `aria-required-parent` or `color-contrast`)

### Requirement: A page states nothing it has not read

Until a read has answered for the first time, no page SHALL show a number, a status pill
with a number, a pager total or a sentence such as "none" or "No projects yet" that stands
for what the read holds. This SHALL hold for the count lines and tabs of Test runs, Test
cases, Defects, Milestones, Projects, Manage dashboards and a space, for the status pills of
Test cases and the report, for the overview beside Test cases, for the pager over an open
defect, for the chips of the comparisons and for the project select of Settings
with the guidance under it. A status pill that waits SHALL keep its icon and SHALL say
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
  list both do
