# Design: fix-db-bloat-and-storage-view

## Evidence model

A synthetic seeder (`internal/ingest/owner_shape_seed_test.go`, env-gated
`TESTORAMA_OWNER_SHAPE=<dir>`) reproduces the owner's measured totals
through the REAL ingest path: 6 runs, 700 cases, 16,002 result rows,
~304k live attachment refs (~19/result; the owner's ~70-per-test holds at
case level once retries are folded in), ~1.6KB average text-log blobs,
outbox pruned to the 4096-row window exactly like the live manager's
sweep. The report quotes its output; fixes are designed against the
measured dbstat split, never guesses.

## Findings (measured, _work/seed.log + dbstat + the owner's specimen DB read-only)

1. **Ladder render bug** — `ops.Ladder` had no JSON tags; embedded in the
   usage envelope it marshaled capitalized (`AttachmentsLargeDays`) while
   the OpenAPI contract, the web client and the TUI read snake_case.
   Vue renders a missing key as empty text → "d large attachments".
   Fix: the tags are the wire contract, on the struct (ops layer).
2. **Storage-view crash on first open** — `ops.UsageHistory` returned a
   nil slice on a DB with no usage_snapshots yet (mid-first-upload);
   JSON null → `points()` crashed on `.map`. The contract says array.
   Fix: non-nil slice at the source + a null-tolerant view guard.
3. **DB bloat** — two evidence bases agree (the synthetic owner-shape
   seed; the owner's specimen DB, ~116 MiB for one big report):
   - Specimen split: upload_files 19.4 MiB data + ~12.6 MiB indexes
     (49,460 rows — ~43k of them ONE registry row per attachment file,
     all version 1), attachments 13.3 + 8.7 indexes, test_results 19.3
     (steps_json 10.4 + attachments_json 3.8 inline), test_labels 8.3 +
     7.3 indexes (78,104 rows, only ~780 DISTINCT (name,value) pairs),
     audit_log 3.1. Attachment metadata (attachments + upload_files +
     indexes) = ~61 MiB ≈ 52% of the file; the owner shape is ~6 reports
     → the reported 971.8 MiB.
   - event_outbox is NOT the bloat on a real server: the live manager
     prunes to the 4096-row resume window every sweep (the seeder mimics
     the prune; unpruned it would add ~100 MiB at owner shape).
   - auto_vacuum=0 (NONE) on every existing DB: purged rows NEVER
     return pages — the file is a high-water mark. Shipped: INCREMENTAL
     on fresh DBs (connection DSN), one-time VACUUM conversion at
     Migrate for existing files, `PRAGMA incremental_vacuum` after the
     gc sweep.
   - Object-plane doubling (shipped): every attachment file's bytes
     were stored TWICE (raw plane + content-addressed blob). The writer
     now registers same-batch-referenced attachment files with the BLOB
     key (no raw copy): /files serving, cross-batch registry reads and
     versioning unchanged; purgeRaw skips blob-keyed rows (refcount-
     governed). One copy, one TTL — ~474 MiB of object storage at the
     owner's shape.
4. **View perf** — EXPLAIN QUERY PLAN on both evidence bases:
   ProjectUsageAll picked ix_attachments_purge + TEMP B-TREEs (the
   DISTINCT includes org_id, absent from every project-leading index)
   — ~5s projected at owner shape; PinnedUsageAll scanned the full hash
   index for an all-zero answer (no pinned runs); the row-count/alloc
   GROUP BYs scanned wide tables (upload_files 0.54s on the specimen).
   Shipped: partial covering index ix_attachments_live (project_id,
   org_id, hash) WHERE deleted_at IS NULL replacing ix_attachments_usage,
   narrow project indexes on upload_files/test_results, the zero-pinned
   EXISTS gate. Remaining known cost: the per-distinct-hash blobs PK
   dive (~linear) — measured at the full shape below; the cache-table
   lever is recorded if numbers still exceed the budget.

## Search-safety + defect-safety confirmations (content moves are safe)

The query layer is structured-fields only: the RSQL compiler's field
vocabularies (internal/query/fields.go) expose status/lifecycle/dates/
labels/properties/milestones — `message`, `trace`, `steps` appear
nowhere as filterable fields (only as API response struct tags). A
future move of inline error/step content to a compressed side-store
cannot change search behavior.

The defect matcher is defect-safe by construction: it consumes
message/traceback IN MEMORY AT INGEST (internal/triage/matcher.go,
defects.go — signatures + samples live on the defect row, not in query
paths). If message search is ever wanted, a ~200-char plaintext prefix
column (LIKE) or an FTS5 table are additive follow-ups, not
prerequisites.

## Recorded follow-up levers (evidence-backed, out of this lane's zone)

Projected savings at the owner shape (~6 reports):

- **Labels + tags split into first-class dictionaries, BUILT ON THE
  EXISTING label_kinds registry** (owner-refined design, no parallel
  taxonomy): the product already has a typed-label registry —
  label_kinds (add-project-properties): project-scoped, per-kind type
  (text/int/float/semver/date/enum/commit), display_name, position,
  use flags (use_tree=group_by, use_metadata=columns, use_facet=
  filter facets), draft/ready lifecycle, system origin. The `tag`
  label (free-form, high-cardinality: 434 distinct values / ~11k rows
  on the specimen) becomes its own KIND with a tags dictionary
  (tag_id → value) + per-result pairs; the STRUCTURAL labels
  (suite/package/feature/framework/language — 4-84 values each) get
  their own dictionary; BOTH key through label_kinds so the typing +
  use flags keep governing ONE taxonomy. The dictionary/FK shape is
  ALSO a query win, not just size: a label filter resolves the id
  once, then joins narrow int pairs over a covering index — smaller
  index, integer joins — instead of scanning wide (name,value) text
  indexes. Plus dropping test_labels' unused PK autoindex (created_at,
  lid). ~65 MiB DB at owner shape + faster filtering. Readers live in
  query/metrics/reports/tri — dedicated lane.
