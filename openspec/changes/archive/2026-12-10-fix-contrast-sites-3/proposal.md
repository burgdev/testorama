# Fix six contrast sites in one batch: the target row's Set-as-base verb and differing value, the interactive chip's tail and box, the Attach verb, the editor's mode pill, the kind badge (six items, one lane, one code review, one UI review)

## Why

THE OWNER'S RULING, verbatim (2026-12-10, the lane speed-up; carried
by the master's dispatch of this batch, the THIRD under it):

> Yes, do the lane speed up changes. ... If possible combine issues
> into one proposal/spec. We need much better development speed with
> sinimilar quality and guard rails ..

(The owner's spelling kept. The elision is the master's: the whole
sentence stands in the ledger's beat "THE OWNER RULES THE SPEED-UP"
and in `speed-up-lanes`'s proposal, with the two levers it names there:
"Make sure it is documented in the skill. Try to reduce claude usage.")

THE BATCH LAW (AGENTS.md, A16 to A19): A16 LIKE ITEMS BATCH INTO ONE
CHANGE — one proposal, one spec with a section per item, one
implementation lane, one code review, ONE UI review where pixels move
(the batch names every item it absorbs and every item it returns); A17
ONE COMMITTED-TREE CHECK PER LANDING TRAIN; A18 THE UI REVIEW IS OWED
WHERE A CHANGE MOVES A PIXEL (this batch moves pixels at every item it
fixes: the review is owed, once); A19 CLAUDE IS RESERVED (GLM-5.4 the
code and the spec's round 1, GLM-5.3 the re-checks and the UI review).

THE CLASS: words and controls under AA on fills. Six items, each
measured on the tip `2ef95e43` in both themes at 1440 and 390 by this
lane (computed style, its own sRGB compositing of the painted chain,
the screenshot's pixel, and axe; the contrast gate's own math beside
every number), its evidence under `~/.tmp-ci/ctr-spec-logs/` (design
0). FIVE findings reproduce and are fixed; the sixth's carried AA
finding does not reproduce (its plain row returns with the evidence),
and its target-row site is absorbed by the law's letter (the master's
ruling on the review's F2).

## What Changes

One lane, one code review, one UI review, one landing by strict
pathspec. The items, in the dispatch's order:

- **1. THE COMPARE PAGE's SET-AS-BASE verb (`.pvt-setbase`): the AA
  finding returns, the target-row site is ABSORBED.** (a) The carried
  finding ("muted on the control family's dark hover fill: 4.05:1
  dark, 4.72 light"; the ledger's 4.11 and 4.74) does not reproduce:
  the row's hover rule names `var(--color-row-bg-hover,
  var(--color-control-bg-hover))`, the package defines the first slot
  (`#1658790f` light, `#9ebff012` dark), and the verb on the hovered
  PLAIN row reads **5.48:1 light and 6.08:1 dark** over the matrix
  rail, 5.51 and 5.49 over the base menu, 5.25 and 6.77 over the
  report pane: the fallback never fires, and the carried numbers were a
  hand blend of its wash. (b) ON THE TARGET ROW the verb is a muted
  word under a fill that arrives at rest through the bound `target`
  key: the muted-on-fill law's plain case, which steps whatever the
  composite — **5.20 and 5.60** over the rail, 5.22 and 5.07 over the
  base menu — and the scan misses it only through the verb's own
  `background: none`. THE RULING (the master's): TWO rules after
  `.pvt-setbase:hover` — `.pvt-row.target .pvt-setbase` reads
  `--color-text-secondary` (6.98 and 6.96 over the rail, 7.02 and 6.29
  over the menu), and `.pvt-row.target .pvt-setbase:hover` reads
  `--color-text-primary` (the verb's own hover kept: 11.17 and 6.36,
  11.23 and 5.84; one rule alone would read 4.10 and 3.76 dark there).
- **2. THE INTERACTIVE ENTITY-ID CHIP: its TAIL and its PADDING (one
  file, `ui/TorEntityId.vue`).** (a) The tail reads the link colour on
  the chip's own fills: **4.56:1 light and 4.81:1 dark under the
  pointer, 4.29:1 and 4.15:1 pressed** — under AA pressed, a hair over
  hovered. THE RULING: on the chip's own two fills the tail keeps
  `--color-text-primary` (12.31 and 8.71 hovered, 11.56 and 7.55
  pressed); the link-coloured tail stays the hover affordance of every
  id that paints no fill of its own (the text and link modes), where it
  sits on a plain surface (5.23 and 8.75). (b)
  The chip computes `padding: 0` (the interactive mode's reset wins by
  source order over the chip's `0 5px`; the chapter and the file's own
  comment say 5px): ONE declaration in the later rest rule. The
  interactive chip grows ten pixels to its grammar's box at the two
  product mounts (the History rows' card chips, the Detectors registry's
  copy chip) and the two styleguide sections that paint an interactive
  chip (TorEntityId, TorEntityIdCard: eight baselines).
- **3. THE ATTACH VERB's LABEL on the defects picker's cursor row**:
  **3.24:1 dark** (axe 3.23; 5.44 light) — `.tor-btn.ghost`'s rest
  wash stacked on the row's hover wash. Measured both ways: the TIER
  (the label primary on that stack: 5.02 dark, 11.04 light) or the
  FILL (the verb's own wash dropped: 4.56 dark, 6.37 light). THE
  RULING: the tier — the cursor's row is the row's hover state, and the
  ghost family's own pairing for a label on a hover wash is the primary
  tier (`.tor-btn.ghost:hover`); one G5-shaped step-up in the fill's
  own file.
- **4. THE MARKDOWN EDITOR's ACTIVE MODE PILL on the drag fill**:
  **4.49:1 light and 4.47:1 dark** (axe's readings; the ledger carried
  one number, 4.47) — the nav active ink over three
  stacked washes (the drag's, the segment control's, the pill's band).
  THE RULING: the label reads `--color-text-primary` on the drag fill
  (8.91 light, 6.87 dark) through the same step-up shape as the
  editor's four muted words; at rest nothing moves (5.55 and 5.14).
- **5. THE COMPARE TARGET ROW's DIFFERS VALUE in the light theme**:
  **4.40:1 over the rail, 4.42:1 over the base menu** (axe 4.37 and
  4.40; dark 6.32 and 5.76) — the data mark's ink over its own wash
  stacked on the accent fill. THE RULING: on the target row a differing
  cell's VALUE reads `--color-text-primary` over the mark's wash and
  radius (12.40 and 12.46 light, 8.24 and 7.51 dark); the patch carries
  the mark on the filled row; every other row keeps the amber ink.
- **6. THE RESULT-DEFECT-LINKS KIND BADGE in dark on the hovered match
  row**: **4.27:1 dark** (axe 4.24; light 4.97, unchanged) — the accent
  ink over the accent wash over the row's hover wash; at rest 4.90
  dark. THE RULING: the R0-d step — under the pointer the badge reads
  `--color-nav-item-text-active` (the same teal-700 in light, one step
  lighter in dark: 5.04), one G5-shaped step-up.

**RETURNED, never absorbed (design 8):** item 1's three returns (the
component's comment names the control family where the package's row
hover paints: the micro's class; the carried AA finding itself: the
verb on the PLAIN row's hover stays muted, the package's wash being
outside the law's family; the L21 scanner's own-background exemption,
which hid the target-row site and hides it still after the step-up: a
muted block declaring any `background`, `none` included, is exempt from
the template arm: queued to the scanner's own batch (G7's, the
cross-file arm's), with this site's wording); the Attach verb's OWN
hover on the cursor
row (4.53:1 dark on a doubled hover wash: over AA by three hundredths,
the button family's rule in `base.css`); the contrast gate's six
mechanics residuals, the queue's
`fix-contrast-gate-mechanics` (the base resolver's root-before-theme
order; the media-nested root blocks the token reader swallows; the one
transition token that cannot resolve; a state rule's `background`
replaces the rest ground, so a stack's base is the HOST's surface,
which no check reads — item 4: the composer's pill read 4.90:1 light
over the card's base where it paints 4.49:1; no fill kind for the
package's row hover, the proxy that read item 1 at 4.05:1 dark where
the page paints 6.08:1; and the unrounded blend's five thousandths on a
stacked wash near the floor: item 4's canvas site reads 4.5047:1 light
by the blend, 4.49:1 by axe and 4.42:1 as the 1x raster paints it, so
C1 is green where the page fails).

## What does NOT change

- No token, no grammar line, no list, no waiver: `tokens.css`,
  `brand.css`, `base.css`, `web/tests/designLaw/**` and `known/*.json`
  are untouched. Every step names a token and stands in its fill's own
  file, the landed G5 shape (item 1's second rule, the verb's own
  hover, beside it as its twin); no markup, no script, no copy.
- At rest no pixel moves at any item (measured; the interactive chip's
  box is the one exception by its own ruling: ten pixels of padding).
- The gate's standing lists keep their own counts: the batch's sites
  ride a SIBLING list through the same measurer.

## Impact

- **Zones (design 7):** `ui/TorEntityId.vue` (item 2);
  `defects/ResultDefectLinks.vue` (items 3, 6);
  `markdown/TorMarkdownEditor.vue` (item 4);
  `report/compare/ParamVariantTable.vue` (items 1, 5);
  `web/tests/statusContrast.spec.ts` (the sites, the fill stack, the
  hex-hued wash, the cells); `web/tests/ui/TorEntityId.spec.ts`;
  `web/tests/journey/entityIdPrefixOnFill.e2e.ts`,
  `compare-matrix-contrast.e2e.ts`, a NEW
  `markdownEditorDragFill.e2e.ts`; the styleguide's eight visual
  baselines (the padding); `web/styleguide/TorEntityId.md`.
- **Specs affected:** `web-ui-shell` (MODIFIED "One entity id
  rendering"), `web-ui-compare` (MODIFIED "Matrix mode is a parameter
  table" and "A quiet word on the compare modes' filled rows reads the
  secondary text tier": the verb joins the words list), `design-system`
  (MODIFIED "The ratchet's known lists are empty and the
  audit-cluster-2 debt is closed"), `web-ui-defects` (ADDED, one
  requirement per item, items 3 and 6). Each MODIFIED block is cut
  from its main spec's own bytes by the lane's script and reversed
  back to it byte for byte.
- **The landing's proof:** the focused cells green; the named mutants
  red at their cells; `openspec validate fix-contrast-sites-3 --strict`,
  the vocabulary, typos at the recorded count 2 green; the UI review
  reads the before and after pairs (both themes, 1440 and 390) at the
  two mounts and two styleguide sections item 2's box moves and the
  five words that change ink.
