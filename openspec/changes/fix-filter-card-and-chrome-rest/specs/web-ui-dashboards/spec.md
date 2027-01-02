## ADDED Requirements

### Requirement: The editor's panels are headed one level under the board

In a board's edit mode the heading of the panel beside the grid SHALL stand at level 2, one under the board's
name, for the dashboard's settings and for a selected widget alike. Its size and weight SHALL NOT follow the
level.

#### Scenario: Either panel

- **WHEN** a board is open in edit mode at 1024 and 1440, with the settings shown and then with a widget selected
- **THEN** axe's `heading-order` finds nothing and the page looks as it did; a level 3 heading in either panel
  reds the cell
