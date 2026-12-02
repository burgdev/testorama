# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". The spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review (sonnet,
`review-medium`: one function's transaction and two pins, with the
racing pin's interleaving the one reading that matters) follows the
last implementation task; fix-first verdicts get a fix round.
Implementers never commit; the master lands by strict pathspec and
re-checks the committed tree. Commands go through `just` (`just testf
<Focus> <pkg>` for a focused run, `just check` for the lane gate); raw
`go test` is forbidden in a lane. Every task names its ZONE (design
section 3) and its ORACLE (design section 2, R-H4). THE OWNER'S WORDS
ARE THE WHY, carried verbatim in `proposal.md` (ruling 4 of
2026-12-02: "Yes" to the rollup in one transaction): no further ruling
is needed, and a deferred item comes back BLOCKED with its wording.
THE ORDER: the pins first, RED on today's tree (task 2), then the
transaction (task 3), then the pins green under it and red under the
named mutants. SECURITY-CRITICAL SURFACES: none; the change touches one
writer function and its tests. The one invariant to keep: the
transaction wraps the upserts and ONLY the upserts, the org-total row
last inside it. Vocabulary law: `testrun`/`testcase` (the gate's grep
stays 0); the word that means "to start" spelled l-a-u-n-c-h exists
nowhere in this change's text or code.

- [x] 0. THE OPUS SPEC REVIEW OF RECORD. The review rules on design
      section 2 (R-H1: the transaction's scope, the org row last
      inside it, the failed-write rollback; R-H2: the contract's
      amendment with "may lag" kept; R-H3: the hook over the brief's
      "driver seam", and whether the reviewer rules the driver seam
      instead; R-H4: the two pins' shapes and the four mutants, the
      racing pin's park and its 2 s bound; R-H5: no Postgres pin, or
      one if the IT harness makes it cheap) and section 5, and on the
      MODIFIED requirement of the `storage` delta ("Usage snapshots and
      the storage analytics read": the restated text faithful to the
      main spec's `:434` to `:506`, the new paragraph and the two new
      scenarios). It re-reads the cited lines against the tree and the
      instance-plane change's design 10 item 3. ZONE: none, a reading.
      DONE (2026-12-02): the opus review of record APPROVED after its fix
      round (`_work/briefs/spec-review-three-small.round2.md`: both
      blocking items fixed, the recommendation stated as an invariant,
      the minor item corrected).
            ORACLE: the review record; `npx --no-install openspec validate
      fix-usage-rollup-transaction --strict` ends `Change
      'fix-usage-rollup-transaction' is valid`.
