# web-ui-compare Specification (delta)

## ADDED Requirements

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
  rail and in the base menu alike.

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

#### Scenario: The gate measures the stepped words and reads the source law

- **WHEN** the contrast gate's walk runs with these sites among its
  list (the rule that reaches each word on its filled row, its ink on
  the accent fill composited over the row's surface, per theme)
- **THEN** each measures at least 4.5:1 in both themes and none is
  skipped; the source law finds each of the twelve step-up selector
  parts (the six at-rest and their six hover parts) naming
  `--color-text-secondary` and never a literal, and each plain
  rule still naming the muted token; with a step-up dropped its
  source-law pin fails while its number reads the muted tier at 5.07:1
  and up (on the accent fills the source law is the gate, not the
  number)
