# Design: fix-chunk-resume-attachments

## Context

- `Service.LandedHashes` (internal/ingest/service.go) answers the
  resume probe from `upload_files` only: stored rows = landed.
- add-storage-v3's registry skip: a same-batch-referenced
  attachment-class file gets NO `upload_files` row — the attachments
  row + blobs refcount are the record. Its blob-plane noop anchor is
  `attachmentsLinkedTx` (live `attachments` row for the hash).
- The CLI's chunk lane (`publishChunkedLane`) probes every planned
  file's sha256 and skips answered hashes — mechanism already generic
  over file kind.

## The two changes

### 1. Probe union (LandedHashes)

After the `upload_files` scan, a second bounded scan over the run's
live attachments:

```sql
SELECT DISTINCT hash FROM attachments
WHERE testrun_id = ? AND deleted_at IS NULL AND hash IN (…)
```

- Same 500-hash batching as the registry half; answers filtered to the
  requested set (`want`).
- Tombstones excluded — identical law to `attachmentsLinkedTx`: a
  tombstoned ref's bytes may be GC'd; a re-send is a legitimate
  re-store, so the probe must NOT suppress it.
- Tenancy unchanged: the run is loaded and org/project-checked before
  any query; `attachments.testrun_id` scopes the scan to that run.

### 2. Mirror-row guard (staging)

In the staging switch's `st.version > 0` branch, a new arm between the
same-batch blob-plane branch and the raw Put:

```go
} else if attachmentClassFile(p.parsed[i]) && linkedBefore(hash) {
    st.key = blobKey(org, hash); st.blobPlane = true
    st.version, st.prevVersion = 0, 1; st.prevKey = st.key
}
```

- Gated to `attachmentClassFile` (parse default branch): a file that
  parsed as results/props/globals keeps its registry path even if its
  bytes match a linked attachment — parse classification stays the
  single discriminator (a results file whose bytes also landed as an
  attachment still lands its results normally through the registry
  noop/dedup paths).
- One extra indexed probe (`ix_attachments_hash`, LIMIT 1) per
  attachment-class file that would otherwise take the raw path — the
  same order as the per-file `latestRegistryTx` already pays.
- The version-0 + blobPlane shape keeps the late-arrival heal reachable
  (`st.version == 0 && !st.blobPlane` is false → the pass runs), so a
  re-send whose bytes are linked but that still has PENDING declared
  refs heals them — strictly better than the pre-fix raw row, which
  healed at the cost of a permanent registry mirror row.

## Alternatives considered

- CLI-side skip ("skip an attachment whose referencing result landed"):
  duplicates the server's linking state client-side, cannot see
  tombstones, and diverges from the probe's one truth. The probe union
  makes it redundant — the CLI's hash-keyed skip already covers
  attachments once the server answers their hashes. Not taken.
- Teaching the batch-internal `runLandedHashesTx` the union too:
  wrong seam — that map drives within-batch content dedup of registry
  files; blob-plane re-send semantics are already owned by
  `attachmentsLinkedTx` in the same-batch branch. Untouched.

## Known pre-existing gap (out of lane, reported)

Cross-batch attachment resolution (`attachmentFromRegistry`) reads
`upload_files` only, so a blob-plane attachment referenced by a result
in a LATER batch resolves only if its bytes re-arrive (the guard's
heal path). This predates the lane (add-storage-v3) and is orthogonal
to resume; noted for the orchestrator, not fixed here.
