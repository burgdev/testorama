# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". The spec exists and is reviewed (opus)
BEFORE implementation; a fresh-context code review follows the last
implementation task (sonnet: a focused Go fix, review-medium); fix-first
verdicts get a fix round; implementers never commit; the master lands by
strict pathspec and re-checks the committed tree. THIS SPEC WAS DRAFTED
ON SONNET AS A FALLBACK: the implementation model (GLM) is rate-limited
until 17:30, so task 0, an OPUS SPEC REVIEW OF RECORD, is owed and
MUST run before any implementation task starts. Every task names its
ZONE (design section 7) and its ORACLE (design section 6). Commands go
through `just` (`just check`, `just testf <Focus> <pkg>`); raw
`go test` is forbidden in lanes. A reading is RECORDED, never asserted:
its logs land under `$HOME/.tmp-ci/` with this change's prefix `fu-`,
and the first line of every evidence log carries the load. The heavy
race batteries take their slot (the slot rule). Vocabulary law:
testrun and testcase.

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD (zone: none, a review). The
      review rules on design 2 (the two outcomes), design 3 (the
      candidates and the three reading steps), design 4 (the law, the
      rejected live aggregation, the owner's-question ruling) and the
      ADDED requirement in `specs/storage/spec.md`. ORACLE: the review
      record; `npx --no-install openspec validate
      fix-usage-view-instance-plane --strict` ends `Change
      'fix-usage-view-instance-plane' is valid`. The reviewer confirms
      the archived law as quoted (`openspec/specs/storage/spec.md:434`
      and the archive's task 1.4) and the line citations of design 1.
      ROUND 1 (opus, fresh, 2026-11-30; the record is
      `_work/briefs/spec-review-usage-view-opus.round1.md`): FIX-FIRST
      on six items, folded on the sonnet FALLBACK (GLM's rate limit):
      (1) the red-first pin under (X) is the new test against named
      product mutants, and under (Y) against HEAD plus the test file
      (design 6 O2); (2) the completeness wording is struck and the
      short-lived gap named in C1, the one-transaction question carried
      BLOCKED to the owner (design 10, item 3), the master's ruling (a);
      (3) the spec delta is narrowed to the test's obligation and points
      to the archived requirement for the law, the union as `SUM(size)`
      over live `blobs` rows; (4) the boot slots are +5 / +15 / +25
      (`milestone-pull`) / +35 s (`quota`); (5) the registry-started
      answer and C4's closure are stated in design 1 and 3, with the
      step-2 prediction (the observed value is 0); (6) the stale
      overwrite window is named in design 9, the test asserts on the
      refresh response and on the read after it, and the scenario is
      softened, the master's ruling. The re-review (opus, fresh) is OWED
      on the logic items (1, 2, 3, 6) before task 1 starts.
      (THE RE-REVIEW, opus, fresh, 2026-11-30: item 1 RIGHT; items 2,
      3 and 6 each one text defect, folded by the master in the
      reviewer's own words: design 10 item 3 now quotes round 1
      verbatim and introduces the owner's question as the master's
      wording, with the ledger line added under `TWO REAL REDS` and
      the gap called SHORT-LIVED (C1); the delta's requirement now
      binds only a test that asserts the figures EQUAL the ledger, with
      `as_of` not earlier than the wall-clock time taken immediately
      before the refresh (never later than: millisecond equality), in
      the delta, design 4 and task 3; design 9's mechanism corrected:
      a stale overwrite is a RED never a silent pass, its `created_at`
      the pass's own `now`, earlier than the refresh's; the wall-clock
      `as_of` catches it only when the pass's writes all land after the
      refresh, the `blob_bytes` assertion in every interleaving (the
      third confirmation's one sentence, folded by the master). Validate
      valid. (THE THIRD CONFIRMATION, opus, fresh, 2026-11-30: (a) and
      (b) closed, (c) that one sentence; nothing else. THE SPEC'S DEBT
      IS CLOSED on the reviewer's words.)
- [x] 1. THE READING (zone Z1: clones and logs only, no file of the
      tree edited). Three steps, design 3: (1) the bisect from
      `3cc630dc` to the tip, `just testf TestOrgsUsageViewOrgBound
      ./internal/server` alone under race in a committed-tree clone,
      3 runs per probe (`just testf` forces `-count=1`, so the repeat
      rides the package argument, `'./internal/server -count=3'`, or
      three separate runs), the box quiet and the load named; (2) the
      state at the failing read, by temporary instrumentation in a
      discarded clone: the bucket days, the `project_id` rows with
      `created_at`, the registry's started state and the boot-pass
      timestamps, against the PREDICTION of design 3 (the observed
      `blob_bytes` is 0, not the bundle's comment-attachment bytes);
      (3) the forced recompute: the refresh verb after the seeds, its
      `blob_bytes` against the ledger. The sweep env starts the registry
      (design 1: no `Roles`, `RunsJobs("")` true), which the reading
      confirms. Under (X) this task also records the REPRODUCTION of the
      race: the OLD leg beside a bucket forced before the seeds fails
      (design 6 O2). ORACLE: the logs
      `$HOME/.tmp-ci/fu-bisect.log`, `fu-state.log`, `fu-recompute.log`;
      the task's note names the commit or the timing boundary, the
      outcome (X) or (Y) of design 2, and the candidate (C1 to C4, or a
      named fifth) the reading decided. NO CAUSE IS WRITTEN INTO ANY
      LATER TASK BEFORE THIS NOTE EXISTS. (THE READING, 2026-11-30,
      17:33 to 18:26; the logs under `$HOME/.tmp-ci/`, each with the
      load on its first line; the box SHARED, a sibling lane's web
      battery from about 17:45, load 1.1 to 28. STEP 1, THE BISECT
      (`fu-bisect.log`; one `fu-probe-<sha>.log` per probe): `git
      bisect run` over `66c0979e` (`3cc630dc^`) to `3eebee9f` (763
      commits, linear), each probe `just testf TestOrgsUsageViewOrgBound
      './internal/server -count=3'` alone under race in a committed-tree
      clone (`-v` added to the package argument for the PASS tally:
      output only). `66c0979e` GREEN 3 of 3; `3cc630dc` RED 3 of 3 and
      every one of the 8 midpoints RED 3 of 3; git bisect's verdict:
      `3cc630dc` is the first bad commit, the commit that introduced the
      rollup read path. NO LATER COMMIT MOVED THE OUTCOME: the observed
      figure is 0 or 9 at every red, never 5009, and varies WITHIN one
      commit (`1828cb1f`, `ed3ed498`, `e5ae9789`, `c87e1057` answer 0 and
      9 inside one probe), the timing boundary the candidate expected,
      at every commit since `3cc630dc`. STEP 2, THE STATE AT THE FAILING
      READ (`fu-state.log`; the discarded clone `fu-state-clone` at the
      tip plus `fu_state_probe_test.go` and marks in the leg, never
      committed; six runs, load 2 to 21): the registry IS started
      (`Roles=""`, `RunsJobs` true, the "job registry started" line in
      every run); a bucket EXISTS at `:908`, `bucket_day` today, WITH
      its `''` org row (C1 no: the row is written, under `''`), the
      right day (C2 no), written by a boot pass BEFORE the seeds:
      `analytics-rollup` at +5 s (its `jobs.last_run_at` is registry
      start + 5 s to the millisecond), 10 to 14 s before the seeds land
      on the quiet box; under load (an 84 to 192 s boot) `quota` at
      +35 s overwrote it, also before the seeds. The figure is the
      ledger's union at that pass: 9 when the bundle's 9-byte blob
      (`blobs.stored_at`) had landed before the pass's read (38 ms and
      128 ms before it in two runs), 0 when it landed after (1.2 s and
      2.1 s after). THE PREDICTION IS WRONG ON THE QUIET BOX, AND SAID
      SO: the observed value there is 9 (the tip probe, 3 of 3), 0 under
      load; both date the bucket before the seeds. THE CANDIDATE IS C3.
      THE REPRODUCTION under (X) (`fu-state.log`,
      `TestFuReproOldLegForcedEarlyBucket`): the OLD leg beside a bucket
      forced before the seeds (the refresh verb before the two blob
      inserts) is RED 3 of 3 at the old line, "operator blob_bytes = 9,
      want the ledger union 5009", the production red itself. STEP 3,
      THE FORCED RECOMPUTE (`fu-recompute.log`, `TestFuForcedRecompute`,
      3 runs, load 5 to 22): the refresh verb after the seeds answers
      `blob_bytes` 5009 = the ledger union read after it, `org_id`
      null, `as_of` its own stamp (the dump: the org row at 0 before,
      5009 after, `created_at` the refresh's); the read after it 5009:
      EQUAL 3 of 3. OUTCOME (X): the product stands, the test is the
      stale spec. No boot pass straddled the refresh in any run (every
      pass ENDED before the seeds or began after the test), so the
      isolation of design 5 is NOT a task-3 addition; the stale
      overwrite window of design 9 stays named, not closed.)
- [x] 2. THE FIX, in the zone the reading names (Z2 the server usage
      read, OR Z3 the rollup writer and the refresher, OR neither under
      (X): then this task is empty and its note says "(X): the product
      stands, the fix is task 3"; Z5 the docs only if a stated behavior
      changes). The fix restores the law of design 4, never a live
      aggregation at open. If the repair needs a change to the rollup's
      contract, the task comes back BLOCKED with the owner's question
      carried verbatim (design 10, item 2), never dropped. ORACLE:
      `just testf TestOrgsUsageViewOrgBound ./internal/server` green
      alone under race, 3 of 3, in a committed-tree clone
      (`fu-fix-green.log`), and the neighbors of design 6 O3 green.
      ((X): the product stands, the fix is task 3. The reading's step 3
      (`fu-recompute.log`) is the oracle met: EQUAL 3 of 3, no zone of
      Z2, Z3 or Z5 touched, no file changed here.)
- [x] 3. THE TEST PIN, red first (zone Z4: the leg of
      `internal/server/it_orgs_tenancy_test.go` at `:899` to `:931`, and
      an `internal/ops` unit test file only under (Y)). The
      instance-plane leg forces the rollup state: the refresh verb after
      the seeds, then asserts on the refresh verb's OWN response and on
      the read after it: `org_id` null, `as_of` not earlier than the
      wall-clock time taken immediately before the refresh, and
      `blob_bytes` equal to the ledger union read AFTER the refresh;
      the lag leg (the ledger moves after the refresh, the view does
      not) is optional and cheap. The RED (design 6 O2): under (X),
      task 2 is empty and the tip is the pre-fix tree, so the new test
      runs against two named PRODUCT MUTANTS of it in a clone, (a) the
      refresh verb without its recompute (`routes_storage.go:190`
      removed), (b) the org-total row never written (`usage.go:272`
      removed), each red; under (Y), the new test against the committed
      HEAD (HEAD plus the task-3 test file only). ORACLE: the red and
      the green, alone under race, 3 of 3 each (`fu-pin-red.log`,
      `fu-pin-green.log`), the first line of each carrying the load; the
      two scenarios of the spec delta each map to an assertion; the
      stale overwrite window of design 9 is named in the task's note.
      (THE PIN, 2026-11-30, 18:28 to 18:38; the clone `fu-clone` at
      `909dca2d` (a clone-local commit, not in the repository; its test
      file is byte-identical to `1a5ecb37`, the tree the green and the
      red ran on); the logs under `$HOME/.tmp-ci/`, the load on each
      first line, the box shared, load 2 to 11.) THE LEG
      (`internal/server/it_orgs_tenancy_test.go:899` to `:958`): after
      the two blob seeds the leg takes the wall clock (`before`,
      `:915`), calls the refresh verb as the operator, reads the
      ledger's union AFTER it, and asserts through one closure
      (`:925` to `:941`) on the verb's OWN response (`:942`) and on the
      read after it (`:948`): `org_id` null, `as_of` not earlier than
      `before`, `blob_bytes` equal to the ledger union. THE TWO
      SCENARIOS, each mapped: "The test forces the rollup state" is
      the closure's three assertions on the refresh response and on the
      read after it; "The test does not race the boot passes" is the
      refresh itself (`:916` to `:919`), which makes every later figure
      the refresh's own pass whatever a boot pass wrote before the
      seeds (the reading's step 2: `analytics-rollup` at +5 s writes a
      0 or a 9 ten to fourteen seconds before the seeds). THE RED
      (`fu-pin-red.log`), each mutant a committed clone = the pin's
      tree plus ONE product line: (a) `fu-mut-a`, the `RecomputeUsageRollup`
      call at `routes_storage.go:190` to `:193` removed: RED 3 of 3 at
      `:942`, "operator usage refresh as_of = 1796059874206, want not
      earlier than 1796059885268" (the verb answered the boot pass's
      bucket, its stamp eleven seconds before the wall clock; the
      `as_of` assertion catches it, as design 6 O2 names); (b)
      `fu-mut-b`, the `upsert("", ...)` at `usage.go:272` removed: RED
      3 of 3 at `:942`, "operator usage refresh blob_bytes = 0, want
      the ledger union 5009" (the project rows carried the refresh's
      stamp, so `as_of` passed and the `blob_bytes` assertion caught
      it). THE GREEN (`fu-pin-green.log`): the committed tree `1a5ecb37`
      (the tip plus this test file and this change's notes), GREEN 3
      of 3, 21 to 25 s. THE NEIGHBORS (`fu-neighbors.log`, design 6
      O3): `just testf TestUsage ./internal/server` 5 of 5 green
      (`TestUsageViewReadsRollupNotLedger`, `TestUsageViewLiveFallbackWhenNoRollup`,
      `TestUsageRefreshAuthBoundary`, `TestUsageAPITrendFromSnapshots`,
      `TestUsageAPIAdminBoundaryAndAudit`); `just testf Usage
      ./internal/ops` 16 passed, 1 skipped (`TestUsageSpecimenBudgets`,
      the owner-specimen instrument, skips without
      `TESTORAMA_USAGE_SPECIMEN`). `-v` rides the package argument
      beside `-count=3` in every probe: output only, so a green run
      shows its three PASS lines. THE STALE OVERWRITE WINDOW (design
      9), NAMED AND NOT CLOSED: a boot pass that reads the ledger
      (`usage.go:433`) before the seeds and lands its org-row upsert
      (`usage.go:272`) after the refresh overwrites the refreshed row
      with its pre-seed figure; its effect is a RED at `:942` or `:948`
      (`blob_bytes` 0 or 9 against 5009), never a silent pass, and
      `as_of` catches it only when the pass's writes all land after the
      refresh. The reading's six runs showed NO pass straddling the
      refresh (each ended before the seeds or began after the test:
      `analytics-rollup`'s pass is 16 to 44 ms long at +5 s; a `quota`
      boot pass at +35 s on a slow boot is the same shape: its ledger
      read and org-row write sit at the pass's tail), so the isolation of design 5 (no registry in
      the env) is NOT added; the window stays a named residual. THE LAG
      LEG (optional) is NOT added, a decision for review: a ledger move
      after the refresh asserts that NO pass wrote between the move and
      the read, which re-couples the leg to the boot slots it just
      left; the archived law's own pin holds it (`TestUsageViewReadsRollupNotLedger`).
      Zone Z4 only: no product file, no `internal/ops` test file (none
      under (X)).)
- [x] 4. THE CODE REVIEW (zone: none, a review): a fresh-context sonnet
      review (review-medium: a focused Go fix) of the diff of tasks 2
      and 3 against this spec. ORACLE: the review record; a fix-first
      verdict gets a fix round and a short re-review of the fold.
      (APPROVED, sonnet, fresh, 2026-11-30 (b5e7f72d; the record
      `_work/briefs/code-review-usage-view.round1.md`): the pin sound,
      the outcome (X, C3) holding against the logs; in the reviewer's
      own clone the green 3 of 3, mutant (a) red 3 of 3 at `:942` on
      as_of, mutant (b) red 3 of 3 at `:942` on blob_bytes, the
      neighbours green with the ops suite's one SKIP named; the pin's
      shape matched to the delta line by line. THREE TEXT ITEMS, folded
      by the master: the clone-local commit named as such; the ops
      neighbour count 16 passed and 1 skipped; the `quota` boot pass
      named in the window. The lane's three decisions for review ruled
      sound: the lag leg not added, the isolation not added, -v in the
      package argument.)
- [x] 5. THE MASTER LANDS BY STRICT PATHSPEC (zone: the files of tasks 2
      and 3 and this change's directory, nothing else). `just check`
      green on the committed tree, the vocabulary gate (the word that
      means "to start" with l-a-u-n-c-h absent) at 0, `npx --no-install
      openspec validate fix-usage-view-instance-plane --strict` valid;
      the ledger's `TWO REAL REDS` paragraph gets one line naming the
      change landed and the reading's outcome. ORACLE: the commit's
      file list equals the zones' union; the committed tree re-checked.
      (LANDED 2026-11-30 at `14241fb0`: the two files by strict pathspec,
      the zone Z4 test and this directory; the master's verification on
      the worktree before the commit: the pin green once under race
      through `just testf` (ok, 35 s), the vocabulary gate at 0 on the
      added lines, validate valid. The lane gate `just check` on a
      committed-tree clone runs after the landing, its result in the
      ledger. THE CHANGE'S RECORD: the test was the stale spec (its
      instance-plane leg predates the rollup), the product stands; the
      one-transaction question stays BLOCKED for the owner, design 10
      item 3.)
