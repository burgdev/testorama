# Fix the compare page's base row: its quiet labels step to the secondary tier on the selected tint

## Why

THE MASTER'S BRIEF (verbatim, the dispatch of 2026-12-10):
"THE FINDING (P2; found by the L21 sites spec's re-check:
`_work/briefs/spec-review-fix-l21-muted-words-on-class-fills.round2-prereview-glm54.md`,
its fold 3): on the compare page the BASE ROW's selected tint
(`--tor-row-selected`, outside the muted-on-fill law's fill family)
carries a muted label reading 4.46:1 in the LIGHT theme: under AA.
Carried, never absorbed, by the sites change."

THE CARRIED DEFERRAL. `fix-l21-muted-words-on-class-fills` (archived
2026-12-09) found the base row's tint, measured it, and ruled: "A
ruling on the family is the design system's; this measure travels with
it" — the change landed with the base row's words unmuted nowhere and
the ruling deferred. The sites change's own requirement already governs
"a row whose fill arrives at rest through a state class bound in
`:class`" — `.pvt-row.base`'s fill arrives through exactly such a
binding (`:class="{ base: v.rid === baseRid }"`) — but its words list
never gained the base row, because round 1 carried the claim that the
tint reads "near the surface's" pairs. That claim is wrong, and this
change's measure (design 1, on the tip `d048ecb4`, live browser plus
the gate's math agreeing) pins the truth:

- the muted label (`.pvt-label`, the plain muted rule) on the tint
  reads **4.46:1 light** over the rail, **4.48:1 light** over the base
  menu's overlay and **4.28:1 light** over the report pane's primary
  surface: UNDER AA in the light theme at every placement;
- dark passes thin: **4.85:1** as the browser paints the mix (4.54:1 by
  a plain sRGB blend);
- the secondary tier on the same composite reads **5.99 / 6.02 / 5.75
  light and 6.04 dark**: the step clears AA with margin everywhere.

## What changes

1. ONE comma part: `ParamVariantTable.vue`'s step-up rule (the sites
   change's own rule for this component) gains the at-rest part
   `.pvt-row.base .pvt-label` — the base row's variant labels read
   `--color-text-secondary` on the tint, in the matrix rail, in the
   base menu and in the report's Matrix tab alike. The plain
   `.pvt-label` rule keeps the muted token. The hover part already
   stands (the pointer steps the word on the base row exactly as on the
   target row).
2. The contrast gate (`web/tests/statusContrast.spec.ts`) gains the
   `row-selected` fill kind, the two base-row sites (rail, base menu)
   in its class-fill walk, the C4 compositors' pin, and the source-law
   pin for the new part.
3. A journey axe cell: the compare matrix (a base pinned, a target
   chosen), rail and open base menu, both themes, gating color-contrast
   on the tinted row's real words.

## What does NOT change

- **The tint's tokens stay as ruled.** `--tor-row-selected` keeps its
  values (teal-600 at 20 percent light — critic P1-1's "distinct band"
  ruling; the neutral raised-85/text-primary-15 dark — the web-brand
  review 4.2 ruling). Moving two ruled tokens to lift one word, when
  the landed grammar has thirteen stepped sites and the step clears AA
  with real margin, is the wrong trade. The design-system spec takes no
  delta: the tint stays OUTSIDE the law's fill family by its letter
  (the scanner's FILL_BG list) and by this ruling (a non-activation
  emphasis band, retired for activations, one live consumer —
  `base.css`'s own record).
- The target row's, history rail's and base menu's landed sites and
  numbers stand untouched; the law's grammar (G1–G6) stands untouched.
