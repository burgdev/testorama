# web-ui-settings Specification (delta)

## MODIFIED Requirements

### Requirement: Grouped saved filters
SavedFilter SHALL carry a group and an order within the group; filter
groups SHALL be persisted and editable through the project settings
surface (rename follows the filters carrying the name, delete ungroups
them), and saved-filter suggestions SHALL report the filter's group.

THE MEMBERSHIP IS THE GROUP's NAME (openspec
fix-filter-group-membership-persist: the Settings' Filters section wrote
it as a scope group and it never persisted). The Settings' Filters
section SHALL assign a saved filter to a filter group by writing the
group's name (`group`) and read the membership off the same field,
never off the scope group (`groupId`, auth-tenancy "Saved-filter scoping
and per-viewer favorites"); the member chip SHALL be the server's stored
row, never a local guess, and a success note SHALL be spoken only when
the write's answer carries the membership asked for: the group's name
after an assign, a row carrying no group after an unassign (an answer
carrying no row speaks the error). A filter whose group names
no filter group SHALL stay reachable in the ungrouped list. The chip's
remove is an icon-only square trigger: its hit area SHALL stand at least
24 by 24 on a fine pointer and 44 by 44 under a coarse pointer by the
house's floor (STYLEGUIDE "A11y floors"), and the group row and its chip
lines SHALL stand far enough apart that no later row or line eats that
extension.
THE ROW's OWN THREE VERBS ARE ONE UNIT (openspec fix-narrow-tier-overflow:
at 390 the row split them across two lines and they hit 24 by 24). The
group row SHALL hold its three icon verbs (Move up, Move down, Delete
group) in one container that carries the row's right alignment by its
own auto margin, so the three wrap onto a line together or stand
together, never split; under a coarse pointer each SHALL stand 44 by 44
by its own box (design-system, "The coarse-pointer floor reaches the
named sites"); on a fine pointer each keeps its 24 by 24 box.

#### Scenario: Rename follows
- **WHEN** a group is renamed on the settings surface
- **THEN** every saved filter carrying the old name moves with it

#### Scenario: The membership persists through the Settings surface
- **WHEN** a viewer who may edit a saved filter picks a filter group for it in the Settings' Filters section, then reloads the page
- **THEN** the filter lists among that group's filters on a member chip and has left the ungrouped list, with its scope as it was; removing the chip clears the name and returns the filter to the ungrouped list after a reload; on the tip the write answers 200 and the filter returns to the ungrouped list after the reload

#### Scenario: A write that stored no membership speaks no success
- **WHEN** an assignment's write is answered without the membership, an unassign's write is answered with the group still on the row, or either is refused
- **THEN** no chip is painted or removed, the filter stays where it was and the note is an error; on the tip the assign paints the chip and both notes speak success whatever the answer

#### Scenario: The chip's remove at the phone tier
- **WHEN** the Settings' Filters section holds member chips at 390 with touch, one group's chips wrapping onto a second line among them
- **THEN** each chip's remove hits at least 44 by 44 (walked from its centre while the hit stays inside it), on the wrapped lines too, each group row stands at least 44 tall, and a real tap just inside the remove's edge removes the membership; at 1440 with a mouse each remove hits at least 24 by 24 and the chip's painted box is as written; on the tip the remove hits 12 by 15

#### Scenario: The group row's verbs at the phone tier

- **WHEN** the Settings' Filters section holds groups of one, two, three and five members at 390 with touch on
- **THEN** every row shows its three verbs on one line, right-aligned, each hit at least 44 by 44, and the row's height grows only by the verbs' line (measured: 148 to 168 for five and three members, 72 to 124 for two, 73 to 92 for one); on the tip the one-member row with a wide chip put Delete alone on a second line and every verb hit 24 by 24

## ADDED Requirements

### Requirement: The Detectors registry's id column keeps the chip room

The row grid of the Settings page's JS detectors section (`DetectorsSection.vue`: the Detectors registry of this requirement's title) SHALL keep a fixed id track
(`--det-id-col`, 8rem: 128 px) so every name starts at the same edge,
and the copy chip in it SHALL render in the id grammar's face (the mono
family at 12 px: 107 px wide whatever the id's characters), which
leaves the track at least 12 px of room at the wide tier (measured on
the tip: 121 and 120 px in the row's proportional face, 7 and 8 px of
room, the width following the id's characters). The registry lists no
row on an anonymous server: the cell reads the section's own rows over
a mocked listing.

#### Scenario: The registry's chip in its column

- **WHEN** the Detectors registry lists two project-tier detectors at 1440 and at 390, in either theme, the listing answered by the journey's own mock
- **THEN** each row's chip computes the mono family at 12 px, stands 107 px wide, and its right edge leaves at least 12 px before the id track's end at the wide tier, the name starting at the track's end plus the row's gap; on the tip the chip read the row's 14 px sans face and stood 120 to 125 px wide
