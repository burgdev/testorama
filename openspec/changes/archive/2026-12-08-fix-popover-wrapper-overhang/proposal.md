# Fix the popover wrapper's overhang: a panel open at 390 never widens the page

## Why

THE MASTER'S FINDING, verbatim (the opus landed re-confirmation of
`fix-grouping-control-and-defect-head`,
`_work/briefs/ui-and-spec-reconfirmation-fix-grouping-control-and-defect-head-landed-opus.md`,
O-1, P1; the ledger `f331af12`): "A NEW PROBLEM, C2's CODE, SERIOUS ON
PHONES (seen by the master's own eye,
`~/.tmp-ci/gcd-opus-rv/shots/c2c-t390-cases-add-panned.png`): at 390 and
360 on touch, opening a group-by picker from a right-hand button makes the
PAGE WIDER THAN THE SCREEN: page widths at a 390 viewport: the board's
chip picker 470, Test runs' chip picker 474, Cases' add picker 514, the
registry's add picker 397; desktop fine; the bottom tab bar jumps to about
y 620, a blank band below it, a ghost shadow box at the right edge. THE
CAUSE: C2's nudge in `TorPopover.vue` (`measureShift`, the
`shiftIntoView` prop) moves only the visible card; the WRAPPER stays at
the trigger's left edge and overhangs the page. WHY THE FALLBACK PASSED IT:
its in-viewport check read the screen width after the page was widened. THE
FIX: move or clamp the WRAPPER, not just the card; THE TEST: with the
picker open at 390 the page stays 390 wide (`documentElement.scrollWidth`
equals the viewport width) and the tab bar stays at the bottom. LIVE ON THE
DEMO the owner uses from the phone: FIRST IN THE QUEUE:
`fix-popover-wrapper-overhang` (its spec lane OPENED: the popover
primitive's requirement MODIFIED, cut from the current main spec text)."

It is LIVE: the demo the owner opens from the phone widens on every
grouping picker. This is the fix-forward on C2 (`improve-dashboards-2`,
`327c2136`, archived `2026-12-08-improve-dashboards-2`): ONE mechanism in
the engine, the pin the gates lacked, one doc line.

## What Changes

- **The shift lands on the wrapper.** `TorPopover.vue`'s `measureShift`
  keeps its read and its arithmetic (improve-dashboards-2's fix rounds 2
  and 3); its WRITE moves from the card (`.tor-pop`, `panelStyle`'s
  `translate`) to the follower wrapper that positions the card
  (`.v-binder-follower-content`), as the individual `translate` property,
  never `transform`; the card carries no translate of its own. The
  wrapper's box then lies where the card paints, and the document's width
  follows it (design 1, 2).
- **The page's width is a pin.** `samplePopoverFrames` reads per frame the
  document's width and the wrapper's box and `translate`; a journey opens
  every `shiftIntoView` host at 390 touch (and two at 360) and reads
  `document.documentElement.scrollWidth` against the CONTEXT's viewport
  width, with `BottomBar`'s rest box; a page scroll under an open panel
  keeps the wrapper inside (design 4, 6).
- **The unit describe follows the write.** The `shiftIntoView` pins read
  the wrapper's `translate` and the card's empty one; two new mutants red:
  the landed shape and the shift on both (design 6).
- **One doc line.** `web/styleguide/TorPopover.md`'s `shiftIntoView` row:
  the wrapper takes the translate, the card rides it, the page never
  widens (design 7).
- **No token, wire, grammar, migration, host-markup or `layers.ts`
  change.** Not breaking. `TorGroupByPicker.vue`, `TorGroupLevels.vue`,
  the dashboards' two hosts, `RegistryLane.vue`, `CasesView.vue` and
  `TestRunsView.vue` need no edit: the engine reaches them.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `design-system`: MODIFIED requirement "Law L38, one popover engine" (the
  main spec's block at `f331af12` byte-exact plus one paragraph and one
  scenario: THE ENGINE OWNS ITS ROOM — a panel renders inside the wrapper
  its follower places and the WRAPPER's box stays inside the viewport,
  since the document's width follows it; where a panel carries
  `shiftIntoView` the shift `measureShift` reads lands on the wrapper, as
  `translate` and never `transform`, in the frame the first placed box is
  read, the panel carrying none of its own, the wrapper outliving the panel
  (the follower keeps it mounted once shown) and the shift cleared from it
  when the panel unmounts and only then; with a panel open the page SHALL
  NOT grow wider than its viewport, `document.documentElement.scrollWidth`
  equal to the viewport's width read from the context, never
  `window.innerWidth`; the scenario "An open panel never widens the page"
  covers every host that carries `shiftIntoView` at the phone tiers (the
  board editor's settings row has none: the builder is hidden at 640 or
  less, design 1) — a chip's picker on the board's filter bar and on the
  Test runs list, the add-level picker on the Cases list and on the
  Defects registry — at 390, and at 360 on the board bar and Cases, with
  the document, the wrapper, the panel and `BottomBar` in every frame).
  MODIFIED, not ADDED: the engine's own requirement is the home (the
  master's ruling). C2's "A shifted card paints in place" is NOT modified:
  it states the card's frames and timing, which the wrapper's shift
  preserves (design 3; recorded for the review).

## Impact

- **Code (by symbol; four zones, design 5):** Z1 `web/src/components/ui/TorPopover.vue`
  (`measureShift`, `panelStyle`, the `shiftIntoView` doc comment); Z2
  `web/styleguide/TorPopover.md` (the `shiftIntoView` row); Z3
  `web/tests/ui/TorPopover.spec.ts` (the `shiftIntoView` describe); Z4
  `web/tests/journey/` (`helpers.ts`: `PopoverFrame`,
  `samplePopoverFrames`; the legs in `dashboards.e2e.ts`,
  `ds-runs-filter.e2e.ts`, `ds-cases-grouping.e2e.ts` and
  `ds-defects-look.e2e.ts`). `layers.ts`, `TorGroupByPicker.vue`,
  `TorGroupLevels.vue`, every host view, `base.css` and `DESIGN.md`
  untouched.
- **Pins and mutants (design 6):** six pins; the mutants that red them
  named per pin (the landed shape, the shift on both, the translate
  dropped, the reset moved to the close, the reset dropped, the shift
  written as `transform`, the helper's read left on the card).
- **Docs:** `web/styleguide/TorPopover.md` rides the change (design 7).
- **The order:** none. No in-flight change touches Z1 to Z4 (the axis-mark
  change names `web/src/lib/dashboardCharts.ts`, its chart specs and
  `tests/visual/keyViews.vis.ts`; read at `f331af12`). FIRST IN THE QUEUE
  (the ledger `f331af12`).

## Deferred

(None. The re-confirmation harness under `~/.tmp-ci/gcd-opus-rv/` is the
lane's own, not in the tree; the repo's journeys take the pin.)
