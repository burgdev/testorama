# Fix the run view's clipped filter card: the card rides the popover engine in its own layer, whole inside the viewport and whole under the tap

## Why

ONE FINDING, PRE-EXISTING (P1), in `web/src/components/filter/TorFilter.vue`
and outside the zones of the change whose review found it: the opus UI
review of `fix-group-by-picker-body-inset` (2026-12-09,
`_work/briefs/ui-review-fix-group-by-picker-body-inset.opus.md`, checks 3d
and 4, its finding UI-1; the ledger's entry of the landing queues it as
`fix-run-view-filter-card-clipped`).

UI-1, verbatim: "On the run view's Tests tab at 1440, the filter card
`.torf-pop` (absolute, 207–713) is clipped by its scroller
`.rp-tabpane.rp-tests` (`overflow: auto`, 220–586). The card shows only
220–586: its left 13 px and right 127 px are hidden under the detail pane.
A tap at a row's right end lands on `.ov-card` (the sweep, both themes).
The shot shows the card cut mid-row." The reviewer's fix, verbatim:
"Queue a new change: the run view's filter card goes through the layers
law (a `ui/` popover in the top layer, like the TorPopover cards)
instead of an absolutely positioned child of the tab pane. Pin: at 1440
the card's box equals its visible box (sweep hits the card at its right
edge)."

The cause (design 1), one sentence: the card is an absolute child of the
filter's root inside a scroll container (the tab pane's per-pane scroll
clips both axes), and an in-flow descendant can never paint outside it.
It sits there by the design system's S6b ruling (DESIGN §8.9: the bar's
panels "ride the stack, not the teleport"), which weighed the zone and
the spec reads, not the clip: a pane narrower than the card's 506 px was
always going to cut it, and the run view's browser column is 366 wide at
1440.

## What Changes

