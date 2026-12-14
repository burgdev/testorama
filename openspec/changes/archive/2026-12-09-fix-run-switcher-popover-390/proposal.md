# Fix the run switcher on the phone: the popover stays inside the viewport at 390, and the active row's live word clears AA in the dark theme

## Why

TWO FINDINGS, ONE COMPONENT (`web/src/components/report/RunSwitcher.vue`),
both P1, both pre-existing, both seen again by the live label fix's review
(2026-12-09). The master's ruling widened this spec to the second: "same
component, one change".

THE FIRST FINDING, verbatim (the master's brief): "AT 390 THE RUN
SWITCHER's POPOVER (the report head's switcher,
`web/src/components/report/RunSwitcher.vue` in the popover primitive)
OPENS PAST THE LEFT EDGE: the panel at x = MINUS 92, the live word at x =
MINUS 24: pre-existing geometry (no box moved by the live label change).
A SIBLING OF THE FIXED GROUP-BY PICKER's OVERHANG (the archived
`fix-popover-wrapper-overhang`)". Its source: the live label fix's lane and
its UI review; the shots
`~/.tmp-ci/live-ui/web/_uirev/shots/switcher-{light,dark}-390.png` and the
lane's `pairs/` (the before and the after read the same row box, x -87:
nothing moved). THE CAUSE (design 1): the follower's own `flip` mirrors the
switcher's `bottom-start` to `bottom-end` for its right-of-centre trigger and
leaves the panel there (its right edge on the trigger's, 282; 374 wide, so
from -92); the host passes no `shiftIntoView`, so `measureShift`, which lifts
the left edge as it does the right, never runs.

