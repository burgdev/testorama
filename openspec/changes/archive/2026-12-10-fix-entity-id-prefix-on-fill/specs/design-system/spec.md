# design-system Specification (delta)

## ADDED Requirements

### Requirement: An entity id's prefix steps on every fill that reaches it

`TorEntityId`'s root (`.tor-eid`) SHALL carry the prefix's ink:
`--color-text-muted` at rest, and the prefix span (`.tor-eid-pfx`) SHALL
declare no colour of its own (it inherits the root's; the tail keeps
`--color-text-primary`). A fill that reaches an id SHALL step the prefix
to `--color-text-secondary`, at least 4.5:1 in each theme (the
muted-on-fill law, L21), and the step-up SHALL stand IN THE FILL'S OWN
FILE as the law's step-up shape (G5) with the id's root as the muted
part: each comma part exactly two compounds, the fill rule's whole comma
part (at rest, or carrying `:hover` or `:focus-visible` alone, as the
stepped sites' hover parts do) then `.tor-eid`, counting more classes
than `.tor-eid`, declaring a colour of its own, each selector leading
its own line, the hover and the keyboard-focus parts first and the
at-rest part last, declared after the fill rule, its comment naming the
law, the change and the measures.
The primitive's own fills (the interactive chip's `:hover` and
`:active`) SHALL pair their ink in the same rule as the fill and keep
the chip's own opaque ground under it (the rest rule's
`--color-bg-primary`, the tint a layer above it), so the pair is the
same on every surface, a banded row included.
`ui/TorEntityId.vue` SHALL name no host's class (DESIGN.md §2.1, one
direction of dependency; L5's principle), and a host's scoped rule
reaches the id's root alone (it carries the host's scope). Outside the
primitive's own file, no host SHALL declare a `color` on a rule whose
every comma part is one class-only compound equal to a class a
`TorEntityId` mount carries (its static `class` tokens): the root's
tier is the primitive's alone. The chip variant's own opaque background
(`--color-bg-primary`) is not a fill under this law. An `aria-disabled`
row's id SHALL keep the disabled grammar's exemption (as the picker's
linked mark does): under the row's 0.7 opacity neither of the
prefix's two tiers reaches 4.5:1 (muted off the cursor, secondary on
it), and no pin measures it.

This is the muted-on-fill law's first finding inside the per-file
scanner's blind set (a child component's own muted word under a
parent's fill, fix-l21-scanner-class-fills design 9) and the shape its
remedy takes; the cross-file grammar line that reads it mechanically is
its own change, never a list and never a waiver.

#### Scenario: The Defects picker's cursor row in the dark theme

- **WHEN** the Defects picker's panel is open in the dark theme, at 1440
  or at 390, and the cursor stands on an ENABLED option (the
  keyboard's, or the pointer's: the option's `mousemove` sets the same
  state)
- **THEN** the id's prefix on that row reads `rgb(184, 194, 193)`
  (`--color-text-secondary` in the dark theme) on the cursor's fill over
  the panel's overlay (`#465050` by the contrast gate's math), at least
  4.5:1 (about 4.56:1; the muted tier read 3.67:1), the tail stays
  primary, and axe over `.tor-pop` reports no colour-contrast failure on
  the id; the hover row and the selected row (`aria-selected`) are that
  same row

#### Scenario: The match row in the light theme

- **WHEN** a failure's match row (`ResultDefectLinks`'s `.rdl-primary`,
  a fill at rest) renders in the light theme, at rest and then under the
  pointer
- **THEN** the prefix reads `rgb(70, 81, 79)` (`--color-text-secondary`
  in the light theme) on the row's resting fill over the section's
  canvas (about 5.94:1; the muted tier read 4.42:1) and on its hover
  fill (about 5.50:1; it read 4.09:1)

#### Scenario: The primitive's own chip under the pointer

- **WHEN** an interactive chip (`variant="chip"` with an action) is
  under the pointer, then pressed, on any surface or banded row
- **THEN** its prefix reads `--color-text-secondary` on the chip's own
  fill over the chip's own ground: about 6.07:1 in the light theme and
  5.62:1 in the dark theme under the pointer (the muted tier read
  4.52:1 in each over that ground), about 5.70:1 and 4.86:1 pressed
  (4.24:1 and 3.92:1), the same pair on the History list's base row,
  declared in the same rules as the fill

#### Scenario: The chip's ground repainted reds the page

- **WHEN** a state rule of the interactive chip replaces the chip's
  ground with the translucent fill again (the tip's shape)
- **THEN** the journey's History cell reads under 4.5:1 in the dark
  theme on the base row (about 3.86:1 hovered, 3.46:1 pressed) and the
  primitive's source pin fails naming the ground

#### Scenario: At rest no pixel moves

- **WHEN** an id renders on any of the four surfaces with no fill
  reaching it, before and after this change
- **THEN** the prefix is `--color-text-muted` (light `rgb(89, 100, 99)`,
  dark `rgb(162, 175, 174)`) and the tail `--color-text-primary`,
  identical before and after: 6.04:1 light and 6.35:1 dark on the
  overlay, 5.75 and 7.72 on `--color-bg-primary`, 5.19 and 8.22 on the
  canvas

#### Scenario: A step-up dropped reds the gate and the page

- **WHEN** any host step-up is removed from its file
- **THEN** the contrast gate's site for it fails and its walk counts the
  pair as skipped (counted, never the muted ink measured as a pass),
  and the journey's cell for that row
  reads the muted tier again (the picker's cursor row 3.67:1 in the dark
  theme, axe naming `.tor-eid-pfx`)

#### Scenario: The prefix given its own colour again reds the page

- **WHEN** `.tor-eid-pfx` declares `color: var(--color-text-muted)`
  again (the hosts' step-ups then reach the root alone)
- **THEN** the primitive's source pin fails ("the prefix declares no
  colour") and the journey's cells read the muted tier on every filled
  row

#### Scenario: A host colour on the id's root reds the gate

- **WHEN** a host declares a `color` on a rule whose only compound is a
  class an id mount carries (`.rdl-cand-id { color: … }`)
- **THEN** the contrast gate's root-colour walk fails naming the file
  and the selector

#### Scenario: A step-up outside the shape reds the gate

- **WHEN** a host step-up carries an intermediate compound, an extra
  class, an attribute or a `:deep()` wrapper, or its fill rule is
  renamed or loses its fill token
- **THEN** the contrast gate's shape cell fails naming the step-up; and
  the primitive's style names no class but its own (a host's class
  there is a tier violation by DESIGN.md §2.1, L5's principle)

#### Scenario: The disabled row keeps its exemption

- **WHEN** the keyboard's cursor stands on an `aria-disabled` option
- **THEN** the prefix there reads the secondary token through the same
  step-up, under 4.5:1 by the row's 0.7 opacity (about 3.2:1 in both
  themes), an inactive component's text (WCAG 1.4.3's exception), and
  no pin measures it
