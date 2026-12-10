# Design: fix-compare-base-row-tint-contrast

## 0. The brief and the measure's rig

The master's dispatch (2026-12-10, verbatim in the proposal) carries
the L21 sites spec's re-check fold 3; the order was measure, read,
rule, cut, pin. THE MEASURE: the tip `d048ecb4`, the clone's scratch
server on 127.0.0.1:8962 (a clean demo+journey seed plus a two-run
matrix fixture of one parameterized test, five variants), Playwright
over the served app; every pair the browser's computed colors with the
oklab mix resolved as Chrome serializes it, composited in sRGB, WCAG
ratio; the gate's token math reproduces every number.

The token: `--tor-row-selected` is `color-mix(in oklab,
var(--tor-teal-600) 20%, transparent)` light (`tokens.css` `:root`) and
`color-mix(in oklab, var(--color-bg-raised) 85%,
var(--color-text-primary) 15%)` dark (`brand.css`) — a DARK opaque mix
(it ignores its surface), a LIGHT 20-percent teal alpha wash. ONE live
consumer: `ParamVariantTable.vue`'s `.pvt-row.base` (`base.css` records
the retirement-for-activations: the token "survives only where a
surface marks a non-activation emphasis, e.g. a compare table's base
row").

The surfaces (read live): the rail `.csh-rail` =
`--color-bg-raised`; the base menu `.tor-pop` = `--color-bg-overlay`;
the report pane `.rp-right` = `--color-bg-primary`.

The composite (the browser-painted tint over the surface):

| placement | light | dark |
| --- | --- | --- |
| matrix rail (raised) | rgb(202, 224, 225) | rgb(53, 62, 62) |
| base menu (overlay) | rgb(202, 225, 226) | rgb(53, 62, 62) |
| report Matrix tab (primary) | rgb(198, 220, 221) | rgb(53, 62, 62) |

The words on the tinted base row (every state listed in §1.1; the
ink tokens read live off the page):

