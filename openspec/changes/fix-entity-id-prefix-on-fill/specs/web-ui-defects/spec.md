# web-ui-defects Specification (delta)

## ADDED Requirements

### Requirement: The defect picker's id prefix steps on the cursor's row, and the match row's on its fill

The defect picker's id prefix SHALL step to `--color-text-secondary`
on the cursor's row, and the match row's on its fill: in
`ResultDefectLinks.vue` the id mounted on an option row
(`.rdl-cand-id`) and on the match row (`.rdl-id`) has its prefix
stepped on every fill that reaches it, through the step-ups
`.rdl-cand.active .tor-eid` and `.rdl-primary .tor-eid` (design-system:
"An entity id's prefix steps on every fill that reaches it"): the
cursor's row (`.rdl-cand.active`: the keyboard's
cursor and the pointer's are one state, and `aria-selected` names that
same row) and the match row (`.rdl-primary`, a fill at rest, whose
`:hover` the same step-up covers), at least 4.5:1 in each theme. The
cursor row reads 6.37:1 light and 4.56:1 dark on the hover fill over the
panel's overlay (the muted tier read 4.74 and 3.67); the match row reads
5.94 and 7.11 at rest and 5.50 and 6.12 under the pointer, on `.rdl`'s
canvas (the muted tier read 4.42 and 4.09 in the light theme: text
living on a fill). `.rdl-cand-id` SHALL declare no `color` (the root's
tier is the primitive's). The `aria-disabled` option SHALL keep the
exemption of "The defect picker's linked mark names its disabled row".

#### Scenario: The cursor row, the hover row and the selected row are one

- **WHEN** the picker lists an enabled candidate and the keyboard's
  cursor, or the pointer, reaches it, at 1440 or at 390, in either theme
- **THEN** that row alone carries `.active` and `aria-selected="true"`,
  its id's prefix reads `--color-text-secondary` on the cursor's fill
  (about 4.56:1 in the dark theme), and the other rows' prefixes stay
  muted on the overlay (6.04:1 light, 6.35:1 dark)

#### Scenario: The match row at rest and under the pointer

- **WHEN** a failure's match row renders, in the light theme
- **THEN** the prefix reads `--color-text-secondary` at rest (about
  5.94:1) and under the pointer (about 5.50:1), where the muted tier
  read 4.42:1 and 4.09:1

#### Scenario: The gate measures both sites

- **WHEN** `statusContrast.spec.ts` runs its sites list for the id's
  prefix
- **THEN** the cursor row is measured on the control hover fill over
  `.tor-pop`'s overlay, the match row on the control fill (a fill at
  rest) and on its hover over `.rdl`'s canvas, each at least 4.5:1 in
  both themes; with either step-up dropped its cells fail and the walk
  counts the pair as skipped (counted, never the muted ink measured as
  a pass)
