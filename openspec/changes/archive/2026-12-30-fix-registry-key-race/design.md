# Design: fix-registry-key-race

## The mechanism

`TorFilter` has one editing state, `editing` = `inputFocused || popKind
!== null || dialogOpen`. `inputFocused` is set at the root's focusin and
cleared 160 ms after a focusout (`scheduleCollapse`), a grace that keeps
the overlay up through a pointer press the browser does not focus and
gives the +N its last fit. `watch(editing)` copies it to the shared
`filterEdit` store; `RegistryLane` `overlayOpen` read `filterEdit.editing`,
and `installDefectsKeys` gates `j`, `k`, `x`, `X` and the rest on it.

## The cure

The store carries two facts (`useFilterEditStore`):

- `editing`, as before, with its grace: Test runs' `liveActive` reads it.
- `hasKeys`: `rootFocused || popKind !== null || dialogOpen`, where
  `rootFocused` is set at the root's focusin and cleared at the focusout
  that leaves the root (the destination outside it, or none). The same
  formula, with the instant focus fact in place of the lingering one.

`RegistryLane` `overlayOpen` reads `hasKeys`. `escAvailable`'s comment
names the same fact (the filter editor owns its own Esc: unchanged).

## Why this shape

- The 160 ms stays where it has a job and moves no pixel: `editing` still
  drives the overlay (`fit`, `gripsOn`, the `editing` class) on its own
  clock. The keys get their own, instant fact.
- A store fact, not a method on the bar: the store is the established
  channel between the bar and its surfaces (RegistryLane's header), and a
  unit pin sets it directly.
- Chromium fires `focusout` (no destination) when the focused control
  leaves the DOM too (measured: a removed button, a blurred input), so the
  instant fact cannot strand on a removed chip.
- The design basis: add-design-system's ruling that a state with no rung
  must not claim Esc ("The Esc gate MIRRORS the ladder": the filter EDITING
  overlay no longer claims the press) is the same law for the letters;
  `keymap.ts`'s overlay guard ("while one is [open], the map yields") names
  overlays the reader can see and use, and a bar whose focus is gone is
  not one.

## Acceptance

- Journey (`list-keys.e2e.ts`, J7 at 1440 and 390): "Defects flat: Escape
  in the filter, then j at once, moves the walk". It pins: `/` focuses the
  filter, Escape, then `j` with no wait between the two presses lands the
  walk on the row after the cursor's. At the tip green 20 of 20
  (`--repeat-each=10`, untraced); at the base (the lane reading
  `filterEdit.editing` again) red 20 of 20 (`Received: null`). The file
  whole at the tip: 43 passed, 3 skipped (the evidence cells).
- Unit, the publishing end (`torFilter.spec.ts`): at the focusout `hasKeys`
  is false at once while `editing` stays true, and rests after 200 ms; an
  open panel keeps `hasKeys` with the focus in its DOM, outside the root.
- Unit, the reading end (`defectsRegistryFilter.spec.ts`, the view
  mounted): in the grace `overlayOpen()` is false, and a `j` heard by the
  window lands on the row after the cursor's.
- The mutants: M1, the lane reads `filterEdit.editing` (the old
  `overlayOpen` reading): the journey cell and the mounted pin red. M2, the
  bar publishes `editing` as `hasKeys`: both unit pins red. M3, `hasKeys`
  is the focus alone: the panel half of the torFilter pin reds.
- `filterAtRest` (the record's cure) stays in its two cells and passes.
- The type check: `dev web types`, green (full check, no cache).

## The residual the cure leaves (named, queued)

A panel of the bar that is CLOSING keeps `popKind` until the popover
engine reports the close, at the END of its 120 ms exit fade
(`TorPopover` `EXIT_MS`: the content clears with the report, never at the
fade's start). On that road (a tap outside an open panel) the letters
still yield for 120 ms after the focus left. Before this change the same
road yielded for the 160 ms grace, or for the fade and then the grace
(280 ms) when the focus sat in the panel: the cure shortens that road; it
does not close it. The law holds by its own definition (a panel that can
still be re-taken is open). The cure for this road is its own change (a
keys' fact that follows the focus into the panel, or the engine's closing
state): queued, not this change's.
