## ADDED Requirements

### Requirement: The flat list covers its pane after it is picked

The rows a picked flat list mounts SHALL cover the part of the list the pane
shows, at any place of the pane's scroll, and SHALL stay a bounded window of
the list, once the grouping menu has handed the focus back to its button.

#### Scenario: scrolled to the middle, the end and the top

- **WHEN** the report of a 500 case run shows the flat list, the grouping
  button holds the focus again, and the pane is scrolled to half its way, to
  its end and to its top
- **THEN** two frames after each scroll the mounted rows cover the list's part
  of the pane with no gap wider than 1 px
- **AND** fewer than 100 rows are mounted
