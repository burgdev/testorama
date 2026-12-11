# web-ui-shell Specification (delta)

## MODIFIED Requirements

### Requirement: One entity id rendering

Every entity id shown to readers SHALL render through `TorEntityId`
(DOM) or `shortId()` from `lib/entityId.ts` (text), as the display
prefix plus the last 7 characters of the id body, uppercase and
monospace. At rest the prefix reads `--color-text-muted` and the tail
`--color-text-primary`; on a fill that reaches the id the prefix reads
`--color-text-secondary` (the muted-on-fill law; design-system, "An
entity id's prefix steps on every fill that reaches it"). The
interactive chip's TAIL SHALL keep `--color-text-primary` on the chip's
own two fills, under the pointer and pressed: the link-coloured tail
is the hover affordance of every id that paints no fill of its own (the
text and link modes), where it sits on a plain surface
(fix-contrast-sites-3). The interactive chip's box SHALL be the chip
grammar's own, `padding: 0 5px`: the interactive mode's reset is
outranked by the chip's rest rule (the same change). The full id
is carried in `title`. The id is never truncated, and no other file
SHALL format an id.
AN INTERACTIVE ID KEEPS THE ID GRAMMAR's FACE (openspec
fix-narrow-tier-overflow: on the tip every button-mode id rendered in
its host's family, size and line-height). The interactive reset SHALL
declare no `font` shorthand: the family comes from the `.tor-mono`
class, the size and the line-height from the root rule, and the reset
SHALL leave the weight to the host (`font-weight: inherit`), so a copy
or card id reads the same mono face and `--tor-text-min` size as the
plain id beside it (the link mode reads them already). The text mode's
hit insets are cut for a 12 px line: with the grammar's line-height
they reach 24 by 24 on a fine pointer and 44 tall under a coarse one,
as written.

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

#### Scenario: An interactive chip under the pointer, then pressed

- **WHEN** an interactive chip (`variant="chip"` with an action) is under
  the pointer, then pressed, on any surface, in either theme
- **THEN** its tail reads `--color-text-primary` on the chip's own fill
  over the chip's ground (about 12.31:1 light and 8.71:1 dark under the
  pointer, 11.56:1 and 7.55:1 pressed, where the link-coloured tail read
  4.56:1 and 4.81:1, then 4.29:1 and 4.15:1), its prefix the secondary
  tier (design-system, "The primitive's own chip under the pointer"),
  and its computed padding is `0px 5px`, the plain chip's; with the
  tail's rule dropped the contrast gate's two sites fail and the
  journey's History cell reads the link colour again (under AA pressed);
  with the padding declaration dropped the primitive's spec fails and
  the chip computes a zero padding, ten pixels narrower than its grammar

#### Scenario: An interactive id reads the id grammar's face

- **WHEN** the History list's defect chip, the styleguide's copy chip and its text-mode copy button, or the Detectors registry's copy chip render, in either theme
- **THEN** each computes the `--tor-font-mono` family at `--tor-text-min` (12 px) with the root's unit line-height, the same as the plain id beside it; on the tip the History chip read the host's 13 px sans face, the styleguide's copy chip 15 px, the registry's chip the row's 14 px (121 and 120 px wide in a 128 px column: 7 and 8 px spare; the grammar's face gives 107 px: 21 px spare)
