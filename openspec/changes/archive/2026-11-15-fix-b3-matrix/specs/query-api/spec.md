# query-api Specification

## ADDED Requirements

### Requirement: The conformance matrix sees real rows

The system SHALL run the operator x field conformance matrix against a
populated dataset (junk, extreme, and boundary values present) on every
dialect it can reach, and SHALL report dialects it skipped.

#### Scenario: A row-level cast error

- **WHEN** a populated row would break a query shape on one dialect
- **THEN** the matrix fails naming the operator and field
