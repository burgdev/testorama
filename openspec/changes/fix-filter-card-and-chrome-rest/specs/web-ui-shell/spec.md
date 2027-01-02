## ADDED Requirements

### Requirement: A milestone's name keeps its room on a phone

At 640 and below a milestone's row SHALL hold its name, its verdict and its menu on the first line, and its
lifecycle word before the counts on the second. Where the second line does not fit it SHALL wrap: nothing in the
row SHALL be dropped, overlap another part or pass the row's edge. While a milestone is renamed there the field
SHALL have the name's room, and the sentence about the old name SHALL stand on the second line. From 641 to 1023
the verdict and the lifecycle word SHALL stand on the first line, 12 px apart.

#### Scenario: Six verdicts on a phone

- **WHEN** milestones named "Release 1.3" with each of the six verdicts, open and released, render at 320, 360
  and 390 with a mouse and with touch on
- **THEN** every name is whole at 390, and at least 60 px wide at 320 and 360, but for "unknown / not run" at 320
  with touch on: at least 20 released and at least 40 open; the lifecycle word on the first line leaves the
  released one 0 px and reds the cell

#### Scenario: A milestone made by hand at 320

- **WHEN** a milestone with the "manual" mark renders at 320
- **THEN** its word and its counts take two lines inside the row, and nothing passes the row's edge; a second
  line that cannot wrap reds the cell

#### Scenario: A rename on a phone

- **WHEN** the reader renames an open "new failed" milestone at 320 and at 390, with a mouse and with touch on
- **THEN** the field is at least 60 px wide and covers neither the chevron nor the verdict (it was 18); under
  "unknown / not run" at 320 with touch on the field has the name's room and no more (about 26 px released, 44 open)

#### Scenario: A tablet

- **WHEN** the same milestones render at 820
- **THEN** the verdict and the lifecycle word share the first line with 12 px between them; the gap's rule
  dropped leaves 6 and reds the cell
