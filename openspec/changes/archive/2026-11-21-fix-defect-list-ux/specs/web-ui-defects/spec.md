# web-ui-defects Specification

## ADDED Requirements

### Requirement: The defect list rows read at a glance

The registry rows SHALL show the short-ULID badge, the state and
facts on the first line, and the defect title as the second line, in
the shared list-activation style used by test selection.

#### Scenario: The badge and title

- **WHEN** a defect row renders
- **THEN** the DFC badge chip leads line one, the state, count, and
  last-seen follow, and the title reads as the subtitle line

#### Scenario: Mute rows carry the CASE badge

- **WHEN** a mute row with a case name renders
- **THEN** the CASE badge chip (prefix + last 7) leads line one and
  the case name reads as the subtitle line; the full id rides the
  chip's title

### Requirement: One list-activation style everywhere

Every list that activates a row SHALL wear the one shared
list-activation class over the test-selection tokens (the selected
band, the 2px inset left accent in the row's own status, hover alive
through the selected-hover sibling); no surface ships a private
band/ring variant. DESIGN.md records the law.

#### Scenario: The defect row and the report tree agree

- **WHEN** a defect row is selected beside a report tree with a
  selected test
- **THEN** both rows wear the same band and left-accent grammar, the
  accent colored by the row's own status

### Requirement: Group by is buttons when space allows

The registry's Group by control SHALL render one pressed-state
button per grouping while the lane has room (the tree rail pattern);
the dropdown remains only as the narrow-lane fallback.

#### Scenario: The rail at a wide lane

- **WHEN** the lane is at or above the rail width
- **THEN** None, Status, Category and Test case render as buttons
  with the active one pressed (aria-pressed)

### Requirement: Suggestion titles derive from the occurrence's text

A triage suggestion's title SHALL be the first non-empty line of its
sample message (the trace's head standing in, an honest status-word
floor last); a bare id or fingerprint hash SHALL never title a
suggestion row or surface.

#### Scenario: The post-merge stray

- **WHEN** a merge detaches occurrences whose shapes the union cannot
  cover and they re-queue as a suggestion with an empty message
- **THEN** the row titles from its trace head or names its shape
  (for example "failed result with no message"), never a hash

#### Scenario: The merge states where uncovered occurrences went

- **WHEN** a merge cannot represent the union (opposite wildcards or
  a patternless target)
- **THEN** the outcome copy says the occurrences re-entered triage
  and may open suggestions; when the union is representable the merge
  runs atomically (broaden with absorb, the already-covered pin, the
  optional retire) in one call

### Requirement: Test cases under a defect wear the CASE badge

The defect's test-cases list SHALL render each linked case as the
CASE short badge plus the case's name and its hierarchy path (the
dotted full name split leaf/path; a slash-path name reads whole);
a bare case id string SHALL never render. The wire carries the
case's own name additively and the full name falls back to it.

#### Scenario: The nameless broken-result case

- **WHEN** a linked case has a name but no dotted full name
- **THEN** the row reads the CASE badge plus the case's own name;
  against an older server without the name field the badge alone is
  the link, never a duplicate and never the bare id