THE SECOND FINDING (the master's ruling; the opus UI re-confirmation of
`fix-live-label-contrast`, 2026-12-09,
`_work/briefs/ui-reconfirmation-nights-two-changes-opus.md`, its "Ruling on
the active row"): on a live report, opening the run switcher parks the cursor
on the CURRENT testrun's row, so the active row's live word (`.rs-opt.active
.rs-live` on the control-hover fill composited over the panel) is the first
pair a reader sees whenever the list is open: 3.91:1 in the DARK theme (6.52
in light): a real AA failure in normal use (12 px text, the resting state of
an open list, not a transient hover), pre-existing and unchanged by the live
label change. The re-confirmation re-ruled the pair a FIX with a named
existing-token form: `fix-group-by-picker-a11y` already resolved the
identical pair inside its own component.

Both are LIVE on the demo the owner opens from the phone: the switcher is the
report's run navigation, and at 390 a quarter of its panel is off-screen while
the row it opens on fails AA in the dark theme.

## What Changes

- **F1, the host passes the prop.** `RunSwitcher.vue`'s `TorPopover` gains
`shift-into-view`. One attribute; the engine is unchanged. The shift lands
on the follower's wrapper (the archived `fix-popover-wrapper-overhang`'s
mechanism: the park for the read, the `translate`, the reset at the
unmount): the finding's box, from -92 to 282, reads `100px 0` and the panel
comes to rest at [8, 382]. Four mounts inherit through the one component:
the shell's trail (the finding's), the bare mount's trail (`?nav=0`, where
the same omission runs the panel past the RIGHT edge and widens the page),
the compare page's Base and Current selectors (a right-aligned cluster: the
left edge again) and its guidance row. - **F2, one rule.** `.rs-opt.active
.rs-live { color: var(--color-nav-item-text-active) }` with its comment
(design 3): in light the token is teal-700, the accent text token's own hex
(6.52:1 on the composite, the computed colour unchanged); in dark spring-400
(`#43d99d`): 4.62:1 on the hover composite (`#465050`) where the accent
token reads 3.91:1. No token sheet is edited; the row's fill, the dot and
the plain rows' word stay as they are. - **The pins (design 4):** F1 by a
journey (the trail's switcher at 390 and 360 in both themes, the compare
selectors and the bare trail once each at 390: every frame with a width
inside at the 8px gutter, the first placed frame and every closing frame
alike, the document no wider than the context's width) and by a unit measure
on the real host (the finding's box reads `100px 0`); F2 by the contrast
gate's live-word walk (the active row's pair measured per theme: red before
at 3.91 in dark, green after at 4.62 on the page's composite and 4.61 by the
gate's unrounded one) and its source law (the rule names the token). - **The
mutants:** the prop dropped from the switcher (F1: the panel from -92 again;
the unit reads no shift); the rule dropped (F2: dark 3.91 again). -
**Spec:** three MODIFIED requirements, cut from the current main specs
(below). - **Docs:** one styleguide row and one prop comment ride the
change; one doc line found on the way is routed to the master (design 7). -
**No token, wire, grammar, migration or engine change.** Not breaking. The
wide tiers do not move (design 2).

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-reports`: TWO requirements, both MODIFIED.
  - "Run context in nav" (the switcher's own): the main spec's block at
    `29422ea0` byte-exact plus one paragraph and two scenarios: THE
    SWITCHER'S PANEL STAYS IN THE VIEWPORT (the switcher's popover carries
    `shiftIntoView`; with the switcher open at a phone viewport the panel's
    box lies wholly inside the viewport at the 8px gutter, every row reading
    whole, on every mount, whichever placement the follower picked, and the
    page never grows wider than its viewport); the scenario "The switcher's
    panel lies inside the phone's viewport at the gutter" (390 and 360, both
    themes, a short-titled and a long-titled testrun, the compare selectors
    and the bare trail at 390; its mutant named) and "The switcher's measure
    in the unit tier" (the finding's box and the engine's standing box).
  - "A live word reads the accent text pair" (as archived by
    `fix-live-label-contrast`): the paragraph's routed pair ("outside these
    pairs ... a brand.css decision", its light number the page's 8-bit
    composite by the spec re-confirmation's B-N1, `a61af4a7`) is REPLACED by
    the ruling (the active
    row's word reads `--color-nav-item-text-active`, 4.62 dark and 6.52
    light on the page's composite); the standing dark scenario's WHEN names
    the plain row it reads; two scenarios added: "The switcher's active row
    in the dark theme" and "The gate measures the active row's pair". The
    three plain pairs, their numbers and their scenarios' THEN lines are
    untouched.
- `design-system`: "Law L38, one popover engine", MODIFIED: the room
  paragraph gains the flip's truth (the follower's `flip` mirrors a
  placement and leaves the mirrored panel where it lands; vueuc's
  `internalShift` is wired by no Naive popover; the flip is never
  room-keeping; the shift brings BOTH edges to the gutter; the prop is the
  host's to pass) and the carriers' scenario "An open panel never widens the
  page" lists the switcher (the report trail, at 390 and at 360), whose
  flipped placement overhangs the LEFT edge where the others overhang the
  right. The engine's code is not touched: MODIFIED, not ADDED, because the
  carrier list is the engine's own and would else read stale on the day the
  switcher joins it.

## Impact

- **Code (by symbol; four zones, design 6):** Z1
`web/src/components/report/RunSwitcher.vue` (F1's `shift-into-view` on its
`TorPopover`; F2's `.rs-opt.active .rs-live` rule and its comment); Z2
`web/tests/reportV3RunSwitcher.spec.ts` (F1's unit measure, beside
`mountSwitcher`); Z3 `web/tests/journey/` (F1's leg, its file the
implementer's, on `helpers.ts`'s `PopoverFrame` and `samplePopoverFrames`);
Z4 `web/tests/statusContrast.spec.ts` (F2's pair in the live-word walk,
`LIVE_WORD_SITES` and `measureLiveWord`, and the source law).
`TorPopover.vue` untouched but for its prop's doc comment; `layers.ts`,
`brand.css`, `tokens.css`, `TorGroupByPicker.vue` and every mount view
untouched; of `web/styleguide/**` only `TorPopover.md`'s `shiftIntoView` row
rides. - **Pins and mutants (design 4):** six pins; the mutants that red
them named per pin. - **Docs:** one styleguide row and one comment ride
(design 7). - **Found on the way, flagged to the master, NOT absorbed
(design 5):** six other fixed-width popover hosts carry no `shiftIntoView`
(two of them right-aligned, the switcher's shape), unmeasured at the phone
tiers; two stale doc lines. - **The order:** FIRST IN THE QUEUE: two P1s. No
open change sits in `openspec/changes/` at `29422ea0` (the archive alone),
so no zone conflicts in the tree. The picker's body inset's spec lane runs
in parallel (the ledger at `29422ea0`, next in the queue): should it modify
the same blocks, the later landing re-cuts them.

## Deferred

(None. The survey of the other fixed-width hosts is a finding for the master,
recorded in design 5; it is not a deferral of this change's scope.)
