# Tasks: fix-shield-scroll-lock-release

## 1. Reproduce and diagnose

- [x] 1.1 The cell at `main`, repeated: unthrottled, throttled, late frames.
- [x] 1.2 The event order around the second Escape (design §2).

## 2. The cure

- [x] 2.1 The P30 leg awaits the release; red at `main` and green with the
  cure under late frames, 30 runs each.
- [x] 2.2 The negative control: with the lock held for good the cell reds.

## 3. The gates

- [x] 3.1 The whole file on a fresh and on a kept world.
- [x] 3.2 The law specs, the token lint, ESLint, vocabulary, typos,
  `openspec validate --strict`.
