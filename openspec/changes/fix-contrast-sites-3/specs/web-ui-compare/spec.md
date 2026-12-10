# web-ui-compare Specification (delta)

## MODIFIED Requirements

### Requirement: Matrix mode is a parameter table
The matrix rail SHALL is a compact TABLE: columns = ONLY the parameters
that VARY across the variants (constants collapse into one muted
"Shared:" caption); cells differing from the base read the
--tor-diff-* tokens (the table previews the parameter diff), and ON THE
TARGET ROW (the accent fill) a differing cell's VALUE reads
`--color-text-primary` over the mark's own wash and radius
(fix-contrast-sites-3: the mark's ink read 4.40:1 in the light theme
over the rail and 4.42:1 over the base menu, its wash stacked on the
accent fill; the primary tier reads 12.40:1 and 12.46:1 light, 8.24:1
and 7.51:1 dark); the
current variant is INCLUDED and carries the base mark (glyph + text);
column headers sort. Labels ride the HistoryKeyPicker columns. The
base-picker popover is the same table.

DATA: the listing is fetched ONCE with the opt-in parameters field
(`GET /testruns/{run}/results?fields=parameters` — the backend field
this change adds; `parameters: [{name, value}]` per item, absent for
others, byte-identical envelopes without the opt-in). Group-by (when
≥2 params vary): any varying param, the grouped column moves to the
group header (status capsules, worst-first) with a "Compare with
base" quick action; `?group=` persists (replace). Filters: status
chips, one facet dropdown per VARYING param, "Differs from base",
text over values.

The report's Matrix tab renders the SAME table component (the
current variant included and marked base, the CompareButton leading)
so the tab is matrix mode's preview.

#### Scenario: the table

- **WHEN** a matrix test with 3 variants (2 varying params, 1 shared)
  opens in matrix mode
- **THEN** the rail shows 2 param columns + the Shared caption, the
  current variant's row carries the base mark, and a differing cell
  reads the diff tokens

#### Scenario: A differing value on the target row

- **WHEN** the matrix rail renders with a target, or the base menu opens
  on the matrix mode, at 1440 or at 390, in either theme
- **THEN** a differing cell on the target row keeps its wash and radius
  and its value reads `--color-text-primary` (at least 4.5:1 on the
  wash over the accent fill: about 12.40:1 light over the rail, 12.46:1
  over the base menu, 8.24:1 and 7.51:1 dark, where the mark's ink read
  4.40:1 and 4.42:1 in the light theme), the differing cells of every
  other row keep the mark's ink, and axe's color-contrast fires on no
  word of the target row; with the step-up dropped the journey's target
  cell reds in the light theme (axe naming the differing value at about
  4.37:1 over the rail) and the contrast gate's two sites fail

#### Scenario: the wire field

- **WHEN** the results list is requested without ?fields=parameters
- **THEN** the envelope is byte-identical to before; WITH the opt-in
  each item carries its parameter pairs (nil for none — never an
  empty array)

