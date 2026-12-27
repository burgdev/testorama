## Why

The owner's rule: "a red main takes only its cure".

`main` at `9321af34` is red (CI runs 52171931307 at `5def99aa` and
52175483772): `web-performance.e2e.ts` "the flat list windows the same way
and walks its own rows" reads a 573 px gap at half the way.

The cell's own order is the cause. Picking Flat closes the grouping menu,
and after its 120 ms exit the menu hands focus back to its button, which
brings the button into view. The cell scrolled without waiting for that. A
return that lands after the scroll takes the pane back to the top while the
window still stands at the middle, and a read in that moment finds no row.
The sibling cell "rows a live wave adds above the flat list's window do not
move the reader" already waits for the return.

Staged (the menu's real exit timer held, then released after the scroll),
the unchanged cell reds five times of five at 574 px.

## What Changes

Test only; no product file changes. The cell waits for the grouping button
to hold the focus before its first scroll. What it asserts is unchanged: the
rows cover the scrollport within 1 px at each place, and the mounted rows
stay under the bound.

The mutant that reds it: the wait taken out, with the menu's exit timer held
until after the first scroll.
