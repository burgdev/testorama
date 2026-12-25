# Simplify the filter field, and keep its picker inside the screen

## Why

The filter field is on every list, and on a phone it is the control that
breaks most visibly. Measured at `main` `14bdbdf5` in a browser (design, "The
measured state"):

- The field picker paints 26 px past its card at 390 and at 360, on every
  surface. The type column ("text", "enum") hangs outside the frame.
- Focusing an empty field makes it jump from 32 to 60 px, before the reader
  has typed anything. At 360 it reaches 80 px on two surfaces.
- A filter the server cannot read offers only "Retry", which returns the same
  refusal. If the filter was typed over a loaded list, the old rows stay under
  a header that calls them "matching".
- Save, Expand and Help stand beside the field at all times, also when there
  is nothing to save. On a phone they take over a third of the row, so a
  single condition hides behind "+1".

## What Changes

1. **The picker stays inside its card** at every width. The cure is in the
   picker, once, for every surface.
2. **Focus costs no height.** An empty field is 32 px at rest and focused. It
   grows only by lines that conditions fill, in place.
3. **A refused filter says so and offers Edit filter and Clear filter**, on
   Test runs and Test cases as one state, on Defects in its inline line. The
   lists stop showing the previous filter's rows and counts under it.
4. **Save and Expand appear when there is a filter.** Help moves into the
   picker's foot as "Filter syntax".
5. **The words fit**: the cases placeholder is short enough to read whole, no
   cut placeholder stands beside a condition, and the input keeps one
   accessible name.

## What does not change

- The filter language, the server, the API and the address's `?filter=` and
  `?saved=`.
- The picker's two panes, its keyboard walk up to the new last stop, its
  search, its value step and the Saved pane.
- The card's own narrow width law and its place under the field.
- Retry, the kept rows and the "could not refresh" note for every failure that
  is not a refused filter.
- Defects' refusal stays inline, as its requirement says.

## Capabilities

- `web-ui-query-builder`: MODIFIED "One filter component, every surface" (the
  help verb is the picker's last tab stop; the card alone reads the viewport);
  five ADDED requirements.
- `web-ui-shell`: MODIFIED "One shared not-found / error state for resources"
  (the refused filter's exception to Retry); one ADDED requirement.
- `web-ui-defects`: MODIFIED "The registry's filter bar is three one-line rows"
  (the search row is taller while the refusal line stands in it).
- `design-system`: MODIFIED "The coarse-pointer floor reaches the named sites"
  (which of the bar's icons exist, and when); two ADDED requirements.

## Impact

Eight product files, their docs and their pins; no new component, dependency,
route or migration. The zone and the reason it stays one change are in the
design. Filter bars are on many screens, so key-view baselines that show the
three icons will move; they are read and retaken at the landing.
