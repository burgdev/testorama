## Why

The storage ops path (docs/specs/03) split out of the data plane (Opus change-set review):
mark-and-sweep GC with grace, retention, state snapshots, and the rebuild command — the
"DB is a rebuildable index" machinery as its own committable unit.

## What Changes

GC (lock + pre-delete re-check + put-if-absent interplay), per-project retention (raw/
attachment floor/report TTL), nightly + manual state snapshots with the authoritative
rebuild-exclusion list, `testorama rebuild` with rebuild.report and the rebuild-parity
golden test.

## Capabilities

### New Capabilities
- `storage-ops`: GC, retention, snapshots, rebuild
