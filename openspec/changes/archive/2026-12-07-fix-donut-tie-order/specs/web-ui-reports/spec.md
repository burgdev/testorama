# web-ui-reports Specification

## MODIFIED Requirements

### Requirement: The summary ring paints every verdict about the centre

The shared summary ring (`StatusDonut`) SHALL draw each of its slices
about the centre of its own box, where the centre figure stands: the
run overview's Run totals card and the case overview's Case health card
wear it. Each
slice's path SHALL be translated to the svg's centre, the same point the
reveal sweep's circle and the empty ring are drawn about. The element
that references the reveal mask SHALL carry no transform of its own. For
any verdict mix the painted slices SHALL tile the full circle once,
clockwise from 12 o'clock, smallest count first and, among equal
counts, in the oracle's status order (failed, broken, passed, skipped,
unknown), separated by the oracle's pad alone. A status with a zero count SHALL paint no slice and
SHALL leave neither a sliver nor an extra separation between its
neighbours. A mix with exactly one non-zero status SHALL paint one
seam-less full ring. A mix with no results SHALL paint the neutral empty
ring and no slice. The reveal mask SHALL be complete at rest (its sweep
dash no shorter than the sweep circle's circumference, its rest offset
zero) and its region SHALL be the whole svg box in user units wherever
the ring is drawn; and under `prefers-reduced-motion: reduce` the ring
SHALL land complete on the first frame after mount.

#### Scenario: The 6 / 2 / 1 / 1 run paints four slices about the centre

- **WHEN** the ring is mounted with passed 6, failed 2, broken 1 and
  skipped 1, at rest
- **THEN** four slices paint, in order from 12 o'clock clockwise:
  broken, skipped, failed, passed; every slice's path lies about the
  svg's centre; the four spans plus the three pads and the seam across
  12 o'clock tile the full circle; no part of the ring falls outside the
  svg's box

#### Scenario: A tie across passed follows the oracle's order

- **WHEN** the ring is mounted with passed 3, failed 3, broken 1 and
  skipped 0, at rest
- **THEN** three slices paint, in order from 12 o'clock clockwise:
  broken, failed, passed: failed takes the middle span and passed the
  last, as the vendored Awesome report's own ring lays the same counts;
  each slice's path string equals the oracle's for its status
#### Scenario: A zero segment leaves no sliver

- **WHEN** the ring is mounted with passed 3, failed 1, broken 0 and
  skipped 0
- **THEN** exactly two slices paint (failed, then passed), their one
  separation is the pad, and the two spans plus the two separations tile
  the full circle; no third path exists

#### Scenario: One status is one full ring

- **WHEN** the ring is mounted with passed 5 and every other count 0
- **THEN** one path paints a complete ring with no seam and no pad

#### Scenario: No results paint the empty ring

- **WHEN** the ring is mounted with every count 0
- **THEN** the neutral ring paints about the centre, no slice path
  exists, and the centre reads the empty value

#### Scenario: The mask is complete at rest

- **WHEN** the mounted ring has finished its draw
- **THEN** the sweep's dash array is at least the sweep circle's
  circumference and its dash offset is zero, so the mask hides no part
  of the ring; removing the mask changes no painted pixel
- **AND** the mask's units are `userSpaceOnUse` and its region spans the
  whole svg box: x and y at the box's origin, its width and height the
  box's side, so a region cut in any direction would hide that part of
  the ring

#### Scenario: Reduced motion lands complete on the first frame

- **WHEN** the ring mounts under `prefers-reduced-motion: reduce`
- **THEN** the first painted frame after mount shows the complete ring,
  with no draw sweep; with no preference the sweep draws once over the
  draw token and completes


## ADDED Requirements

### Requirement: The ring's accessible sentence names every painted count

A caller's sentence for the summary ring's accessible name SHALL name,
with its count, every status the ring paints, so that the counts it
names sum to the population the ring summarizes. The case overview's
Case health ring SHALL name the unknown count whenever the loaded
window carries cases of unknown status; a window with no such cases
SHALL carry no unknown clause (its sentence names passed, failed,
broken and skipped, as today). The run overview's Run totals sentence
SHALL name every status its ring is passed.

#### Scenario: A window with cases of unknown status

- **WHEN** the case overview is mounted over a loaded window of N cases
  of which k carry no known status (unknown), k greater than zero
- **THEN** the ring's accessible name carries `k unknown` beside the
  passed, failed, broken and skipped counts, each with its count, and
  the counts it names sum to N, the window's size

#### Scenario: A window with no unknown cases

- **WHEN** every case in the loaded window carries a known status
- **THEN** the ring's accessible name is the sentence the case overview
  carries today: the four counts and no unknown clause
