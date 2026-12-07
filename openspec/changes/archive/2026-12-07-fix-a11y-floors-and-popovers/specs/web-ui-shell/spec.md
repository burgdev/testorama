## ADDED Requirements

### Requirement: The nav badge's defect lanes clear AA on every nav surface

RULED by the owner's word of 2026-12-07 ("yes", ledgered; the owner's steer, verbatim: "The title Defects in the left navbar is cutoff (with ...) when I have 99+ suggestions and defects. Can we better add the badges? Maybe dont add the icon, just two numbers with different colors?"): the Defects item's badge SHALL be ONE stadium holding two numbers, the
OPEN count first and the SUGGESTED count second, each in its lane's
tinted pair (the defect view's own lane colours, the owner's 2026-11-22
ruling), with NO glyph, a thin divider between them (a gap of the
badge's own ground, wide enough that a whole device pixel of ground
renders at 1x — 2px, since one css pixel straddles two device pixels
when the row's fractional widths land the gap off-grid) and the counts
capped at 99+ as today. The two numbers SHALL be separated by one
whitespace text node in the badge's DOM (fix round 2: without it the
row's visible text glues the digits — "Defects 312" at 3 and 12 — and
the name rule below survives only where the cap's plus signs split the
tokens). The
order and the divider are the non-colour cue ("status never colour
alone"); the nav link's accessible name SHALL carry the full meaning
(the open and suggested counts in words) AND the badge's shown forms as
part of the name — the label, then the shown (capped) numbers exactly
as the chip renders them, then the words, so the row's visible text is
part of its accessible name (WCAG 2.5.3, axe's
`label-content-name-mismatch` reads the row's visible text — label and
digits — and requires it inside the name, contiguously; the row renders
one plain space between the label and the badge cluster and one between
the numbers so the visible text tokenizes separately) — and the badge SHALL carry a
`title`. The link's own `title` (its hover tooltip) SHALL carry the
WORDS ONLY form (the label and the counts in words, never the shown
forms: a mouse user already sees the numbers on screen; fix round 2) —
and so shall the bottom bar's tab links, which carry the same name. A lane alone is one number in the same stadium. The label SHALL
never be truncated for the badge: at 99+ and 99+ the item's label
renders whole at the expanded rail's width, in both themes, and so does
"Test runs" with its badge (the side-nav cell forces the new-runs count
to the cap too, so that leg measures a real capped badge). Each number SHALL measure at least 4.5:1
(text on its composited fill) on every nav surface it sits on (the
rail's rest, the row's hover, the active band and its hover, the bottom
bar's More sheet) in both themes: `.nav-badge-num.defect-open` and
`.nav-badge-num.defect-suggested` in `NavBadge.vue`; the shared status
text tokens SHALL NOT be stepped. The badge SHALL paint its own opaque
ground (the canvas token) so the row's band and hover no longer show
through it. The contrast gate (`web/tests/statusContrast.spec.ts`) SHALL
read the badge's rule for that ground and measure both lanes' text over
the tint-on-canvas pair, in both themes, at or above 4.5, and SHALL hold
no pinned value under that floor.

#### Scenario: The light active band clears AA

- **WHEN** the Defects page renders at 1440 in the light theme with the
  Defects nav row active
- **THEN** both numbers measure at least 4.5:1, and an axe scan scoped
  to the side nav reports no `color-contrast` violation

#### Scenario: The gate holds the floor, not a pinned value

- **WHEN** the contrast gate runs after this change
- **THEN** the two lanes' text measures at least 4.5:1 over its ground in
  both themes and no pinned value under 4.5 remains; restoring today's
  chip (its ground gone) reds the gate

#### Scenario: The look is the lane's

- **WHEN** the badge renders on the rail
- **THEN** it is one stadium, each number in its lane's tint, no glyph,
  and the defect view's own chips are unchanged

#### Scenario: One badge, two numbers, no glyph (the owner's steer, 2026-12-07)

- **WHEN** the project holds 150 open defects and 1211 suggestions and
  the expanded rail renders at 1440, in both themes
- **THEN** the Defects item holds ONE badge of two numbers, "99+" in the
  open lane's colour then "99+" in the suggested lane's, a thin divider
  between them and no glyph in its DOM; the link's name reads "Defects
  99+ 99+: 150 open defects, 1211 suggestions" — the shown pair right
  behind the label, then the counts in words — and an axe scan of the
  side nav reports no `label-content-name-mismatch` (restoring the
  words-only name reds it); the badge's title keeps the counts in
  words; reverting to the two-chip form, or restoring a glyph, reds the
  pin

#### Scenario: The name holds at an uncapped two-lane pair too

- **WHEN** the counts read 3 and 12 (uncapped, both lanes live) and the
  expanded rail renders at 1440
- **THEN** the side-nav axe scan reports no `label-content-name-mismatch`
  (the name reads "Defects 3 12: 3 open defects, 12 suggestions" and the
  row's visible text tokenizes "Defects 3 12"); deleting the whitespace
  text node between the two numbers reds the scan (the digits glue to
  "312"), and so it would at 2/2, 12/3, 99/99 and the raw demo's own
  counts — the side-nav cell scans the uncapped pair beside the 99+ pair

#### Scenario: The hover tooltip speaks to humans

- **WHEN** a mouse user hovers the Defects label
- **THEN** the link's `title` reads the words-only form ("Defects, 150
  open defects, 1211 suggestions"), never the shown forms; the
  accessible name is unchanged

#### Scenario: The label is never truncated for the badge

- **WHEN** both counts read 99+ at the expanded rail's width, in both
  themes
- **THEN** the "Defects" label's `scrollWidth` does not exceed its
  `clientWidth` (no ellipsis), and the same holds for "Test runs" with
  its badge; the side-nav axe cell measures exactly that for both
  labels (the pin: the two-chip revert — the wider cluster — squeezes
  the label and reds it)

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
