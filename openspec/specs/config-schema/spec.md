# config-schema Specification

## Purpose
TBD - created by archiving change add-config-schema. Update Purpose after archive.
## Requirements

### Requirement: Generated config schema with editor wiring
A JSON Schema describing the testorama.toml surface SHALL be generated from
the loader's mirror struct and kept drift-free by a golden test, and editors
with Taplo SHALL validate testorama.toml against it via the export directive
and repository association.

#### Scenario: Typo caught in the editor
- **WHEN** a user with a Taplo-equipped editor types [sever] in testorama.toml
- **THEN** the editor flags it against the schema before the first server boot
