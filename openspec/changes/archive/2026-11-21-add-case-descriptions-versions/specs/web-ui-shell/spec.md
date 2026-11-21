# web-ui-shell Specification

## ADDED Requirements

### Requirement: Cases carry descriptions and tagged revisions

A test case SHALL carry a markdown description synced from its last
result until manually edited (then pinned, resettable), promote only
the settings-curated labels, and record every edit as a revision
tagged with the version label's current value when configured.

#### Scenario: The tagged edit

- **WHEN** the description is edited while cases.version_label=name
  and the case's latest result carries name=2.4.1
- **THEN** the revision records the edit tagged 2.4.1 beside its
  increment
