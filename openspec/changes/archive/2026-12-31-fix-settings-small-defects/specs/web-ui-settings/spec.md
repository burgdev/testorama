## ADDED Requirements

### Requirement: A session's expiry reads forward

My sessions SHALL state under Expires when a session ends. A coming moment SHALL read "in" and its
largest whole unit, never rounded up, in the units of the past times beside it ("in 40s", "in 3h",
"in 1d", "in 2mo"); a moment that has passed SHALL read as a past time does. It SHALL NOT read
"just now" for a session that is still good. The full date stays in the title.

#### Scenario: A session good for two more days
- **WHEN** a session ends 44 hours from now
- **THEN** Expires reads "in 1d" with the date in its title (it read "just now"); the past-time
  words back reds the cell

#### Scenario: A session that has ended
- **WHEN** the list holds a session that ended four hours ago
- **THEN** Expires reads "4h ago"

### Requirement: A row of Defaults stacks only where its control does not fit

In Preferences, Defaults, a row SHALL stand its label beside its control while the section has at
least 524 px of room, and over it below that, with a mouse as under a finger;
from 641 up (at 640 and below the house's compact tier keeps the label over its control). The grouping switch
SHALL show both its labels whole at every width from 360 up. The segments keep their floor.

#### Scenario: A touch laptop
- **WHEN** Defaults renders at 1440 with touch on
- **THEN** each label stands beside its control, as with a mouse (every row was stacked)

#### Scenario: A narrow window with a mouse
- **WHEN** Defaults renders at 1024 and at 820 with a mouse
- **THEN** the rows are stacked and "Project default" and "Remember my choice" each stand whole on
  one line (both were cut in half); the rule kept for a finger alone reds the cell

### Requirement: The chips of Settings wear the inks of a fill

The remove on a filter's chip in Filter groups and the "draft" chip in Label kinds SHALL wear
`--color-text-secondary` and read at least 4.5:1 in both themes. "draft" SHALL be told from
"default" by its words and its stronger border, not by a test status's colour.

#### Scenario: A draft kind
- **WHEN** Label kinds lists a kind found in recent results, in the light theme
- **THEN** "draft · found 1mo ago" reads at least 4.5:1 (it read 4.36:1); the skipped status's ink
  back reds the cell

#### Scenario: A filter in a group
- **WHEN** a filter's chip renders in Filter groups in either theme
- **THEN** its remove wears the secondary ink; the muted ink back reds the cell
