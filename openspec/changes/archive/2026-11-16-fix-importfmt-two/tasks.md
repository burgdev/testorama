# fix-importfmt-two tasks

Red-test-first: the clone fix landed with its failing test written before
the fix (the red evidence is in the lane report).

- [x] 1. Bug 1 red test
  - [x] 1.1 `TestAllure3ReportClonedRetriesNotMultiplied` (listing leg):
        3 real tests + 5 injected clones must import as exactly 3 results.
  - [x] 1.2 Static-block-fallback leg: the real retry's file unreachable,
        the retries block the only source — the REAL retry (different
        start) lands with its identity and chain (shared historyId), the
        clones do not.
  - [x] 1.3 RED evidence: the pre-fix tree imported 8 results for 3 real
        tests on both legs.
- [x] 2. Bug 1 fix
  - [x] 2.1 `collectA3Records` retries expansion skips a cloned entry:
        historyId AND start AND stop equal to its parent record's, with a
        non-zero shared start (records with absent timing — both fields
        zero — never read as clones, because dropping a possible real
        retry is worse than counting a duplicate).
- [x] 3. Bug 2 investigation (the named mint/first-batch seam)
  - [x] 3.1 Drive every ingest lane with the 600-result multi-batch
        shape: importfmt sink→IngestBatch, ingest Service multi-batch
        with wrapper executor + implicit finish, HTTP project lane via
        the real CLI URL stream, chunked `--results-dir` lane via the
        real CLI, server remote-import IT, offline boot, generated-report
        walker (env widget in the final batch).
  - [x] 3.2 Verdict: file props land from EVERY batch on this tree
        (idempotent DO UPDATE in the ingest commit); no ingest code
        changed (sibling-lane zone, no reproducible defect).
- [x] 4. Bug 2 regression pin
  - [x] 4.1 `TestMultiBatchImportKeepsFileProperties`: raw-results (env
        file in the LAST batch) and generated-report (widgets-derived env
        in the FINAL batch) shapes through the streaming sink → real
        ingest, explicit finish; source=file assertions on the run.
- [x] 5. Spec deltas
  - [x] 5.1 `import-formats`: the allure3 retries contract gains the
        cloned-retries scenario (one result per real attempt).
  - [x] 5.2 `ingest`: the file-properties-from-every-batch law ADDED
        (landed in code with 3d60ba9, never specced).
- [x] 6. Gates: `just testf` focused suites (importfmt full + ingest
      `TestIngest|Props`), `just build`, go vet + gofmt on the touched
      packages, `just check` (the lane gate).
- [x] 7. The probe: re-import the owner's shape into a throwaway server
      (generated-report fixture with cloned retries — exact per-test
      counts; multi-batch raw dir — env props present).
