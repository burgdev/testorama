# web-ui-defects Specification

## ADDED Requirements

### Requirement: Detection runs through the Detector interface

Both builtin detectors SHALL run as reference implementations of the
Detector interface with byte-identical outputs (proven by the
generator-corpus equivalence oracle), the registry answering
placement for every registered type.

#### Scenario: The equivalence gate

- **WHEN** the same generator corpus ingests before and after the
  migration
- **THEN** the defect groupings, suggestion tuples, and stored
  hashes are identical