- **THE ROUTING.** One `TorPopover` in `manual` mode under the component's
  own open state carries the four page-surface panels (the field picker,
  the value step, the save form, the named card), each the engine's
  `dialog` kind named by its own opener's words, anchored `bottom-start`
  on the filter's root and teleported into the popover's own layer
  container: the card escapes the pane's clip and its hit area is whole
  (design 2). The root is the anchor and no control: it binds the slot's
  `ref` alone; each opener keeps the semantics it has. The card's look
  moves once, ruled: the overlay shadow (the hand-rolled 6 px gap goes with
  its rule and the engine's own 6 px takes its place).
  No `shiftIntoView`: the card keeps its own narrow law, so Law L38's text
  does not move.
- **THE CLOSE AND FOCUS LAWS under the engine** (design 3): the outside
  close is the engine's one listener, and the component's local listener
  and the S6b L4 waiver retire with it; Escape, Back and the route close
  through the stack, as before; the bar keeps today's focus law, ruled
  (a focus move from the card into the bar keeps the card open; a Tab on
  a bar control walks the bar, never into the card but the last
  control's, which enters it, as today); the exit is the engine's fade
  with the content in place through it; a panel opened
  while another is open, or during its exit, takes its place by the
  engine's retake; the focus return is the bar's (the input, the overlay
  open); the three focus landings on open survive the engine's own K2,
  and a switch's landing survives the retake's; the expand shortcut
  works inside the card, as before.
- **The inline variant keeps its place** (the expand dialog's nested bar: in
  flow, riding the dialog's layer; the save form and the named card, absolute over the dialog's body before, join the picker's in-flow law).
- **The pins (design 5):** the journey's measure on the run view at 1440
  and 820, both themes (the card's box against the viewport, its descent
  from no pane, the `elementFromPoint` sweeps at its edges, a real tap at
  a row's right end); the unit cells (the card in its layer, the close
  paths and the bar's kept focus law, the switch and its landing, the
  landings, the expand shortcut); the L4 gate (the listener and the
  waiver gone).
- **The mutants:** the routing dropped (the 1440 cells and the unit's
  layer cell red; at 820 the routing red and the geometry green, stated); the content
  dropped at the close's start; the bar's guard dropped; the reopening
  dropped; the landing re-registered before K2, and the landing left to
  the content's mount after a switch; the content wrapper's shortcut
  binding dropped; the local listener and the waiver record put back.
- **Spec:** TWO MODIFIED blocks (below), each cut from the current main
  spec.
- **Docs:** `web/STYLEGUIDE.md`'s standing-waiver sentence and
  `web/styleguide/TorPopover.md`'s trigger line move with the change.
- **No token, wire, grammar, migration, primitive or engine change.** Not
  breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-query-builder`: ONE requirement, MODIFIED.
  - "One filter component, every surface": the block AS THE MAIN SPEC
    READS IT (the archived `fix-group-by-picker-body-inset` left it;
    byte for byte this change's base) plus one paragraph and five
    scenarios: THE CARD RIDES THE POPOVER ENGINE (through `ui/TorPopover`
    in `manual` mode, the `dialog` kind, anchored on the root, in its own
    layer container, never a child of the surface, so no scroll
    container clips it; whole inside the viewport at 1440 and 820 in both
    themes, every point 1 px inside its edges resolving to the card, a
    real tap at a row's right end landing on that row; no
    `shiftIntoView`; the open, close and focus laws under the engine: the
    landings, the engine's one outside listener with the L4 waiver
    retired, the bar's kept focus law (a move into the bar keeps the
    card open; a Tab on a bar control never enters the card but the last
    control's, which enters it, as today), the fade with the content in
    place, the switch by the retake with its landing
    kept, the return to the input, the keyboard contract's clauses with
    the input for the trigger, the expand shortcut from inside the card;
    the inline variant in flow as before);
    the scenarios "The card lies whole on the run view's Tests tab", "The
    unit tier reads the card in its layer", "The close paths under the
    engine", "A panel takes another's place" and "The card under the
    keyboard contract", each naming its mutant.
- `design-system`: ONE requirement, MODIFIED (found while reading: the
  waiver's reason dies with the routing, design 3).
  - "The ratchet's known lists are empty and the audit-cluster-2 debt is
    closed": the block as the main spec reads it, two spans moved (the
    sentence "S6b's L4 stays the one standing waiver" becomes the
    retirement, with its why; the closeout scenario's line reads no
    waiver on any slice) plus one scenario, "The filter bar's outside
    listener stays retired" (the L4 scan and the closeout cell, with the
    listener and the record put back as the mutants).
- NOT MODIFIED, and why: Law L38 (the card passes no `shiftIntoView`: its
  host list is the same; the engine's room law is unchanged: design 2);
  "The popover keyboard contract" (its text binds every popover already;
  the queued `fix-listbox-hosts-kind` owns its next edit).

## Impact

- **Code (by symbol; five zones, design 7):** Z1
`web/src/components/filter/TorFilter.vue` (the engine mount, the
writable open state, the trigger slot on the root, the close and switch
paths, the content wrapper's surface rules reduced to the engine panel's,
the S6b comment rewritten, `onDocPointerdown` and its L4 marker gone);
Z2 `web/tests/torFilter.spec.ts` and `web/tests/torFilterBlocks.spec.ts`
(the document reads; the unit cells); Z3 `web/tests/journey/` (the
measure, a file of the implementer's choosing); Z4 the waiver's records
(`web/tests/designLaw/known/S6b.json`, the closeout cell of
`web/tests/designSystemLaw.spec.ts`); Z5 `web/STYLEGUIDE.md` and
`web/styleguide/TorPopover.md`. `TorPopover.vue`, `layers.ts`,
`TorFilterPicker.vue`, `TorFilterValueStep.vue`, `TestRunReportView.vue`,
`ds-runs-narrow.e2e.ts`, `designLaw/laws.ts`, `scan.ts`, `brand.css` and
`tokens.css` untouched. - **Pins and mutants (design 5):** eight pins;
the mutants that red them named per pin; the 820 cells' geometry stated.
- **Docs:** two sentences in the styleguide and the styleguide chapter
ride with the change (rule 5); DESIGN §8.9 is the archived change's and
stands as history. - **Found on the way, flagged to the master, NOT
absorbed (design 6):** the picker's dead first-Escape law under the
stack's capture listener; the card's overlap of the grown editing bar
(today's geometry); the block layout's clip in the dashboards' sheets
(closed by this routing, glanced once). - **The order:** no change is
open; the design-system block edited here is the ratchet's, not the
keyboard contract's; tasks 7.2 re-cut both blocks at the landing.

## Deferred

NONE of this change's own. The sibling's queue holds what its review
found beside UI-1 and is not this change's to take: UI-2 (the picker
body's overrun past its card at 390 and 360, 13 px past the edge and 26
past the content box) and UI-3 (the touch contrast axe leaves
unmeasured, to re-read once UI-2 lands), both recorded in the ledger of
the `fix-group-by-picker-body-inset` landing. The queued
`fix-switcher-overflow-tab-trap` owns the engine's next edit and
`fix-listbox-hosts-kind` the keyboard contract's.
