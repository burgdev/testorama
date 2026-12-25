# Proposal: fix-shield-scroll-lock-release

## Why

`main` is red at `a6d3a33f`, the landing of
`fix-notice-state-keyboard-shield`: CI's journeys (1/4) failed one cell,
`attachment-refused-in-modal` in `awesome-trace-opener.e2e.ts`, at its P30
leg "the scroll lock is released": after the second Escape the body's
`overflow` was still `hidden`.

THE CAUSE is the cell's, not the product's. The vendored attachment modal
releases the scroll lock in an after-paint effect: its overlay leaves the DOM
first, the lock follows after the next frame. The cell waited for the overlay
to be gone and then read the body once. A runner whose frame comes after that
read loses the race; the lock is released all the same, later.

## What changes

- The P30 leg AWAITS the release (`expect.poll` over the same read, the same
  assertion). One statement in one journey file.
- The scenario "The vendored attachment modal stays under the refused notice"
  says that the release follows the modal's removal and is waited for.

## What does NOT change

- The product: no byte of the shell, the vendored viewer, the server or
  `web/src`. No pixel, no interaction, no screen a reader settles on: the
  code review alone is owed (A18).
- The other legs of the cell and the other cells.

## The pin

The cell itself, on a runner whose frames come late (the page's frame
callback and the effect's fallback timer held back by 100 ms, on two cores):
red at `main` 30 of 30 with CI's message, green with the cure 30 of 30.

## Impact

- Spec delta, `web-ui-reports`: MODIFIED "The embedded report never saves an
  error answer as an attachment's file" (the one scenario).
- Files: `web/tests/journey/awesome-trace-opener.e2e.ts`, this folder.
