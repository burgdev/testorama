# spec-governance Specification

## ADDED Requirements

### Requirement: The main specs group by topic

The main specification tree SHALL organize requirements into topic
specs (one per product domain surface, e.g. TUI, Web UI Defects, API
Defects) of roughly 20 to 100 requirements each, preserving exact
requirement wording and carrying a provenance index of the source
capabilities each topic absorbed.

#### Scenario: A future change delta

- **WHEN** a new change carries spec deltas
- **THEN** its capability name is a topic name from the taxonomy
