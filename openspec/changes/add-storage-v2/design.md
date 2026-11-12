# Design: add-storage-v2

Binding context: the advisor's ranked levers and verification bar in
`openspec/changes/archive/2026-11-11-fix-db-bloat-and-storage-view/design.md`
(the recorded follow-up levers section is this change's program).

## 1. Labels dictionary

### Shape

- `label_values(id, project_id, kind, value, UNIQUE(project_id, kind,
  value))` — kind is the LABEL NAME keyspace, i.e. the same keyspace
  label_kinds governs (`tag` is just a kind; ONE taxonomy). NO hard FK
  to label_kinds: default kinds exist as code-level registry rows only
  ("Absent rows = the code-level default registry", 00015) and drafts
  are inserted in the SAME batch transaction — a hard FK would reorder
  the writer for no integrity gain. NO org_id: derived via
  project/result (org scoping rides the project boundary like every
  other project-leading surface).
- `result_labels(result_rid BIGINT, label_id BIGINT, PK(result_rid,
  label_id))` — int-keyed pairs. SQLite: `WITHOUT ROWID` (the PK is the
  table b-tree; no rowid copy, no separate PK index) + secondary
  `(label_id, result_rid)` for the value→results direction. All columns
  in both indexes: every read is a covering seek.
- **PG layout — explicit decision**: plain heap pair table with
  UNIQUE/PK `(result_rid, label_id)` + secondary `(label_id,
  result_rid)`. The archived design's "(created_at, lid) partition
  autoindex" comment is REJECTED deliberately: the pair table carries
  no created_at (partition shape would need a fabricated lead column),
  Postgres b-trees need no WITHOUT ROWID equivalent, and both join
  directions stay index-only.
- `CREATE UNIQUE INDEX uq_results_rid ON test_results(rid)` — the
  integer join key becomes a real constraint (rid was already unique by
  deterministic mint; PG also requires it for the FK).

### Dialect-split migrations

Goose has no in-file dialect conditionals and rejects duplicate
versions per provider run, so 00043 ships as a PAIR —
`00043_storage_v2_labels.sqlite.sql` and
`00043_storage_v2_labels.postgres.sql` — and `db.migrations()` filters
the FS by dialect (`.sqlite.sql` hidden from Postgres and vice versa;
unmarked files stay shared, keeping the "single portable SQL set"
policy for everything that is portable). Down restores the wide table
(lid from ROW_NUMBER — the old deterministic InternalRid is not
expressible in SQL; lid is storage-tier and never read).

### Compatibility VIEW + triggers

`test_labels(lid, org_id, result_id, name, value, created_at)` becomes
a VIEW over `result_labels ⋈ label_values ⋈ test_results` (lid = the
result's rid; created_at/org_id = the result's — the old writer stamped
both from the same batch `p.now`/org as the result itself, so values
are identical). Readers OUTSIDE this lane's zone (internal/metrics
batchedLabels, internal/triage verify.go, server spec tests) keep
working unchanged; INSTEAD OF INSERT/UPDATE/DELETE triggers keep the
old writer contract (server it-tests INSERT/UPDATE through it) —
dupes ignore like the old UNIQUE(result_id, name, value) did.

Tie-break law (binding): where a reader takes the FIRST value of a
multi-valued label, "first" is the LOWEST TEXT VALUE — never dictionary
id order (insertion order would make it nondeterministic across DBs).
The tree reader's ORDER BY stays `... value`; the parity test pins both
the tree path and the metrics-shaped view query. The out-of-zone
metrics query has no ORDER BY (pre-existing); the parity test exercises
its exact SQL shape against the view so a plan change that would break
value-ordering is caught in CI, and the ORDER BY addition is recorded
as its follow-up.

## 2. Dashboards group-by-value

The old plan `SEARCH lb USING INDEX ix_labels_name_value (name=?)`
measured on the specimen is the defect: an UNSCOPED seek that walks
every same-named label across ALL projects (78k rows for a 5-value
severity chart) probing results one by one. The dictionary rewrites the
join: resolve `label_values` under `(project_id, kind)` (UNIQUE index
seek — the chartable kinds are the project's registry kinds), fan out
through `ix_result_labels_label (label_id, result_rid)`, and join
results by `uq_results_rid`. Cross-project same-name labels are
invisible by construction (the dictionary is project-scoped).

## 3. steps_json compression

- Encode at ingest (zstd, klauspost/compress — already a dependency),
  decode ONLY where steps are rendered: reports `testResult` (per-result
  detail) and query/compare's body digest. The codec lives in
  internal/db (beside the backfill; ingest/query/reports already import
  db — putting it in ingest would cycle with db's backfill).
- The column stays `steps_json` (SQLite dynamic typing stores the BLOB
  under TEXT affinity unchanged; PG gets `ALTER TYPE BYTEA` in its
  dialect file) so out-of-zone readers keep compiling: internal/triage
  reads steps_json ONLY inside live-computed body digests
  (digestFields/bodyDigest6 — never rendered, never stored), and
  deterministic zstd output keeps digest equality semantics intact
  (identical step trees → identical bytes → identical digests).
- Old rows are compressed by a chunked Go pass at Migrate (SQL cannot
  zstd): cursor-marked in storage_meta (resumable across boots), pages
  of N rows per transaction, `PRAGMA wal_checkpoint(TRUNCATE)` at the
  end, then chunked `incremental_vacuum` so the reclaimed pages return
  (auto_vacuum=INCREMENTAL ships already).

## 4. attachments_json retirement

The declared-refs JSON is the LINKING STATE: it exists so late batches
can link still-unlinked refs. Once a ref has an attachments row
(matched on (result_id, name) — the linking paths key by display name),
the JSON copy is dead weight (3.8 MiB on the specimen). The one-time
backfill retires every linked ref; ingest's storeAttachmentBlob retires
at link time in the same transaction. The tus lane's insertAttachment
(internal/server — outside this lane's zone) keeps its current
behavior; its retirement is recorded as a follow-up (its linked refs
are retired by the next backfill-style sweep, never re-linked wrongly
thanks to (result_id, name, hash) dedupe).

## 5. DSN pragmas

Already shipped in 7e809bd (cache_size -65536, mmap_size 128 MiB,
journal_size_limit 64 MiB) — verified present in db.go; this change
adds nothing there.

## Search-safety / defect-safety

Inherited from the archived design's confirmations: steps/message are
not filterable fields (fields.go vocabularies); the defect matcher
consumes message/trace at ingest, never steps_json; triage digests stay
internally consistent (see §3).
