## MODIFIED Requirements

### Requirement: Group expansion defaults and j/k roving focus
Grouped lists SHALL expand Suggested and Open by default, and j/k SHALL
move the cursor.
The default expansion law (Suggested and Open under Group by Status;
every group under the other groupings) SHALL also apply to groups that
first appear after mount (an async feed landing or a reload), while a
group the user collapsed themselves stays collapsed through data
reloads. The arrow keys SHALL move the same focus (web-ui-shell, "A long
list is one tab stop"): they stop at group heads too and open no group on
their way, while j/k walk rows only. The j/k cursor SHALL move roving focus to the target row's
open button; when the target sits inside a collapsed group, the group
SHALL expand (never toggle) and the row SHALL take focus.
The letter keys (`j`, `k`, `x`, `X`) SHALL yield only while the focus is
the filter bar's: the focus within the bar, or a panel or a dialog of the
filter open. The bar's grace window after the focus leaves it (its
collapse held back to guard a pointer gap) SHALL hold the collapse and the
live list's pause, never the keys: a letter pressed the moment the focus
leaves the bar, after Escape in the input or after a Tab out of it, SHALL
act.

#### Scenario: the feed lands after mount
- **WHEN** the URL names Status grouping (`?group_by=status`) and the rows
  load asynchronously after mount
- **THEN** the Suggested and Open groups stand expanded without any
  user interaction, and the grouping survives a reload because the URL
  carries it

#### Scenario: j crosses into a collapsed group
- **WHEN** j moves the cursor onto a row inside a collapsed group
- **THEN** the group expands, the row takes focus, and k moving back
  into an expanded group never collapses it

#### Scenario: the arrows stop at a collapsed group
- **WHEN** the down arrow moves from a row onto the head of a collapsed
  group, and is pressed again
- **THEN** the head takes focus and the group stays collapsed; the second
  press moves to the next head or row after it

#### Scenario: Escape in the filter, then j at once
- **WHEN** the filter's input has the focus, the reader presses Escape and
  `j` within the bar's grace window
- **THEN** the cursor moves to the next row; the keymap yielding to the
  grace window reds the cell
