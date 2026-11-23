# triage-defects Specification

## ADDED Requirements

### Requirement: Custom patterns route incoming results

User-authored custom patterns SHALL match incoming results before the
detection policy's primary tier, routing to a target defect (an
existing one by reference, or a pattern-born defect created in the
same transaction), with explicit priority ordering, replace or
supplement semantics, and no backfill by default. Clearing a pattern
SHALL release the fingerprint claims it stole. A manually attached
second defect on a result SHALL survive re-triage.

#### Scenario: A standalone custom pattern

- **WHEN** a user creates a custom pattern without a signature
  reference
- **THEN** a pattern-born defect is created in the same transaction,
  and the next matching incoming result attaches to it

#### Scenario: The supplement mode keeps the signature

- **WHEN** a supplement-mode custom matches a result that also
  matches the target's computed fingerprint
- **THEN** both the computed claim and the custom link exist, and
  clearing the custom releases only the custom link
