# Fix compare shell history contrast and narrow L21's own-background exemption (three items, one lane, one code review, one UI review)

## Why

THE MASTER's BRIEF (verbatim; the queue's `fix-compare-shell-contrast`,
the ledger's beats of Dec 11 at 14:33 and Dec 12 at 04:09): A16's batch
of THREE items — (1) THE SET-BASE VERB (`.cmv-setbase` in
`CompareModeView.vue`): rendered in the compare shell's rail on the
RAISED ground, not the canvas: its target reads 5.20:1 light and 5.60:1
dark muted (6.98 and 6.96 secondary), below the muted-on-fill law's
floor; (2) THE HISTORY ROWS' HOVER (`.cmv-hist-row:hover` in
`CompareShell.vue`'s `.csh-rail`): a plain row's hover wash 4.72:1 light
and 4.05:1 dark (under AA in the dark), the family's margin restored;
(3) THE GATE's 7a (the own-background exemption narrowed: the scanner
reads one site, this verb, once its step-up lands: the cut item's pins
`O1` and `O3`, its task and its delta sentence, now unblocked, with the
known list empty and staying empty after).

THE BATCH LAW (AGENTS.md, A16 to A19): one class (compare shell history
contrast and the exact L21 scanner arm that guards its verb), one
proposal, one design with a section per item, one implementation lane,
one code review (GLM-5.4), ONE UI review (A18: pixels move on hover and
focus in `CompareModeView.vue`; GLM-5.3 per A19; Claude reserved for the
train's batched confirmation).

MEASURED FIRST on a fresh build of the tip `49ebc8a3` (design 0; private
server on `127.0.0.1:8984`, stopped via `stop-recorded-pid.sh`;
Playwright at 1440 and 390 in both themes; computed chain, pixel RGB,
axe `color-contrast`, contrast-gate math, and an in-memory 7a scanner
prototype over `web/src`). Measuring live surfaced TWO additional facts
behind item 2: on a hovered plain or base history row in dark mode,
`.cmv-hist-run` (the run link, `--color-link-text`) ALSO fails axe
`color-contrast` at **4.31:1** (axe 4.29:1, under AA) on the same
`--color-control-bg-hover` wash (`#414a49`), and hovering `.cmv-setbase`
itself on a plain row stacks a DOUBLED control-hover wash (`#606868`),
pulling its primary ink down to **4.85:1 dark**.

## What Changes

One lane, one code review, one UI review, one landing by strict
pathspec. The three items:

- **1. THE HISTORY RAIL's "SET AS BASE" VERB (`.cmv-setbase` on
  `.cmv-hist-row.target` in `CompareModeView.vue`).** Rendered inside
  `CompareShell.vue`'s `.csh-rail` (`--color-bg-raised`, `#fcfdfd` light
  / `#1b2424` dark), hidden at rest and revealed on `:hover` and
  `:focus-within`. On the target row's at-rest accent fill
  (`--color-accent-bg-subtle`, `#e3eeef` / `#1c3830`), muted reads
  **5.20:1 light and 5.60:1 dark** — violating L21's muted-on-fill law
  (hidden from the scanner today only by `.cmv-setbase`'s `background:
  none`). THE RULING: TWO rules declared after `.cmv-setbase:hover`,
  matching `ParamVariantTable.vue`'s `.pvt-setbase` (the sibling rail in
  the same `CompareShell.vue` `.csh-rail`, `fix-contrast-sites-3` item 1)
  and the G5 two-compound shape (`fix-entity-id-prefix-on-fill`):
  `.cmv-hist-row.target .cmv-setbase` reads `--color-text-secondary`
  (**6.98:1 light and 6.96:1 dark**), then
  `.cmv-hist-row.target .cmv-setbase:hover` reads `--color-text-primary`
  (**11.17:1 light and 6.36:1 dark** on `#cad6d6` / `#425a53`). The
  second rule kills the one-rule specificity trap: alone, `(0,3,0)`
  outranks `.cmv-setbase:hover` `(0,2,0)` and drops the hovered verb box
  to **5.51:1 light and 4.10:1 dark** (axe 4.08:1, under AA in dark).
- **2. THE HISTORY ROWS' HOVER (`.cmv-hist-row:hover` in
  `CompareModeView.vue`, painted in `CompareShell.vue`'s `.csh-rail`).**
  At the tip `.cmv-hist-row:hover` paints `var(--color-control-bg-hover)`
  (`#e0e2e2` light / `#414a49` dark over `--color-bg-raised`), failing
  live axe in dark on TWO words on a plain row — `.cmv-setbase`
  (**4.72:1 light / 4.05:1 dark**, axe 4.03) and `.cmv-hist-run`
  (**4.76:1 light / 4.31:1 dark**, axe 4.29) — failing live axe on
  `.cmv-hist-run` on the hovered base row at 1440 (4.29; at 390
  `.cmv-hist-run` clips to zero width beside `.cmv-hist-current`), and
  doubling the wash
  under `.cmv-setbase:hover` (**10.19:1 light / 4.85:1 dark**). THE
  RULING: align `.cmv-hist-row:hover` to `var(--color-row-bg-hover)`
  (`#1658790f` light / `#9ebff012` dark -> `#eef3f5` / `#242f32` over
  `.csh-rail`), declared BEFORE `.cmv-hist-row.target` so a hovered
  target row keeps `--color-accent-bg-subtle`. This matches
  `ParamVariantTable.vue`'s `.pvt-row:hover` (in the same `.csh-rail`),
  `ChangeList.vue`, and `TorListRow.vue` + 25 other row surfaces: plain
  `.cmv-setbase` keeps muted at **5.48:1 light / 6.08:1 dark** (5.49 /
  6.07 gate), `.cmv-hist-run` moves to **5.53:1 / 6.47:1** (5.54 / 6.46
  gate), `.cmv-setbase:hover` moves to **11.77:1 / 6.80:1** (11.79 /
  6.79 gate on `#d4dadb` / `#495255`), the four already-stepped quiet
  words read **7.37:1 / 7.55:1** (their 8-line grouped rule kept intact
  for `compareAnatomy.spec.ts`), and live axe reports **0 violations**
  across every state at 1440 and 390 in both themes. The contrast gate
  gains the fail-closed `row-hover` 8-digit-hex fill kind
  (`--color-row-bg-hover`), guarded per-kind in `compositeFill` through
  `alphaHexLiteral` alone (mirroring `diff-subtle`; `pressed` untouched).
- **3. THE L21 SCANNER's OWN-BACKGROUND EXEMPTION (7a, lifted from
  `fix-contrast-gate-mechanics` design 8).** Cut from that change behind
  item 1 under hard rule 9, now unblocked. On `49ebc8a3` (with 7b
  landed), 85 non-fill muted rules declare an own `background` or
  `background-color` reaching arms 2 and 3 (13 surfaces, 72 non-surfaces;
  0 arm-2 hits; 6 with arm-3 placements: 4 same-element-only, 2
  ancestor-only — `.pvt-setbase` already stepped by G5, `.cmv-setbase`
  the sole hit). Narrowing the exemption so only a surface
  (`var(--color-bg-…)` or an opaque 3-/6-digit hex or non-keyword named
  colour; last declaration wins; optional trailing semicolon) withdraws
  ancestor placements in arms 2 and 3 (keeping same-element withdrawal
  as before) reads **1** before item 1 and **0** once item 1 lands. All
  twelve `known/*.json` slice files stay empty with zero waivers.

