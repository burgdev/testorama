# web-ui-settings Specification (delta)

## ADDED Requirements

### Requirement: The detection policy row's id prefix steps under the pointer

The detection policy row's id prefix SHALL step to
`--color-text-secondary` under the pointer: in
`DetectionPolicyActiveTypes.vue` the id mounted on a type's row
(`.dp-id`) steps through the step-up `.dp-row:hover .tor-eid`
(design-system: "An entity id's prefix steps on every fill that reaches
it"), at least 4.5:1 in each theme: 6.69:1 light and 7.75:1 dark on the
accent fill over the card (the muted tier read 4.98 and 6.24: over AA,
muted on a fill against the law's letter). At rest the prefix stays
muted. The row renders only for a type that carries an id, which the
clean seed has none of (only a JS detector type's row carries one):
this site's pin is the contrast gate's, by the rules' own tokens, and
its page cell comes with the first journey world that builds one.

#### Scenario: A type with an id under the pointer

- **WHEN** a detection policy type that carries an id renders its row on
  a fine pointer and the pointer rests on the row, in either theme
- **THEN** the row's id prefix reads `--color-text-secondary` on the
  accent fill over the card (about 6.69:1 light and 7.75:1 dark), and
  with the pointer away it reads `--color-text-muted`

#### Scenario: The gate measures the site

- **WHEN** `statusContrast.spec.ts` runs its sites list for the id's
  prefix
- **THEN** the site is measured on the accent fill over `.card`'s
  surface at least 4.5:1 in both themes, and with the step-up dropped
  its cells fail and the walk counts the pair as skipped (counted,
  never the muted ink measured as a pass)
