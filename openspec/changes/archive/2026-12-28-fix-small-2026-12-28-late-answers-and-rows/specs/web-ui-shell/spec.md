## ADDED Requirements

### Requirement: A project switch shows only the new project
A view kept across a project switch SHALL show the new project's numbers and
rows alone. An answer asked of the former project,
landed or failed, SHALL be dropped. This holds for the Milestones list and its
Unassigned count, the Unassigned tab's runs and the Defects registry with its
new-items pill. Defects SHALL read the new project in full on the switch.

#### Scenario: A late answer on Milestones
- **WHEN** the former project's list and Unassigned count answer after the new
  project's, or its list fails while the new one is read
- **THEN** the new project's list and count stand, and no error state of the
  former project shows; with any of the three answer checks dropped the pin
  fails

#### Scenario: Defects with a count waiting in the pill
- **WHEN** the new-items pill holds a count and the reader switches project
- **THEN** no pill stands while the new project is read, and its rows take the
  placeholder's place when it answers; with the pill not cleared, or with no
  full read on the switch, the pin fails

#### Scenario: The Unassigned tab is open across the switch
- **WHEN** the tab shows runs and the reader switches to a project whose runs
  are held back
- **THEN** the placeholder stands and no run of the former project; with the
  lane not keyed by project the pin fails
