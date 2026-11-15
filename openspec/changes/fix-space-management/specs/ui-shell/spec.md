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
