# web-ui-settings Specification (delta)

## ADDED Requirements

### Requirement: The auto-create setting's chosen row reads its hint at the secondary tier

The auto-create setting's hint SHALL read `--color-text-secondary` on
the chosen row (`.auto-row.on` in the milestone sources card's
auto-create setting, `MilestoneSourcesCard.vue`: the accent fill, at
rest while the setting holds that value), on a row under the pointer
(`.auto-row:hover`: the control-hover fill, a hover part of the
step-up rule, the master's ruling beside the law) and
`--color-text-muted` on a
plain row: the muted-on-fill law (design-system's L21) applied where
its landed scanner cannot see (the row's fill arrives through a
`:class` binding). The plain rule SHALL keep the muted token, and the
step-up SHALL name the token and never a literal.

#### Scenario: The chosen option's hint

- **WHEN** the card renders the auto-create setting with a value set,
  in either theme
- **THEN** the chosen option's hint reads `--color-text-secondary`
  (`rgb(184, 194, 193)` dark, `rgb(70, 81, 79)` light) and the other
  options' hints keep the muted token (`rgb(162, 175, 174)` dark,
  `rgb(89, 100, 99)` light); the hint measures at least 4.5:1 in both
  themes on the accent fill over the card's primary surface (7.75:1
  dark and 6.69:1 light by the gate's unrounded math), where the muted
  tier read 6.24:1 and 4.98:1 before this change

#### Scenario: The gate measures the hint and reads the source law

- **WHEN** the contrast gate's walk runs with the chosen row's hint
  among its sites
- **THEN** it measures at least 4.5:1 in both themes and is not
  skipped; the source law finds `.auto-row.on .auto-hint` and
  `.auto-row:hover .auto-hint` naming
  `--color-text-secondary` and never a literal, and `.auto-hint` still
  naming the muted token; with the step-up dropped its source-law pin
  fails while its number reads the muted tier at 4.98:1 and up (on the
  accent fill the source law is the gate, not the number)
