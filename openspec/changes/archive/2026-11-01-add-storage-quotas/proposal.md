# Storage quotas: blob ledger + byte quotas on the retention tier ladder

## Why

Retention bounds by age only; nothing bounds total bytes. Self-hosters need a
hard ceiling (disk/S3 bill). Sizes are already recorded per attachment row, but
content-addressed dedup means SUM(attachments.size) double-counts shared blobs —
exact accounting needs a blob ledger, which GC also wants.

## What Changes

- `blobs` ledger (hash PK, size, compressed_size, refcount, stored_at) maintained
  transactionally at put (refcount++) and tombstone (refcount--); GC hard-delete
  removes the row; backfilled from existing attachment refs (migration).
- Quotas: `storage.quota.global_bytes` + per-project override (settings). Quota
  job enforces via the SAME tier ladder as time retention, oldest-first within
  tier (age-blind) — one deletion policy, two triggers.
- Soft limit at 80%: metric + /api/v1/status flag. Hard: enforce to limit.
  `keep` pattern rules are NEVER violated — job reports "quota unreachable due to
  keep rules" + metric instead.
- Per-project + global usage from the ledger only — zero S3 stat calls.

## Capabilities

### New Capabilities
- `storage-quotas`: blob ledger + byte quotas enforced via the retention ladder
