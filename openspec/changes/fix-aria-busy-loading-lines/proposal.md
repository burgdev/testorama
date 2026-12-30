# Proposal: fix-aria-busy-loading-lines

## Why

The standing requirement "A loading line reads as one sentence" puts every loading line
"on an element with `aria-busy`". `fix-loading-states` swept the lines in its own files.
Its reviews queued the rest, in the ledger's words: "the 28 loading lines outside the
change's files without `aria-busy` (`fix-aria-busy-loading-lines`, one micro)".

The census on `main` `b89e212c` finds 39 such lines in 32 files (design): 29 paragraph
lines of the review's kind and 10 more. That is over the small class's ten files (A20),
so this change is **not small**: this spec stands, nothing is implemented, and the
master lots it.

## What changes

- Each of the 39 lines stands on, or under, an element that carries `aria-busy` while it
  waits, and no longer says busy once its read has answered or failed.
- The requirement says which element, for how long, and what is not a loading line.
- A source-reading pin holds it for every template, so a new bare line reds.

No pixel, copy or interaction changes: no style or script selects these lines by the
attribute.
