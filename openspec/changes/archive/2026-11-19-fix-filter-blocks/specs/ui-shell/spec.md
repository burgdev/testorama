# ui-shell Specification

## ADDED Requirements

### Requirement: The filter groups and reorders blocks

The filter SHALL express bracket grouping (an OR inside an AND) with
drag-and-drop and keyboard block reordering, composed through every
filter consumer recursively, with the RSQL grammar as the oracle.

#### Scenario: A bracketed filter

- **WHEN** the reader groups (name~=login,status==failed) and adds
  duration=gt=1000
- **THEN** the wire carries the bracket intact and the client
  evaluation matches the grammar's semantics
