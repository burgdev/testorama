# web-ui-shell Specification (delta)

## MODIFIED Requirements

### Requirement: One entity id rendering

Every entity id shown to readers SHALL render through `TorEntityId`
(DOM) or `shortId()` from `lib/entityId.ts` (text), as the display
prefix plus the last 7 characters of the id body, uppercase and
monospace. At rest the prefix reads `--color-text-muted` and the tail
`--color-text-primary`; on a fill that reaches the id the prefix reads
`--color-text-secondary` (the muted-on-fill law; design-system, "An
entity id's prefix steps on every fill that reaches it"). The full id
is carried in `title`. The id is never truncated, and no other file
SHALL format an id.

#### Scenario: A run id in a defect run row

- **WHEN** a run row renders `run_01M6VZA2NM02VB4BP69STV7QT7`
- **THEN** it shows `RUN-STV7QT7` with the full id in `title`

#### Scenario: A front cut is introduced

- **WHEN** a component renders `resultId.slice(0, 8)`
- **THEN** the law gate fails (L2)

#### Scenario: A foreign id

- **WHEN** `TorEntityId kind="defect"` receives an id without the `dfc_` prefix
- **THEN** it renders the raw string as plain text, with no chip, card or copy styling

#### Scenario: An id on a filled row

- **WHEN** an id renders on a row whose fill reaches it (the Defects
  picker's cursor row, a match row, the Defects tab's hovered,
  focused or selected row, a detection policy row under the pointer, an
  interactive chip under the pointer), in either theme
- **THEN** the prefix reads `--color-text-secondary` at least 4.5:1 on
  the painted fill while the tail stays primary, and on a row no fill
  reaches the prefix reads `--color-text-muted` as before; with the
  fill's step-up dropped the prefix reads the muted tier on that fill
  again and the contrast gate's site fails (design-system, "A step-up
  dropped reds the gate and the page")
