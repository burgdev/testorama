# Design — fix-contrast-sites-3

The batch law (A16): one proposal, one spec with a section per item,
one implementation lane, one code review, ONE UI review (A18: every
fixed item moves a pixel). The class: words and controls under AA on
fills, and one muted word under an at-rest fill of the law's family.
Each section: the finding, the measure, the ruling, the pins and their
mutants, the zones. Six sites land (five under AA, one by the law's
letter); item 1's carried AA finding returns with its evidence.

## 0. The measure's rig (the tip `2ef95e43`; `~/.tmp-ci/ctr-spec-logs/`)

HOW: the recipe's build by hand (no install) under the compile slot; a
private server on 127.0.0.1:8981, a clean seed (the demo and the
journey seed), its pid recorded, stopped by `stop-recorded-pid.sh`.
Playwright at 1440 and 390, touch and fine pointers, both themes.
Every site: the computed ink; the painted chain under it (every
ancestor's background colour, then its flat gradient layer, composited
root to element in sRGB); the WCAG ratio; THE PIXEL beside it (the
crop's dominant colour, within two levels); axe's color-contrast; and
the contrast gate's own math (`gatemath.py`, the
`compositeFill` blends). The page and the gate agree to the hundredth
on every pair once each site stands on its mount's own base (section
4's first cut stood on the other mount's). THE WORLDS are the
standing journeys' own, seeded through the API: `cbt-matrix` (one
parameterized test, four variants) and `eid-prefix` (the defect, the
pattern, two failures); the editor is the demo case's comments
composer and its description card. Hover and press are real mouse
input; the drag state a `dragenter`/`dragover` pair dispatched on the
editor's root. THE RECORD: `measure-tip/cells-{1..6}.jsonl` and the
shots, `pixel.txt`, `cands-axe.txt` (each ruled candidate injected as
scratch style: axe fires on nothing after), `gatemath.txt`; the fix
round's `fix1/` beside them.

## 1. "Set as base" on the compare page: the AA finding returns, one site absorbed

**Finding (the ledger):** `.pvt-setbase` "muted on the dark hover fill
4.11 (under AA; 4.74 light)"; the compare change's design carried 4.05
dark / 4.72 light as "the gate's sRGB measures". THE REVIEW (round 1,
F2), which the master ruled ABSORBED: the verb on the TARGET row is a
muted word under a fill that arrives at rest through the bound `target`
key — the muted-on-fill law's plain case, which steps whatever the
composite (the row's labels were stepped on that letter at the same
5.20 / 5.60); the scan misses it only through its own-background
exemption (`.pvt-setbase` declares `background: none`).

**Measure (light / dark; re-read in the fix round).** THE PLAIN ROW's
hover: the verb **5.48 / 6.08** over the matrix rail, 5.51 / 5.49 over
the base menu, 5.25 / 6.77 over the report pane, 6.01 / 7.01 under
keyboard focus. The row's hover rule names
`var(--color-row-bg-hover, var(--color-control-bg-hover))` and the
package DEFINES the first slot (`#1658790f` light, `#9ebff012` dark):
the fallback never fires, and the carried 4.05 / 4.72 were a hand blend
of the control-hover proxy, a wash this row never paints. THE TARGET
ROW (the accent fill, at rest): the verb, under the pointer or the
row's keyboard focus, **5.20 / 5.60** over the rail, 5.22 / 5.07 over
the base menu; its own box under the pointer: 11.17 / 6.36 over the
rail, 11.23 / 5.84 over the menu. THE ONE-RULE TRAP:
`.pvt-row.target .pvt-setbase` alone (0,3,0) outranks the verb's own
`.pvt-setbase:hover` (0,2,0), and its box reads the step's ink on its
own wash: 5.51 / **4.10** over the rail, 5.54 / **3.76** over the menu:
UNDER AA in dark.

