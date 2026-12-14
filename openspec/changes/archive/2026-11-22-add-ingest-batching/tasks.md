# Tasks

- [x] 1. The resolution map (one query per chunk; resultIDForFile
      per-file loop dead)
- [x] 2. The chunk transaction (attachment rows + ledger emits;
      per-blob tx dead)
- [x] 3. The bounded parallel prepare (parse/hash/stage workers;
      the single-writer law held)
- [x] 4. The growth audit (no per-result step scales with history;
      EXPLAIN evidence)
- [x] 5. Gates: the oracle re-run + full ingest/db/triage suites +
      the dedup equivalence
- [x] 6. The opus-review fix round (fix-first, 2026-11-22): the
      late-link liveness sweep (one pk IN-probe per chunk — dead cached
      links dropped, never a FOREIGN KEY 500; the reviewer's four-batch
      repro as TestLateAttachmentAfterReplacementLinksLiveResult), the
      shared statement builders (internal/db/ingestplans.go — tus,
      metrics, service and the EXPLAIN tests render the same
      statements), the oracle claim restated (determinism vs the
      cross-tree equivalence run; triage gap stated; count loop fails
      on query errors), and the spec's retry scenario stating the TRUE
      at-least-once/exactly-once contract
