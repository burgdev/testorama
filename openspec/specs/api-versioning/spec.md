# api-versioning Specification

## Purpose
TBD - created by archiving change add-api-versioning. Update Purpose after archive.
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
