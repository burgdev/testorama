# Proposal: fix-notice-copy-pair-flake

## Why

`main` is red at `7579cd20`, the landing of `fix-batch-queued-small-1224`:
CI's journeys (1/4) failed one cell, `attachment-notice-copy-pair` in
`awesome-trace-opener.e2e.ts`: "failed 390: the notice shows". The notice
was hidden with the class `tor-trace-notice is-refused`.

THE CAUSE is the cell's. One dialog serves every state of the notice, so the
"refused" notice in CI's log is that dialog as the leg before left it. Its
class lacks `is-refused-failed`: the failed state was never applied. The
shell drops a refusal that arrives while the notice is closing, and closing
lasts until the dialog's `close` event is heard. The dialog is already
hidden before that event (up to 21 ms before it, over 80 closes on the lane's box).
The cell waited for "hidden" and then raised the next refusal at once; a runner whose
`close` event comes after that refusal loses it for good.

Ruled out: a locator matching an old notice while the new one was still to
open (the guard dispatches its event before the fetch settles, so the show
has run or been dropped when the cell's `evaluate` returns), and a stuck
notice (after the `close` event the next refusal shows).

## What changes

- The cell AWAITS the close: after "hidden", the notice no longer carries
  `is-closing` (the shell lifts it in the handler that ends closing).
- Each leg asserts its own state's notice by the dialog's class.
- The requirement says when closing ends, and gains one scenario.

## What does NOT change

- The product: no byte of the shell, the vendored viewer, the server or
  `web/src`. No pixel, no interaction, no screen a reader settles on: the
  code review alone is owed (A18). The gap is about a frame after the notice
  leaves the screen; a reader cannot press and be answered inside it.
- The cell's texts, shots and widths, and the other cells.

## The pin

The cell itself, with the dialog's own `close` listeners hearing the event
100 ms late, on two cores: red at `main` 20 of 20 (CI's class, hidden),
green with the cure 20 of 20. Controls: the class assertion kept and the
wait removed reds 3 of 3; the failed leg left unrouted reds on the class.

Unforced, the cell at `main` is 20 of 20 green on the lane's box, and 20 of
20 green under late frames (the page's frame callback and 35 ms timer held
back 100 ms), which does not delay the browser's `close` event.

## Impact

- Spec delta, `web-ui-reports`: MODIFIED "The embedded report never saves an
  error answer as an attachment's file" (one sentence, one scenario).
- Files: `web/tests/journey/awesome-trace-opener.e2e.ts`, this folder.
