# web-ui-dashboards Specification (delta)

## ADDED Requirements

### Requirement: The More browser's widget count reads the secondary tier on the active board's row

The More browser's widget count SHALL read `--color-text-secondary` on
the active board's row (`.more-row.active`: the nav-active fill, at
rest while that board is the active one, in the popover at the wide
tier and in the compact sheet alike), on a row's open button under the
pointer (`.more-open:hover`: the control-hover fill, a hover part of
the step-up rule, the master's ruling beside the law) and
`--color-text-muted` on a
plain row: the muted-on-fill law (design-system's L21) applied where
its landed scanner cannot see (the row's fill arrives through a
`:class` binding). The plain rule (`.more-count`) SHALL keep the muted
token, and the step-up SHALL name the token and never a literal.

#### Scenario: The active board's row in the More browser

- **WHEN** the More popover opens at the wide tier, or the More sheet
  at the compact tier, on the active board
- **THEN** the active board's row shows its widget count in
  `--color-text-secondary` (`rgb(184, 194, 193)` dark, `rgb(70, 81, 79)`
  light) and the other rows' counts keep the muted token; the count
  measures at least 4.5:1 in both themes on the nav-active fill over
  the popover's overlay (6.04:1 dark and 6.56:1 light by the gate's
  unrounded math) and over the sheet's primary surface (7.43:1 and
  6.27:1), where the muted tier read 4.67:1 and up before this change

#### Scenario: The gate measures the count and reads the source law

- **WHEN** the contrast gate's walk runs with the More browser's two
  placements among its sites
- **THEN** each measures at least 4.5:1 in both themes and neither is
  skipped; the source law finds `.more-row.active .more-count` and
  `.more-open:hover .more-count` naming
  `--color-text-secondary` and never a literal, and `.more-count` still
  naming the muted token; with the step-up dropped its source-law pin
  fails while its number reads the muted tier at 4.67:1 and up (on the
  nav-active fill the source law is the gate, not the number)