**Ruling.** (a) THE AA FINDING RETURNS: the plain row's hover is the
package's wash, outside the law's family; the verb stays muted there
(the comment: section 8). (b) THE TARGET-ROW SITE IS ABSORBED: after
`.pvt-setbase:hover`, TWO rules — `.pvt-row.target .pvt-setbase {
color: var(--color-text-secondary); }` (the G5 shape: 6.98 / 6.96
over the rail, 7.02 / 6.29 over the menu), then
`.pvt-row.target .pvt-setbase:hover { color: var(--color-text-primary);
}` (the verb's own hover kept: 11.17 / 6.36, 11.23 / 5.84).

**Pins and mutants.** The gate: S1 (the rail) and S2 (the base menu),
"the target row's "Set as base" verb" (the fill `accent-subtle` over
the raised and the overlay; the winner the first rule, the secondary
token; `rule` the plain `.pvt-setbase`, muted): 6.98 and 6.96, 7.02
and 6.29, PINNED (C2); S3 "the verb's own box hovered on the target
row" (`accent-subtle` then `control-hover` over the raised; the winner
the second rule, the primary token): 11.17 and 6.36, PINNED. m-S, the
first rule dropped: S1 and S2 read the muted ink (5.20 / 5.60, 5.22 /
5.07: over AA; the source law and the pinned numbers are the gate).
m-S', the second dropped: S3 reads 5.51 light and 4.10 dark (C1 RED in
dark, C2 in both). The journey (`compare-matrix-contrast.e2e.ts`, the
target row's cell): the row under the pointer: the verb the secondary
token's colour, at least 4.5:1; its own box under the pointer: the
primary token's (dark about 6.36).

**Zones:** `ParamVariantTable.vue` (two rules and their comments; the
hover comment stays: the micro's); the gate; the journey; the words
list.

## 2. The interactive entity-id chip: its tail and its box

**Finding:** "the tail under AA when pressed (and thin when hovered):
the link-text token on hover and press, 4.29 light and 4.15 dark over
the chip's own fills"; "its padding is 0 (a reset wins by source order
over the chip's 5 px)".

**Measure:** the styleguide's copy chip and the History base row's
card chip, the same to the hundredth: the tail (link-text) **4.56 /
4.81 hovered, 4.29 / 4.15 pressed** (the prefix as landed); the TEXT
mode's tail under the pointer, no fill: 5.23 / 8.75: the finding is
the chip's own fills' alone. CANDIDATES pressed: the primary tier
11.58 / 7.52; the link family's hover tokens 5.85 / 4.90. THE BOX: the
interactive chip computes `padding: 0px`, the plain chip `0px 5px`;
the chapter and the file's comment say `padding 0 5px`. THE CAUSE: the
reset `.tor-eid-btn { padding: 0 }` stands AFTER the chip rule's at
equal specificity; the later rest rule `.tor-eid-chip.tor-eid-btn`
re-asserts the border and the ground, not the padding.

**Ruling (a) THE TAIL KEEPS THE PRIMARY TIER ON THE CHIP'S OWN FILLS.**
One rule after the hover-affordance rule, two comma parts each leading
its own line: `.tor-eid-chip.tor-eid-btn:hover .tor-eid-tail,` then
`.tor-eid-chip.tor-eid-btn:active .tor-eid-tail { color:
var(--color-text-primary); }` — 12.31 / 8.71 hovered, 11.56 / 7.55
pressed. WHY: the tail's ink is the two-tone's own (DESIGN.md §5.1.7);
the chip's hover speaks through its border, its tint (R5) and the copy
mark; the link colour stays the hover affordance of every id that
paints no fill of its own (the text and link modes); and the button
family's own grammar reads a label on its control fill under the
pointer primary (`.tor-btn.ghost:hover`). WHY NOT the link family's
hover tokens: two hover greens on one primitive for a margin of 0.40.
**Ruling (b) ONE DECLARATION:** `padding: 0 5px;` in the later rest
rule `.tor-eid-chip.tor-eid-btn` — the interactive chip's box is its
grammar's: ten pixels wider at the two product mounts (the History
rows' card chips, the Detectors registry's copy chip) and the
styleguide's sections that paint an interactive chip at the shot
(TorEntityId, TorEntityIdCard: eight; TorPopover's and Motion's sit closed).

**Pins and mutants.** The gate: T1 "the interactive chip's tail under
the pointer" (the winner the hover part; the fill `control-hover` over
the chip's rest rule's ground; `rule`, the hover-affordance rule's
selector, the one that wins the tail when the step-up is gone) and T2
"…pressed" (the active part, the `pressed` kind), each naming the
primary token: 12.31 and 11.56 light, 8.71 and 7.55 dark, PINNED
(C2). m1, the rule dropped: the source-law cell reds naming both parts
and C2 reds both sites (the link colour measures 4.56 and 4.81 on T1,
4.28 and 4.17 on T2: T1 over AA by a hair, where the pinned number and
the source law are the gate). m2, the padding dropped: the primitive's
spec reds (the rest rule declares `0 5px`) and the journey reads
`0px`. The journey (`entityIdPrefixOnFill.e2e.ts`, cell (e)): the
History chip hovered, then pressed (read before the release), the tail
the primary token's colour, at least 4.5:1 (dark about 8.71 and 7.52);
the chip's computed padding `0px 5px`.

