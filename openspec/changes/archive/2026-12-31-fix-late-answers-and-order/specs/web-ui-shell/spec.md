## MODIFIED Requirements

### Requirement: A project switch shows only the new project
A view kept across a project switch SHALL show the new project's numbers and
rows alone. An answer asked of the former project,
landed or failed, SHALL be dropped. This holds for the Milestones list and its
Unassigned count, the Unassigned tab's runs and the Defects registry with its
new-items pill. Defects SHALL read the new project in full on the switch.
Each read SHALL be keyed to its ask, not only to its project: an answer to
an earlier ask for the same project, landing after the reader left it and
returned, SHALL be dropped. Defects SHALL read the new project under the keys
its address shows: the search, the filter, the chips, the category, the
override, the sort and the grouping follow the address at the switch, as at
a load.

#### Scenario: A late answer on Milestones
- **WHEN** the former project's list and Unassigned count answer after the new
  project's, or its list fails while the new one is read
- **THEN** the new project's list and count stand, and no error state of the
  former project shows; with any of the three answer checks dropped the pin
  fails

#### Scenario: Away and back on Milestones
- **WHEN** the reader switches from a project whose list and count are still
  being read, to another, and back, and the first visit's answers land
  or fail before or after the second visit's
- **THEN** only the second visit's list and count stand, no row, number or
  error state of the first visit shows, and the placeholder stands until
  the second visit answers; the read keyed by project alone reds the pin

#### Scenario: Defects with a count waiting in the pill
- **WHEN** the new-items pill holds a count and the reader switches project
- **THEN** no pill stands while the new project is read, and its rows take the
  placeholder's place when it answers; with the pill not cleared, or with no
  full read on the switch, the pin fails

#### Scenario: Defects under an address without its keys
- **WHEN** the registry is filtered by its address (a status chip, a search,
  a structured filter) and the reader switches project, which drops the
  address's keys
- **THEN** no chip is pressed, the search and the filter are empty, and the
  new project is read with none of those keys; a key kept across the
  switch reds the pin

#### Scenario: The Unassigned tab is open across the switch
- **WHEN** the tab shows runs and the reader switches to a project whose runs
  are held back
- **THEN** the placeholder stands and no run of the former project; with the
  lane not keyed by project the pin fails
