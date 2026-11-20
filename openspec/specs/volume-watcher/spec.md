# volume-watcher Specification

## Purpose
TBD - created by archiving change add-volume-watcher. Update Purpose after archive.
## Requirements

### Requirement: Server-side volume ingest
Mapped results directories SHALL be watched by the server and ingested without
any CI-side tooling, with settle/debounce batching, quarantine for unparsable
files, lease-protected single-watcher semantics across replicas, and auto-finish
when a volume goes quiet.

#### Scenario: Compose CI mount
- **WHEN** CI writes allure results into a directory mapped by volumes.yaml
- **THEN** batches ingest as they settle (no client software), the testrun
  auto-finishes when the volume goes quiet per the shared staleness rules, and
  a second replica does not double-ingest (registry lease)
