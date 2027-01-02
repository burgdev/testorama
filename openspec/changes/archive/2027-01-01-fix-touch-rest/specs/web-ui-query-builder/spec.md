## ADDED Requirements

### Requirement: A press on a resting condition does what was pressed

While the filter bar is at rest, a primary press on a condition, a named filter or a connector SHALL
move nothing in the bar before the release, so the click lands on what was pressed: a condition's cross
SHALL remove the condition at the first click, its name SHALL open its card and its value SHALL do what
it does today, wherever inside them the press falls. The bar SHALL open when a card or an edit opens, as
today. When a condition leaves the resting bar, the +N count SHALL be taken again: no other condition stays
behind it while it fits.

Three things SHALL keep their behaviour: a press with Shift selects and opens the bar; a press while the
bar is open commits an open value edit; the focus that the keyboard brings opens the bar. The press SHALL
still reach the rest of the page: another open menu or popover SHALL close on it, and a field focused outside the bar SHALL
lose the focus.

#### Scenario: The cross at the first click

- **WHEN** a list is open at 1440 and at 390 with a mouse, a condition in its bar at rest, and the reader
  clicks the condition's cross once
- **THEN** the condition leaves the bar and the address, and the list reads again; with the bar opening
  on the press the chip slides 24 px, the click removes nothing and the cell reds

#### Scenario: The left end of a name and of a value

- **WHEN** the reader presses 4 px inside the left edge of a condition's name, and then of its value, each
  from the bar at rest
- **THEN** the name opens its card and the value its edit; the rule kept to the cross alone reds the cell

#### Scenario: A condition removed beside a counted one

- **WHEN** at 390 with a mouse the resting bar shows one condition and counts a second behind +1, and the
  reader removes the shown one by its cross
- **THEN** the second is shown and no +N stands; the count kept from before the removal reds the cell

#### Scenario: What keeps its behaviour

- **WHEN** the reader presses a condition with Shift; presses another condition with a value edit open;
  reaches the bar with Tab; presses a condition while the list's sort menu is open; and presses one while a
  field outside the bar has the focus
- **THEN** the condition is selected; the edit is committed; the bar opens; the menu closes; and the field
  loses the focus
