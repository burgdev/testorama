# ingest Specification

## ADDED Requirements

### Requirement: Attachment ingest is chunk-batched

The upload path SHALL resolve attachment→result mappings with one
query per chunk, write attachment rows and ledger emits in one
transaction per chunk, and parallelize parsing, hashing, and blob
staging on bounded workers while writes remain on the serialized
writer.

#### Scenario: The per-attachment round-trips are dead

- **WHEN** a 4000-result/975MiB batch uploads
- **THEN** the attachment loop issues O(chunks) queries and
  transactions, not O(attachments), with zero behavior change
  (dedup re-upload byte-identical)

#### Scenario: The retired per-file probe stays dead

- **WHEN** any ingest-path statement filters by filename within a
  testRun
- **THEN** it plans through `ix_results_filename` (the chunked IN-probe
  or an equivalent pinned shape) — never the `ORDER BY seq DESC` walk
  of `ix_results_testrun` that served `resultIDForFile` (1-6ms per
  probe at the 4000 shape, ~240× the indexed cost, EXPLAIN-verified);
  the retired method is deleted, the pinned statements are SHARED CODE
  (internal/db builders render them per dialect for the production
  callers AND the tests), and EXPLAIN-asserting tests pin the
  surviving plans — a pin dropped from a builder fails the suite

#### Scenario: Busy retry is at least once for events, exactly once for rows

- **WHEN** a chunk transaction loses the write lock and the pass
  retries
- **THEN** attachment rows land exactly once regardless of retries (the
  unique-ref dedupe on `(result_id, name, hash)` makes re-commits
  idempotent no-ops), while `attachment.stored` events are
  at-least-once like every outbox emission under retry: re-emits of
  already-committed links carry `dedup=true`. Because every DISTINCT
  blob is put-if-absent BEFORE the first chunk transaction, a retry
  that restarts the pass finds `existed=true` for every hash — so
  links in chunks that NEVER committed land for the FIRST time with
  `dedup=true` as well: the flag reports blob-plane existence, not
  ref-row novelty. Consumers are idempotent by the same law

#### Scenario: Blobs-before-rows is crash-safe

- **WHEN** the process dies after the parallel blob staging but
  before the chunk transaction commits
- **THEN** the orphan content-addressed blob is covered by the GC
  sweep's refcount ladder (ops/gc.go: unreferenced blobs are swept;
  the ledger row only exists once a ref row lands) — the crash
  window leaves no leak

#### Scenario: Cached late links are live-or-dropped

- **WHEN** a late attachment's cached declared-ref link points at a
  result row that no longer exists (a replacement deleted it in a
  batch that carried no late attachment, or the ops quota purge
  removed it from outside ingest)
- **THEN** the pass validates the chunk's late-link result ids with
  one primary-key IN-probe per chunk before the chunk commits and
  drops dead links from both the job list and the cached index — the
  late attachment links only live rows and never surfaces a
  foreign-key failure, with no invalidation protocol required of any
  deletion path

#### Scenario: Per-result cost is flat in RUN SIZE

- **WHEN** a 10000-result single-run upload grows from the 2000 shape
- **THEN** no ingest-path step walks the run's whole index per batch:
  the declared-ref index is cached per run and folded incrementally
  (seq high-water), the retry-chain seed chunk is pinned to
  `ix_results_case`, and the landed-refs scan carries no per-batch
  sort — per-result cost stays within 1.3× of the 2000 shape (stamp
  off, quiet machine)
