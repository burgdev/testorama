# documentation Specification

## ADDED Requirements

### Requirement: The docs build on Docusaurus

The documentation SHALL build on Docusaurus with the trying-pan OpenAPI
plugin, carrying the brand theming, with the internal API reference as
the default and the external full-screen Scalar viewer linked.

#### Scenario: The API reference default

- **WHEN** a reader opens the API section of the docs
- **THEN** the internal plugin-rendered reference shows, with a
  prominent link opening the external full-screen Scalar explorer

### Requirement: Native docs versioning

The documentation SHALL support native versioning, with the API version
registry as the source of truth feeding the OpenAPI plugin's version
set.

#### Scenario: A dated API version

- **WHEN** the registry carries a dated version (2026-11-09)
- **THEN** the docs offer that version's pages and spec artifact