- **Attachment registry slimming** (~43k upload_files rows per report):
  ~190 MiB DB. Needs the cross-batch linker re-keyed
  (attachments.source_file) + noop/version semantics rework.
- **Message/trace DICTIONARY as the compressed content side-store**
  (owner-refined design): not a per-result blob/compress — a
  dictionary table (hash → text, deduplicated exactly like the blob
  plane; results carry message_id/trace_id). The specimen proves the
  scale: 802 failed results but only 145 DISTINCT messages
  (first-200-char) on one report — the dictionary IS the compression.
  It also enables the owner's anticipated message/traceback full-text
  search the cheap way: FTS5 over the DICTIONARY ONLY (the index is
  ~1-2× the DISTINCT texts — KBs at real scale, not per-result MBs);
  search hits dictionary ids, then joins results. Tracebacks same
  shape. With steps_json+attachments_json ≈ 14 MiB/report ≈ 85 MiB at
  owner shape on the result rows themselves, plus message/trace
  dedupe — a dedicated lane (readers in reports/tri); search-safe and
  defect-safe per the confirmations above.
- **Precomputed per-project usage** (the <500ms law's last mile): the
  measured SQLite floor for the live per-project aggregate at 304k
  refs is ~1.2s ± machine noise (pure ordered index aggregate —
  SQLite's row machine, not a plan defect). Serving the view under
  500ms at that shape needs the aggregate maintained (a per-project
  usage summary updated by the quota job + retention sweep, or the
  view reading the fresh daily snapshot with a labeled staleness
  bound and live fallback) — routes+ops lane.
- **audit_log sampling** (15,075 rows/report, per-batch entries): the
  recorder lives in the auth package (live lane) — follow-up.
- **Docs** (operator how-to for the one-time VACUUM conversion +
  storage notes): docs/** is closeout-live — rides the docs lane.

## Decisions

- The ref RATE is legitimate input (owner-confirmed): no writer dedupe
  changes; the storage model must simply not mirror blob bytes in DB
  rows at that rate.
- Wire-contract fixes land in internal/ops (the embedded struct), never
  in routes_storage.go (hot package, audit lane live): recorded as a
  routes-layer note if any delta remains.
- Perf law: the storage view's read path answers in <500ms at the
  owner's shape (pinned by a scaled-shape regression test + the
  env-gated full-shape instrument).
