# Proposal: fix-touch-rest

## Why

One class: what a finger or a mouse presses, and what moves, hides or is cut under it. The items are
the owed list of `fix-touch-floors-rest` and the queue its reviews and those of
`fix-reader-visible-defects` left. A16 combines them into one proposal and one spec with a section
per item. Each was measured on `main` `5b66828c`, and each cure was tried on a built prototype.

| Item | What the reader meets |
|---|---|
| 1 | With a mouse, the first click on a filter condition's cross removes nothing; the second does. A press on the left end of a condition's name or value does nothing either |
| 2 | At 390 the compare's base menu is cut by the screen; at every width it opens with the current base out of sight |
| 3 | Under a finger the narrow Test runs list and Test cases grow while they are scrolled: 657 px over 240 test runs |
| 4 | Compare, History, at 1024 with touch and the rail open: "Side by side" is cut by the pane |
| 5 | The quick filter's "Default value" is cut in its field; the property type's editor stands flush against its ground, its Cancel on a line of its own |
| 6 | Nine small controls answer less than 44 px under a finger, in no table of any design |

## What changes

- **A press on a resting condition does what was pressed** (item 1): the bar no longer opens under the
  pointer, for the cross, the name and the value alike.
- **The base menu opens on the screen, at its mark** (item 2), at every width and under both pointers.
- **A list assumes the height its rows have under the reader's pointer** (item 3): 45 under a finger.
- **The compare head keeps its verbs inside the pane** (item 4): the date in the base trigger gives way.
- **The quick filter's placeholder reads "Default"**, and **the type's editor stands at least 8 px in from its
  ground with Save type and Cancel side by side** (item 5).
- **All nine controls are ruled into this change** (item 6). The owed list is empty after it.

## Impact

- Specs: `web-ui-query-builder`, `web-ui-compare`, `web-ui-settings` (ADDED); `web-ui-shell`,
  `web-ui-dashboards`, `design-system` (one MODIFIED each).
- No migration, route, field, permission, dependency, token or new control.
- With a mouse, pixels move in four places alone: the base menu's place where its 460 px do not fit, the entry
  its list opens at, the property type's editor, and one placeholder.
- Three lots of ten files or fewer: 1 and 2 at once, 3 after 2 (`design.md`, "The lots").

## Not in this change

- Confirm and Hide 12 px apart in the property keys' rows: ruled "nothing" (`design.md`, item 5). With a
  mouse the two touch in the table: returned to the queue.
- A hidden test run opened by Enter or Space losing `?show=hidden`: `fix-false-claims-rest` holds it.
- Test cases' tree with a mouse, which assumes 44 px for its 32 px group heads: returned to the queue.
