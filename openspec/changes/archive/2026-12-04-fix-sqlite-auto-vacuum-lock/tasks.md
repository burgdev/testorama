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
- [x] 1. THE FIX (zone: `internal/db/db.go` (the two DSNs, the comments at the DSN and at Migrate's conversion), `internal/query/querycount_test.go`'s `sqliteTestReadDSN` and the six read-DSN mirrors of design 4 (dropped in lockstep; `internal/ingest`'s `z7WriteDSN` keeps the pragma), the pins): R-V1 and R-V2 as ruled — pin (a) RED FIRST, then GREEN; pin (b) with its write-DSN mutant RED; `just dev test '.' ./internal/db/...` (the package's suite), `dev test` each mirror package's `lint_resources` tests, `dev lint` once, the vocabulary gate.

      (DONE 2026-12-03. Commit `c0635bc9` on `b455287a`, the bot's; the
      record `_work/briefs/impl-auto-vacuum-lock.report.md`; the logs under
      `$HOME/.tmp-ci/avl-logs/`. R-V1: `openSQLite` builds two DSNs — the
      read pool's without `_pragma=auto_vacuum(INCREMENTAL)`, the write
      pool's with it (`db.go:200`); the DSN comment states why the read DSN
      omits it (the pragma takes the write lock at open, this change cited)
      and that the driver runs it before `journal_mode(WAL)`; Migrate's
      conversion comment says "the write pool's DSN"; R-V3's seven pragmas
      stay in both DSNs. The six read-DSN mirrors and `sqliteTestReadDSN`
      drop the pragma in lockstep; `z7WriteDSN` keeps it. R-V2, the pins in
      `internal/db/auto_vacuum_lock_test.go`: `TestReadConnectionOpenedUnder
      WriterAnswersAtOnce` RED on the old tree at the 2 s watchdog
      (`pin-ab-prefix.log`), GREEN after — 152.7 ms under the writer
      (`pin-ab-postfix.log`; 205 ms inside the suite), RED again under the
      mutant that puts the pragma back in the read DSN
      (`pin-ab-mutant-read-dsn.log`); `TestFreshFileIsCreatedIncremental`
      GREEN before and after the fix, RED under the write-DSN mutant
      (`auto_vacuum=0`, `pin-ab-mutant-write-dsn.log` — whose run shows
      Migrate's conversion hiding that mutant, the reason the pin runs before
      Migrate). Gates on `c0635bc9`: `just build` exit 0; `just vet` exit
      0; gofmt 0 files; `just dev test '.' './internal/db/... -v'` `ok …
      896.180s` — 67 PASS, 0 FAIL, 3 SKIP by design (the specimen copies),
      the seven Postgres legs run on docker; the mirror packages'
      `lint_resources` tests by name — auth 2, config 2, ops 1, ingest 3,
      query 12 (the `lint_resources_z4` nine and the three n1 pins), triage
      4, server 4, all PASS; `dev lint` once, the last go command:
      `lint-baseline: green: 405 findings in 46 keys, none above the
      baseline`; `vocab: OK — 3059 files walked`; `openspec validate
      --strict` `valid`. STOPPED before the review (task 2).)
- [x] 2. THE SONNET REVIEW (product code: the database layer).

      DONE (2026-12-04: the Claude window closed, the review on the
      FALLBACK profile by mutation, `_work/briefs/code-review-auto-vacuum-lock.round1.md`
      FALLBACK APPROVED: both pins re-planted red, the pragma order
      confirmed load-bearing on this engine, the mirrors text-identical;
      one VERBATIM-TRIVIAL comment folded at landing (Migrate's comment);
      sonnet's re-confirmation owed when the window reopens at 01:40).
      - [ ] 3. THE MASTER LANDS; archived. The db-template routing lands after.
