# Fix: the touch floors that were returned

## Why

`fix-touch-floors` gave the app its floor for a finger and returned what needed a layout of
its own. `fix-touch-floors-settings` took the first of those. This change takes the rest, as
one batch (A16).

THE HIT-TARGET LAW stands unchanged: "A control keeps its look; the area that takes the tap
grows." Under a coarse pointer a control answers over 44 px of height, and one that shows an
icon alone over 44 px of width too.

Measured on `main` `b89e212c`, five things are wrong beyond the size:

- The defect's Test runs tab does not fit its pane. At 390 the test's name has 0 px on two
  rows of three; at 1024, where the pane is 394 wide, the same. Its tool line is 571 px wide
  in 326. This is so with a mouse too.
- A filter chip holds up to four controls in 24 px. With a cross of 44 px in each, the bar at
  390 shows no condition at all, only "+2".
- A finger cannot drag a condition: the browser takes the gesture for a scroll and cancels it
  after one move. The grip is also invisible until a mouse hovers it.
- The three verbs of a dashboard tile need 132 px side by side; the narrowest tile has 95.
- The rail's collapse toggle answers over 28 by 28 on every wide page. Expanded, nothing
  stands within a square of it; collapsed, the brand, the first crumb, the list and the page's
  first verb each lie within 44 px of it.

## What changes

**1. The dashboards** (absorbs `fix-touch-floors-dashboards`, whole). Every control of the strip, the
board, Manage and the editor answers over 44 px. A tile in the editor shows one verb under a
finger, "Actions for" and its title, whose menu holds Configure, Duplicate and Remove. The
rows of every dropdown menu stand 44 px tall.
Returns: nothing.

**2. Wide touch screens** (absorbs `fix-touch-floors-wide`, whole). From 1024 up, with a finger: the
rail's collapse toggle (expanded, the square; collapsed, a second row in the head, R9), the heads
that sort, the compare picker, the head of the defect page and of its list. The rows of the wide
tables stand 45 px. The sweep found more than the row named: the Defects table's checkboxes and
verbs, the Test cases' quick row, the Projects cards.
Returns to the queue: the alignment of the wide Defects table's Status column with a mouse, and
that table's 970 px in a pane of 804 at 1024; the table widget's heads, which hold no control;
`TestRunTable`'s `groups` branch, which no view draws, to a micro; Settings, Labels and
properties at 1024, 915 px in 804, which this sweep saw.

**3. The defect's Test runs tab and three controls of the page** (absorbs
`fix-touch-floors-defect-runs`, whole). In a pane of 767 px or less a row takes two or more lines and
the name is whole, with a finger and with a mouse alike. The split strip's cross, the
confidence link and the driving defect's link take the band.
Returns: nothing.

**4. The filter chips** (absorbs `fix-filter-chip-touch`, whole). Under a finger a condition's name
and each of its values are the targets, and the crosses inside the chip are not drawn. A
condition is removed in its card, by a new verb. The grips are drawn in the filter's dialog,
where a finger can now drag them.
Returns: nothing. Removing in two taps is a ruling (R6), put to the owner as Q1.

## Lots

| Lot | Section | Files | May run beside |
|---|---|---|---|
| 1 | the boards, read | 10 | 2 |
| 2 | the Test runs tab and the three controls | 7 | 1 |
| 3 | the filter chips | 9 | 6 |
| 4 | the board's editor | 6 | 5 |
| 5 | wide touch screens: the shell and the lists | 10 | 4 |
| 6 | wide touch screens: the defects | 9 | 3 |

The order and the waits between lots are in the design.

## Impact

- Specs: `design-system`, `web-ui-dashboards`, `web-ui-defects`, `web-ui-query-builder`.
- Code: 34 components, two shared sheets, the style guide. No route, field, permission, storage
  format or migration.
- With a mouse nothing moves at 1440. Below that one thing does, on purpose: the Test runs tab
  in a pane of 767 px or less.
- Under a finger a board's filter row stands 44 instead of 32, the Test cases bar 8 taller from
  1024 up, and the mini rail's list 44 lower.
