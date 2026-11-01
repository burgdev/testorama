## 1. Ledger

- [x] 1.1 Migration 00008: blobs table + backfill (distinct hashes from live
      attachments; sizes known from rows) + indexes
- [x] 1.2 Refcount maintenance in put/tombstone/hard-delete paths (same tx);
      drift-reconcile sub-pass in the job
- [x] 1.3 Usage queries (per-project distinct-hash join, global refcount>0 sum)

## 2. Quotas

- [x] 2.1 Config: storage.quota.global_bytes + settings per-project override
- [x] 2.2 Quota job: soft 80% (metric+status), hard enforce (ladder oldest-first),
      keep-rule protection + unreachable reporting
- [x] 2.3 /api/v1/status usage fields + testorama_storage_usage_bytes gauges

## 3. Tests & commit

- [x] 3.1 Integration: dedup accounting (same blob two projects = counted once
      globally, once per project), backfill correctness, enforcement order,
      keep-rule conflict, drift reconcile
- [x] 3.2 Review, fix, test-verify, commit
