# documentation Specification

## Purpose
TBD - created by archiving change add-documentation-site. Update Purpose after archive.
## Requirements
### Requirement: Guides-first documentation
The site SHALL provide task-oriented how-to guides for the core flows (upload from CI,
live watching, filtering, deploy, rebuild/restore) with copy-pasteable, tested snippets.

#### Scenario: New user quickstart
- **WHEN** a reader follows the quickstart verbatim
- **THEN** they get a running server, an uploaded result set, and a viewed test run

### Requirement: Generated API reference
API reference pages SHALL be generated from OpenAPI artifacts and CI-gated against drift;
/docs SHALL be served unauthenticated by the binary for air-gapped installs.

#### Scenario: Endpoint change without docs
- **WHEN** an endpoint changes and docs are not regenerated
- **THEN** CI fails the drift check

