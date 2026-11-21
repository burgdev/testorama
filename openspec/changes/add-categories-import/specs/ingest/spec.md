# import-formats Specification

## ADDED Requirements

### Requirement: Imported reports carry their categories

An imported Allure report's categories file SHALL seed defect-pattern
suggestions (name + regex pair), on by default and disable-able per
project, without executing script content.

#### Scenario: A category imports as a suggestion

- **WHEN** a report with categories.json imports and a category's
  regex matches failures
- **THEN** the triage queue offers a defect-pattern suggestion with
  the pattern pre-filled, and confirming creates the defect with the
  pattern applied
