# Design: fix-popover-wrapper-overhang

Basis: the master's finding (the opus landed re-confirmation of
`fix-grouping-control-and-defect-head`, O-1, P1; the ledger `f331af12`),
read against HEAD `f331af12`: `TorPopover.vue` (`measureShift`,
`panelStyle`, `shiftIntoView`, the `v-placement` wait), `TorGroupByPicker.vue`
(the one `shift-into-view` host), `layers.ts` (`makeContainer`: a
popover's layer container is a `position: relative` no-flow box on
`body`), vueuc 0.4.66 (`binder/src/Follower.js`, `syncPosition`;
`get-placement-style.js`, `internalShift`), naive-ui 2.45.3
(`popover/src/PopoverBody.mjs`: the follower's wiring), and the pins
(`tests/ui/TorPopover.spec.ts`, the `shiftIntoView` describe;
`tests/journey/helpers.ts`, `PopoverFrame` and `samplePopoverFrames`;
`dashboards.e2e.ts` and `ds-runs-filter.e2e.ts`, the F3 legs;
`ds-milestones-list.e2e.ts`, `assertNoSidewaysScroll`). THE MASTER'S
WORDS, verbatim: "THE FIX: move or clamp the WRAPPER, not just the card;
THE TEST: with the picker open at 390 the page stays 390 wide
(`documentElement.scrollWidth` equals the viewport width) and the tab bar
stays at the bottom." The home, the master's ruling: the popover
primitive's own requirement, MODIFIED, cut from the current main spec.

## 1. The cause: the card moves, its wrapper stays

THE CHAIN. `TorGroupByPicker` is the one host passing `shift-into-view`
(`TorPopover` with `placement="bottom-start"` and `:width="480"`);
`TorGroupLevels` mounts it under every chip's pick button and under its add
button, so it rides the board's filter bar, the builder's settings row, the
Test runs list, the Defects registry and the Cases list. No other host
passes the prop (read over `web/src`).

THE BUILDER'S ROW IS NO CELL. The builder's settings row has no panel in
the scenario: the builder does not exist at the phone tiers
(`DashboardBoardView`'s `/edit` entry gate lands a compact viewport, 640
or less, on the view — the owner's ruling D4, "Hidden"), so its group-by
never opens at 390 or 360; the four panels the scenario names are every
one that can.

THE WRAPPER. `NPopover` places its content through vueuc's `Follower`: a
`.v-binder-follower-container` teleported to the layer's own container
(`teleportTarget`; `layers.ts` appends it to `body` as a `position:
relative` no-flow box) holding THE WRAPPER, `.v-binder-follower-content`,
`position: absolute`. vueuc places the wrapper by writing
`follower.style.transform = translateX(left) translateY(top) ...` in
`syncPosition`: at mount, and again on every scroll of the trigger's scroll
ancestors (`Binder.addScrollListener`), every resize (the height-only
reposition `onViewportResize` dispatches one) and every placement change.
The card (`.tor-pop`) is the wrapper's only child and fills it in x: 374
wide at 390 (`min(480px, calc(100vw - 16px))`).

THE NUDGE. `measureShift` waits for a placed box (the card's width and the
wrapper's `v-placement` attribute), reads the card's box, corrects the
enter scale from the element's own width, brings the right edge to the
8px gutter and lifts the left edge after; `panelStyle` binds the result as
the individual `translate` property on THE CARD. At 390 on the board's bar
the wrapper's box is [96, 470] and the card's paint [8, 382].

THE OVERHANG. The document's scrollable overflow takes the wrapper's
POST-transform box: the wrapper's layout place is x 0 (a pre-transform box
of [0, 374] could never read 470; the page did). The wrapper's box stays at
the trigger's left edge, so the document is 470 wide with the panel open.
On a phone the LAYOUT viewport grows to the content (`innerWidth` 470 while
the visual viewport stays 390): the shell grid lays out against the wider
viewport, `BottomBar` (`.shell-bottombar`, the grid's `bottombar` row)
lifts to about y 620 with a blank band under it. The finding's measures at
390: the board 470, Test runs 474, Cases 514, the registry 397; 440 on the
board at 360; 1440 clean (there the wrapper equals the card).

WHY vueuc GIVES NO ROOM ITSELF. At the touch tiers every one of these
triggers sits in the left of the viewport, and vueuc keeps `bottom-start`
with no horizontal give: its own `internalShift` is not wired by
`NPopover`'s body (`PopoverBody.mjs` wires `flip`, `placement`, `overlap`
and `width` to `VFollower`, never `internalShift`), and its geometry is
the target's edge, not the viewport's gutter.

## 2. The fix: the shift lands on the wrapper

THE WRITE MOVES; THE READ STAYS. `measureShift` keeps everything
improve-dashboards-2's fix rounds 2 and 3 gave it: the wait for a placed box,
the scale correction, the right edge to the gutter first and the left edge
lifted after, the read in the frame's callback before that frame paints. Its
result lands on THE WRAPPER — the same `.v-binder-follower-content` element
the wait already reads — as the individual `translate` property (`<shift>px
0`), written in that same callback. The measure reads the UN-shifted place:
for the read the wrapper is PARKED (`translate: -10000px 0`, the offset added
back to the box), so a re-measure (the open and the mount watchers both call
`measureShift`) never derives a shift from a box the shift itself has moved,
and no layout ever runs with the wrapper at its trigger's edge (a phone's
layout viewport grows with the page and shrinks back late). The read runs at
the microtask after the wrapper gains `v-placement` (a MutationObserver),
ahead of any layout and before that frame paints; the frame loop stays as the
fallback. `panelStyle` carries the card's width alone: the card carries no
`translate` of its own. The card's box is then the wrapper's, and the
document's width follows a box that lies inside the viewport.

THE READ IS PARKED. The placed wrapper sits at the trigger's edge, and ANY
layout with it there (the read's own forced layout included) widens the
document; on a phone the layout viewport grows with it and shrinks back only
about 200 ms later. So the read parks the wrapper at `translate: -10000px 0`
(negative overflow never scrolls), reads the card's box, adds the 10000 back
(rounded to a hundredth) so the read stays the UN-shifted place, and writes
the shift in the same synchronous callback: no paint falls between, the card
never paints parked or unshifted. The re-measure derives from the parked read
for the same reason (it never reads a box the shift moved).

THE READ RUNS AT THE PLACEMENT'S MICROTASK. A `MutationObserver` on the
wrapper's `v-placement` attribute runs the read the moment vueuc places it (a
microtask, ahead of any layout); if the attribute is already set it reads at
once. The `requestAnimationFrame` loop stays as the fallback (bounded about
0.5 s; a repeat read is idempotent). The observer disconnects on firing, on a
re-measure and when the component unmounts. Without it the page reads wider
than the viewport for the frames between placement and the first frame
callback (P4 red on every cell).

WHY `translate`, NEVER `transform`. vueuc owns the wrapper's `transform`:
every `syncPosition` rewrites it. A `transform` write would be undone by
the next sync (a scroll under the open panel, the keyboard's height-only
reposition, a resize) and the wrapper would snap back to its trigger's
edge: the page widening mid-open, after the pins had passed it.
`translate` composes with `transform` (the individual properties apply
before it; both are pure translations here) and vueuc never touches it.
The house has relied on the property since C2 (the card's shift).

THE TIMING HOLDS, AND C2's LAW WITH IT. `A shifted card paints in place`
states the card's frames: the first frame with width shifted and inside,
every painted frame inside, every closing frame shifted. The card rides
the wrapper, so each holds by the wrapper's shift: the first placed frame
carries it (the write is in the reading callback, before the paint), and
through the exit fade the wrapper stays mounted (`:show="open || closing"`)
with its shift. The wrapper OUTLIVES the panel: vueuc's LazyTeleport keeps
it mounted once shown (vooks' useFalseUntilTruthy) and PopoverBody unmounts
only the content, so the reset on the card's unmount clears the wrapper's
translate explicitly, holding the wrapper element (the card's closest() is
gone by then). The reset watcher on `panelEl` stays and is load-bearing:
its unmount branch clears the held wrapper's translate.

THE COUPLING, NAMED. `.v-binder-follower-content` is vueuc's class.
`measureShift` already couples to it for `v-placement`; the coupling stays
in that one function. No other source file names the class; the pins name it
only to read the wrapper as `.tor-pop`'s ancestor.

## 3. Not taken (with the why)

- **Clamping the panel's width to the room right of the trigger.** 242 wide
  on Cases (its add at x 140) against C2's 374 with every row whole; the
  gallery, the star and "No grouping, One flat list, no groups" would
  re-wrap. Rejected.
- **`max-width` on the wrapper.** vueuc writes `style.width` and
  `style.minWidth` at every sync; a cap shrinks the panel as above.
  Rejected.
- **`overflow: hidden` or `clip` on the layer container** (`layers.ts`,
  `makeContainer`). Every layer's legitimate overflow would clip (a Naive
  select's menu riding the container, a sheet's overscroll), and the file
  is S-N's zone. The engine's room is the engine's to keep. Rejected.
- **`left` or `top` on the wrapper.** vueuc's, through `transform`.
  Rejected.
- **vueuc's `internalShift`.** Not exposed through `NPopover` (design 1);
  its edge is the target's, not the gutter's. Rejected.
- **The shift on both the wrapper and the card.** The card would move
  twice (184 px at 390 on the board bar). Rejected; P1 reds it.
- **Modifying `A shifted card paints in place`.** Not needed (design 2):
  it speaks of the card's box and frames, which the wrapper's shift
  preserves, and its journeys read `translate` through
  `samplePopoverFrames`, whose read moves to the wrapper (task 4.1) while
  their assertions stay as written; and its "the shift dropping only when
  the panel unmounts" holds by the load-bearing `panelEl` reset (design 2),
  the wrapper outliving the card. RECORDED for the spec review: should it
  want "the card carries the shift" to read "the wrapper's shift carries
  the card", that is a fold in that block, named as such.

## 4. Why the gates passed it; the gates now

- **The re-confirmation harness** (the lane's own, `~/.tmp-ci/gcd-opus-rv/`)
  compared the card's right edge with `window.innerWidth` AFTER the open:
  382 inside 470 passed on the page the open had widened.
- **The repo's journeys** compare the card's right edge with the context's
  390 (`right <= 390.5` in the F3 legs of `dashboards.e2e.ts` and
  `ds-runs-filter.e2e.ts`), which the card's own translate satisfied; none
  read the document's width with a panel open. The precedent is
  `ds-milestones-list.e2e.ts`'s `assertNoSidewaysScroll`:
  `documentElement.scrollWidth <= page.viewportSize().width`.
- **Now.** The viewport's width is read from the CONTEXT
  (`page.viewportSize().width`), never `window.innerWidth`, which grows
  with the page. `samplePopoverFrames` grows each `PopoverFrame` with
  `docWidth` (`document.documentElement.scrollWidth`), `vw`
  (`document.documentElement.clientWidth`) and the wrapper's `left`,
  `right` and `translate`; its `translate` field reads the WRAPPER's
  (`.tor-pop`'s `.v-binder-follower-content` ancestor), so the F3 legs'
  `not.toBe('')` keep their meaning unedited. The read and the document
  are sampled in one frame's callback: a frame that widens the page cannot
  hide between reads.

## 5. Zones and the landing order

Four zones. Z1 `web/src/components/ui/TorPopover.vue` (S-N's `ui/` bucket;
`layers.ts`, the same bucket, is untouched: design 3). Z2
`web/styleguide/TorPopover.md`. Z3 `web/tests/ui/TorPopover.spec.ts`. Z4
`web/tests/journey/`: `helpers.ts` and the legs in `dashboards.e2e.ts`,
`ds-runs-filter.e2e.ts`, `ds-cases-grouping.e2e.ts` and
`ds-defects-look.e2e.ts`. Shared files have one owner: the change's. No
in-flight change touches Z1 to Z4 (the axis-mark change names
`web/src/lib/dashboardCharts.ts`, its chart specs and
`tests/visual/keyViews.vis.ts`; read at `f331af12`). The order: FIRST IN
THE QUEUE (the ledger).

## 6. Pins and the mutants that red them

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| P1 | unit, `tests/ui/TorPopover.spec.ts`, the `shiftIntoView` describe | the WRAPPER's `translate` reads `-92px 0` for the card stubbed [100, 474] on a 390 room; `28px 0` for the left-edge case [-20, 354]; `-92px 0` under the 0.98 scale with `offsetWidth` 374; and the card's own `translate` reads `''` in each | the landed shape (the shift on the card): the wrapper reads `''`; the shift on both: the card reads `-92px 0` |
| P2 | unit | without the prop neither the wrapper nor the card shifts | the translate dropped (the standing mutant) |
| P3 | unit | the wrapper's shift is kept through the exit fade (the v-model close, the picker's own Esc path); a fresh open's wrapper reads `''`; after the unmount the (persisting) wrapper reads `''` | the reset moved to the close (the shift dropped at the fade's start): the closing wrapper reads `''`; the reset dropped (the shift left on the wrapper): the wrapper reads the old shift after the unmount |
| P4 | journey, 390 touch (the finding's four cells); 360 on the board bar and Cases | the spec's scenario: in every frame with a width `docWidth <= page.viewportSize().width`; the wrapper's box inside at the gutter with the card's box inside it; the wrapper's `translate` set and the card's `''`; every closing frame alike; `BottomBar`'s box equals its rest box (read before the open: its bottom edge at the viewport's bottom) | the landed shape: `docWidth` 470 (board), 474 (Test runs), 514 (Cases), 397 (registry) |
| P5 | journey, Test runs at 390 (a page that scrolls) | with the panel open, a page scroll (the trigger's scroller moves): the wrapper stays inside and `docWidth` stays 390 | the shift written as `transform`: vueuc's scroll sync rewrites it; the wrapper back at its trigger's edge, `docWidth` 474 |
| P6 | journey, the F3 legs of `dashboards.e2e.ts` and `ds-runs-filter.e2e.ts`, unedited | green through the helper's moved read | the helper's `translate` left on the card: both legs red on their first frame's `translate` |

A9: the mutants run on the shared caches and are logged, each restored.
A4: the mechanics are the implementer's; seven hazards to honour. (1) The
reference is `page.viewportSize().width`, never `innerWidth`. (2) The
unit's `stubBox` stays on the CARD: `measureShift` reads the card's box and
writes the wrapper's. (3) The wrapper exists under jsdom (vueuc renders it
through its `LazyTeleport`; the `v-placement` wait already depends on it);
the pins read it as `card.closest('.v-binder-follower-content')`, and
P3's after-unmount leg holds the wrapper's element before the close (the
card's `closest()` is gone once it unmounts). (4)
`isMobile: true` is the context whose LAYOUT viewport widens (`innerWidth`
grows with the page); a `hasTouch`-only context still overflows
`scrollWidth`: the pin reads `scrollWidth` in both, and the 390 cells run
`isMobile` as the finding's did. (5) The registry's add at 360 is the
compact glyph: every open is by testid (`${testid}-${i}` for a chip's
pick, `${testid}-add`, the panel `${testid}-...-popover` inside the
`.tor-pop` card), never by text. (6) `BottomBar`'s rest box is read before each open, in
the same context, and compared within half a pixel. (7) P5's page must
scroll under the open panel: the scroller that moves is asserted before
the scroll (`scrollHeight > clientHeight` on the trigger's scroll
ancestor; the lane seeds until it does), and the leg reads the wrapper's
x and `docWidth`, never its y (the scroll moves the trigger and the
wrapper follows it, as it should).

## 7. Docs riding the change

`web/styleguide/TorPopover.md`, the `shiftIntoView` row: the WRAPPER takes
the `translate` (the follower's content element, the one vueuc positions
by `transform`; the card rides it and carries none of its own), read on
the first placed frame before it paints, kept through the exit fade,
cleared from the wrapper when the card unmounts; with the panel open the
page never grows wider than its viewport. The prop's doc comment in
`TorPopover.vue` says the same (code, Z1). `web/STYLEGUIDE.md` and
`DESIGN.md` carry no line on the shift and are untouched.

## 8. The review tiers

The spec review: opus, the pipeline law's tier for every spec (A6: round 1
at opus; re-check rounds on sonnet). The code review: GLM-5.4, a fresh
context (a routine change: one mechanism, its pins and one doc line). The
UI review: opus, on the finding's two cells — the Cases add picker and the
board bar's chip picker at 390 touch, both themes — with
`document.documentElement.scrollWidth` and `BottomBar`'s box in the
record, and the shots beside the finding's
(`c2c-t390-cases-add-panned.png`, `c2-board-pop-t390-light.png`). Code and
UI in parallel on one commit (A10).
