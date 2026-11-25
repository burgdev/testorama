# web-ui-defects Specification

## ADDED Requirements

### Requirement: The fallback match source is visible on the defect

The system SHALL carry match_source='fallback' on defects minted
by the declared-builtin-fallback tier (immediate deterministic
causes and park-expiry resolutions), SHALL treat fallback-born
defects as computed-shaped for every identity rule (recurrences,
message-tier candidacy, generated patterns, suggest-role claims —
only 'override' abandons the computed shape), and SHALL show the
fallback provenance on the defect surfaces.

#### Scenario: The chip renders beside the override chip

- **WHEN** a defect's match_source is 'fallback' renders in the
  registry row or the overview
- **THEN** it carries the fallback chip ("matched via the declared
  fallback while the primary was down") with the same placement
  laws the override chip follows

#### Scenario: A fallback-born defect receives recurrences

- **WHEN** a later failure matches a defect born
  match_source='fallback' under the same typed shape
- **THEN** the defect is a full candidate (the identity probes
  match computed and fallback alike) and the attach never
  rewrites the match_source of an existing defect

#### Scenario: The parked shape stays in the queue

- **WHEN** a result parks (its async primary transiently
  unavailable) and later attaches when the cause clears
- **THEN** the triage queue showed the shape under the fallback
  identity during the park, and the attach lands on the defect the
  async primary claims — the queue's row follows the existing
  suggestion lifecycle
