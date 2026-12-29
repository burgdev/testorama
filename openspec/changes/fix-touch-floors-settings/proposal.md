# Proposal: fix-touch-floors-settings

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern." On Settings the owner approved the
recommended list whole (2026-12-28; the words stand in the archived
`simplify-settings-sections`, proposal).

THE HIT-TARGET LAW, as `fix-touch-floors` wrote it (verbatim): "The master's ruling:
the 44 px law is a HIT-TARGET law, never a box law. A control keeps its look; the
area that takes the tap grows."

Two landed changes returned what stands here. `fix-touch-floors`: the forms of
Settings and Preferences, since "44 px needs a new row layout on a phone, a design of
its own". `simplify-settings-sections`: "Server scrolls sideways at 390 [...] A table
on a phone wants its own row layout".

Seen on `main` `4e210892` with touch on, over 55 states of Settings and Preferences,
each at 390 and 820:

- **40 of 88 kinds of control are short.** In Labels and properties 150 of the 213
  controls on the page. The smallest: Link types' order pair, 22 by 14, 1 px apart.
- **Eight tables scroll sideways at 390, not one.** Runtime settings stands 746 px wide
  in 366, My notifications 601 in 334, Label kinds 587 in 366.
- **Two still do not fit at 820.** Runtime settings leaves its Value column about 30 px:
  "configured · never echoed" takes seven lines.
- **The API key field in Preferences is cut at 820**: it ends 24 px past its pane.

## What changes

- **A TABLE THAT DOES NOT FIT BECOMES ROWS** (R1, R2): the name and its verb on the first
  line, then a line for each column with the column's word before the value. One shared
  rule for the eight tables.
- **EVERY CONTROL MEETS THE FLOOR** (R3, R4): the band on what is short, room where two
  bands would meet, a 44 px box only where controls stand in a grid or hold others.
- **THREE SMALL REPAIRS IN THE SAME FILES** (R6): the API key field stays in its pane, the
  Spaces page's disabled pickers get a name, and Server loses its written exception
  from the "no sideways scroll" cell.

With a mouse no control changes. A mouse in a window narrower than the table's own line
(640, or 1023 for three tables) gets the rows too, since the layout follows the width.
No word, colour, font, address or API moves.

## Five lots

| Lot | What | Files |
|---|---|---|
| 1 | the row layout; Server, Template variables, Requirement sources, Milestone sources | 9 |
| 2 | Labels and properties, Defect verification, Detection policy | 9 |
| 3 | Reports, Filter groups, Link types, Spaces, Virtual projects | 9 |
| 4 | Preferences | 6 |
| 5 | Detectors, the id chip, Export and import | 6 |

Lot 1 goes first: lots 2 and 4 use its rule. No two run side by side, since each holds
`touch-floors.e2e.ts`. The change stays open until the last one lands.

## Not here

`fix-filter-chip-touch` stays its own change, Detach's question stays a micro (R7).
Returned with their reasons in `design.md`: the front-cut `spc_` id, Milestones' rename
field, the import preview's narrow last column, a heading order on Detection policy.

## Impact

- Specs: `design-system`, three requirements modified.
- Size: NOT the small class as a whole (A20): 28 components and `base.css`. Each lot is ten files or
  fewer.
- Order: `refine-shell-and-tables` is open. It shares `web/STYLEGUIDE.md` with lot 1, in
  another section, and no component.
- Labels and properties grows by about a third on a phone (5,044 to 6,884 px).
  Milestone sources shrinks (2,491 to 1,791).
