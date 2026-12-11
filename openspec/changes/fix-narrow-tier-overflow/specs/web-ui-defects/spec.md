# web-ui-defects Specification (delta)

## MODIFIED Requirements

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
THE FAMILY's OWN HOVER RULE IS SINCE RE-TAKEN (openspec
fix-narrow-tier-overflow, item 7; the sentence above states
fix-contrast-sites-3's scope): under the pointer the verb's own box
reads at least 7:1 on the cursor row in the dark theme (it read 4.50 by
compositing, 4.53 by the gate: over AA by three hundredths) and keeps
its 10.23 in the light theme, by the rule design-system carries ("A
ghost verb's hover keeps the family's margin on any ground").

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

#### Scenario: The verb's own hover on the cursor row keeps the family's margin

- **WHEN** the pointer rests on the Attach verb's own box on the cursor row at 1440, in either theme
- **THEN** the label measures at least 7:1 over its painted ground in the dark theme (about 7.08: the family's own hovered pair on the overlay) and at least 7:1 in the light theme (about 10.23), read by the journey's own compositing; with the family's dark rule dropped the dark pair reads about 4.50 again
