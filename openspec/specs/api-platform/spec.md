# api-platform Specification

## Purpose

Cross-cutting laws of the public HTTP API: version resolution and deprecation signaling, the fixture gate, and the one testrun/testcase vocabulary over every plane.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `api-versioning` — 3 requirements — version resolution, the fixture gate, deprecation signaling
- `api-vocabulary` — 1 requirement — the testrun/testcase vocabulary across the public surface

## Requirements

### Requirement: Version resolution
Every API request SHALL resolve an effective version (header > key pin > project default >
latest), echo it in the response, and reject unknown versions with a supported list.

#### Scenario: Preview via header
- **WHEN** a request sends Testorama-Version with a supported version
- **THEN** the response is served and echoed at that version without changing the key pin
### Requirement: Fixture gate
CI SHALL canonically compare golden responses per supported version; any diff without a
new dated version fails the build.

#### Scenario: Accidental shape change
- **WHEN** a response field changes without a version bump
- **THEN** the fixture test fails
### Requirement: Deprecation signaling
Deprecated versions SHALL be signaled via response headers (Testorama-Version-Deprecated
with sunset date); keys pinned to removed versions floor to the oldest supported version
with a floor header and admin notice.

#### Scenario: Sunset approaching
- **WHEN** a key is pinned to a version inside its sunset window
- **THEN** responses carry the deprecation header and the admin dashboard lists the pin
### Requirement: One vocabulary across the public surface
The HTTP API, SSE topics, event names, auth scopes, and OpenAPI SHALL use
testrun/testcase naming matching the UI URLs and CLI, with no legacy aliases.

#### Scenario: Full rename, no alias
- **WHEN** a client calls GET /api/v1/projects/{p}/testruns
- **THEN** it lists test runs, GET on the retired pre-rename path returns 404 (no
  redirect, no alias), and /testruns/{id}/report serves the viewer
