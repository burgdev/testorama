# fix-audit-cluster-3 — the design rulings (what the fix decided, and why)

Every item below is a DELIBERATE ruling recorded per the design-system
law ("deliberate improvements are rulings, never silent drift"). The
before/after numbers live in DESIGN-NOTES' evidence section and the
run manifests; this file records the MECHANISMS and the DECISIONS.

## 1. The dialog body is content-sized (findings 1-2, the P0)

**Mechanism (measured)**: `.tor-dlg-body` carried `flex: 1 1 0`.
The desktop panel sets only `max-height` (no definite height), so the
column flex container is content-sized and flex-grow had ZERO free
space to distribute — the body computed to its 24px padding (the
640×71 / 560×118 slivers at 820/1440; 16/76/61/1 children mounted
inside the 24px box). At ≤640 it worked only because compact sets a
definite `100dvh`, which mints free space for grow.

**The ruling**: `flex: 1 1 auto` — the body sizes to its content,
`flex-shrink` + `overflow-y: auto` keep the 640px cap scrolling, grow
still fills the compact full-screen posture. Content-sizing is the
desktop dialog's truth (§7.7: the panel hugs its form), NOT a
stretched body.

## 2. The bottom menu sheet: content-sized, viewport-capped (finding 3)

**Mechanism**: the bottom placement's drawer `height` is `auto`; the
frame's `height: 100%` resolved against an indefinite parent, and the
body's `1 1 0` collapsed to a literal 0px with all items mounted but
invisible.

**The ruling**: the body takes `flex: 1 1 auto`; the MENU variant
(`.tor-sheet-menu`) caps the frame at `min(85dvh, 100dvh - 16px)` and
gives the BODY the scroll (payloads ride `flex: none` at natural
height). The side placement keeps its fill-and-scroll chain verbatim.
85dvh: a nav menu never swallows the screen; the grab handle still
invites the drag-close.

## 3. The dark scrim steps to 55% black (finding 4)

**Mechanism (measured)**: Naive paints the same `rgba(0,0,0,.3)` mask
in both schemes — a ~31% RELATIVE dim in each. But over the dark
canvas (#0e1414) that is a 17/255 absolute change (vs light's 71/255):
the audit's vision pass correctly read it as fully transparent.

**The ruling**: dark's mask steps to `rgba(0,0,0,.55)` — the sheet
reads as a LAYER over dimmed content in both themes (vision-verified
"DIMMED — moderate"). Light stays pinned at 0.3.

## 4. The popover anchors (findings 6-7)

**Grouping menu (finding 6)**: `.groupsel-pop` still carried the
pre-TorPopover hand-rolled `position: absolute; top: calc(100%+4px);
right: 0` — inside the teleported `.tor-pop` panel it ripped itself
out of the popover's box (the 26×26 padding-only ghost aligned to the
trigger) and positioned against the teleport ancestor (~140px left /
~38px low). The block is now plain TorPopover content — the same
shape as the report sidebar's tree-menu (the reference pattern).

**HistoryKeyPicker (finding 7)**: `bottom-end` was demoted by
vueuc's align-flip whenever `target.right + target.w < panel.w`
(340px panel): it served bottom-start at 820 (dx=0, accidentally
fine) and bottom-CENTER at 1440 (dx=-128, over the expanded rail).
Ruling: `bottom-start` — every mount of this picker sits at the LEFT
edge of its chip/facet bar; the panel lands under its own trigger at
every width and vueuc never flips it.

## 5. The filter-help examples fold at operator boundaries (finding 8)

RSQL examples are long unbreakable mono tokens. The fix has three
legs (each round of the vision review caught the previous one):
1. `<wbr>` after every `, ; ( )` segment — lines fold BETWEEN
   clauses, never mid-token.
2. The ops column wraps at its own spaces (its nowrap let
   "=ge= =le= =gt= =lt=" claim ~150px and starve the examples).
3. `table-layout: fixed` with 20/34/46% column budgets —
   `overflow-wrap: anywhere` collapses a cell's min-content to ONE
   character, so auto layout starved the example column to ~78px and
   broke tokens anyway. `break-word` (never `anywhere`) is the guard:
   it does not participate in intrinsic sizing.

## 6. The tile budget (findings 9-10)

**Mechanism**: rotation spends HEIGHT — a 90° label stack ~110px tall
against the board tile's measured 162px body left the plot a ~6px
strip, with the five-status legend wrapping into what remained. The
compact law (cluster 2, I2) guards only the ≤640 VIEWPORT tier; a
tile-sized chart has the same disease on any viewport.

**The ruling**: `TILE_MAX_H = 260` — the measured body HEIGHT drives
the budget (the honest signal: the labels eat height, not width).
Under the budget the axis takes the compact law verbatim (flat,
sampled, truncated at the measured slot — first+last only when even
that cannot fit; the axis tooltip carries the full labels), and the
legend's NATURAL block is dropped: the axis tooltip already lists
every series with its color — the legend's whole information — and a
~200px tile cannot hold a five-status row. A forced
`display.legend='show'` still wins (the user asked). Full-height
surfaces (the widget route, tall custom tiles) keep the 0/45/90
escalation + the legend.

**The edit bar (finding 10)**: the bar's fixed chrome (padding + grip
+ gaps + three 24px buttons ≈ 122px) outruns a 4-column kpi tile
(108px at 820 / 129px at 1440) — flex squeezed the title to a 13px
"P." while the icons rode full-size (the mixed overflow). Below
`EDIT_BAR_MIN = 180` the bar drops title AND grip (drag starts from
the whole bar — `drag-allow-from=".edit-bar"`) and centers the
actions; the gridcell's aria-label keeps the identity.

## 7. The fn subtitles read the 12px floor (finding 11)

The case row's full-identity subtitle (`.crow-sub`, the fn:/id line —
the two-line law's second line) is READING text, not auxiliary
metadata: it reads `--tor-text-min` (12px inside `.tor-type-v1` too).
The `▾` caret glyph follows (a text node, not an icon — the sweep's
minFont 11 '▾'). Tertiary timestamps (`.crow-meta`) and badge chips
stay on the licensed 11px auxiliary tier (the recorded ruling's own
examples).

## Evidence pointers

- Runs: `.review/screens/cluster3fix-{cases,board,compare}/`
  (manifest + PNGs; scrollGate PASS on every cell) and
  `composites-cluster3fix-{cases,board,compare}/` (INDEX.md, 100%
  coverage).
- The verification server: a clean worktree build embedding the fixed
  dist, db = a copy of the demo db, on 127.0.0.1:8674.
- The probe scripts: `.review/screens/probe-cluster3.mjs` (+ the
  per-finding probes) carry the before/after numbers printed in the
  closeout report.
