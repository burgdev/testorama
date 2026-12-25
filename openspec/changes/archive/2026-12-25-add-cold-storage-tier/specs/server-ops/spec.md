# server-ops Specification (delta)

## MODIFIED Requirements

### Requirement: Health endpoints
The server SHALL expose /healthz (liveness) and /readyz (readiness: db ping, storage HEAD,
config valid, migrations current); readiness never writes to storage.
Readiness SHALL probe the hot storage root only. The doctor command SHALL report
the cold root, when one is set, as a check of its own.

#### Scenario: Storage down
- **WHEN** the storage backend is unreachable
- **THEN** /readyz fails with a reason code while /healthz stays green

#### Scenario: Cold storage down
- **WHEN** a cold root is configured and unreachable while the hot root answers
- **THEN** /readyz stays green, uploads and hot reads work, and doctor reports
  the cold root as failed
