# Tasks: fix-b3-musts

- [ ] 1. B3-01: the write-time numeric projection (the ingest-side
      DOUBLE PRECISION column + backfill); the compiler's cast
      removed; ordering ops use the projection; equality stays
      string; the junk-text test red-then-green on both dialects
- [ ] 2. B3-02: the operator whitelist + the compile conformance
      matrix (field × operator × dialect); ~= on a property and
      =isnull= as key-absent; the broken-SQL test red-then-green
- [ ] 3. B3-03: the transform chain moved before the transaction;
      the slow-plugin test (a slow transform cannot stall the write
      lock) red-then-green; fail-closed stores nothing
- [ ] 4. B3-04: the blob ledger owner seam + the three-table
      reconcile; the run_artifacts-only-reference test (the row is
      NOT zeroed) red-then-green
- [ ] 5. Gates: just test + the touched suites; both dialects where
      applicable
