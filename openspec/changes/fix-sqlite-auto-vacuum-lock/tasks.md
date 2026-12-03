# Tasks: fix-sqlite-auto-vacuum-lock

- [x] 0. THE OPUS SPEC REVIEW (two rounds at most).

      (DONE 2026-12-03. Round 1, opus
      (`_work/briefs/spec-review-auto-vacuum-lock.round1.md`): FIX-FIRST on
      one logic defect in R-V1, carried into the delta, with four folds;
      every text landed verbatim. Round 2, the fallback profile while the
      Claude window is closed
      (`_work/briefs/spec-review-auto-vacuum-lock.round2.md`):
      APPROVED-WITH-FOLDS, no logic defect; the five folds applied
      exactly: R-V1's version-independent reason for rejecting a Migrate
      pragma; the fresh-file scenario's WHEN (the write pool's connection
      is the file's first); design 4 (the helper is `z5ReadDSN`;
      `internal/ingest`'s `z7WriteDSN` derives from the read mirror and
      would lose the pragma the write DSN keeps; `warmReadPool` LANDED at
      0217114c in `internal/server/it_plugin_*_test.go`); the proposal's
      Impact and task 1 naming "the six read-DSN mirrors of design 4",
      task 1 running the mirror packages' `lint_resources` tests. OPUS'S
      RE-CONFIRMATION OF THE FOLD IS OWED after 01:40, when the Claude
      window reopens. ORACLE: the two review records;
      `npx --no-install openspec validate fix-sqlite-auto-vacuum-lock --strict`
      ends `Change 'fix-sqlite-auto-vacuum-lock' is valid`.
- [ ] 1. THE FIX (zone: `internal/db/db.go` (the two DSNs, the comments at the DSN and at Migrate's conversion), `internal/query/querycount_test.go`'s `sqliteTestReadDSN` and the six read-DSN mirrors of design 4 (dropped in lockstep; `internal/ingest`'s `z7WriteDSN` keeps the pragma), the pins): R-V1 and R-V2 as ruled — pin (a) RED FIRST, then GREEN; pin (b) with its write-DSN mutant RED; `just dev test '.' ./internal/db/...` (the package's suite), `dev test` each mirror package's `lint_resources` tests, `dev lint` once, the vocabulary gate.
- [ ] 2. THE SONNET REVIEW (product code: the database layer).
- [ ] 3. THE MASTER LANDS; archived. The db-template routing lands after.