**RETURNED, never absorbed (design 8, each with its owner):**
`.cmv-defopt:hover .cmv-defopt-meta` in `CompareModeView.vue` (4.74:1
light / 3.67:1 dark muted over `.cmv-defmenu` overlay; queued to the
next contrast batch); `CaseRunGroups.vue`'s `.crg-run:hover` with
`.crg-time` muted (4.72:1 / 4.05:1 over `.csh-rail`; outside our views,
queued to the next contrast batch); G7's child-root own-background
check (`l21CrossFilePlacements`, e.g., `TorCopyButton.vue`, 0 at-rest
placements; stays G7's pinned limit); arm 3's same-element specificity
order (pinned limit); `audit.md`'s stale waiver paragraph (daily micro,
A13).

## What does NOT change

- `CompareShell.vue` stays untouched (`.csh-rail` keeps
  `--color-bg-raised`; Matrix and Defect rails move 0 pixels).
- No other view or component moves: `TorEntityId.vue`, `ParamVariantTable.vue`,
  `CaseRunGroups.vue`, `tokens.css`, `brand.css`, `base.css` (the ghost
  verb untouched), every template and script, and every `known/*.json`
  file stay untouched.
- Zero pixels move at rest on `CompareModeView.vue` (`.cmv-setbase` is
  `visibility: hidden` at rest; `.cmv-hist-row:hover` fires only under
  the pointer). Zero visual baselines under
  `web/tests/visual/__screenshots__/` cover `CompareModeView` or
  `CompareShell`, so zero baseline PNGs move.
- Standing contrast-gate lists (`CLASS_FILL_QUIET_WORDS`, `SITES_3`)
  keep their exact counts; this batch's five sites (`H1` to `H5`) ride
  a sibling list through the same measurer.

## Impact

- **Zones (design 7):** `web/src/views/CompareModeView.vue` (style
  block alone); `web/src/components/report/compare/CompareShell.vue`
  (read-only surface owner, no edit); `web/tests/designLaw/scan.ts`,
  `web/tests/designSystemLaw.fixtures.spec.ts`,
  `web/tests/designSystemLaw.spec.ts` (7a);
  `web/tests/statusContrast.spec.ts` (`row-hover` fill kind + sibling
  cells `H1` to `H5`); `web/tests/journey/compare-matrix-contrast.e2e.ts`
  (history-rail contrast cells `J1`); `web/STYLEGUIDE.md` and
  `web/styleguide/audit.md` (7a's grammar line).
- **Specs affected (cut via `build-deltas.py`, 0 words lost):**
  `design-system` MODIFIED twice ("The ratchet's known lists are empty
  and the audit-cluster-2 debt is closed" for 7a; "The contrast gate's
  resolver, literal readers and walk read the cascade's own shapes" for
  `row-hover`); `web-ui-compare` MODIFIED once ("A quiet word on the
  compare modes' filled rows reads the secondary text tier" for
  `.cmv-setbase` and `.cmv-hist-row:hover`).
- **The landing's proof:** focused unit slice green
  (`statusContrast.spec.ts`, `designSystemLaw.spec.ts`,
  `designSystemLaw.fixtures.spec.ts`, `compareAnatomy.spec.ts`);
  `compare-matrix-contrast.e2e.ts` green in both themes; every mutant
  of design 5 red and restored; `bash scripts/token-lint.sh`, the law
  specs (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`), `openspec validate fix-compare-shell-contrast
  --strict`, `bash scripts/check-vocabulary.sh`, `./devtool typos`, and
  `build-deltas.py --check` green; UI review (GLM-5.3) on before/after
  pairs at 1440 and 390 in both themes.
