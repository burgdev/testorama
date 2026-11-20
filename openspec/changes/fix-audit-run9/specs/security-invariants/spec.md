# security-invariants Specification

## ADDED Requirements

### Requirement: The webhook mapped lane is org-gated

A reused tracker name's webhook MUST NOT mutate the first org's
defects through surviving issue mappings.

#### Scenario: Name reuse

- **WHEN** org B registers a tracker name org A released, and org B's
  webhook receives an event for a mapping org A left behind
- **THEN** the mapped-link lane refuses the mutation
