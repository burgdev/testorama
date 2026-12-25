# Design: fix-shield-scroll-lock-release

## 1. Who holds the lock

ONE OWNER: the vendored viewer's attachment modal. An effect keyed on its open
state writes the body's `overflow` (`hidden` while open, empty otherwise). The
shell's notice takes no lock and writes no body style: it is a platform modal
dialog. The effect is Preact's `useEffect`: it is flushed after the next
painted frame (with a 35 ms fallback timer), then one task later. The removal
of the overlay is the commit itself.

## 2. The event order, measured

Lane instrumentation in the page, eight unthrottled runs, times from the
second Escape's keydown:

| the event | when |
|---|---|
| keydown Escape, the notice's dialog already closed | 0 ms |
| the overlay removed | 1 to 3 ms |
| the body's `overflow` emptied | 2 to 18 ms |
| the cell's one read | 19 to 53 ms |

The read came as little as 4 ms after the release.

## 3. What it is not

- The shield does not swallow the key: CI passed the leg before (the overlay
  has count 0), so the modal heard the second Escape and closed; the notice's
  dialog was closed at that press.
- No two owners: the notice has no lock to release.
- Not the fade: the press comes after the notice is hidden and 150 ms more,
  and a key the shield stopped would leave the overlay mounted.

## 4. The cure, and why it is test mechanics

The cell polls the same read for the same assertion. A reader cannot tell a
lock released in the frame after the modal left from one released with it, and
the timing is the vendored viewer's own on every close of its modal, notice or
none; the vendored bytes are not ours to change. The journey law "A journey
waits on a stable fact" already asks for this: the fact is the released lock,
the overlay's removal is another fact.

The poll is not vacuous: with the lock held for good the cell reds on the same
message.

## 5. The reproduction

CPU throttling through CDP (rate 6, two cores, 24 runs) and busy loops
sharing the two cores (rate 4, 8 runs) stayed green: they slow the reader of
the page along with the page. What reds is a late frame alone: the page's
`requestAnimationFrame` callback and the 35 ms fallback timer held back by
100 ms. That delay is larger than a healthy runner's; it makes the race's
losing side certain. It lives in a lane's copy of the journey helpers, not in
the tree.
