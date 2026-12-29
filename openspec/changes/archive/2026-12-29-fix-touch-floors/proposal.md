# Proposal: fix-touch-floors

## Why

THE OWNER'S ORDER (2026-12-25, verbatim): "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern."

The review's finding UX32, "Controls under the 44 px floor on a phone", and the
controls later reviews named. The master's ruling: the 44 px law is a HIT-TARGET
law, never a box law. A control keeps its look; the area that takes the tap grows.

Seen on `main` `e5f32288` at 390 and 820 with touch on, over 80 views, their menus
and their dialogs, each control swept with `elementFromPoint`:

- **156 of 333 kinds of control are short.** The review's table named about 30.
- **On every page:** the theme switch 30 by 30, the account chip 32 by 28, the
  dialog's Cancel and Create 28 tall, its cross 28 by 28, every Retry 34, every
  copy icon 24 by 24.
- **Named since:** Detach 34 by 24, History's "×2" 20 tall, the sort menus'
  direction pair 35 and 31.
- **The house class is not enough alone.** With the band put on every short
  control, 41 kinds reach the floor and 77 do not: a box clips it, or a neighbour
  covers it. In dense rows the band takes taps that land on the neighbour's own
  paint: up to 23 of 25 points of a "Move up" in Settings, Links.

## What changes

- **THE SHARED CONTROLS CARRY THE FLOOR** (R4, R5): the button family, the copy
  icon, Retry, the dialog's cross, the page head's "?". Fixed once, in the primitive.
- **A BAND NEVER TAKES A NEIGHBOUR'S TAP** (R3): where two would meet, a coarse
  pointer gets more room between them. A new cell proves it.
- **THE SHELL** (R6): the rail, the top bar's two icons, the section crumb.
- **ROWS ARE THEIR OWN TARGET** (R7): a list row stands 44 px under a finger.
- **THE SORT MENUS** (R8): the direction pair becomes a menu choice, 44 px tall, and
  Test runs' menu gets the arrow keys. This absorbs the queued `fix-sort-menus-a11y`.
- **THE VIEWS** (R10): the rest of UX32, in lots 2 and 3.

Nothing changes with a mouse, except R8's roles and keys. No colour,
font, word, address or API moves.

## Three lots, and what is returned

Each lot lands alone; the change stays open until the last one.

| Lot | What | Product files |
|---|---|---|
| 1 | the shared controls, the shell, every control named since | 21 |
| 2 | the report, the result view, compare | 20 |
| 3 | Milestones, the test case, a defect, the lists' heads, two strips | 24 |

Returned to the queue with their sizes (`design.md`, "Returned"): the Settings
forms, the dashboards' editor and tabs, the filter field's chips.

## Impact

- Specs: `design-system` (1 modified, 2 added), `web-ui-shell` (2 added).
- Order: lot 1 after `refine-control-look` and lot 1b of `improve-web-performance`
  (`base.css`, `App.vue`); lot 2 also after whichever of its lots holds
  `TestRunReportView.vue`. `fix-attachment-viewer-ux` has landed.
- Size: NOT the small class (A20). It meets the second half (no migration, route,
  field, permission or format change, no new screen or control) and fails the
  count: lot 1 alone is 29 files with its tests, against ten.
- Review: the full UI form (A18): rows and gaps move under a finger.
