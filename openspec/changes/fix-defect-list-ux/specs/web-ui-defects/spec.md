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
