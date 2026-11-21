# Tasks

- [ ] 1. The resolution map (one query per chunk; resultIDForFile
      per-file loop dead)
- [ ] 2. The chunk transaction (attachment rows + ledger emits;
      per-blob tx dead)
- [ ] 3. The bounded parallel prepare (parse/hash/stage workers;
      the single-writer law held)
- [ ] 4. The growth audit (no per-result step scales with history;
      EXPLAIN evidence)
- [ ] 5. Gates: the oracle re-run + full ingest/db/triage suites +
      the dedup equivalence
