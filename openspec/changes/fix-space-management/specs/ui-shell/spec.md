# ui-shell Specification

## ADDED Requirements

### Requirement: The spaces management table shows membership

The settings Spaces section SHALL show every space with its member
projects listed inline by name, and SHALL offer assign, move, and
unassign controls in place.

#### Scenario: The owner asks which projects are in which spaces

- **WHEN** the owner opens settings > Spaces
- **THEN** every space row lists its member project names, and each
  member carries unassign and move controls

#### Scenario: The owner assigns or removes a project

- **WHEN** the owner assigns, ungroups, or moves a project on the
  management surface
- **THEN** the member list updates in place, with no manual page
  refresh (the owner, 2026-11-15: "when I add a new or remove it again
  the list is not directly updated, I need to refresh the page")

#### Scenario: The owner types into the assign picker

- **WHEN** a large number of projects exists and the owner types into
  the assign picker
- **THEN** the options filter by name as typed and the selection is
  keyboard navigable (the owner, 2026-11-15: "project adding might be
  difficult if we have a large number of projects, maybe add a
  autocomplete select")
