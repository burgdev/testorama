# Design — fix-compare-shell-contrast

The batch law (A16): one class (compare shell history contrast and L21's
narrowed own-background arm that guards its verb), one proposal, one
design with a section per item, one lane, one code review (GLM-5.4), ONE
UI review (A18: pixels move on hover and focus; GLM-5.3 per A19). Code
is cited by symbol, never line number; test mechanics are the
implementer's (A4). Limit: 400 lines or fewer. ROUND 1 of the spec's
review folded: `row-hover` per-kind guard in `compositeFill` and
`m-row-hover` (F1), `H5`'s declared-fill wiring and `H2`'s red oracle
(F2), and the 390 base-row `.cmv-hist-run` clip qualifier (F3).

## 0. The measure's rig (tip `49ebc8a3`; `~/.tmp-ci/csc-spec-logs/`)

HOW. Fresh build of `49ebc8a3` in the clone by hand without `pnpm
install` (`scripts/gen-web-buildinfo.sh`, `pnpm run build`,
`scripts/gen-embed.sh`, `go build`) under `scripts/compile-slot.sh`
(`build-tip.log`); private server on `127.0.0.1:8984`, pid recorded,
stopped cleanly via `scripts/stop-recorded-pid.sh`. Dedicated fixture
project `csc-hist` (three testruns of one testcase: latest = base,
middle = target, oldest = plain). Playwright at 1440 and 390 in light
and dark (`measure-tip.mjs`, `measure-tip.json`; Option A verified in
real cascade order in `measure-verify.mjs`, `measure-option-a.json`):
computed colour, full ancestor background chain composited in sRGB, WCAG
ratio, axe `color-contrast` over each row, and PNG pixel crops on `.csh-rail`
(`shots/tip-*.png`, agreeing within 1 RGB level of 255: dark `#1c382f`
vs `#1c3830`, `#414949` vs `#414a49`, `#606767` vs `#606868`; light
`#e2eeef` vs `#e3efef`, `#e0e2e2` exact, `#c7caca` vs `#c7cbcb`). Note:
for `--color-row-bg-hover` (`#1658790f` light / `#9ebff012` dark), Chrome
serialises `getComputedStyle` alpha to 2 decimals (`0.06` / `0.07`)
while the gate uses exact `0x0f/255` and `0x12/255` — both composite to
the same rounded hex (`#eef3f5` / `#242f32`, `#d4dadb` / `#495255`) and
agree within 0.01 ratio. Scanner 7a measured via in-memory bundle of
`scan.ts` over `web/src/**` (`probe-7a.mjs`, `probe-7a-census.mjs`).
Standing unit baseline (`baseline-unit.log`): 4 files, 373 passed, 1
skipped.

| # | Site (over `.csh-rail` `--color-bg-raised`) | Before (live L / D) | After live (L / D) | Gate math (L / D) | Gate hex (L / D) |
|---|---|---|---|---|---|
| H1 | `.cmv-setbase` on `.cmv-hist-row.target` (`accent-subtle`) | 5.20 / 5.60 | **6.98 / 6.96** | 6.98 / 6.96 | `#e3efef` / `#1c3830` |
| H2 | `.cmv-setbase:hover` on `.cmv-hist-row.target` (`accent-subtle`, `control-hover`) | 11.17 / 6.36 (trap 5.51 / **4.10**) | **11.17 / 6.36** | 11.17 / 6.36 | `#cad6d6` / `#425a53` |
| H3 | `.cmv-setbase` on plain `.cmv-hist-row:hover` (`row-hover`) | 4.72 / **4.05** (axe **4.03**) | **5.48 / 6.08** | 5.49 / 6.07 | `#eef3f5` / `#242f32` |
| H4 | `.cmv-hist-run` on plain/base `.cmv-hist-row:hover` (`row-hover`) | 4.76 / **4.31** (axe **4.29**) | **5.53 / 6.47** | 5.54 / 6.46 | `#eef3f5` / `#242f32` |
| H5 | `.cmv-setbase:hover` on plain `.cmv-hist-row:hover` (`row-hover`, `control-hover`) | 10.19 / 4.85 (doubled wash) | **11.77 / 6.80** | 11.79 / 6.79 | `#d4dadb` / `#495255` |

## 1. The history rail's "Set as base" verb (item 1)

