# storage Specification

## ADDED Requirements

### Requirement: Existing databases upgrade to the typed schema

Databases created before the typed-fingerprint columns SHALL
receive them through new versioned migrations (never by editing
applied ones), preserving data and rebuilding the registry primary
key.

#### Scenario: An upgraded database lists defects

- **WHEN** a pre-typed database migrates up and the defects list
  runs
- **THEN** fp_type exists on defects, triage_suggestions, and
  defect_fingerprint_aliases (PK (project_id, fp_type,
  fingerprint)), case_comments.parent_id exists, and no data is
  lost
