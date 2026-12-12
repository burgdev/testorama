# web-ui-compare Specification (delta)

## MODIFIED Requirements

### Requirement: A quiet word on the compare modes' filled rows reads the secondary text tier

A quiet word of the compare modes SHALL read `--color-text-secondary`
on a row whose fill arrives at rest through a state class bound in
`:class`, and on the same rows under the pointer (`:hover`: a hover
part of each step-up rule, the master's ruling beside the law, whose
grammar reads at-rest fills alone), and `--color-text-muted` on a
plain row:
the muted-on-fill law (design-system's L21) applied where its landed
scanner cannot see. The plain rule SHALL keep the muted token, the
step-up SHALL name the token and never a literal, and the words SHALL
be these:

- the history rail's target row (`CompareModeView.vue`,
  `.cmv-hist-row.target`): the base mark (`.cmv-basemark`), the "this
  attempt" mark (`.cmv-hist-current`), the meta line's duration
  (`.cmv-hist-meta`; its date already reads secondary) and the
  run-property chips (`.cmv-dimchip`; a label chip already reads
  secondary);
- the base menu's chosen row (`.cmv-baseopt.on`): the row's meta
  (`.cmv-baseopt-meta`), whether a plain span (the default row, a
  run's row) or the `TorMetaLine` host of the history rows (the
  step-up's specificity wins over both the view's plain rule and the
  primitive's own secondary one);
- the parameter table's target row (`ParamVariantTable.vue`,
  `.pvt-row.target`): the variant labels (`.pvt-label`), in the matrix
  rail and in the base menu alike; and the row's "Set as base" verb
  (`.pvt-setbase`: a muted word under the row's at-rest fill whenever
  it shows, under the pointer and the row's keyboard focus), through
  TWO rules (fix-contrast-sites-3, the master's ruling: the
  muted-on-fill law's at-rest case, which the scanner misses through
  the verb's own `background: none`) — `.pvt-row.target .pvt-setbase`
  reading `--color-text-secondary` (6.98:1 light and 6.96:1 dark over
  the rail, 7.02:1 and 6.29:1 over the base menu, where the muted tier
  read 5.20:1 and 5.60:1, 5.22:1 and 5.07:1), then
  `.pvt-row.target .pvt-setbase:hover` reading `--color-text-primary`
  (the verb's own hover kept: 11.17:1 light and 6.36:1 dark over the
  rail; one rule alone would dim it to 5.51:1 and 4.10:1 there);
- the parameter table's base row (`ParamVariantTable.vue`,
  `.pvt-row.base`): the same variant labels, in the matrix rail, in
  the base menu and in the report's Matrix tab alike. THE BASE ROW'S
  TINT (the ruling this change carries, closing the sites change's
  deferral): the row's fill is the selected tint `--tor-row-selected`,
  a non-activation emphasis band OUTSIDE the muted-on-fill law's fill
  family (the design-system's token list keeps the accent, control,
  nav and status fills; the tint stays a token of its own, retired for
  activations, its values as ruled — teal-600 at 20 percent light, the
  neutral raised-over-text dark mix); the base row qualifies by this
  requirement's own letter (the fill arrives at rest through the
  `base` key bound in `:class`), and the sites list was cut short by
  the carried mis-measure. Measured with the contrast gate's math on
  each site's own composite, each word's secondary tier SHALL measure
  at least 4.5:1 in BOTH themes (the accent fill reads 5.07:1 and up
  under the muted tier and 6.29:1 and up under the secondary one; the
  selected tint reads 4.46:1 light over the rail's raised surface,
  4.48:1 light over the base menu's overlay and 4.28:1 light over the
  report pane's primary surface under the muted tier — UNDER AA in the
  light theme, the carried measure corrected — and 4.54:1 dark by the
  gate's sRGB blend (4.85:1 as the browser paints the oklab mix);
  under the secondary tier it reads 5.99:1, 6.02:1 and 5.75:1 light
  and 5.64:1 dark by the blend (6.04:1 painted): there the step is the
  law's licence, as the grouping picker's picked row was).