**Zones:** `web/src/components/ui/TorEntityId.vue` (one rule, one
declaration, their comments); the primitive's spec (two source pins);
the chapter (one sentence; its padding sentence becomes true); the
gate; the journey; the styleguide's eight visual baselines.

## 3. The Attach verb's label on the picker's cursor row

**Finding:** "3.23:1 dark (`#b8c2c1` on `#5d6666`: `.tor-btn.ghost`'s
rest fill stacked on the row's hover fill: the button family's)".

**Measure:** the label (secondary) on the cursor's row — the
keyboard's and the pointer's are one row — **3.24 dark** (axe 3.23),
5.44 light, at 1440 and 390: the verb's rest wash (`--color-control-bg`)
over the row's hover wash over the overlay (`#ced3d3` / `#5d6666`).
The verb ITSELF under the pointer: 10.23 / 4.53 (a doubled hover
wash). BOTH WAYS, read live as injected style: THE TIER (the label
primary on the stack) 5.02 / 11.04; THE FILL (the verb's own wash
dropped, the label secondary on the row's wash) 4.56 / 6.37; both
7.08 / 12.92; the link colour 2.77 / 4.09. Axe: nothing after.

**Ruling: THE TIER.** `.rdl-cand.active .rdl-cand-btn { color:
var(--color-text-primary); }`, declared after the verb's rule: the
cursor's row IS the row's hover state, and the ghost family's own
pairing for a label on a hover wash is the primary tier
(`.tor-btn.ghost:hover`: primary on `--color-control-bg-hover`), in
the G5 shape. WHY NOT THE FILL: the thinnest passing
pair of the house (4.56 dark) and an outlined box on the row; the tier
clears AA by 0.52 dark and changes ink alone. The verb's own hover rule
(the family's, `base.css`) is untouched (its 4.53 dark: section 8).

**Pins and mutants.** The gate: V1 "the Attach verb's label on the
picker's cursor row", a STACK of two fills (the row's `control-hover`,
then the verb's `control`) over `.tor-pop`'s overlay, the winner the
step-up naming the primary token: dark about 5.02, light about 11.04.
m-V, the step-up dropped: the host's `.rdl-cand-btn` declares no
colour, so the pair SKIPS, counted, and the walk reds (never the
family's secondary measured as a pass). The journey (cell (a)): axe
over `.tor-pop` fires on NO node (today the verb is printed, never
asserted: the returned finding closes), and the label reads the primary
token's colour, at least 4.5:1 (dark about 5.02). A drifted layer of
the stack skips the pair (fail-closed).

**Zones:** `web/src/components/defects/ResultDefectLinks.vue` (one
rule and its comment); the gate; the journey.

## 4. The markdown editor's active mode pill on the drag fill

**Finding:** `fix-editor-active-mode-pill-contrast` (P2): "in the drag
state a contrast flag on the active mode pill (the accent text at
4.47)".

**Measure:** the pill's label (`--color-nav-item-text-active`: teal-700
light, spring-400 dark) at rest 5.55 / 5.14 (its band over the segment
control's wash over bg-primary); in the DRAG state **4.49 light / 4.47
dark** (axe; the compositing 4.50 / 4.48), at 1440 and 390: three
stacked washes (the drag's accent, the control's, the band's).
CANDIDATES on that stack: the primary tier **8.91 / 6.87**; the intent
text 4.50 / 3.80; the link tokens 3.30 / 3.80; a stronger band 4.27 /
4.04; the segment's wash dropped 5.18 / 6.43 (the OFF button's ground
moves too); the pill's own ground 6.43 / 7.51 (two declarations, a
layer; the pill no longer shows the segment's
wash). Axe after the ink: nothing, both themes. THE SECOND MOUNT: the
description card's editor stands on its section's card surface
(`.tor-section-card`: bg-primary), the drag wash REPLACING the editor's
rest ground: there 4.90 light / 4.18 dark (primary 9.69 / 6.42).

**Ruling: THE LABEL READS THE PRIMARY TIER ON THE DRAG FILL.**
`.tme.dragging .tme-mode-btn.on { color: var(--color-text-primary); }`
after `.tme-mode-btn.on`: the same step-up shape as the editor's four
muted words, the same fill, the same file; the band, the weight and
`aria-pressed` carry the active state (never colour alone); at rest
nothing moves. WHY NOT THE OTHERS: a token step is the design system's
(the intent text is WORSE in dark); a fill change moves the segment or
the pill's box; the ink is one declaration, AA by 4.41 and 2.37.

**Pins and mutants.** The gate: TWO sites, the stack (`accent-subtle`,
`control`, `nav-active`) on each mount's own base — P1 over the canvas
(`body`'s rule in `base.css`: the composer), P1b over the card
(`.tor-section-card` in `TorSection.vue`) — the winner naming the
primary token: P1 8.91 light and 6.87 dark, P1b 9.69 and 6.42, PINNED
(C2). m-P, the step-up dropped: P1's plain ink 4.49 light and 4.47 dark
(C1 RED in dark; the blend reads 4.5047 light, five thousandths over the
floor where axe reads 4.49 and the pixel 4.42 at 1x, 4.51 at 2x: C2 and
the source law red it there), P1b's 4.90 light and 4.18 dark (RED in dark).
The JOURNEY, the real paint's witness beside: a NEW
`markdownEditorDragFill.e2e.ts` on the clean seed (the demo case's
comments composer), the drag state dispatched, axe over `.tme` gated
on color-contrast in both themes at 1440 and 390 (today the pill
fires at 4.49 and 4.47), the label's computed pair at least 4.5:1 by
the file's own compositing, the nav active ink again on `dragleave`.

**Zones:** `web/src/components/markdown/TorMarkdownEditor.vue` (one
rule and its comment); the gate; the new journey file.

## 5. The compare target row's differing value in the light theme

**Finding:** the compare UI review's returned P2: "the target row's
differing-parameter value (`.tor-mono` in the `.differs` cell,
`--tor-diff-text` on `--tor-diff-bg-subtle`) fails AA in light".

**Measure:** the value (`#8a5a06`) **4.40 light over the rail, 4.42
over the base menu** (axe 4.37 and 4.40; dark 6.32 and 5.76), at 1440
and 390: the mark's wash on the accent fill on the raised or overlay
surface; on a PLAIN row the same pair reads 5.06 light. CANDIDATES on
the rail's composite: the primary tier **12.40 / 8.24** (the base menu
12.46 / 7.51); the mark on its own ground 5.06 / 7.85 (a raised patch
inside the band); the flaky family's amber 4.50 (at the floor, and a
changed cell would read flaky: refused). Axe after the ink: nothing,
both placements.

**Ruling: THE WORD STEPS, THE PATCH CARRIES THE MARK.** The rule
`.pvt-row.target .pvt-c-param.differs` reads `--color-text-primary`,
after `.pvt-c-param.differs`: on the target row (the accent fill) a
differing cell's VALUE reads the primary tier over the mark's own wash
and radius; every other row's differing cells keep `--tor-diff-text`
(the data mark's grammar unchanged on plain rows); the base row never
differs and is never the target. The G5 shape (the fill rule's whole
compound, then the cell's). WHY NOT THE GROUND: a patch of another
ground inside the band for 5.06, a hair over AA; WHY NOT a token:
twenty sites read the mark; the sheets are not this batch's.

**Pins and mutants.** The gate: a NEW fill kind `diff-subtle` on
`--tor-diff-bg-subtle`, whose hue is a SIX-DIGIT HEX LITERAL in the
wash (`color-mix(in oklab, #8a5a06 10%, transparent)` light,
`#facc15` at 12 dark): the parser's fourth ruled shape, fail-closed on
any other spelling (a 3- or 8-digit hex, rgb(), a var, a second
layer). The sites D1 (over the rail's raised surface) and D2 (over the
base menu's overlay), stacks of `accent-subtle` then `diff-subtle`,
the winner naming the primary token: 12.40 and 12.46 light, 8.24 and
7.51 dark. m-D, the step-up dropped: both sites read the mark's ink,
4.40 and 4.42 light (C1 RED; dark 6.32 and 5.76 stands) and the pinned
numbers (C2) red in both themes, and the journey reds in light. The
journey: the TARGET row's real words (the differing values, the other
values, the duration) join the scan in the rail and the open base
menu; axe reads each as a pass (today the value fires at 4.37).

**Zones:** `ParamVariantTable.vue` (item 5's rule; item 1's: section
1); the gate; the journey.

## 6. The kind badge in dark on the hovered match row

**Finding:** the entity id UI review's returned: "the `rdl-kind` badge
fires axe color-contrast in dark on the hovered match row —
pre-existing on both builds; the status badge family's".

**Measure:** `.rdl-kind` ("the defect": `--color-intent-primary-text`
on `--color-accent-bg-subtle`) on the match row: at rest 5.35 / 4.90;
under the pointer **4.97 light (unchanged by any candidate: teal-700 is
both tokens' light value), 4.27 dark** (axe 4.24). CANDIDATES on the
hovered composite: the nav active ink (the R0-d step) **5.04 dark**;
the primary tier 7.74; the secondary tier 4.98.

**Ruling: THE R0-d STEP UNDER THE POINTER.** `.rdl-primary:hover
.rdl-kind { color: var(--color-nav-item-text-active); }` after the
badge's rule: the same teal-700 in the light theme (no pixel moves
there), spring-400 for spring-500 in dark — the step the nav's active
ink took for the same reason (R0-d: "spring-500 measured 4.35, under
AA; spring-400 gives 5.14"), 4.27 to 5.04. At rest the badge keeps the
intent ink (4.90 dark: pinned, over AA). WHY NOT primary: an accent
word keeps its family; the house's remedy for an accent ink on a
stacked fill is the family's lighter step (the `.pvt-base` chip's).

**Pins and mutants.** The gate: K1 "the match row's kind badge under
the pointer" (a stack of `control-hover` then `accent-subtle` over
`.rdl`'s canvas, the winner the step-up naming the nav active ink:
4.97 light, 5.04 dark) and K2 "…at rest" (the plain rule's intent ink
on `control` then `accent-subtle`: 5.35 and 4.90). m-K, the step-up
dropped: K1 reds at 4.27 dark (light 4.97 stands: no pixel moves
there) and the journey's cell reds in dark. The journey (cell (c)):
the row under the pointer, axe over the section fires on nothing, the
badge the nav active token's colour (dark about 5.04).

**Zones:** `web/src/components/defects/ResultDefectLinks.vue` (one
rule and its comment); the gate; the journey.

## 7. The zones (disjoint; product files under `web/src/components/`)

- Z1 `ui/TorEntityId.vue` — item 2 (one rule, one declaration, their
  comments).
- Z2 `defects/ResultDefectLinks.vue` — items 3 and 6 (two rules).
- Z3 `markdown/TorMarkdownEditor.vue` — item 4 (one rule).
- Z4 `report/compare/ParamVariantTable.vue` — items 1 and 5 (three
  rules; the hover comment stays: the micro's).
- Z5 `web/tests/statusContrast.spec.ts` — the sibling sites list
  (twelve sites, twenty-four pairs), `fills` (a site's fill STACK,
  outermost first, each composited over the last: the measurer's one
  generalisation), the hex-hued wash, the cells C1 to C4.
- Z6 `web/tests/ui/TorEntityId.spec.ts` — item 2's two source pins.
- Z7 `web/tests/journey/entityIdPrefixOnFill.e2e.ts` — cells (a), (c),
  (e) extended.
- Z8 `web/tests/journey/compare-matrix-contrast.e2e.ts` — the target
  row's scan and its verb's cell.
- Z9 `web/tests/journey/markdownEditorDragFill.e2e.ts` — NEW.
- Z10 `web/styleguide/TorEntityId.md`; the styleguide's visual
  baselines under `web/tests/visual/__screenshots__/` for the two
  sections that paint an interactive chip (eight files; the suite by
  hand, the recipe's steps with the install left out; each diff is the
  chips' ten pixels, the diff images riding with the review).
- NOT touched: `tokens.css`, `brand.css`, `base.css`,
  `web/tests/designLaw/**`, `known/*.json`, every template and script,
  the standing sites lists' counts.

## 8. Returned, never absorbed

1. **Item 1's residuals:** the comments (the control family named where
   the package's row hover paints: A13's class, the micro's); the L21
   arm's own-background exemption (`background: none` exempts a muted
   block; it hid the target-row site): the scanner's batch (G7's).
2. **The Attach verb's own hover** on the cursor row: 4.53:1 dark on a
   doubled hover wash, the family's rule in `base.css`: over AA by
   three hundredths; margin there is the button family's ruling.
3. **THE GATE's RESIDUALS (the queue's fix-contrast-gate-mechanics):**
   the base `resolve()` reads brand's `:root` before the package's
   theme block (no name overlaps today); `tokensRoot` swallows
   media-nested root blocks (the motion tokens read their
   reduced-motion values); one transition token cannot resolve; a state
   rule's `background` REPLACES the rest ground, so a stack's base is
   the HOST's surface, which no check reads (section 4: 4.49 light read
   as 4.90 over the card's); no fill kind for the package's row hover
   (item 1's proxy: 4.05 dark where the page paints 6.08); and the blend's
   five thousandths on a stacked wash near the floor (section 4: axe 4.49).

## 9. The deltas' basis (five blocks, by the lane's script)

Each item that moves law has its delta: `web-ui-shell` MODIFIED "One
entity id rendering" (the tail's tier on the chip's fills; the box);
`web-ui-compare` MODIFIED twice — "Matrix mode is a parameter table"
(the target row's value) and "A quiet word on the compare modes' filled
rows reads the secondary text tier" (the verb joins the words list, by
its two rules); `design-system` MODIFIED "The ratchet's known
lists are empty…" (the pill on the drag fill, its two mounts named);
`web-ui-defects` ADDED, one requirement per item (3 and 6). Every
MODIFIED block is cut from the main spec's bytes, its spans replaced
and reversed back byte for byte (`deltas.py`; the lost words: the
compare's one `diff);`).

## 10. Risks

- **The chip's box (item 2b)** moves pixels at two product mounts and
  eight styleguide baselines: the UI review reads the pairs; a row that
  wraps a chip ten pixels later is its finding, never a silent revert.
  axe cannot measure the hovered chip (R5's gradient ground reads as
  incomplete): compositing and pixel witness there.
- **The verb's twin (item 1):** one rule alone would put the verb's
  own box under AA in dark (4.10 over the rail, 3.76 over the menu):
  the second rule and S3 hold it.
- **The verb on the keyboard's cursor row (item 3)** reads the primary
  tier before the pointer reaches it: the family's own hover pairing.
- **The gate's bases (item 4):** the drag wash replaces the editor's
  rest ground; each site stands on its mount's own surface; the gate
  reds the dropped step-up on P1 in both themes and on P1b in dark.
- **The mark's ink on the target row (item 5)** is lost there (the
  wash and the radius carry it); **the stacked sites (items 3 to 6)**
  are the gate's first: a layer mis-ordered would measure another
  surface (item 4's first cut did); C4 pins each stack by its hex.
