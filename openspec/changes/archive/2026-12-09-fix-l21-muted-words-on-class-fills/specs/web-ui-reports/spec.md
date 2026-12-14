# web-ui-reports Specification (delta)

## ADDED Requirements

### Requirement: A quiet word on the report's filled rows reads the secondary text tier

A quiet word of the report SHALL read `--color-text-secondary` on a
row whose fill arrives at rest through a state class bound in `:class`,
and, for the fact line and the report view's `.rp-dim` words, on the
same rows under the pointer or focused by the
keyboard (`:hover`, `:focus-visible`: parts of each step-up
rule, the master's ruling beside the law, whose grammar reads at-rest
fills alone), and `--color-text-muted` on a plain row: the
muted-on-fill law (design-system's L21) applied where its landed
scanner cannot see. The plain rule SHALL keep the muted token (licensed
on the surface), the step-up SHALL name the token and never a literal,
and the words SHALL be these:

- the report view's `.rp-dim` words (`TestRunReportView.vue`): a tag's
  or a failure message's count on the active item of the Tags menu
  beside the Tests tab's filter bar (`.rp-pop-item.active`: the item
  paints the accent text, the count steps), a global attachment's or
  capture's size on the selected row of the Attachments tab
  (`.rp-global-row.sel`), and a test's time in the Defects tab's "Tests
  in this test run" list on the open test's row (`.rp-dt-row.sel`);
- the Defects tab's per-test defect surface (`ResultDefectsTab.vue`):
  the fact line (`.rdt-line2`: the state, the occurrences, the category
  and the updated time) on the expanded defect's row (`.rdt-row.sel`),
  its words (`.rdt-fact`) keeping the secondary tier they already read
  there;
- the milestone picker's option meta (`MilestoneCombobox.vue`,
  `.mst-opt-meta`: the source or the occurrences) on the cursor's row
  (`.mst-opt.hi`: the row the pointer last entered or the keyboard's
  cursor, lit at rest until the cursor moves).

Measured with the contrast gate's math on each site's own composite
(the fill over the surface the row paints on), each word's secondary
tier SHALL measure at least 4.5:1 in BOTH themes. On the tip before
this change the milestone picker's meta read 3.67:1 in the dark theme
under the muted tier (the one pair under AA) and 4.56:1 under the
secondary one, the light theme 4.74:1 and 6.37:1; the accent fills read
4.98:1 and up under the muted tier and 6.29:1 and up under the
secondary one (there the step is the law's licence, as the audit's
thirteen and the grouping picker's picked row were).

#### Scenario: The milestone picker's cursor row in the dark theme

- **WHEN** the milestone picker opens on the report head, in the dark
  theme, and the pointer enters an option and leaves it (or the
  keyboard's cursor parks on one)
- **THEN** that option's meta reads the dark theme's
  `--color-text-secondary` (`rgb(184, 194, 193)`) and measures at least
  4.5:1 on the row's hover fill over the panel's overlay (4.56:1 by the
  gate's unrounded math), where the muted token read 3.67:1 before
  this change; the other options' meta keeps the muted token
  (`rgb(162, 175, 174)`); in the light theme the same rule reads
  `rgb(70, 81, 79)` and measures 6.37:1

#### Scenario: The report's quiet words step on their filled rows

- **WHEN** the Tags menu stands open with a tag added (its item active),
  the Attachments tab has a selected row, the Defects tab's tests list
  has an open test, and the per-test defect surface an expanded defect
- **THEN** on each the quiet word (the count, the size, the time, the
  fact line) reads `--color-text-secondary` in the theme's value, and
  its plain rows keep the muted token; the fact line's words read the
  secondary tier they read before this change (no pixel of theirs
  moves), and every word keeps its place, size and weight

#### Scenario: The gate measures the stepped words and reads the source law

- **WHEN** the contrast gate's walk runs with these sites among its
  list (the rule that reaches each word on its filled row, its ink on
  the fill composited over the row's surface, per theme)
- **THEN** each measures at least 4.5:1 in both themes and none is
  skipped; the source law finds each step-up selector (the hover and
  keyboard-focus parts included) naming
  `--color-text-secondary` and never a literal, and each plain rule
  still naming the muted token; with the milestone picker's step-up
  dropped its dark pair measures 3.67:1 again, and with any other
  step-up dropped its source-law pin fails while its number reads the
  muted tier at 4.98:1 and up (on the accent fills the source law is
  the gate, not the number)