The base mark never renders on a target row (the target is never the
base: the compare page's own grammar), and its step-up's at-rest part
is the scanner's shape with no pixel to move (its hover part moves one:
the base row's mark reads secondary under the pointer); the other five
words change colour on their filled row. Measured with the contrast
gate's math on each site's own composite, each word's secondary tier
SHALL measure at least 4.5:1
in BOTH themes (the accent fill reads 5.07:1 and up under the muted
tier and 6.29:1 and up under the secondary one on the tip: there the
step is the law's licence, as the grouping picker's picked row was).
The base row under the
pointer keeps the tint (the at-rest part stands after the hover part
at equal specificity — the emphasis survives the cursor) and its
labels step through the shared hover part, with no fill change.

THE HISTORY RAIL's "SET AS BASE" VERB AND ROW HOVER JOIN THIS LAW
(fix-compare-shell-contrast):

- the history rail's target row (`CompareModeView.vue`,
  `.cmv-hist-row.target`, over `CompareShell.vue`'s `.csh-rail`
  `--color-bg-raised` ground): the "Set as base" verb (`.cmv-setbase`:
  a muted word with `background: none`, hidden at rest and revealed on
  row hover or row focus-within, under the row's at-rest accent fill)
  SHALL step through TWO rules declared after `.cmv-setbase:hover`,
  matching `ParamVariantTable.vue`'s `.pvt-setbase` —
  `.cmv-hist-row.target .cmv-setbase` reading `--color-text-secondary`
  (6.98:1 light and 6.96:1 dark on `#e3efef` / `#1c3830`, where muted
  read 5.20:1 and 5.60:1), then `.cmv-hist-row.target .cmv-setbase:hover`
  reading `--color-text-primary` (11.17:1 light and 6.36:1 dark on
  `#cad6d6` / `#425a53`: one rule alone outranks `.cmv-setbase:hover`
  and drops the hovered verb box to 5.51:1 light and 4.10:1 dark, under
  AA in the dark theme). Plain `.cmv-setbase` SHALL keep
  `--color-text-muted` and `background: none`.
- the history rail's row hover (`CompareModeView.vue`,
  `.cmv-hist-row:hover`, declared BEFORE `.cmv-hist-row.target` so the
  target row keeps `--color-accent-bg-subtle` under the pointer): the
  rule SHALL paint `var(--color-row-bg-hover)` (the package's row-hover
  wash, `#1658790f` light and `#9ebff012` dark -> `#eef3f5` / `#242f32`
  over `.csh-rail`, matching `ParamVariantTable.vue`'s `.pvt-row:hover`,
  outside L21's fill family), never `--color-control-bg-hover` (which
  painted `#e0e2e2` / `#414a49`, putting `.cmv-setbase` at 4.72:1 light
  and 4.05:1 dark and `.cmv-hist-run` at 4.76:1 light and 4.31:1 dark —
  both under AA in dark — and stacking a doubled control-hover wash
  `#606868` under `.cmv-setbase:hover` at 4.85:1 dark). On
  `--color-row-bg-hover`, plain `.cmv-setbase` keeps muted at 5.48:1
  light and 6.08:1 dark painted (5.49 / 6.07 by the gate's blend),
  `.cmv-hist-run` reads 5.53:1 light and 6.47:1 dark (5.54 / 6.46),
  `.cmv-setbase:hover` reads `--color-text-primary` at 11.77:1 light
  and 6.80:1 dark (11.79 / 6.79 on `#d4dadb` / `#495255`), and the
  existing stepped quiet words keep their grouped hover-and-target rule
  at 7.37:1 light and 7.55:1 dark (7.38 / 7.54). `CompareShell.vue`'s
  `.csh-rail` keeps `--color-bg-raised` unchanged.

#### Scenario: The history rail's target row

- **WHEN** the compare page opens in history mode with a base pinned,
  so the attempt the reader came from is the target
- **THEN** on that row "this attempt", the duration and the run-property
  chips read `--color-text-secondary` in the theme's value
  (`rgb(184, 194, 193)` dark, `rgb(70, 81, 79)` light) and measure at
  least 4.5:1 on the accent fill over the rail's raised surface (6.96:1
  dark and 6.98:1 light by the gate's unrounded math); the other rows'
  same words keep the muted token; the date and the label chips read
  the secondary tier they read before this change

#### Scenario: The base menu's chosen row, the host included

- **WHEN** the base menu opens in history mode (the chosen row's meta a
  `TorMetaLine`) and in defect mode (plain spans)
- **THEN** the chosen row's meta reads `--color-text-secondary` in the
  theme's value and measures at least 6.29:1 on the accent fill over
  the panel's overlay; the other rows' meta keeps the muted token,
  the history rows' host included

#### Scenario: The parameter table's target row

- **WHEN** the matrix rail renders with a target, and the base menu
  opens on the matrix mode
- **THEN** the target row's labels read `--color-text-secondary` in the
  theme's value in both placements and measure at least 4.5:1 on the
  accent fill over the rail's raised surface and over the panel's
  overlay; the other rows' labels keep the muted token

#### Scenario: The target row's "Set as base" verb

- **WHEN** the matrix rail renders with a target, or the base menu
  opens on the matrix mode, and the pointer rests on the target row
  (or the row takes the keyboard's focus), at 1440 or at 390, in
  either theme
- **THEN** the verb reads `--color-text-secondary` on the accent fill
  (about 6.98:1 light and 6.96:1 dark over the rail, 7.02:1 and
  6.29:1 over the base menu); with the pointer on the verb's own box
  it reads `--color-text-primary` on its own hover wash over the
  accent fill (about 11.17:1 light and 6.36:1 dark over the rail);
  the PLAIN row's hover keeps the muted tier (the package's row wash
  is outside the law's family: 5.48:1 light and 6.08:1 dark); with
  the first rule dropped the contrast gate's two sites fail on their
  pinned numbers and the source law; with the hover rule dropped its
  third site reads under AA in the dark theme (about 4.10:1)

#### Scenario: The parameter table's base row

- **WHEN** the matrix rail renders with the base pinned (with a target
  chosen and without one), the base menu opens on the matrix mode, or
  the report's Matrix tab renders the current variant, at 1440 and at
  390, in both themes
- **THEN** the base row's labels read `--color-text-secondary` in the
  theme's value in every placement and measure at least 4.5:1 on the
  selected tint over each surface it paints on (5.99:1 light over the
  rail, 6.02:1 light over the base menu's overlay, 5.75:1 light and
  6.04:1 dark over the report pane's primary); the tinted row's other
  words keep their tokens and measure at least 4.5:1 — the chip's ink
  over its own accent wash on the tint, the rest on the row's
  composite (the base chip 5.37:1 light over the rail, 5.41:1 over the
  base menu and 5.20:1 over the report pane, 4.95:1 dark: the thinnest
  word on the row; the durations 5.99:1 light and 6.04:1 dark; the
  parameter values 12.14:1 light and 9.37:1 dark at 1440, 5.75:1
  light and 6.04:1 dark in the 390 sheet, where they read the
  secondary tier); the labels keep the secondary tier under the
  pointer while the
  tint survives it; the tinted row's words' inks are never color-alone
  (the chip's word carries the base meaning)

#### Scenario: The gate measures the stepped words and reads the source law

- **WHEN** the contrast gate's walk runs with the base-row sites among
  its list (the rule that reaches each word on its filled row, its ink
  on the selected tint composited over the row's surface, per theme;
  the gate's fill kinds gain the selected tint: teal-600 at 20 percent
  light over the site's surface token, the dark neutral mix — raised
  at 85 percent over text-primary — composited opaque in the gate's
  sRGB blend, 58, 66, 66, where the browser's oklab paint is 53, 62,
  62, both above AA; any literal that does not composite kept
  fail-closed: the
  pair skips, counted, and the walk reds)
- **THEN** each site measures at least 4.5:1 in both themes and none is
  skipped; the source law finds each of the thirteen step-up selector
  parts (the seven at-rest and their six hover parts: the base row's
  at-rest part rides the target row's hover part) naming
  `--color-text-secondary` and never a literal, and each plain
  rule still naming the muted token; with a step-up part dropped its
  source-law pin fails while its number reads the muted tier — 5.07:1
  and up on the accent fills, where the source law alone is the gate,
  and 4.46:1 light and 4.54:1 dark on the selected tint, where the
  number reds too; and the journey battery's compare cell scans the matrix rail (a
  base pinned, a target chosen) and the open base menu with axe in both
  themes, color-contrast green on the tinted row's real words (the base
  chip, the durations, the parameter values), reds when a live drift
  drops one under AA

#### Scenario: The history rail's target row "Set as base" verb

- **WHEN** the compare page opens in history mode with a base pinned and a target selected, at 1440 or at 390, in either theme, and the pointer rests on the target row (or the row takes keyboard focus)
- **THEN** `.cmv-setbase` is hidden at rest (no at-rest pixel moves); on target-row hover and keyboard focus it is visible, reads `--color-text-secondary`, and measures at least 4.5:1 on the accent fill over `.csh-rail` (about 6.98:1 light and 6.96:1 dark); with the pointer on `.cmv-setbase`'s own box it reads `--color-text-primary` and measures at least 4.5:1 (about 11.17:1 light and 6.36:1 dark); axe `color-contrast` fires on no node of the target row and withholds no verdict
- **AND** with `.cmv-hist-row.target .cmv-setbase` dropped the contrast gate's source law and pinned numbers red and L21's narrowed own-background scan reds naming `CompareModeView.vue` and `.cmv-setbase`; with `.cmv-hist-row.target .cmv-setbase:hover` dropped the verb box reads under AA in dark (about 4.10:1; axe about 4.08:1) and both the contrast gate and the journey red

#### Scenario: The history rail's plain and base rows under the pointer

- **WHEN** the compare page opens in history mode at 1440 or at 390, in either theme, and the pointer rests on a plain history row, on a plain row's `.cmv-setbase` box, or on the base row
- **THEN** `.cmv-hist-row:hover` paints `var(--color-row-bg-hover)` over `.csh-rail`'s `--color-bg-raised` (`#eef3f5` light, `#242f32` dark), declared before `.cmv-hist-row.target` so a hovered target row keeps `--color-accent-bg-subtle`; on a plain row hovered `.cmv-setbase` keeps `--color-text-muted` at least 4.5:1 (about 5.48:1 light and 6.08:1 dark painted; 5.49 / 6.07 gate), `.cmv-hist-run` measures at least 4.5:1 (about 5.53:1 light and 6.47:1 dark), `.cmv-setbase:hover` reads `--color-text-primary` at least 4.5:1 (about 11.77:1 light and 6.80:1 dark on `#d4dadb` / `#495255`), and axe `color-contrast` passes every visible word of the plain and base hovered rows with zero violations and zero incomplete nodes
- **AND** with `.cmv-hist-row:hover` reverted to `var(--color-control-bg-hover)` the contrast gate's source law and dark AA pins red (`.cmv-setbase` 4.05:1 and `.cmv-hist-run` 4.31:1) and the journey's dark axe scan fires on both words on a plain row (at 1440 and 390) and on `.cmv-hist-run` on the base row at 1440 (at 390 `.cmv-hist-run` clips to zero width beside `.cmv-hist-current`); with `.cmv-hist-row:hover` moved after `.cmv-hist-row.target` the rule-order pin reds
