## Why

The storage ops path (docs/specs/03) split out of the data plane (Opus change-set review):
mark-and-sweep GC with grace, retention, state snapshots, and the rebuild command — the
"DB is a rebuildable index" machinery as its own committable unit.

## What Changes

GC (lock + pre-delete re-check + put-if-absent interplay), the **layered retention ladder**
(attachments.large, attachments, raw.passed, raw.failed, result rows, launch rows; aggregates
forever — tombstones keep reports useful), **transparent zstd compression on by default** (hash
over uncompressed bytes, type-aware skip-list for media, fs + S3 identical), nightly + manual state snapshots
with the authoritative rebuild-exclusion list, `testorama rebuild` with rebuild.report and the
rebuild-parity golden test.

## Capabilities

### New Capabilities
- `storage-ops`: GC, retention, snapshots, rebuild
