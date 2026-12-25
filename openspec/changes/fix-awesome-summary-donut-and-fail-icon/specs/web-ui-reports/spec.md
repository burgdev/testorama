## ADDED Requirements

### Requirement: The embedded report's summary ring is the release's

The synthesized pie chart file of an embedded Allure report SHALL carry, for any
counts, the slices the vendored release's own CLI writes for them: the same statuses and counts in the same order, and the same
path strings. The slices SHALL together paint one ring, clockwise from 12
o'clock, smallest count first and equal counts in status order (failed, broken,
passed, skipped, unknown), with the centre left free. The served mounts and the
offline export SHALL carry the same file.

#### Scenario: A testrun with four statuses

- **WHEN** the embedded report opens at 1440 pixels, in light and in dark, for a
  testrun with 2 failed, 1 broken, 5 passed and 1 skipped result
- **THEN** the ring paints broken, skipped, failed and passed clockwise from 12
  o'clock, over 38.5, 38.5, 77.5 and 195.5 degrees at the middle of the band,
  each within 1 degree
- **AND** the gaps sum to 10 degrees within 1, no slice covers another, nothing
  is painted inside the hole, and the centre reads "62.5%"

#### Scenario: The CLI's reference report

- **WHEN** the pie chart files synthesized for the conformance corpus are
  compared with the reference report the matching CLI wrote
- **THEN** every slice's status, count and path string and the percentage are
  equal, and no deviation is recorded for the ring's geometry

#### Scenario: One status, or none

- **WHEN** every counted result has the same status
- **THEN** one slice paints the full ring without a gap
- **AND** with no counted result the file carries the release's one empty slice
  and a percentage of 0

### Requirement: A status icon in the embedded report shows its glyph in both themes

A status icon of the embedded Allure report SHALL paint its glyph on its disc in
the light and in the dark theme. Every token of ours that the viewer's brand
stylesheet reads in a theme without a fallback SHALL be declared for that theme.

#### Scenario: A failed test in the dark theme

- **WHEN** the embedded report opens in the dark theme for a testrun with a
  failed result
- **THEN** the failed row's icon, and a failed step's icon in the test's body,
  show a near-white cross on the red disc, as in the light theme

#### Scenario: A token declared for one theme only

- **WHEN** a theme block of the viewer's brand stylesheet reads one of our tokens
  without a fallback, and neither that block nor the shared root block declares it
- **THEN** the stylesheet's check fails and names the token and the theme

### Requirement: A corrected embedded report reaches a returning reader

A browser that holds an earlier version's files of an embedded report SHALL get
the corrected ones after an upgrade without clearing its cache. The shell SHALL
link the brand stylesheet by a URL that changes with the stylesheet's content.
The ETag of the synthesized files SHALL change when the synthesizer writes other
bytes for the same testrun.

#### Scenario: The stylesheet changed between two versions

- **WHEN** a reader opened a report before an upgrade that changed the brand
  stylesheet, and opens the same report again after it
- **THEN** the shell names another stylesheet URL and the browser fetches it

#### Scenario: The synthesizer changed between two versions

- **WHEN** a client asks for a synthesized file with the ETag of a version whose
  synthesizer wrote other bytes for the same testrun
- **THEN** the answer is 200 with the corrected file, not 304
