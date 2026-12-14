# Storage ops: mark-and-sweep GC, layered retention ladder, transparent zstd compression

## Why

The storage ops path (docs/specs/03) split out of the data plane (Opus change-set review):
mark-and-sweep GC with grace, retention, state snapshots, and the rebuild command — the
"DB is a rebuildable index" machinery as its own committable unit.

## What Changes

GC (lock + pre-delete re-check + put-if-absent interplay), the **layered retention ladder**
(attachments.large, attachments, raw.passed, raw.failed, result rows, launch rows; aggregates
forever — tombstones keep reports useful) with **per-project attachment pattern rules**
(first-match keep / purge_after on name globs and type prefixes — e.g. never delete logs,
drop videos after a day), **transparent zstd compression on by default** (hash
over uncompressed bytes, type-aware skip-list for media, fs + S3 identical), nightly + manual state snapshots
with the authoritative rebuild-exclusion list, `testorama rebuild` with rebuild.report and the
rebuild-parity golden test.

## Capabilities

### New Capabilities
- `storage-ops`: GC, retention, snapshots, rebuild