- [x] 1. THE RE-READ (zone: none, a reading; design 1). Every line
      reference of design 1 against the tree at the lane's head: the
      writer's probes on the Read pool and the upsert's line numbers
      (`usage.go:197` to `:274`), the four callers and their laws, the
      pools' shape (`db.go:155` to `:190`), the existing tests. A drift
      is recorded in the DONE note with the new line; a drift that
      changes a RULING comes back as a question, never an edit of the
      spec. ORACLE: the note carries the readings; `just` runs nothing
      in this task.
      (THE DONE NOTE, 2026-12-02, the clone `$HOME/.tmp-ci/urt-clone` on
      `f873e8e4`, the branch one ledger-only commit past the brief's
      `9c9aa34a`: `git diff --stat 9c9aa34a f873e8e4` is
      `openspec/FOLLOWUPS.md | 43 +` alone, no code drift). EVERY LINE
      OF DESIGN 1 HOLDS: `usage.go:43` DBBytes, `:80` ProjectDBBytes,
      `:135` PinnedUsageAll, each on `d.Read`; `:186` to `:188`
      bucketDay; `:197` the writer's signature, `:199` listProjects on
      the Read pool, `:204` to `:229` the two context counts on
      `d.Read.QueryContext`, `:236`, `:240`, `:244` the three probe
      errors that fail the write, `:246` to `:265` the upsert closure
      (`:250` `d.Write.ExecContext`, `:250` to `:261` the INSERT, the
      only INSERT into the table, and no DELETE anywhere), `:267` to
      `:270` the project rows, `:272` the org-total row LAST; `gc.go:274`
      listProjects, `:275` `ORDER BY id`; the callers: `usage.go:432`
      to `:445` RecomputeUsageRollup with the write at `:441`,
      `analytics.go:251` after the commit at `:234`, `usage_refresh.go:137`
      through `recompute` (the default closure `:136` to `:142`),
      `internal/server/routes_storage.go:190`, `quota.go:444` under
      `!opts.DryRun` at `:443` with `RunQuota` (`:312` to `:451`)
      holding no `BeginTx`; the pools: `db.go:155` to `:190`, WAL
      `:161`, `busy_timeout(30000)` `:162`, `&_txlock=immediate` `:186`,
      `SetMaxOpenConns(1)` `:190`; the tests: `usage_rollup_test.go:53`,
      the comment `:65` to `:67`, `:127`, `:180`, `:219`, `:255`; the
      precedents: `querycount_test.go:45` countingDriver, `:159`
      dsnConnector, `server_close_internal_test.go:88` to `:90` the
      `pluginCloseWait` swap under `t.Cleanup`, `:249` `p.book`; no
      `t.Parallel()` anywhere in the package (a serial pin is safe by
      construction). TWO DRIFTS, both at a range's END, neither moving
      a cited line nor a ruling: the writer closes at `:276` (the
      design's `:274` is the org row's `if` close; `:275` `return nil`,
      `:276` the brace), and the `migrateDB` var is at
      `internal/commands/full/serve.go:329` (its comment opens `:326`;
      the design's `:325` is the blank line above it). ONE READING FOR
      TASK 3: the repo's deferred-rollback convention is
      `defer func() { _ = tx.Rollback() }()` (128 sites against 3 of
      `defer tx.Rollback()`, one of them `gc.go:781`; `Rollback` is
      outside the std-error-handling preset, so the bare form is an
      errcheck finding): the transaction writes the dominant form, the
      same deferred Rollback. ORACLE: this note; `just` ran nothing.
- [x] 2. THE SEAM AND THE PINS, RED FIRST (zone U for the hook var:
      `internal/ops/usage.go`, the one `var usageRowWritten` and its
      call sites AFTER each upsert as today's code stands, which the
      transaction task then moves inside the write; zone P for the
      pins: `internal/ops/usage_tx_test.go`). R-H3, R-H4: the hook var
      (a no-op in production) called after each project row and after
      the org row; `TestWriteUsageSnapshotsLandsABucketWhole` (two
      subtests, a fresh day and a rewrite day; the hook reads the day's
      rows on `d.Read` at every call and the test asserts the reading:
      EMPTY on the fresh day, the OLD set on the rewrite day, at every
      hook including the org row's; the NEW set after the write
      returns) and `TestWriteUsageSnapshotsRacingWritersLeaveTheLastWhole`
      (the pin creates `pa` and `pb`; writer A parked on the hook's
      FIRST call only, until B is done or 2 s pass; B started by the
      test only after A signalled that it parked, so B's own hook calls
      pass through; the day is exactly A's set `{pa: 100, pb: 0, "": 100}`
      or exactly B's set `{pa: 300, pb: 50, "": 350}`). BOTH RED on
      today's tree: the readings named in
      design R-H4 (the fresh day's `{pa: 100}` with no org row; the
      rewrite day's `{pa: 100, pb: 0, "": 7}`; the race's `{pa: 300,
      pb: 0, "": 100}`, A's zero for `pb` under B's `pa`), their logs
      kept. ORACLE: `just testf
      '^TestWriteUsageSnapshots' ./internal/ops` red with the three
      readings in the log (`$HOME/.tmp-ci/ur-logs/red.log`); the hook
      var's diff is the var and its calls, nothing else in the
      function.
      (THE DONE NOTE, 2026-12-02, the clone over `f873e8e4`, commit
      `464c71fe`). THE HOOK: `internal/ops/usage.go` +7 lines and
      nothing else (`git diff --stat`: `1 file changed, 7 insertions(+)`;
      the file's sha256 `b23478b882118c8988ad0be517259b100485065535157af9b5bcd972ceb3d069`):
      the var `usageRowWritten` with R-H3's doc comment at `:190` to
      `:193`, after `bucketDay`, and its two calls, `usageRowWritten(p)`
      at `:276` after each project row's upsert and `usageRowWritten("")`
      at `:281` after the org row's, where today's autocommitted upserts
      stand (task 3 moves them inside the write). THE PINS:
      `internal/ops/usage_tx_test.go` (new, 322 lines, sha256
      `1260e9b9b513b4cb45f89360007a2827f51a72c51b6aa60f263bcad738781cba`).
      `TestWriteUsageSnapshotsLandsABucketWhole`: two subtests over one
      temp database with `pa`, `pb`; the hook closure reads
      `SELECT project_id, blob_bytes FROM usage_snapshots WHERE
      bucket_day = ?` on `d.Read` at every call and records the reading
      with the row it followed; `assertHookRows` is the precondition
      (exactly one reading after `pa`, one after `pb`, one after `""`);
      the write is `{pa: 100, pb: 50}`, 150; the rewrite day is seeded
      with `{pa: 7}`, 7 and asserted as `{pa: 7, pb: 0, "": 7}` first;
      the NEW set is asserted after each write returned.
      `TestWriteUsageSnapshotsRacingWritersLeaveTheLastWhole`: serial;
      `pa`, `pb` created; the one hook closure parks on its FIRST call
      only (an `atomic.Bool` CompareAndSwap, never `sync.Once`, whose
      `Do` would hold B's call until A's park ended and turn today's red
      green), closes `parked` BEFORE it waits, then waits on `bDone`
      or `time.After(2 s)`; the test starts B only after `<-parked`; B's
      goroutine closes `bDone` after its write returned; each writer is
      waited 30 s and a writer that never returns fails as a deadlock;
      the assertions: B NOT done inside the bound, and the day exactly
      A's `{pa: 100, pb: 0, "": 100}` or exactly B's `{pa: 300, pb: 50,
      "": 350}`. THE BOUND CHECK is R-H4's own sentence ("B is not done
      inside the bound") made a check, so that a B finishing before A
      commits cannot hide behind A's set landing whole over it;
      recorded for the review (task 5). RED ON THE BEFORE TREE (the
      hook var present, no transaction): `just testf
      '^TestWriteUsageSnapshots' ./internal/ops` rc=1,
      `$HOME/.tmp-ci/ur-logs/red.log`, the three readings of R-H4:
      `fresh day: the reading after the pa row = {pa: 100}, want EMPTY`
      (then `{pa: 100, pb: 50}` after `pb`, `{pa: 100, pb: 50, "": 150}`
      after the org row);
      `rewrite day: the reading after the pa row = {pa: 100, pb: 0, "": 7}, want the OLD set {pa: 7, pb: 0, "": 7}`
      (then `{pa: 100, pb: 50, "": 7}`, then the new set);
      `the park: B done inside A's 2s bound = true` and
      `the day after both writers returned = {pa: 300, pb: 0, "": 100}, want exactly A's set {pa: 100, pb: 0, "": 100} or exactly B's set {pa: 300, pb: 50, "": 350}`.
      STABLE: `just testf '^TestWriteUsageSnapshots' './internal/ops -count=3'`
      rc=1, 3 of 3 red on both pins with the same reading,
      `$HOME/.tmp-ci/ur-logs/red-count3.log`. gofmt and `go vet` clean
      on both files. ZONES: U (`usage.go`) and P (`usage_tx_test.go`)
      alone; nothing outside.
- [x] 3. THE TRANSACTION (zone U: `internal/ops/usage.go`,
      `WriteUsageSnapshots` and its doc comment). R-H1: `BeginTx` on
      the Write pool after the probes, the upserts through the `*sql.Tx`
      (the same portable statement, `d.Rebind` as before), the
      deferred `Rollback`, the org-total row LAST inside the
      transaction, `Commit` as the function's last statement; the hook
      calls stay after each row, now inside the write; the doc comment
      says the bucket lands whole and the day's previous set stands on
      a failure. R-H6: no caller changes. ORACLE: `just testf
      '^TestWriteUsageSnapshots' ./internal/ops` GREEN (both pins),
      `-count=3` on the two pins; the package's suites green: `just
      testf '^Test(LatestUsage|Usage|Recompute|AnalyticsRollup|Quota|UsageRefresh|WriteUsage)'
      ./internal/ops`; `just testf '^TestOrgsUsageViewOrgBound'
      ./internal/server` green (the instance-plane pin keeps its
      meaning); THE NAMED MUTANTS, each red where R-H4 says and
      restored byte-identical after (a pathspec'd checkout of the one
      committed file, the sha256 in the note): M1 the transaction
      removed (both pins red), M2 the org row outside after `Commit`
      (the read-between pin red at the org row's reading), M3 `Commit`
      before the last project row (the read-between pin red at that
      row's reading), M4 the hook not called for the org row (the pin
      fails its own precondition). THE BUDGET: the maintenance pass
      stays under its 2 s law at the owner shape (`TestUsageSpecimenBudgets`
      if the specimen env is set; else the note says it was not run and
      the budget's reading is owed to the next specimen run). `just
      check` is the master's, after the review.
      (THE DONE NOTE, 2026-12-02, the clone over `9cbc1c9c`, commit
      `6119075a`; the committed `internal/ops/usage.go` sha256
      `c1d27532fb1331755589d917bec5c6b6312cb49a0eaff738115e307a9abcef42`,
      the sha every mutant's restore was checked against). THE
      TRANSACTION: the diff of `usage.go` (`464c71fe..6119075a`: `28
      +++---`, the file and nothing else outside this change's
      directory) is the function and its doc comment: `BeginTx` on
      `d.Write` at `:266` AFTER the probes (the last, `PinnedUsageAll`,
      at `:260`), its error wrapped `usage: snapshot begin <day>`; the
      deferred Rollback at `:270` in the repo's dominant form (`defer
      func() { _ = tx.Rollback() }()`, a no-op after Commit); the upsert
      closure through `tx.ExecContext` (`:275`) with the statement and
      its nine arguments UNCHANGED (the diff's one changed line inside
      the closure: `d.Write.` to `tx.`); the hook after each project
      row (`:296`) inside the write; the org-total row LAST inside the
      transaction (`:300` to `:302`, its hook at `:303`); `return
      tx.Commit()` the function's last statement (`:304`). The doc
      comment (`:203` to `:214`) says the bucket lands whole, a read
      never finds the day with project rows and no org row, the last
      racing writer's bucket stands whole, a failed write leaves the
      day's previous set whole, and no caller may hold a write
      transaction around the call. R-H6: no caller changed. GREEN: `just
      testf '^TestWriteUsageSnapshots' ./internal/ops` rc=0 `ok ...
      21.673s` (`$HOME/.tmp-ci/ur-logs/green.log`); `-count=3` rc=0 `ok
      ... 74.326s` (`green-count3.log`); with `-v` (`green-v.log`): `---
      PASS: TestWriteUsageSnapshotsLandsABucketWhole`, `--- PASS:
      TestWriteUsageSnapshotsRacingWritersLeaveTheLastWhole`, `the park:
      B done inside A's 2s bound = false`, `the day after both writers
      returned = {pa: 300, pb: 50, "": 350}` (B's set, the last writer
      whole, R-H4's predicted reading). THE PACKAGE'S SUITES: `just
      testf
      '^Test(LatestUsage|Usage|Recompute|AnalyticsRollup|Quota|UsageRefresh|WriteUsage)'
      ./internal/ops` rc=0 `ok ... 377.791s` (`suites.log`); THE
      INSTANCE-PLANE PIN: `just testf '^TestOrgsUsageViewOrgBound'
      ./internal/server` rc=0 `ok ... 25.316s` (`server-pin.log`); THE
      WHOLE PACKAGE: `just testf '.' './internal/ops' 40m`: rc=0 `ok ... 1513.888s` (25 min under race on a
      box at load 17; `full-ops.log`).
      THE MUTANTS (`$HOME/.tmp-ci/ur-logs/mutants.sh`: each applied to
      the committed file, run through `just testf
      '^TestWriteUsageSnapshots' ./internal/ops`, restored by `git
      checkout -- internal/ops/usage.go` and verified sha256
      `c1d27532…` byte-identical; the diffs `M1.diff` to `M4.diff`, the
      run `mutants-run.log`):
      M1, the transaction removed (`M1.log`, rc=1): BOTH pins red, the
      read-between at both subtests' first reading (`fresh day: the
      reading after the pa row = {pa: 100}, want EMPTY`; `rewrite day:
      the reading after the pa row = {pa: 100, pb: 0, "": 7}, want the
      OLD set {pa: 7, pb: 0, "": 7}`) and the racing pin (`B done inside
      A's 2s bound = true`; `the day after both writers returned = {pa:
      300, pb: 0, "": 100}`);
      M2, the org row outside after Commit (`M2.log`, rc=1): the
      read-between pin red at the org row's reading on BOTH days
      (`fresh day: the reading after the org-total row = {pa: 100, pb:
      50, "": 150}, want EMPTY`; `rewrite day: the reading after the
      org-total row = {pa: 100, pb: 50, "": 150}, want the OLD set {pa:
      7, pb: 0, "": 7}`), the project rows' readings green; the racing
      pin green under M2 (B waits for A's commit and writes its whole
      set over it; R-H4 names the read-between pin for M2);
      M3, Commit before the last project row (`M3.log`, rc=1): the
      read-between pin red at the LAST project row's reading (fresh:
      `the reading after the pb row = {pa: 100, pb: 50}, want EMPTY`,
      pa's reading green; rewrite: `the reading after the pb row = {pa:
      100, pb: 50, "": 7}, want the OLD set {pa: 7, pb: 0, "": 7}`),
      and at the org row's;
      M4, the hook not called for the org row (`M4.log`, rc=1): the
      read-between pin fails its own precondition on both days (`the
      hook fired after the rows "pa" "pb", want exactly "pa" "pb" ""`),
      no reading asserted; the racing pin green.
      THE BUDGET: `TESTORAMA_USAGE_SPECIMEN` is not set, so
      `TestUsageSpecimenBudgets` skipped in the suite runs; the budget's
      reading is owed to the next specimen run (design 4). THE GATES
      (on the committed tree `6119075a`): `just build` rc=0
      (`build.log`), `just vet` rc=0 (`vet.log`), gofmt clean on both
      files, `just lint` through the scratch baseline
      `$HOME/.tmp-ci/ur-logs/lint-baseline.txt` (written by
      `scripts/lint-baseline.sh write` on this tree: `1618 findings in
      161 keys`, the committed list's very numbers, the header's sha the
      only difference) rc=0 `lint-baseline: green: 1618 findings in 161
      keys, none above the baseline` (`lint.log`, `lint-write.log`;
      `internal/ops`' per-linter counts unchanged, no finding in the
      new file: `lint-ops-before.log`, `lint-ops-after.log`), the
      vocabulary gate `scripts/check-vocabulary.sh` rc=0 `vocab: OK —
      3035 files walked` (`vocab.log`), `npx --no-install openspec
      validate fix-usage-rollup-transaction --strict` valid. ZONES: U
      (`usage.go`) and P (`usage_tx_test.go`) alone; nothing outside.
- [x] 4. THE DOCS READING (zone D: none expected). `docs-site/docs/
      self-hosting/database-storage.md` carries the lag policy; a
      sentence on the write's atomicity is added ONLY if the page
      describes how a bucket is written (read first; none is
      expected); otherwise the DONE note says so and no file is edited.
      ORACLE: the note names the page or the absence.
      (THE DONE NOTE, 2026-12-02): the page read whole (160 lines).
      The lag policy is "### Freshness: the usage rollup and the as-of
      stamp" (`:141` to `:160`): the rollup is the per-project, per-day
      snapshot series, rewritten by the hourly quota and
      analytics-rollup jobs, the as-of stamp the contract, Refresh
      recomputing on demand, a fresh install answering live until the
      first pass. NOTHING on the page describes how a bucket is written:
      no row, no org-total row, no write transaction, no write's shape
      (the page's only "transaction" is the SQLite single writer at
      `:39`, the storage page's own subject). The sentence is not
      added; no file is edited (zone D: empty). ORACLE: this note names
      the absence.
- [x] 5. THE CODE REVIEW (sonnet, `review-medium`, fresh context,
      against the diff of tasks 2 to 4 and this spec). It reads: the
      transaction's scope (the probes before `BeginTx`, the upserts
      through the tx, the org row last inside, `Commit` last, the
      deferred `Rollback`), that the statement and its arguments are
      unchanged, that no caller changed, that the hook is a no-op in
      production and called once per row inside the write, the racing
      pin's interleaving (the park is the hook's FIRST call only and B
      is started after A signalled that it parked, so B never parks;
      A's 2 s bound is what frees the Write connection B's `BeginTx`
      waits for, so the fixed tree cannot deadlock the pin), the caller
      precondition (no caller holds a write transaction around the
      writer, R-H1) and the upsert order that is the Postgres deadlock
      guard (the projects by id, the org row last, R-H5), the
      read-between pin's
      readings (one per project row and one for the org row, asserted
      so M4 cannot pass), that the pins are serial with their reason,
      the four mutants' reds with their logs, and the zones (no file
      outside U and P, D if task 4 found a page). Fix-first verdicts
      DONE (2026-12-02; the record
      `_work/briefs/code-review-usage-rollup-transaction.round1.md`):
      APPROVED, no fix-first item. The pins GREEN at count=3 (`ok ...
      49.423s`), RED on the before tree three times with the lane's ten
      lines each time, the four mutants re-planted red with their
      readings; the scope, the rollback's form, the four callers' reach
      and the deadlock guard read in the code; the racing pin's added
      check RULED sound, deterministic (the Write pool is one
      connection) and KEPT; the fresh-cache lint: every `internal/ops`
      key at the baseline, the three red keys (`internal/server` and
      `internal/triage` contextcheck, `internal/ingest` gosec) not this
      change's.
            get a fix round, then a short re-read. ORACLE: the review record
      and, if fixes, the re-read's note.
- [x] 6. THE MASTER LANDS (zone: strict pathspec, the files of tasks 2
      to 4 and this change's directory, nothing else). `just check` on
      the working tree; commit; the committed tree re-checked (the
      pipeline's check, commit, review, check, commit); the change
      archived, its MODIFIED requirement folded into `storage`; THE
      LEDGER: `fix-usage-view-instance-plane` design 10 item 3's
      BLOCKED question closes with this commit (the owner's "Yes" and
      the landing's hash beside it). The DONE note carries: the pins'
      reds on today's tree and greens after, the four mutants' reds,
      DONE (2026-12-02): the two files applied by pathspec from
      `$HOME/.tmp-ci/urt-clone` at aac923f1 (353 insertions, 2
      deletions), `^TestWriteUsageSnapshots` `ok ... 33.752s`, gofmt
      empty; the baseline needs no line (no key moved: the master's
      fresh reading at the landing confirms it); the archive in the
      consecutive commit.
            the budget reading or its deferral. ORACLE: the committed tree
      green, the DONE note, `npx --no-install openspec validate
      fix-usage-rollup-transaction --strict` valid until the archive,
      `openspec archive` clean.
