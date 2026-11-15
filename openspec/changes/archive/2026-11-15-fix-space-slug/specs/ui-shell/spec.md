# ui-shell Specification

## ADDED Requirements

### Requirement: Space URLs resolve by id or slug

The system SHALL render a space's member projects for both the id form
and the slug form of the space URL segment, per the opaque-segment law.

#### Scenario: The slug form after a reload

- **WHEN** a space URL carries the slug segment (the server's canonical
  form, e.g. after a 301 or F5)
- **THEN** the space landing shows the space's member projects
