# ingest Specification

## ADDED Requirements

### Requirement: Pushed projects resolve a space

The system SHALL resolve a newly minted project's space at push time:
an explicit push parameter wins; else a token-scoped space; else the
pushing identity's single space; else ungrouped. An identity with
multiple spaces and no explicit choice SHALL receive a clear error
naming the spaces.

#### Scenario: The single-space user's first push

- **WHEN** a user belonging to exactly one space pushes results for an
  unknown external_ref
- **THEN** the minted project carries that space

#### Scenario: The explicit space on push

- **WHEN** the push carries a space (slug or id) the identity may use
- **THEN** the minted project carries that space, the explicit choice
  winning over any default

#### Scenario: The multi-space user without a choice

- **WHEN** a user belonging to multiple spaces pushes without an
  explicit space
- **THEN** the push fails with an error naming the spaces