**Finding.** `.cmv-setbase` in `CompareModeView.vue` declares
`background: none` and `color: var(--color-text-muted)`, hidden at rest
(`visibility: hidden`) and revealed by `.cmv-hist-row:hover .cmv-setbase`
and `.cmv-hist-row:focus-within .cmv-setbase`. On the target row
(`.cmv-hist-row.target`, `--color-accent-bg-subtle` arriving at rest via
`:class`), it is a muted word under an at-rest law fill (L21). The
landed scanner missed it only through its own-background exemption
(`fix-contrast-gate-mechanics` §8 item 2).

**Measure.** Rendered inside `CompareShell.vue`'s `.csh-rail`
(`--color-bg-raised`: `#fcfdfd` light / `#1b2424` dark), NOT the canvas:
on `.cmv-hist-row.target` (`#e3eeef` / `#1c3830`), muted reads **5.20:1
light and 5.60:1 dark** at 1440 and 390 on both row hover and row
keyboard focus (`.cmv-hist-row.target` stands after `.cmv-hist-row:hover`
at equal specificity, so hovering a target row keeps the accent fill).
THE ONE-RULE TRAP (measured live in `c6_trap_no_twin`): adding
`.cmv-hist-row.target .cmv-setbase` `(0,3,0)` alone outranks
`.cmv-setbase:hover` `(0,2,0)`, dimming the hovered verb box
(`accent-subtle` then `control-hover`, `#cad6d6` / `#425a53`) to
secondary: **5.51:1 light and 4.10:1 dark** (axe **4.08:1**, under AA in
dark).

**Ruling.** TWO rules declared after `.cmv-setbase:hover`, matching
`ParamVariantTable.vue`'s `.pvt-setbase` (`fix-contrast-sites-3` §1, the
sibling rail in the same `.csh-rail`) and the G5 two-compound step-up
shape (`fix-entity-id-prefix-on-fill` R1):
1. `.cmv-hist-row.target .cmv-setbase { color: var(--color-text-secondary); }`
   — **6.98:1 light / 6.96:1 dark** (H1), withdrawn by L21's G5 arm once
   7a turns on.
2. `.cmv-hist-row.target .cmv-setbase:hover { color: var(--color-text-primary); }`
   — **11.17:1 light / 6.36:1 dark** (H2), keeping the verb's own hover
   ink and killing the one-rule trap.

Plain `.cmv-setbase` keeps `--color-text-muted` and `background: none`;
at rest it stays `visibility: hidden` (0 pixels moved at rest).

## 2. The history rows' hover (item 2)

**Finding.** `.cmv-hist-row:hover` in `CompareModeView.vue` paints
`var(--color-control-bg-hover)` (12.1% light / 18.6% dark of
`--color-text-primary`) over `CompareShell.vue`'s `.csh-rail`
(`--color-bg-raised`). On a plain hovered row `.cmv-setbase` read 4.72:1
light and 4.05:1 dark — under AA in the dark theme.

**Measure (live on `49ebc8a3`, 1440 and 390).** Painting
`--color-control-bg-hover` (`#e0e2e2` / `#414a49`) over the entire row
causes THREE dark-mode defects on the live page:
- `.cmv-setbase` (muted): **4.72:1 light / 4.05:1 dark** (axe **4.03:1**,
  FAIL in dark).
- `.cmv-hist-run` (the run link, `--color-link-text` `#046c73` /
  `#27ca85`): **4.76:1 light / 4.31:1 dark** (axe **4.29:1**, FAIL in
  dark on plain hovered rows at 1440 and 390 and on the hovered base
  row at 1440; at 390 `.cmv-hist-run` clips to zero width beside
  `.cmv-hist-current` — surfaced by measuring live).
- `.cmv-setbase:hover` on a plain hovered row stacks TWO
  `--color-control-bg-hover` washes (`#c7cbcb` / `#606868`), pulling
  primary ink down to **10.19:1 light / 4.85:1 dark**.
- The four already-stepped quiet words (`.cmv-basemark`,
  `.cmv-hist-current`, `.cmv-hist-meta`, `.cmv-dimchip`) read 6.34:1 /
  5.03:1.

