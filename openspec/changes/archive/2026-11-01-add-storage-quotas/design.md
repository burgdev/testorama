## Decisions

- Ledger, not recalculation: refcount maintained in the same tx as put/tombstone;
  drift impossible by construction; a reconciliation sub-pass (job) re-derives
  refcounts from attachment rows as a safety net and logs drift.
- Per-project usage = SUM(blobs.size) over DISTINCT hashes referenced by the
  project's live attachment rows (SQL join, indexed); global = SUM(size WHERE
  refcount>0). Compressed_size informational (billing truth = stored bytes).
- Enforcement ordering: reuse retention ladder tiers verbatim (attachments.large →
  attachments → raw.passed → raw.failed → rows), but select by oldest-first within
  tier instead of age cutoff; never cross into a tier the ladder marks
  aggregate-forever.
- Quota job runs after retention job (both in jobs registry); emits
  testorama_storage_usage_bytes{scope=project|global} gauge (capped vec) +
  testorama_quota_unreachable{project} if keep rules block.
