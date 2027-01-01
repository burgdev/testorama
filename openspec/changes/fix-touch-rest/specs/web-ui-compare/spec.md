## ADDED Requirements

### Requirement: The base menu opens on the screen, at its mark

In the three compare modes the base menu SHALL stand whole between the screen's left and right edges at
every width from 320 up, and opening it SHALL NOT widen the page. On opening, the entry of the current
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

### Requirement: The compare head keeps its verbs inside the pane

From 1024 up the compare head's mode tabs, base trigger, Swap and Diff | Side by side SHALL stand on one
line inside the pane, in the three modes, under both pointers and with the rail expanded or collapsed.
Where the line is too narrow the base trigger's date SHALL give way, cut with an ellipsis; the word "Base" and the base's id SHALL NOT be cut, and the whole date SHALL stay in the pair's header.

#### Scenario: A tablet with the rail open

- **WHEN** History mode renders at 1024 with touch on and the rail expanded
- **THEN** "Side by side" ends inside the pane (it ended 7 px past it), the verbs are on one line, and the
  trigger reads the whole id; the date kept whole reds the cell, and so does a cut id
