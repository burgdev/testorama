# Design: fix-run-switcher-popover-390

Basis: the master's two briefs (the first finding's, and the ruling that
widened the spec to the second), read against HEAD `29422ea0`: the live
label fix's lane shots (`~/.tmp-ci/live-ui/web/_uirev/shots/`, its
`measure.json`) and `pairs/` (before and after: the same row box, x -87);
the opus UI re-confirmation of `fix-live-label-contrast`
(`_work/briefs/ui-reconfirmation-nights-two-changes-opus.md`, its "Ruling on
the active row"); `RunSwitcher.vue` (its one `TorPopover`, `placement`,
`width`, `watch(open)`, `.rs-live`, `.rs-opt.active`); `TorPopover.vue`
(`measureShift`, `panelStyle`, the `shiftIntoView` doc comment); the four
mounts (`App.vue`'s RUN TAIL, `TestRunReportView.vue`'s bare crumbbar,
`TestRunCompareView.vue`'s `cv-actions` and guidance row); vueuc 0.4.66
(`es/binder/src/Follower.js`, `syncPosition`; `get-placement-style.js`,
`getPlacementAndOffsetOfFollower` and `getOffset`; `utils.js`, `getRect`);
naive-ui 2.45.3 (`es/popover/src/Popover.mjs`, `flip`'s default;
`PopoverBody.mjs`, the `VFollower` wiring); `brand.css` (the two tokens); and
the pins (`web/tests/ui/TorPopover.spec.ts`, the `shiftIntoView` describe;
`web/tests/reportV3RunSwitcher.spec.ts`, `mountSwitcher`;
`web/tests/journey/helpers.ts`, `PopoverFrame`, `samplePopoverFrames`,
`assertPickerKeepsPageInside`; `web/tests/statusContrast.spec.ts`, the
live-word walk and the I1 helpers). The archived siblings READ FIRST:
`fix-popover-wrapper-overhang` (the wrapper's shift, the park, the reset)
and `fix-group-by-picker-a11y` (the picked row's hover pair).

THE MASTER'S WORDS on the first finding, verbatim: "what is the
smallest fix through the primitive (the host passes the prop; or the
primitive's flip covers the left edge too); the pin: with the switcher open
at 390 (and 360) the panel's box lies wholly inside the viewport with the 8
px gutter, in both themes, by a journey or a unit measure; its mutant." On
the second, verbatim: "ONE RULE in `web/src/components/report/RunSwitcher.vue`:
`.rs-opt.active .rs-live { color: var(--color-nav-item-text-active) }` (the
token the archived fix-group-by-picker-a11y already used for this exact pair
inside its own component): 4.62 in dark (passes) and 6.52 in light
(unchanged); no brand.css edit."

## 1. The cause of the first finding: the follower flips, the host never asked

THE CHAIN. `RunSwitcher` renders ONE `TorPopover` (`placement="bottom-start"`,
`:width="400"`, `kind="listbox"`) under four mounts: `App.vue`'s RUN TAIL (the
shell's trail: the finding's), `TestRunReportView.vue`'s bare crumbbar
(`?nav=0`, the `Breadcrumbs` tail), and `TestRunCompareView.vue`'s
`cv-actions` (the Base and Current selectors, a cluster the view
right-aligns and wraps "every switcher reachable at 390") and its guidance
row. The card's width is `min(400px, calc(100vw - 16px))` (`panelStyle`): 374
at 390, 344 at 360, the viewport less the two gutters, never wider. Over
`web/src` the prop `shiftIntoView` has ONE carrier, `TorGroupByPicker.vue`.

THE FOLLOWER'S FLIP. `TorPopover` never overrides Naive's `flip` (`NPopover`'s
default true; `PopoverBody.mjs` wires `flip`, `placement`, `overlap` and
`width` to `VFollower` and never `internalShift`), so at every placement
vueuc's `syncPosition` calls `getPlacementAndOffsetOfFollower('bottom-start',
targetRect, followerRect, false, true, false)`. Its rects come from vueuc's
`getRect`, whose `right` is the ROOM from the element's right edge to the
viewport's and whose `bottom` the room below. For a non-centre align whose
panel is wider than its trigger, vueuc asks whether the room from the
trigger's START edge to the border falls short
(`targetRect.right + targetRect.width < followerRect.width`); if so it hands
the align to the side with more room when either side is shorter than half
the overhang, and centres otherwise; the offset it derives for the new align
(`deriveOffset`) is kept only under `internalShift`. So `bottom-start`
becomes `bottom-end` with NO offset.

THE NUMBERS AT 390 (the finding's testrun, `live-run-44`). The panel reads
x -92, w 374 (`measure.json`, `switcher-*-390.popRect`): its right edge is
282, which under `bottom-end` (`getOffset`: `translateX(-100%)` at the
trigger's right edge) is the trigger's right edge. The room right of the
trigger is 108. With the trigger w wide (about 132 by the shot): 108 + w <
374, so the start's room is short; 108 < (374 - w) / 2 for w under 158, and
108 < 282 - w for w under 174: the opposite align has the larger space, and
the offset is dropped: `bottom-end`, the panel's left edge 282 - 374 = -92.
The live word sits 68 px into the panel (its border, the padding less the
content's negative margin, the row's padding, the status label): -24.

THE TITLE DECIDES THE PLACEMENT. The same arithmetic at the same place gives
`bottom-end` for a trigger under 158 px, `bottom` (centred on the trigger)
from 158 to 190, and `bottom-start` kept, without offset, above 190: a long
title runs the panel past the RIGHT edge or centres it short of the gutter, a
short one past the LEFT. The trigger caps at 260 px (`max-width`) and at the
trail's own room. All three land outside the gutter; the pin reads the box,
never the placement.

WHY NOTHING CAUGHT IT. (1) The prop is opt-in and the switcher never opted
in. (2) The overhang is to the LEFT: negative overflow is not scrollable, the
document stays 390 wide and the tab bar keeps its box, so the
wrapper-overhang pins (`docWidth`, `BottomBar`) are blind to it. (3) No
journey opens the switcher at any tier: `run-switcher` appears in
`oneShell.spec.ts`, `reportV3ComparePage.spec.ts`,
`reportV3RunSwitcher.spec.ts` and `coarseFloor.vis.ts`'s hit list, never
under `tests/journey/`. (4) The live label lanes measured the word's pair
and saw the box.

NOT THE WIDTH. The panel is never wider than the viewport less its two
gutters: inside them it has exactly ONE resting place, [8, 382] at 390.

THE MASTER'S THREE CANDIDATES, answered. (1) "a right-aligned trigger
with a placement that flips": YES, the first half of the cause (the
trail's last crumb sits right of centre; vueuc's flip mirrors the start to
the end and keeps no offset). (2) "the primitive's `shiftIntoView` not
passed by this host": YES, the second half (the engine's left-edge lift
exists and is pinned; for the switcher it never ran). (3) "a width wider
than the viewport minus the gutters": NO (`panelStyle` is exactly that
width, never wider). The smallest fix is (2)'s repair: the host passes the
prop. The primitive's FLIP cannot cover the left edge (vueuc's; its
`internalShift` is unwired and slides flush to the border); the primitive's
SHIFT already does.

## 2. The fix of the first finding: the host passes the prop

ONE ATTRIBUTE. `shift-into-view` on `RunSwitcher`'s `TorPopover`. The engine
is untouched: `measureShift` already lifts the left edge (the right edge to
the gutter first, the left after; its unit pin "a card wider than the room
shifts right so its LEFT edge clears the gutter too").

THE SHIFT ON THE FLIPPED BOX. The read (the wrapper parked at -10000, the
offset added back, at the `v-placement` microtask) takes [-92, 282]: the
right clause idles (282 is inside 382); the left clause reads -92 and adds
100: `translate: 100px 0` on the wrapper, and the card rides it to [8, 382].
At 360 alike, to [8, 352]. A centred or kept-start panel takes the right
clause first and the left after, to the same resting place.

THE TIMING HOLDS, AND NOTHING NEW IS TIMED. The first placed frame carries
the shift (the write is in the reading callback, ahead of the paint: `A
shifted card paints in place`); through the exit fade the wrapper keeps it
and the unmount alone clears it; a re-placement (a scroll of the trigger's
ancestors, the keyboard's height-only reposition through the engine's resize
rule) rewrites `transform` alone. The park keeps the un-shifted wrapper from
ever widening the page on the bare mount, whose overhang is to the right.

THE WIDE TIERS DO NOT MOVE. The measure writes a translate only when an edge
sits outside the gutter: at 1440 the panel lies at [650, 1050] (the lane's
`popRect`) and the wrapper carries none.

FOUR MOUNTS, ONE ATTRIBUTE. The shell's trail (the finding's, the LEFT edge);
the bare mount's trail, left-aligned: the follower keeps `bottom-start` and
the panel runs past the RIGHT edge, widening the page (the archived
overhang's own class, today unpinned); the compare page's two selectors and
its guidance row, right-aligned like the trail (the LEFT edge).

## 3. The second finding: the first-seen pair, and one rule

THE FIRST-SEEN PAIR. `watch(open)` parks the cursor on the current testrun's
row (`findIndex` on `current`, else the first); on a live report's scoped
list (the same-ref lineage) that row is the list's only one, so `.rs-opt
.active` is the resting state of every open list. The row paints
`--color-control-bg-hover` (a text-primary mix, 12.1 per cent light, 18.6
dark) over the panel's `--color-bg-overlay`: the composite is `#dfe3e3` light
and `#465050` dark (the gate's sRGB composite and the page's read agree:
`measure.json`'s `surfaceComposite`). On it the word's
`--color-intent-primary-text` measures 6.52 light (teal-700) and 3.91 dark
(spring-500), under AA's 4.5:1 for the word's normal text (13 px, 12 px at
the phone tier).

THE TOKEN. `--color-nav-item-text-active` resolves to teal-700 in light, the
accent text token's own hex (6.52, the computed colour unchanged), and to
spring-400 (`#43d99d`) in dark: 4.62 on the page's 8-bit composite `#465050`,
4.61 by the gate's unrounded one (the hundredth between them is the
composite's rounding; `fix-live-label-contrast`'s design 7 named this
candidate at 4.61, the re-confirmation measured 4.62). It is the token
`fix-group-by-picker-a11y` ruled for the IDENTICAL pair inside the grouping
picker (`.tgp-grow.picked`'s hover rule, "never its name's colour on the
hover fill (3.91:1 in the dark theme)"). The gate already carries the
composite's reader (`compositeControlHover`, the I1 helpers).

ONE RULE. `.rs-opt.active .rs-live { color: var(--color-nav-item-text-active)
}`, after `.rs-live`: the higher specificity wins whatever the order. The
plain rows keep the accent token; the row's fill, the dot (`.tor-live-dot`,
the pulse) and every token sheet are untouched; `brand.css` is not edited.
The margin is the token's: 4.6 against 4.5, the same hundredth on either
composite, measured on the bound hexes.

## 4. Pins and the mutants that red them

| # | Finding | Tier | The pin | Red (the mutant) |
|---|---|---|---|---|
| 1 | F1 | journey, phone contexts at 390 and 360, both themes | the spec's scenario: in every frame with a width the wrapper's box and the panel's box inside it lie inside the viewport at the gutter (8 less half a pixel each side, the width read from the context), the first placed frame and every closing frame alike, `scrollWidth` equal to that width; the trail on a short-titled and a long-titled testrun, the compare selectors and the bare trail once each at 390; on the shell's trail the tab bar's rest box and, at 390, a page scroll with the panel open (Law L38's carrier scenario) | the prop dropped: the trail's panel from -92 |
| 2 | F1 | unit, `reportV3RunSwitcher.spec.ts`, the real engine under `mountSwitcher` | the wrapper's `100px 0` for the finding's box [-92, 282] and `-92px 0` for the engine's standing box [100, 474] on a 390 room; the card's own translate empty; the rendered `TorPopover` reads the prop true | the prop dropped: no shift, the prop false |
| 3 | F2 | gate, `statusContrast.spec.ts`, the live-word walk (`liveWordReport`, `measureLiveWord`) | the active row's pair measured per theme: dark 4.61 and light 6.53 on the gate's unrounded composite (4.62 and 6.52 on the page's), both at or above 4.5 | the rule dropped: dark 3.91, the same measurement that reds the tip |
| 4 | F2 | gate, the source law (`ruleHas`) | `.rs-opt.active .rs-live` names `--color-nav-item-text-active` by name and neither the pulse token nor a literal; `.rs-live` still names the accent token | the accent token or a literal in the active rule: pin 3 reds (3.91, or no token to resolve) |
| 5 | both | the UI pairs (design 8) | the trail's switcher open at 390 and 360 in both themes, the panel's rect and `scrollWidth` in the record; the active row's word's computed colour per theme | none (evidence) |
| 6 | F1 | standing: `TorPopover.spec.ts`'s `shiftIntoView` describe, unedited | green | the engine's left-edge lift dropped: pins 1 and 2 and the engine's own left-edge pin red |

A9: the mutants run on the shared caches and are logged, each restored.
A4: the mechanics are the implementer's; ten hazards to honour. (1) The
reference width is `page.viewportSize().width`, never `innerWidth`. (2) The
standing helper `assertPickerKeepsPageInside` reads INSIDE (half a pixel of
the edges) and a non-empty translate; this pin reads the GUTTER: a sibling
helper or a gutter parameter, the implementer's, and the standing legs'
assertions stay as written. (3) Both themes by the H1 recipe
(`ds-defects-floors.e2e.ts`: `emulateMedia`, the `testorama.theme` init
script, `data-theme` asserted). (4) Every mount's trigger shares the testid
`run-switcher`: the compare page's two are told apart by order (the Base one
first, as `reportV3ComparePage.spec.ts` reads them) or by their aria-label.
(5) The placement follows the trigger's width: each cell logs the trigger's
rect and the wrapper's `v-placement` (evidence, never an assertion). (6)
The frames are sampled with the house motion ON (the enter scale is the
harder read); the screenshots may run under reduced motion, as the probe
did. (7) jsdom: the stubbed rect follows the wrapper's translate (the engine
spec's `stubBox`), `clientWidth` is stubbed to 390 and `offsetWidth` reads
0 there. (8) The gate reads the rule that REACHES the word on the active row
(the matching rule of the highest specificity, source order breaking a tie:
the cascade's sense): on the tip it reads `.rs-live` and reds by measurement
at 3.91 in dark, never by a skip; the composite is the gate's own
(`compositeControlHover`) over the panel's OVERLAY, not the canvas. (9) The
light pair's computed colour is identical before and after
(`rgb(3, 86, 92)`): the light pairs read pixel-equal, the evidence of
"unchanged". (10) A live testrun for the pairs: the demo seed's
`live-run-44` on the lane's own server, its heartbeat timeout held long
(`TESTORAMA_HEARTBEAT_TIMEOUT`), as the re-confirmation's lane held it.

## 5. Not taken (with the why), and found on the way

- **The engine shifts every fixed-width panel (no opt-in).** It closes the
  class, but it rewrites the engine's contract ("the host passes the prop")
  and its pin "without the prop the card never shifts", and it moves every
  width-carrying host's geometry at the phone tiers with no eyes on it: its
  own change, with a survey. The smallest fix is one attribute.
- **vueuc's `internalShift`.** Wired by no Naive popover (design 1); and
  where it would slide it slides flush to the border (by 92: the panel at
  0), never to the gutter. Rejected.
- **Turning the follower's `flip` off** (an engine prop that does not exist
  today). Keeps `bottom-start`: the panel past the RIGHT edge at the phone
  tiers, and the wide tiers lose the flip that keeps a panel under a
  trigger near an edge. Rejected.
- **`placement="bottom-end"` on the host.** The finding's own placement at
  every tier: at 1440 the panel would hang left over the trail's earlier
  crumbs. Rejected.
- **A narrower card at the phone tiers.** The rows re-wrap, and any width
  wider than the room right of the trigger still needs the shift. Rejected.
- **The archived design's rejections stand**: the width clamped to the room,
  `max-width` on the wrapper, `overflow` on the layer container, `left` or
  `top` on the wrapper, the shift on both the wrapper and the card.
- **`--color-text-primary` on the active row.** 7.09 in dark, but the live
  word stops reading as the accent pair on the row the reader sees first
  (the re-confirmation's own table). Rejected.
- **The picker's full pair (the fill to `--color-accent-bg-subtle` too).**
  It moves the row's look; the ruling names the ink alone. Rejected.
- **A brand.css step (spring-500 to spring-400).** It moves every spring-500
  consumer; the ruling says no brand.css edit. Rejected.
- **The owner's recorded acceptance.** The alternative the re-confirmation
  names; the master ruled the fix.

FOUND ON THE WAY, flagged to the master, NOT absorbed. Six other fixed-width
hosts carry no `shiftIntoView` (read over `web/src`): `compare/BaseTrigger.vue`
(460, `bottom-end`), `defects/ResultDefectLinks.vue` (420, `bottom-end`),
`report/HistoryKeyPicker.vue` (340), `filter/TorFilterQuickChips.vue` (340),
`compare/FacetMenu.vue` (240) and `ui/TorEntityId.vue` (the entity card's
`CARD_W`). The two right-aligned ones have the switcher's shape; whether
their panels leave the viewport at 390 is UNMEASURED. They are the master's
call: a sibling change, or the engine's default (the first item above).

## 6. Zones and the landing order

Four zones. Z1 `web/src/components/report/RunSwitcher.vue` (the report
bucket; both findings' code: F1's `shift-into-view`, F2's rule and its
comment). Z2 `web/tests/reportV3RunSwitcher.spec.ts` (F1's unit measure). Z3
`web/tests/journey/` (F1's leg, its file the implementer's; `helpers.ts`'s
sampler, read, and a sibling helper if the gutter needs one). Z4
`web/tests/statusContrast.spec.ts` (F2's site in the live-word walk and the
source law). `TorPopover.vue`, `layers.ts`, `brand.css`, `tokens.css`,
`TorGroupByPicker.vue`, every mount view and `web/styleguide/**` untouched
but for that comment. Shared files have one owner: this change's. No open
change sits in `openspec/changes/` at `29422ea0` (the archive alone); the
picker's body inset's spec lane runs in parallel and is next in the queue:
should it modify the same blocks, the later landing re-cuts them. THE ORDER:
FIRST IN THE QUEUE, two P1s live on the phone.

## 7. Docs: a styleguide row and a comment ride; one line routed

No doc in the zones carries a line this change falsifies beyond the one it
corrects. CORRECTED BY THE REVIEW's FOLD (N2), both riding this change: (a)
`TorPopover.vue`'s `shiftIntoView` doc comment and
`web/styleguide/TorPopover.md`'s row said "Naive's follower flips a panel
vertically alone": vueuc mirrors the ALIGN as well (design 1 is this
change's cause). FOUND ON THE WAY (routed to the master, never edited here):
(b) `DESIGN.md`'s token excerpt prints the dark
`--color-nav-item-text-active` at spring-500 where `brand.css` (the
authoritative file, by the excerpt's own word) has bound spring-400 since
`32bc56bc`: the excerpt is stale, a doc line for the micro.

## 8. The review tiers

The spec review: opus, round 1 (A6; re-check rounds on sonnet). The code
review: GLM-5.4, a fresh context (routine: one attribute, one rule, their
pins). The UI review: opus (rule 2's tier for UI; the second finding is its
own): the pairs on a live testrun, both themes, at 1440, 390 and 360: the
trail's switcher open (the panel's rect and `documentElement.scrollWidth`
in the record, the rows whole), before and after beside the finding's
`switcher-{light,dark}-390.png`; the active row's word, its computed colour
per theme in the record. Code and UI in parallel on one commit (A10).
