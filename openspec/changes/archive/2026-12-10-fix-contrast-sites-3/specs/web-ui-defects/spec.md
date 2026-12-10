# web-ui-defects Specification (delta)

## ADDED Requirements

### Requirement: The defect picker's Attach verb reads the hover tier on the cursor's row

The defect picker's Attach verb SHALL read `--color-text-primary` on
the cursor's row (the option row's `.rdl-cand-btn`, a
`.tor-btn.ghost.small`, in `ResultDefectLinks.vue`), through the step-up
`.rdl-cand.active .rdl-cand-btn` declared after the verb's rule
(fix-contrast-sites-3: the cursor's row is the row's hover state, and the
ghost family's own pairing for a label on a hover wash is the primary
tier). The verb's rest wash (`--color-control-bg`, the button family's)
stacks on the row's hover wash; under the secondary tier the label read
3.24:1 in the dark theme and 5.44:1 in the light theme on that stack over
the panel's overlay, and the primary tier reads 5.02:1 and 11.04:1. Off
the cursor the verb keeps the family's rest pairing, and the verb's own
hover rule (the family's, in `base.css`) is untouched.

#### Scenario: The cursor row's Attach verb

- **WHEN** the picker lists an enabled candidate and the keyboard's cursor,
  or the pointer, rests on that row, at 1440 or at 390, in either theme
- **THEN** the verb's label reads `--color-text-primary` (`rgb(232, 238,
  237)` dark, `rgb(21, 32, 31)` light) and measures at least 4.5:1 on its
  wash over the row's hover wash over the overlay (about 5.02:1 dark and
  11.04:1 light), and axe over `.tor-pop` reports no colour-contrast
  failure on the panel; with the step-up dropped the label reads the
  secondary tier again, the contrast gate's site fails and the journey's
  cell reds in the dark theme (axe naming `.rdl-cand-btn`, about 3.23:1)

#### Scenario: The gate measures the stacked washes

- **WHEN** `statusContrast.spec.ts` runs its sites list for this change
- **THEN** the verb's site is measured on a STACK of two fills (the row's
  control hover wash, then the verb's own control rest wash) composited
  over `.tor-pop`'s overlay, each layer fail-closed: with either layer's
  literal drifted the pair skips, is counted, and the walk reds

### Requirement: The match row's kind badge reads the nav active ink under the pointer

The match row's kind badge SHALL read `--color-nav-item-text-active`
under the pointer (`.rdl-kind` on `.rdl-primary`, in
`ResultDefectLinks.vue`: the accent ink `--color-intent-primary-text` on
the accent wash at rest), through the step-up `.rdl-primary:hover
.rdl-kind` declared after the badge's rule
(fix-contrast-sites-3, the R0-d step: the same ink in the light theme, one
step lighter in the dark). The badge's accent wash stacks on the row's
hover wash, and the accent ink read 4.27:1 in the dark theme there (4.97:1
in the light theme, unchanged by the step); the nav active ink reads 5.04:1
dark. At rest the badge keeps `--color-intent-primary-text` (5.35:1 light
and 4.90:1 dark on the row's rest wash).

#### Scenario: The match row's kind badge under the pointer

- **WHEN** a failure's match row renders and (a fine pointer) the pointer
  rests on it, in either theme
- **THEN** the badge reads `--color-nav-item-text-active` (`rgb(67, 217,
  157)` dark; the light theme's value the same teal-700 as before) and
  measures at least 4.5:1 (about 5.04:1 dark and 4.97:1 light), and axe
  over the section reports no colour-contrast failure; at rest it reads
  `--color-intent-primary-text` (about 4.90:1 dark); with the step-up
  dropped axe fires on `.rdl-kind` in the dark theme (about 4.24:1) and
  the contrast gate's hover site fails
