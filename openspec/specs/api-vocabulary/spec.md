# api-vocabulary Specification

## Purpose
TBD - created by archiving change add-api-vocabulary. Update Purpose after archive.
## Requirements
### Requirement: One vocabulary across the public surface
The HTTP API, SSE topics, event names, auth scopes, and OpenAPI SHALL use
testrun/testcase naming matching the UI URLs and CLI, with no legacy aliases.

#### Scenario: Full rename, no alias
- **WHEN** a client calls GET /api/v1/projects/{p}/testruns
- **THEN** it lists test runs, GET on the old /launches path returns 404 (no
  redirect, no alias), and /testruns/{id}/report serves the viewer

