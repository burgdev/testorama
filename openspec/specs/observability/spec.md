# observability Specification

## Purpose
TBD - created by archiving change add-observability. Update Purpose after archive.
## Requirements
### Requirement: Product metrics endpoint
/metrics SHALL expose ingest/test run/system series with cardinality caps and require a
global scrape token or admin scope — never a project-scoped key.

#### Scenario: Project key denied
- **WHEN** a project-scoped key requests /metrics
- **THEN** the request is denied (cross-project series leak prevented)

### Requirement: Health endpoints
The server SHALL expose /healthz (liveness) and /readyz (readiness: db ping, storage HEAD,
config valid, migrations current); readiness never writes to storage.

#### Scenario: Storage down
- **WHEN** the storage backend is unreachable
- **THEN** /readyz fails with a reason code while /healthz stays green