**Ruling (Option A, ACCEPTED): `.cmv-hist-row:hover` paints
`var(--color-row-bg-hover)`.** Design basis: the sibling rail in the
same `CompareShell.vue` `.csh-rail` (`ParamVariantTable.vue`'s
`.pvt-row:hover`, `fix-contrast-sites-3` §1), the run-compare rail
(`ChangeList.vue`'s `.clist-row:hover`), and the house list-row
primitive (`TorListRow.vue`, `STYLEGUIDE.md` "The list row", plus 25
other row surfaces). The package defines `--color-row-bg-hover` as
`#1658790f` light and `#9ebff012` dark -> `#eef3f5` / `#242f32` over
`--color-bg-raised`:
- `.cmv-setbase` keeps `--color-text-muted` on plain row hover (exact
  parity with `.pvt-setbase`, outside L21's fill family): **5.48:1 light
  / 6.08:1 dark** live (5.49 / 6.07 gate; H3).
- `.cmv-hist-run` moves to **5.53:1 light / 6.47:1 dark** live (5.54 /
  6.46 gate; H4), closing the live dark axe failure on both plain and
  base hovered rows without distorting link colour on row hover.
- `.cmv-setbase:hover` on a plain hovered row (`row-hover` then
  `control-hover` -> `#d4dadb` / `#495255`) moves to **11.77:1 light /
  6.80:1 dark** live (11.79 / 6.79 gate; H5), eliminating the doubled
  control-hover wash and matching `.pvt-setbase:hover` to the hundredth.
- The existing 8-line grouped step-up rule (`.cmv-hist-row:hover` and
  `.cmv-hist-row.target` for `.cmv-basemark`, `.cmv-hist-current`,
  `.cmv-hist-meta`, `.cmv-dimchip`) stays untouched so
  `compareAnatomy.spec.ts` and `CLASS_FILL_HISTORY` stay green (its
  stale comment updates to name `--color-row-bg-hover` and 7.37 / 7.55).
- `.cmv-hist-row:hover` stays BEFORE `.cmv-hist-row.target`, so hovered
  target rows preserve `--color-accent-bg-subtle`. Live axe across all
  six row states at 1440 and 390 in both themes: **0 violations, 0
  incomplete, every visible word passes**.
- Contrast gate (`statusContrast.spec.ts`): adds `'row-hover'` ->
  `'--color-row-bg-hover'` to `FillKind` / `FILL_SLOT`, with an
  explicit `kind === 'row-hover'` branch in `compositeFill` reading
  `alphaHexLiteral` ALONE (mirroring `diff-subtle`'s per-kind guard;
  `'pressed'` stays untouched, so a token-hued or two-token
  `color-mix()` drift skips instead of falling through `fillMix` /
  `fillTwoMix` — closing the residual noted in `fix-contrast-sites-3`
  §8 item 3).

**Rejected alternatives (measured live).** (a) Keeping
`--color-control-bg-hover` on `.cmv-hist-row:hover`, stepping
`.cmv-setbase` on `:hover`, and giving `.cmv-setbase:hover` a dark
overlay ground (the ghost-verb shape from `fix-narrow-tier-overflow`
item 7): tested live (`c1`, `c2`, `c3` in `measure-tip.json`) — leaves
`.cmv-hist-run` failing live axe at **4.29:1 dark** on every hovered
plain and base row, forcing link-colour distortion and three extra rules
to fight one wrong row-hover token. (b) Changing `CompareShell.vue`'s
`.csh-rail` ground off `--color-bg-raised`: violates DESIGN.md's
four-step surface ramp and shifts every Matrix, History, and Defect rail
pixel (`CompareShell.vue` stays read-only).

## 3. L21's narrowed own-background exemption (item 3: cut 7a)

**Finding.** In `web/tests/designLaw/scan.ts`, L21's per-file arms
(arms 2 and 3) skip any muted rule declaring `background` or
`background-color` regardless of value. `background: none` and
`transparent` paint no surface, so an ancestor's fill shows through; the
blanket skip hid both `ParamVariantTable.vue`'s `.pvt-setbase` and
`CompareModeView.vue`'s `.cmv-setbase`. Cut from
`fix-contrast-gate-mechanics` (§8 item 1) solely because hard rule 9
forbade landing it while `.cmv-setbase` remained unstepped.

**Measure (`49ebc8a3`, with 7b landed; `probe-7a-census.mjs`).**
- **85** non-fill muted rules declaring own `background` /
  `background-color` reach arms 2 and 3: **13** surfaces
  (`--color-bg-canvas` ×6, `--color-bg-raised` ×4, `--color-bg-primary`
  ×2, `--color-bg-overlay` ×1) and **72** non-surfaces (`none` ×69,
  `transparent` ×3).
- **0** arm-2 hits; **79** with 0 arm-3 placements; **6** with arm-3
  placements (every one `background: none`): **4** same-element-only
  (`ResultDefectLinks.vue` `.rdl-chiprow .rdl-kind`,
  `ResultsTreeSidebar.vue` `.tree-rail-btn`,
  `VirtualProjectsSection.vue` `.space-chip.mixed, .space-chip.none`,
  `DashboardView.vue` `.pc-space.dim`), withdrawn as before; **2**
  ancestor-only — `ParamVariantTable.vue` `.pvt-setbase` (2 placements,
  already withdrawn by G5) and `CompareModeView.vue` `.cmv-setbase` (1
  placement, unstepped on the tip).
- **Verdict**: **1** hit on `49ebc8a3` (`.cmv-setbase`); **0** hits once
  item 1 lands; dropping `.pvt-row.target .pvt-setbase` reads **1** hit
  (previously hidden). All 12 `known/*.json` slices stay empty.

**Ruling (7a, lifted whole from `fix-contrast-gate-mechanics` round 0
plus round 1 F3's arm-2 and `background-color` acceptance).** A muted
block's own `background` or `background-color` (the last such
declaration in the block, ending on a semicolon or on the block's close)
withdraws a placement under a fill ANCESTOR — in BOTH arm 2
(compound-descendant) and arm 3 (template arm) — ONLY when the declared
value is a SURFACE: one `var(--color-bg-…)` token, or an opaque colour
literal (a 3- or 6-digit hex, or a named CSS colour that is no keyword:
never `none`, `transparent`, `inherit`, `initial`, `unset`, `revert`,
`revert-layer`, `currentcolor`). `none`, `transparent`, the keywords, an
alpha hex (4- or 8-digit), a function (gradient, `color-mix()`, `rgb()`,
`oklch()`), a multi-token shorthand, and any other token keep the
ancestor placement (withdrawn only by G5). A placement on the muted
element's OWN element (`sameElement`) through its own fill rule is
withdrawn by any own `background` / `background-color` as before,
without hiding a companion ancestor placement. G7's child-root
own-background check keeps its pinned limit (§8 item 3).

## 4. The shape, verbatim (`CompareModeView.vue` style block alone)

```css
.cmv-hist-row:hover {
  background: var(--color-row-bg-hover);
}
.cmv-hist-row.base {
  cursor: default;
}
.cmv-hist-row.target {
  background: var(--color-accent-bg-subtle);
}
/* ... after .cmv-setbase:hover ... */
.cmv-hist-row.target .cmv-setbase {
  color: var(--color-text-secondary);
}
.cmv-hist-row.target .cmv-setbase:hover {
  color: var(--color-text-primary);
}
```

Each change carries a comment naming L21, this change, the sibling
precedent (`ParamVariantTable.vue`), and the measured ratios; the stale
hover-measure line in the grouped step-up rule's comment updates to name
`--color-row-bg-hover` (its 8 selector lines untouched).
`CompareShell.vue` takes no edit.

## 5. The pins and their mutants (A4)

| # | Unit | The pin | The mutant that reds |
|---|---|---|---|
| H1 | `statusContrast.spec.ts` (sibling list) | `.cmv-setbase` on `.cmv-hist-row.target` over `.csh-rail` (`accent-subtle`): winner `.cmv-hist-row.target .cmv-setbase` (`--color-text-secondary`), rest `.cmv-setbase` (`--color-text-muted`), >= 4.5:1, pinned 6.98 light / 6.96 dark (`#e3efef` / `#1c3830`) | `m-H1`: drop `.cmv-hist-row.target .cmv-setbase` -> source law and pinned numbers red (reads muted 5.20 / 5.60) and O3 reds |
| H2 | `statusContrast.spec.ts` (sibling list) | `.cmv-setbase:hover` on `.cmv-hist-row.target` (`accent-subtle` then `control-hover`): winner `.cmv-hist-row.target .cmv-setbase:hover` (`--color-text-primary`), fallbacks `[.cmv-hist-row.target .cmv-setbase, .cmv-setbase:hover]`, >= 4.5:1, pinned 11.17 light / 6.36 dark (`#cad6d6` / `#425a53`) | `m-H2`: drop `.cmv-hist-row.target .cmv-setbase:hover` (one-rule trap) -> fallback reads secondary 5.51 light / **4.10 dark** (AA floor reds dark, pinned numbers and source law red both) |
| H3 | `statusContrast.spec.ts` (sibling list) | `.cmv-setbase` on plain `.cmv-hist-row:hover` over `.csh-rail` (fill kind read from `.cmv-hist-row:hover`'s own declaration -> `row-hover`): plain rule `--color-text-muted`, >= 4.5:1, pinned 5.49 light / 6.07 dark (`#eef3f5` / `#242f32`) | `m-H3`: revert `.cmv-hist-row:hover` to `--color-control-bg-hover` -> reads 4.72 light / **4.05 dark** (AA floor reds dark, pinned numbers and H-fill red) |
| H4 | `statusContrast.spec.ts` (sibling list) | `.cmv-hist-run` on plain/base `.cmv-hist-row:hover` over `.csh-rail` (same declared fill -> `row-hover`): `--color-link-text`, >= 4.5:1, pinned 5.54 light / 6.46 dark (`#eef3f5` / `#242f32`) | `m-H3`: revert `.cmv-hist-row:hover` to `--color-control-bg-hover` -> reads 4.76 light / **4.31 dark** (AA floor reds dark, pinned numbers red) |
| H5 | `statusContrast.spec.ts` (sibling list) | `.cmv-setbase:hover` on plain `.cmv-hist-row:hover` (same declared fill -> `row-hover`, then `control-hover`; all three hover sites `H3`–`H5` derive their row-hover layer from `.cmv-hist-row:hover`'s own `background` declaration and skip/red on any unknown token or literal): `--color-text-primary`, >= 4.5:1, pinned 11.79 light / 6.79 dark (`#d4dadb` / `#495255`) | `m-H3`: revert `.cmv-hist-row:hover` to `--color-control-bg-hover` -> reads 10.19 light / 4.85 dark (`#c7cbcb` / `#606868`: pinned numbers and hex red) |
| H-shape | `statusContrast.spec.ts` | H1 and H2 each stand in one rule after `.cmv-setbase:hover`, head `.cmv-hist-row.target` is a `FILL_BG` rule declared before them, H2's second compound `.cmv-setbase:hover` is a `FILL_BG` rule declared before it; plain `.cmv-setbase` keeps `--color-text-muted` and `background: none`; walk prints 10 measured, 0 skipped, 0 below | intermediate compound, extra class, wrong order, or literal ink -> shape/source pin reds |
| H-fill | `statusContrast.spec.ts` | `row-hover` resolves `--color-row-bg-hover` (`#1658790f` light / `#9ebff012` dark) via an explicit `kind === 'row-hover'` branch in `compositeFill` reading `alphaHexLiteral` ALONE (mirroring `diff-subtle`; `'pressed'` untouched), composites to `#eef3f5` / `#242f32` over `--color-bg-raised`; a six-digit opaque hex, a token-hued `color-mix()` drift, a two-token `color-mix()` drift, `rgb()`, or `oklch()` on `--color-row-bg-hover` skips H3–H5 (counted, walk reds); `.cmv-hist-row:hover` declares `var(--color-row-bg-hover)` BEFORE `.cmv-hist-row.target` | `m-H3` (wrong hover token) reds; `m-order` (`.cmv-hist-row:hover` moved after `.cmv-hist-row.target`) reds; `m-row-hover` (per-kind `kind === 'row-hover'` guard dropped from `compositeFill` so `row-hover` falls through `fillMix` / `fillTwoMix` as `'pressed'` does): token-hued and two-token `color-mix()` drifts measure instead of skipping -> RED |
| O1 | `designSystemLaw.fixtures.spec.ts` | 7a fixtures — **arm 3**: `.label` under `.row.on` flags for `none`, `transparent`, `background-color: transparent`, all CSS keywords (`inherit`, `initial`, `unset`, `revert`, `revert-layer`, `currentcolor`), 4-/8-digit alpha hex, `linear-gradient()`, `color-mix()`, `rgb()`, `oklch()`, multi-token shorthand, non-surface token (`--tor-diff-bg-subtle`), and `background: var(--color-bg-primary); background-color: transparent;` (last wins); passes for `var(--color-bg-*)`, `background-color: var(--color-bg-raised)`, semicolon-less trailing `var(--color-bg-canvas)`, `#fcfdfd`, `#fff`, `white`, `background: none; background-color: var(--color-bg-overlay);`, and G5 step-up; same-element `.chip.dim` (`background: none`) over `.chip` passes alone and flags if also under an unstepped fill ancestor. **Arm 2** (compound-descendant): `.row.on .label` with `background: none` or `background-color: transparent` flags; with `background` or `background-color` surface passes | `m-O1a` (blanket skip restored): `none` fixtures pass; `m-O1b` (only `none`/`transparent` rejected): gradient/alpha/keyword/wash fixtures pass; `m-O1c` (skip left ahead of arm 2): arm-2 `none` fixture passes; `m-O1d` (same-element withdrawal dropped): `.chip.dim` flags; `m-O1e` (first decl or required `;`): multi-decl / semicolon-less fixtures fail |
| O3 | `designSystemLaw.spec.ts` | On the landing tree L21 reads 0, all 12 `known/*.json` slices empty with 0 waivers; in-memory self-checks: dropping `.cmv-hist-row.target .cmv-setbase` from `CompareModeView.vue` reads 1 naming `CompareModeView.vue` and `.cmv-setbase`; dropping `.pvt-row.target .pvt-setbase` from `ParamVariantTable.vue` reads 1 naming `ParamVariantTable.vue` and `.pvt-setbase` | `m-O1a` (blanket skip restored): both in-memory self-checks return `[]` -> RED |
| J1 | `compare-matrix-contrast.e2e.ts` | Dedicated self-seeded project `csc-hist` (3 testruns of one testcase), light & dark, 1440 & 390: target row `.cmv-setbase` hidden at rest, secondary & >= 4.5:1 on row hover/focus, primary & >= 4.5:1 on verb box hover, axe 0 violations/0 incomplete; plain row hovered `.cmv-setbase` muted & >= 4.5:1, `.cmv-hist-run` >= 4.5:1, `.cmv-setbase:hover` primary & >= 4.5:1, axe 0 violations/0 incomplete; base row hovered axe 0 violations/0 incomplete (1440 reads `.cmv-hist-run`; at 390 `.cmv-hist-run` clips to zero width beside `.cmv-hist-current`) | `m-H1` reds target-row colour; `m-H2` reds target verb box dark (4.10 / axe 4.08); `m-H3` reds dark axe on plain row at 1440 and 390 (`.cmv-setbase` 4.03 + `.cmv-hist-run` 4.29) and on `.cmv-hist-run` on the base row at 1440 (at 390 `.cmv-hist-run` clips beside `.cmv-hist-current`) |

## 6. The hazards

- **L21 gate order and known lists (hard rule 9)**: turning on 7a BEFORE
  item 1 lands reds `designSystemLaw.spec.ts` with 1 hit
  (`CompareModeView.vue` `.cmv-setbase`). Item 1 lands first (or in the
  same commit); all 12 `known/*.json` slices stay empty with 0 waivers.
  O3 pins both `.cmv-setbase` and `.pvt-setbase` in memory, and H1–H5
  plus J1 pin both themes (light and dark).
- **The one-rule specificity trap**: `.cmv-hist-row.target .cmv-setbase`
  `(0,3,0)` outranks `.cmv-setbase:hover` `(0,2,0)` and drops the verb's
  own hover box to 4.10:1 dark unless `.cmv-hist-row.target
  .cmv-setbase:hover` stands after it (pinned by H2 and J1).
- **Rule order**: `.cmv-hist-row:hover` MUST remain declared BEFORE
  `.cmv-hist-row.target` at equal specificity `(0,2,0)` so hovering a
  target row keeps `--color-accent-bg-subtle` (pinned by H-fill).
- **Standing test pins**: `compareAnatomy.spec.ts` asserts an exact
  8-line match on the grouped `.cmv-hist-row:hover`/`.target` rule
  (untouched); `SITES_3` (12 sites / 24 pairs) and
  `CLASS_FILL_QUIET_WORDS` keep their exact counts (H1–H5 use a sibling
  list).
- **Visual baselines**: `web/tests/visual/__screenshots__/` holds 0
  snapshots of `CompareModeView` or `CompareShell`, and at-rest pixels
  do not move (`.cmv-setbase` is hidden at rest; `:hover` is transient):
  **0 visual baseline PNGs move**.

## 7. The zones (disjoint)

- Z1 `web/src/views/CompareModeView.vue` — style block alone (items 1
  and 2: `.cmv-hist-row:hover` token, two `.cmv-setbase` target rules,
  comments). `CompareShell.vue` is READ-ONLY (surface owner, no edit).
- Z2 `web/tests/designLaw/scan.ts`,
  `web/tests/designSystemLaw.fixtures.spec.ts`,
  `web/tests/designSystemLaw.spec.ts` — item 3 (7a surface helper, arms
  2 and 3, O1, O3).
- Z3 `web/tests/statusContrast.spec.ts` — `row-hover` fill kind +
  sibling block (`H1`–`H5`, `H-shape`, `H-fill`).
- Z4 `web/tests/journey/compare-matrix-contrast.e2e.ts` — `J1` (history
  rail cells).
- Z5 docs: `web/STYLEGUIDE.md` (L21 law paragraph) and
  `web/styleguide/audit.md` (L21 own-background sentence).
- NOT touched: `CompareShell.vue`, `ParamVariantTable.vue`,
  `TorEntityId.vue`, `CaseRunGroups.vue`, `tokens.css`, `brand.css`,
  `base.css` (ghost verb untouched), every other view, every template
  and script, `known/*.json`, visual baselines.

## 8. Returned, never absorbed (each with its owner)

1. **`.cmv-defopt:hover .cmv-defopt-meta`** (`CompareModeView.vue`):
   hover-only defect-picker option inside `.cmv-defmenu`
   (`--color-bg-overlay`): `--color-control-bg-hover` puts muted at
   **4.74:1 light / 3.67:1 dark** (secondary 6.37 / 4.56). Outside this
   batch's three items. OWNER: next contrast sites batch.
2. **`CaseRunGroups.vue` `.crg-run:hover`** (defect rail inside
   `.csh-rail`): `--color-control-bg-hover` over `--color-bg-raised`
   puts `.crg-time` (muted) at **4.72:1 light / 4.05:1 dark**. Outside
   this batch's zone ("NOT any other view"). OWNER: next contrast sites
   batch.
3. **G7's child-root own-background check** (`l21CrossFilePlacements` in
   `scan.ts`): `TorCopyButton.vue` declares `background: none` and has 0
   at-rest fill placements on `49ebc8a3`. DISPOSITION: stays G7's pinned
   limit; its own scanner change if a muted `background: none` component
   ever mounts under an at-rest fill.
4. **Same-element own-background specificity order** (arm 3): a muted
   rule less specific than its own element's fill rule is withdrawn by
   `background: none` (0 offenders among the 4 same-element-only own-bg
   rules on `49ebc8a3`). DISPOSITION: pinned limit (carried from
   `fix-contrast-gate-mechanics` round 0 §8).
5. **`audit.md`'s stale "custom-surface licence" paragraph**: OWNER
   daily micro (A13); untouched here.

## 9. The deltas and UI verification (rule 8, A18, A19)

**Deltas** (`~/.tmp-ci/csc-spec-logs/build-deltas.py`, pure additions,
**0 lost words**): `design-system` MODIFIED twice — "The ratchet's known
lists are empty and the audit-cluster-2 debt is closed" (+412 words, 0
lost, +1 scenario: 7a) and "The contrast gate's resolver, literal
readers and walk read the cascade's own shapes" (+213 words, 0 lost, +1
scenario: `row-hover`); `web-ui-compare` MODIFIED once — "A quiet word
on the compare modes' filled rows reads the secondary text tier" (+675
words, 0 lost, +2 scenarios: `.cmv-setbase` and `.cmv-hist-row:hover`).

**UI verification (A18, A19)**: GLM-5.3 UI review over before/after
pairs on one clean seed at 1440 and 390 in both themes (localStorage
cleared): at-rest history rows 0-px identical; hovered/focused target
row, hovered target verb box, hovered plain row, hovered plain verb box,
and hovered base row verified with screenshots and axe (0 violations).
