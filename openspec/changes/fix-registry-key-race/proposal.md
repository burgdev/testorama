# fix-registry-key-race

## Why

The owner's standing words: a reader's quick j/k/x must not be dropped.

The registry's keymap yields while an overlay is open, and it counts the
filter bar's editing state as one. `TorFilter` holds that state for 160 ms
after the focus has left it (`scheduleCollapse`: the pointer gap of a
browser that does not focus a button on click, and the +N overlay's
collapse). So a reader who leaves the bar (Escape in its input, a tap
elsewhere) and presses `j` at once loses the key: nothing moves, nothing
says why. The record is fix-small-2026-12-29-list-keys-j7-world (its
review's queue line Q1): that change cured its cells by waiting for the bar
to rest, and named this product cure.

The guard means "the filter has the keys", and in the grace it no longer
does: the focus is on the page, where `j` is live by design.

## What Changes

- `TorFilter` publishes a second, instant fact beside the lingering
  `editing`: the store's `hasKeys` (the focus in the bar, or one of its
  panels or its expand dialog open). It drops the moment the focus leaves.
- `RegistryLane` `overlayOpen` reads `hasKeys`, never the grace.
- The 160 ms window stays where it has a job: `TorFilter`'s own editing
  state (the pointer gap, the +N overlay's last fit) and Test runs' live
  rows, which keep pausing on `editing`.
- One `web-ui-defects` delta (ADDED) states the law; the `journey-battery`
  requirement the record added is MODIFIED to say why its cells still wait
  (the journey's discipline, no longer the product's need).
- No template, style or copy changes (the diff under `web/src` is script
  only, and no template reads the new fact): every screen the product
  renders is the base's. The change moves an interaction (A18, "or an
  interaction"): inside the race the screen a reader settles on becomes
  the walk's own focused-row screen, the one the base reaches by the same
  key once the bar has rested.

The SMALL class (A20): one lane wrote this spec and implemented it; test
files counted, the change is six files outside `openspec/`, no migration,
no route, field, permission or storage change, no security surface, no new
screen or control.
