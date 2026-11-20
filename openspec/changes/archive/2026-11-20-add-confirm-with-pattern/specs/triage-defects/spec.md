# triage-defects Specification

## ADDED Requirements

### Requirement: A suggestion's signature edits at confirm

Confirming a suggestion SHALL accept an edited pattern applied to the
created defect in one transaction, with the editor running in draft
mode before the defect exists.

#### Scenario: Bad regex rejects clean

- **WHEN** a confirm carries an invalid pattern
- **THEN** the request rejects and no defect is created
