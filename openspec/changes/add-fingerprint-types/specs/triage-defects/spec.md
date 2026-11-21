# triage-defects Specification

## ADDED Requirements

### Requirement: Fingerprints are typed facts

Each failing result SHALL carry per-type fingerprint facts (builtin
top and bottom; plugin types registered), the defect registry SHALL
key on (project, type, hash), and the matching settings SHALL select
the active type(s) — changing them never rewrites stored facts.

#### Scenario: The anchor flip

- **WHEN** the project's matching type flips from top to bottom
- **THEN** stored fingerprints are untouched and matching uses the
  bottom facts immediately
