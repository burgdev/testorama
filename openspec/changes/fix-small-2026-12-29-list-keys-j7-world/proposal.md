# fix-small-2026-12-29-list-keys-j7-world

## Why

Main's journeys are red on `eac8c172`: CI run 52607579590, job journeys (2/4),
454 passed, 2 failed, both `list-keys.e2e.ts` "Defects grouped: j and k walk
rows only and open a closed group on the way" (1440 and 390): `j` did nothing.

The cause is timing, not the world. The cell Tabs through the filter bar into
the list. `TorFilter` holds its editing state for 160 ms after the focus has
left it, and the Defects keymap yields while it is held, so a `j` pressed
sooner is dropped. The arrows are the list's own and still walk. CI reaches
`j` inside the window; a traced run on the lane's box does not.

The `x and Shift+X` cell presses `x` after the same Tab walk and is exposed
to the same window (8 of 10 red untraced).

## What Changes

- Test only: `list-keys.e2e.ts` waits for the filter bar to rest before the
  letter that follows a Tab walk (`filterAtRest`, two call sites).
- No product change and no behaviour change. One `journey-battery` delta
  states what the cells pin (strict validation requires a delta).
