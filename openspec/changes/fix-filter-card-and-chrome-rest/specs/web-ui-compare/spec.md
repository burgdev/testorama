## MODIFIED Requirements

### Requirement: The base menu opens on the screen, at its mark

In the three compare modes the base menu SHALL stand whole between the screen's left and right edges at
every width from 320 up, and opening it SHALL NOT widen the page. Where the trigger's foot stands in the
screen's upper half the menu SHALL end on the screen: its list SHALL be no taller than half the screen less
16 px, and never taller than 420 px (360 for
Matrix's table), with no second list inside it that ends past it. On opening, the entry of the current
base SHALL be in view: where it is not, the menu's list SHALL scroll to it; the page SHALL NOT scroll, and
a menu whose mark is in view SHALL NOT move. Rows that arrive while the menu is open SHALL NOT scroll it.
In History and Defect mode the run's own entry SHALL be the mark, and it alone SHALL carry `aria-current`:
"Oldest occurrence", the default's entry, SHALL NOT, and SHALL keep its paint while the default stands. In Matrix mode the mark SHALL be the base's row of the
parameter table, which reads "base". Where the base is on no entry the menu SHALL open at its top.

#### Scenario: A phone

- **WHEN** the base menu of a defect compare opens at 390 and at 320, with a mouse and with touch on
- **THEN** its card stands inside the screen and the page is no wider than the screen; the menu hung from
  the trigger alone (38 to 412 at 390) reds the cell

#### Scenario: The oldest of 52

- **WHEN** the menu opens at 390, 820 and 1440 on a defect with 52 matching runs, for the default base and
  for a base picked from a later page
- **THEN** the base's entry stands inside the menu's list and the page has not scrolled; the list opened
  at its top reds the cell

#### Scenario: The mark is spoken

- **WHEN** the menu opens in each of the three modes
- **THEN** in History and Defect one entry carries `aria-current`, the current base's own, and in Matrix the
  base's row reads "base"; the mark given to "Oldest occurrence" reds the test

#### Scenario: A short screen

- **WHEN** the base menu opens in Defect mode on a defect with 52 matching runs and in Matrix mode over 24
  variants, at 320x568 with a mouse and with touch on, and at 568x320 and 844x390 with touch on
- **THEN** the menu's foot is on the screen and the current base's entry answers a tap as the menu opens; a list
  of 420 px reds the cell, and so does Matrix's table kept at 360

#### Scenario: A tall screen

- **WHEN** the same menus open at 1440x900
- **THEN** they stand 420 px and 360 px, as before
