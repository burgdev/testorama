## ADDED Requirements

### Requirement: The shell answers a finger without growing

The shell's controls SHALL each answer a finger over at least 44 px of height on a coarse
pointer: the rail's items, the brand mark, the build info button, the rail's space button
(drawn only with a second space), the theme switch, the
account chip, the section crumb and the run's crumb on compare; and those that show an icon alone over 44 px of width. A rail item keeps its own width: its label is there, hidden for the eye only. The
top bar SHALL stay 48 px tall while its trail fits one line. Where the trail wraps, the
first line's hit area SHALL NOT be cut by the window's edge. On a phone a long section
name SHALL still be cut with an ellipsis, and the cut SHALL NOT clip the crumb's hit area.

#### Scenario: The top bar at both widths
- **WHEN** Test runs renders at 390 and 820, and a board at 390, with touch on
- **THEN** the bar is 48 px tall and every control in it meets the floor; the crumb given
  a 44 px box of its own makes the bar 53 and reds the cell

#### Scenario: A trail on two lines
- **WHEN** a board renders at 820 with touch on and its trail wraps
- **THEN** the section crumb answers over 44 px; without the bar's block padding it answers
  over 40 and the cell reds

#### Scenario: No sideways scroll
- **WHEN** the shell renders at 320 and 390 with touch on
- **THEN** the page does not scroll sideways

### Requirement: A sort menu's direction is a menu choice

In the sort menus of Test runs and of Defects, Ascending and Descending SHALL be
`menuitemradio` items with `aria-checked`, in a group named "Direction", exactly one of
them checked. On a coarse pointer each SHALL stand at least 44 px tall. Opening
either menu SHALL put focus on the checked key, or on the first key where none is checked.
In both menus ArrowDown and ArrowUp SHALL walk the keys and then the pair, and wrap. Picking a
direction SHALL keep the sort key and close the menu.

#### Scenario: Both menus read as menus
- **WHEN** each menu is open and axe reads it
- **THEN** there is no `aria-required-children` finding; the pair back on `aria-pressed`
  reds the cell

#### Scenario: The keyboard reaches the direction
- **WHEN** the reader opens the Test runs sort menu and presses ArrowDown past the last key
- **THEN** focus lands on Descending, then Ascending, then the first key, and Enter on
  Ascending sorts the same key the other way

#### Scenario: A finger on the direction
- **WHEN** each menu is open at 390 with touch on
- **THEN** Descending and Ascending each answer over 44 px (35 and 31 before)
