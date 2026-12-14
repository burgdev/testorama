# Core data plane: portable schema, fs/S3 storage, allure2+junit ingest, event outbox

## Why

The heart of testorama (docs/specs/01–03): ingest allure2/JUnit results idempotently,
store raw bytes content-addressed (S3/fs), index into SQLite/Postgres, emit canonical
events, plus the M0 disk-hygiene floor (rebuild/GC = add-storage-ops).

## What Changes

Entity schema + migrations (goose), storage abstraction (fs + S3), allure2 + JUnit parsers
with PoC hardening, upload APIs (batch/live) with implicit batch finish, transform-pipeline
no-op placeholder, event outbox, `testorama rebuild`, storage GC (mark & sweep) + state
snapshots.

## Capabilities

### New Capabilities
- `ingest`: transports, formats, idempotency, pipeline, agent-facing upload API
- `storage`: layout, content addressing, GC, retention, rebuild, snapshots
