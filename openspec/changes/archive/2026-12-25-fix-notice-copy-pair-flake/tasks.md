# Tasks: fix-notice-copy-pair-flake

## 1. Reproduce and diagnose

- [x] 1.1 The cell at `main`, 20 runs each: unforced, late frames, the
  `close` event heard late.
- [x] 1.2 The order of the dialog's hide, its `close` event and the guard's
  refusal event.

## 2. The cure

- [x] 2.1 The leg awaits the close and asserts its state's notice; red at
  `main` and green with the cure with the `close` event heard late.
- [x] 2.2 The controls: the wait removed reds; the failed state never raised
  reds.

## 3. The gates

- [x] 3.1 The whole file on a fresh and on a kept world.
- [x] 3.2 ESLint, the token lint, vocabulary, typos,
  `openspec validate --strict`.