| word | token | light rail | light menu | light report | dark |
| --- | --- | --- | --- | --- | --- |
| variant labels `.pvt-label` (at rest) | muted | **4.46** | **4.48** | **4.28** | 4.85 |
| the same, secondary (the step) | secondary | 5.99 | 6.02 | 5.75 | 6.04 |
| the base chip `.pvt-base` (ink over its own accent wash on the tint; axe's reading) | nav-item-text-active | 5.37 | 5.41 | 5.20 | 4.95 |
| the duration `.pvt-c-dur` | secondary | 5.99 | 6.02 | 5.75 | 6.04 |
| the parameter values `.tor-mono` | primary (inherited) | 12.14 | 12.20 | 11.66 | 9.37 |

The muted tier is UNDER AA in the light theme at every placement; dark
passes thin (4.85 painted; 4.54 by a plain sRGB blend — both composite
paths agree above 4.5). The carried round-1 claim ("muted on it
measures near the surface's" — 6.01/7.01) is dead: the wash pulls the
pair 1.5 ratios below the surface's.

### 1.1 The states (live, both themes, 1440 and 390)

- SELECTED at rest: the tint on; the pairs above. HOVERED: the tint
  SURVIVES the pointer (`.pvt-row.base` stands after `.pvt-row:hover`
  at equal specificity — the sites change's placement note); the label
  steps through the shared hover part (5.99 light / 6.04 dark); the
  chip, durations and values keep their tokens. THE CURRENT BASE: the
  report's Matrix tab renders the same component with
  `baseLabel='current'` — the same tint, the same pairs. WITH and
  WITHOUT a compare: every pair is identical with a target hash and
  without one (the base row is never the target — the compare page's
  own grammar).

The band itself vs its surface reads 1.31–1.59: a UI-state emphasis
whose meaning rides the chip's WORD (never hue alone); the non-text 3:1
is not owed here and is not met — recorded, not contested. At 390 the
report's Matrix tab renders in the compact sheet: the same tint, the
durations on the same token (5.75/6.04) and the values reading the
secondary tier there (5.75/6.04 too, against 12.14/9.37 at 1440).

THE EVIDENCE: the scripts, JSON and 20 screenshots under
`~/.tmp-ci/cbt-spec-logs/{measure,shots}/` (never committed); the
scratch server's pid recorded, stopped only through `serve-stop.sh`.

## 2. The law and the family

The muted-on-fill law (L21) reads fills whose background is one of the
family tokens: the scanner's `FILL_BG` list is `--color-control-bg*`,
`--color-accent-bg-subtle`, `--color-nav-item-bg-active*`,
`--color-status-*-bg-subtle` (`designLaw/scan.ts`). `--tor-row-selected`
is NOT in the list: by the law's LETTER the tint is not a fill, and the
landed scan reads `ParamVariantTable.vue` clean today (the law specs
green at the tip — the G3 arm reads the `:class` binding but finds no
family fill rule to complete). The sites change asked whether the tint
should JOIN the family, carrying the question with a wrong number.

THIS RULING: the tint does NOT join the family — a non-activation
emphasis band (the selected-row law's retirement record), retired for
activations, one live consumer; admitting it to FILL_BG would put a
1.31–1.59-ratio band inside a TEXT-contrast law family and drag every
future consumer into the gate. The base row's words are governed by the
compare spec's own requirement, whose letter already covers "a row
whose fill arrives at rest through a state class bound in `:class`" —
the base row qualifies by that letter today; the sites list was cut
short by the carried mis-measure. The design-system spec takes no
delta.

## 3. THE RULING: the words step, the tokens stay

Two candidate fixes; the measure decides:

- **The tint's tokens** (a design-system ruling): lift muted-on-tint to
  4.5 by weakening the light wash (20 → ~17.5 percent) and tending the
  dark mix. REJECTED: it erodes critic P1-1's ruling ("20% teal reads
  as a distinct band"; accent-subtle sits at 10 percent — the selection
  band would blur into the target row's fill), it moves TWO ruled
  tokens to fix ONE word, and the dark side would move for nothing.
- **The words' step-up** (the landed grammar): the base row's labels
  join the step-up rule the sites change already wrote for this
  component — ONE comma part, `.pvt-row.base .pvt-label`, named
  `--color-text-secondary`, the plain rule keeping muted. ACCEPTED: the
  exact shape of the thirteen landed sites; AA cleared with margin at
  every placement (5.75 and up); the scanner needs nothing (the new
  part IS the step-up shape); the hover part already covers the
  pointer (the base row's word steps under the cursor today, with no
  fill change — the tint survives).

## 4. The fix's shape

1. `ParamVariantTable.vue`: the step-up rule's selector list gains the
   at-rest part (`.pvt-row:hover .pvt-label, .pvt-row.target .pvt-label,
   .pvt-row.base .pvt-label`); the comment names the tint, the ruling
   and the measures.
2. The gate (`statusContrast.spec.ts`): `FillKind`/`FILL_SLOT` gain
   `'row-selected'` → `--tor-row-selected`; the compositor resolves the
   light shape (hue-percent-transparent — parses today) and the dark
   opaque two-token mix (raised 85 over text-primary 15 — a new
   literal shape, blended opaque; the fail-closed law stands: a literal
   that does not composite skips the pair, counted, the walk reds).
   THE RESOLVER'S HOLE (round 2, verified by probe): the gate's
   `resolveWithTokens` reads tokens.css's theme blocks and `:root`
   before it ever falls to brand.css, and tokens.css's `:root` declares
   this slot — so for the DARK theme it hands back the LIGHT teal
   literal (the dark override lives in brand.css's
   `:root[data-theme='dark']`, which the chain never reaches), and
   `mixLiteral` parses that literal: nothing fails closed on it. A
   compositor dispatching on the literal's SHAPE would measure dark on
   a teal wash the browser never paints (about `#163234` over the
   rail) and stay green. The slot's dark resolution must reach
   brand.css's dark block before the compositor parses (the slot's own
   chain, or the chain's order mended for dark); C4's dark pin, read
   through the walk's own resolver, is the red that proves it, and the
   walk's dark lines print the neutral blend (`#3a4242`), never the
   wash. The walk's dark numbers are the blend's (5.64:1 secondary;
   the browser paints 6.04:1).
   Two sites join `CLASS_FILL_QUIET_WORDS` — the rail's and the base
   menu's base-row labels (CLASS_FILL_RAIL / CLASS_FILL_POPOVER), each
   with the step `['.pvt-row:hover .pvt-label', '.pvt-row.base
   .pvt-label']` (the last the at-rest winner). C4 pins the
   compositors; the source-law test names the new part secondary and
   the plain rule muted.
3. A journey axe cell (`web/tests/journey/compare-matrix-contrast.e2e.ts`,
   the audit-cells shape): self-seeded through the API (two results of
   one parameterized test — the seed-cbt.py shape), the matrix opened
   with the base pinned and a target chosen, axe over the rail and the
   open base menu, both themes, gating color-contrast on the tinted
   row's real words (the chip, the durations, the values). The labels
   do not render in the rail at the tip (§7.1), so the cell's honest
   mutant is a live drift, not the step-up.

## 5. The pins and their mutants (A4)

1. The source-law pin: `.pvt-row.base .pvt-label` names
   `--color-text-secondary`; the plain `.pvt-label` keeps muted.
   MUTANTS: the part dropped, the plain rule stepped wholesale, the
   token swapped for a literal → red naming the file.
2. The walk pin: both base-row sites measured, none skipped, each at
   least 4.5 in both themes. MUTANTS: a site dropped → the count reds;
   the fill unparseable → fail-closed red.
3. The C4 pin: row-selected is teal-600 at 20 percent light; the dark
   mix resolves both tokens. MUTANT: the percentage or a token
   drifted → red.
4. The axe cell: color-contrast green over the rail and the open base
   menu in both themes. MUTANT: the tint's light literal drifted
   darker drops the durations on the tinted row under 4.5 → red.

## 6. The zones (disjoint; nothing in flight — `openspec/changes/`
holds only the archive)

- `web/src/components/report/compare/ParamVariantTable.vue` — the
  step-up rule (one comma part + its comment).
- `web/tests/statusContrast.spec.ts` — FillKind/FILL_SLOT, the dark
  compositor, the two sites, C4, the source-law list.
- `web/tests/journey/compare-matrix-contrast.e2e.ts` — NEW, the axe
  cell.
- NOT touched: `tokens.css`, `brand.css`, `base.css`, the design-law
  grammar and its fixtures, every other component.

## 7. Found on the way, RETURNED unabsorbed (the master rules)

1. **The report Matrix tab's base row renders no label chips**: with
   the label columns chosen every variant row shows chips and the base
   row shows none — `dedupeVariantRows` drops the viewed variant's
   combination from `matrixRows` and `loadMatrixDocs` fetches docs for
   `matrixRows` only, so `matrixDims` finds no doc for the viewed id.
   When that lands, the chips will sit on the tint — this change's
   step-up already covers them. Its own change, its own brief; NOT
   absorbed here.
2. **"Set as base" on the dark hover fill**: `.pvt-setbase` (muted,
   hover/focus-within only, never on the base row) sits on the
   control-family hover fill and reads **4.05:1 dark** (4.72 light; the
   gate's sRGB measures, the component's own record) —
   under AA on dark hover. Off the tint, a transient state the law's
   at-rest letter does not read; the next site of the same shape.
   Returned with its measure; not fixed here.

## 8. The risks

- The gate's dark compositor is new machinery: the fail-closed law
  keeps any parse miss a red, never a green. The axe cell seeds its own
  data (the audit-cells shape is the proven one). The step-up's
  specificity (0,3,0) outranks the plain rule (0,1,0) and ties the
  target part — no placement can be both base and target (the computed
  refuses it), so the tie never decides. Journey greps: no surface
  renames; the compare journeys read the same grammar — nothing to
  re-pin.
