## ADDED Requirements

### Requirement: The nav badge's defect lanes clear AA on every nav surface

The Defects rail badge's two lane chips SHALL measure at least 4.5:1
(text on its composited fill) on every nav surface they sit on (the
rail's rest, the row's hover, the active band and its hover, the bottom
bar's tab at the compact tier) in both themes: `.defect-open` and
`.defect-suggested` in `NavBadge.vue`. They SHALL keep the status-tone
stadium grammar, the lane glyph beside the count and the lane's tinted
pair; the shared status text tokens SHALL NOT be stepped. The chip SHALL
paint its own opaque ground (the canvas token) so the row's band and
hover no longer show through it. The contrast gate
(`web/tests/statusContrast.spec.ts`) SHALL read the chip's rule for that
ground and measure both lanes' text over the tint-on-canvas pair, in
both themes, at or above 4.5, and SHALL hold no pinned value under that
floor.

#### Scenario: The light active band clears AA

- **WHEN** the Defects page renders at 1440 in the light theme with the
  Defects nav row active
- **THEN** both chips measure at least 4.5:1, and an axe scan scoped to
  the side nav reports no `color-contrast` violation

#### Scenario: The gate holds the floor, not a pinned value

- **WHEN** the contrast gate runs after this change
- **THEN** the two lanes' text measures at least 4.5:1 over its ground in
  both themes and no pinned value under 4.5 remains; restoring today's
  chip (its ground gone) reds the gate

#### Scenario: The look is the lane's

- **WHEN** the badge renders on the rail
- **THEN** each chip is still a stadium in its lane's tint, the lane
  glyph beside the count, and the defect view's own chips are unchanged

### Requirement: The shell's named sites meet the keyboard and touch floors

The Milestones row menu's trigger (`MilestoneRowMenu.vue`) SHALL be
named "Actions for <milestone name>". On a coarse pointer, Milestones'
Re-derive, Show archived and New milestone actions and the crumb's root
link at the compact tier SHALL have a hit area of at least 44 px tall
(the crumb's icon-only root 44 px wide as well). Visual geometry on a
fine pointer SHALL NOT change.

#### Scenario: The row menu's trigger is named

- **WHEN** the Milestones page renders with row menus
- **THEN** each row menu's trigger is announced "Actions for <milestone
  name>", and an axe scan reports no `button-name` violation

#### Scenario: The floor holds at Milestones and in the crumb

- **WHEN** Milestones and the shell render at 390 with touch on
- **THEN** Re-derive, Show archived, New milestone and the crumb's root
  link each measure a hit area of at least 44 px tall

### Requirement: Standing axe cells for the review's four sites

The a11y gate (`web/tests/visual/a11y.vis.ts`) SHALL scan Milestones,
Settings › General in the project scope and in the global scope, the
builder in edit mode (at the tiers where it renders), and the side nav
on the Defects page (a cell scoped to the side-nav element, never to
`#main`). Each cell SHALL report zero serious or critical violations and
SHALL add no entry to the known list.

#### Scenario: The four sites are clean

- **WHEN** the a11y gate runs after this change
- **THEN** Milestones, Settings General (both scopes), the builder and
  the Defects nav badge report zero serious or critical violations, and
  `a11y-known.json` gains no entry

#### Scenario: A regression on a site reds its cell

- **WHEN** the Milestones trigger's name, the file input's label, the
  builder item's role or the chip's pair is reverted
- **THEN** the site's cell fails naming the rule (`button-name`,
  `label`, `aria-required-parent` or `color-contrast`)
