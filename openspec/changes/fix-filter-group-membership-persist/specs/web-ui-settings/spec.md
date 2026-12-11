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
the write's answer carries the membership. A filter whose group names
no filter group SHALL stay reachable in the ungrouped list. The chip's
remove is an icon-only square trigger: its hit area SHALL stand 44 by 44
under a coarse pointer by the house's floor (STYLEGUIDE "A11y floors"),
and the group row SHALL be tall enough that no later row eats that
extension.

#### Scenario: Rename follows
- **WHEN** a group is renamed on the settings surface
- **THEN** every saved filter carrying the old name moves with it

#### Scenario: The membership persists through the Settings surface
- **WHEN** a viewer who may edit a saved filter picks a filter group for it in the Settings' Filters section, then reloads the page
- **THEN** the filter lists among that group's filters on a member chip and has left the ungrouped list, with its scope as it was; removing the chip clears the name and returns the filter to the ungrouped list after a reload; on the tip the write answers 200 and the filter returns to the ungrouped list after the reload

#### Scenario: A write that stored no membership speaks no success
- **WHEN** an assignment's write is answered without the membership, or is refused
- **THEN** no chip is painted, the filter stays where it was and the note is an error; on the tip the chip is painted and the note says assigned

#### Scenario: The chip's remove at the phone tier
- **WHEN** the Settings' Filters section holds member chips at 390 with touch
- **THEN** each chip's remove hits at least 44 by 44 (walked from its centre while the hit stays inside it), each group row stands at least 44 tall, and a real tap just inside the remove's edge removes the membership; at 1440 with a mouse the chip is as written; on the tip the remove hits 12 by 15
