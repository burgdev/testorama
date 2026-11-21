# web-ui-defects Specification

## ADDED Requirements

### Requirement: The suggestion lifecycle holds

Suggestions SHALL stay one live row per fingerprint (dismissed rows
bump silently instead of re-minting), carry editable state (title,
draft pattern, note, pin), ask on dismiss (this-run vs future-ignore),
and merges SHALL claim the merged shapes for the future through the
fingerprint registry so no stray suggestion can re-mint.

#### Scenario: Merge then rerun

- **WHEN** two defects merge and a later run fails with the source's
  shape
- **THEN** the failure attaches to the merged defect through the
  registry claim and no new suggestion appears

#### Scenario: The dismiss ask

- **WHEN** the reader dismisses a suggestion
- **THEN** the dialog offers this-run hide versus future-ignore (with
  an optional until-date), and the chosen row keeps its identity
