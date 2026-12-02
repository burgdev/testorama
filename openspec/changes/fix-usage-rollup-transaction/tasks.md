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

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD. The review rules on design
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
      ORACLE: the review record; `npx --no-install openspec validate
      fix-usage-rollup-transaction --strict` ends `Change
      'fix-usage-rollup-transaction' is valid`.
- [ ] 1. THE RE-READ (zone: none, a reading; design 1). Every line
      reference of design 1 against the tree at the lane's head: the
      writer's probes on the Read pool and the upsert's line numbers
      (`usage.go:197` to `:274`), the four callers and their laws, the
      pools' shape (`db.go:155` to `:190`), the existing tests. A drift
      is recorded in the DONE note with the new line; a drift that
      changes a RULING comes back as a question, never an edit of the
      spec. ORACLE: the note carries the readings; `just` runs nothing
      in this task.
- [ ] 2. THE SEAM AND THE PINS, RED FIRST (zone U for the hook var:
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
- [ ] 3. THE TRANSACTION (zone U: `internal/ops/usage.go`,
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
- [ ] 4. THE DOCS READING (zone D: none expected). `docs-site/docs/
      self-hosting/database-storage.md` carries the lag policy; a
      sentence on the write's atomicity is added ONLY if the page
      describes how a bucket is written (read first; none is
      expected); otherwise the DONE note says so and no file is edited.
      ORACLE: the note names the page or the absence.
- [ ] 5. THE CODE REVIEW (sonnet, `review-medium`, fresh context,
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
      get a fix round, then a short re-read. ORACLE: the review record
      and, if fixes, the re-read's note.
- [ ] 6. THE MASTER LANDS (zone: strict pathspec, the files of tasks 2
      to 4 and this change's directory, nothing else). `just check` on
      the working tree; commit; the committed tree re-checked (the
      pipeline's check, commit, review, check, commit); the change
      archived, its MODIFIED requirement folded into `storage`; THE
      LEDGER: `fix-usage-view-instance-plane` design 10 item 3's
      BLOCKED question closes with this commit (the owner's "Yes" and
      the landing's hash beside it). The DONE note carries: the pins'
      reds on today's tree and greens after, the four mutants' reds,
      the budget reading or its deferral. ORACLE: the committed tree
      green, the DONE note, `npx --no-install openspec validate
      fix-usage-rollup-transaction --strict` valid until the archive,
      `openspec archive` clean.
