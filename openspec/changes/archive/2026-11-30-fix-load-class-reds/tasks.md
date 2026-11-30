# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review follows the
last implementation task (sonnet, by mutation, the review tier the
advice names); fix-first verdicts get a fix round. Implementers never
commit; the master lands by strict pathspec and re-checks the committed
tree. Commands go through `just`. Every task names its ZONE (design 7)
and its ORACLE. A BEFORE red is recorded, never asserted: its log lands
under `$TMPDIR` with this change's prefix (`flc-`), never a bare `/tmp`
name. No product file is edited; every mutant is a scratch copy. The
evidence run of every fix is the battery's load class (design 6): the
lane gate's race battery on this box, or its reproduction: the
package's `-race -run <the named test> -count=20` run beside the heavy
manifest's six packages' `-race` runs (each a `-run` of one cheap
test), inside a `race_slots` take or inside the gate's own battery,
their pids recorded.

- [x] 0. THE OPUS SPEC REVIEW: the four rulings (the two shape (a)
      clocks, the lease law's deterministic drive, Q15's build) against
      the advice's Q14 step 2 and Q15, the laws L1 to L4 and R6, and
      the owner's delegation carried verbatim in the proposal; its
      verdict folded into design.md. Review tier of the code review:
      sonnet. ORACLE: the review record; `npx --no-install openspec
      validate fix-load-class-reds --strict` passes. (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota ran out at about 10:30, so the GLM fallback reviewer took the brief; FIX-FIRST, five items, folded in one round; a fresh fallback re-review APPROVED every item folded with its meaning intact. THE OPUS CONFIRMATION IS OWED on the record once the quota returns, 23:00 Europe/Zurich, against the same briefs: _work/briefs/spec-review-gates-2.md and spec-rereview-gates-2.md.)

      (THE OPUS REVIEW OF RECORD, 2026-11-29, after the quota returned:
      the fallback's approval CONFIRMED in substance (the every-loop
      mutant with the batch-bound line first; the grandfather clause
      naming the three race bars; the reproduction with the six heavy
      packages, a race_slots take and pids; the search mutant a product
      edit; HEAD re-dated and the sibling widened; the LINT_BASELINE
      line); the quiet preconditions R6 confirmed (cpuBusy reads
      /proc/stat over a 200 ms window); the code review's ruled
      deviations (60 s, 10 s, the comment fix) accepted, their text not
      yet in the design. FIX-FIRST on five items, all text, folded by
      the master: the isolation test's figures as built (the job budget
      twice the wall, the batch bound 10 s); the lost always-on proof of
      the reference script's 28 patterns said where the design said
      nothing is weakened; "from this change on" given its referent; the
      precedent's line; the ledger entry read answered. The reviewer
      found two drifts in the master's brief (the brief's number, and the
      isolation test grouped under corpusLimits where it has its own
      Limits) and read the truth from the files. Counts: 4 requirements,
      17 scenarios, two deltas, 7 tasks, 6 ticked. A FRESH RE-REVIEW OF
      THE FOLD is owed.)

      (THE RE-REVIEW, 2026-11-29, opus, fresh: every item read in place
      except two: the ledger's RESOLVED line stood six times, the fold's
      ledger step repeating itself on each re-run of the script (one
      copy now, by construction); and one live passage of the design
      kept the old batch bound with lines that moved (now 10 s at
      `engine_test.go:348` to `:350`, the spinner at `:332`). The block
      whole, the counts, the copy laws, validate. A FOURTH SHORT
      RE-REVIEW of the three fixes is owed.)

      (THE FOURTH CONFIRMATION, 2026-11-29, opus, fresh: the three fixes
      right; one parenthesis missing in each of the two records, the
      same slip as before, restored now; nothing else a lane would trip
      on. THE SPEC'S DEBT IS CLOSED on the reviewer's own words.)
- [x] 1. THE GOLDEN'S CLOCKS, AND ITS SIBLING'S (zone E1,
      `internal/script/engine_test.go`, `TestEngineMatchesSpikeGojaGolden`
      and `TestShuffledSecondPassAgrees`): the per-result wall and the
      match timeout set wide beside the job budget (`soakLimits()`'s
      figures or wider, measured), each with its L3 comment (the
      sweep's quiet time on this box, the battery's 29.33 s for the
      whole test, the multiple, and that the clock proves nothing: the
      oracle is the keys; for the sibling, the two passes' agreement,
      with its own battery time recorded by the lane, none being in the
      gate's log). The four assertions unchanged; the sibling's
      agreement and `#1` assertions unchanged. READING:
      before, `engine_test.go:141` and `:146` under the battery (the
      gate's log, `ats-gates-check.log` at `1974fc75`; reproduced
      where the lane can); after, 1,000 keys with no breach, twenty of
      twenty under the load class. ORACLE (law L4): the PRODUCT mutant
      (a scratch edit to the engine that alters one result's key bytes;
      the lane names its edit) fails with `N of 1000 keys differ`,
      recorded; the wall back at its default reads the before red under
      the load class (recorded, or the gate's line cited); the SIBLING's
      PRODUCT mutant (a scratch edit letting state survive a result,
      one runtime reused across results) fails its stateful leg with
      `state survived a result`, recorded, and the sibling's note says
      it has NO before red (not red in the gate's log; widened by the
      law's sentence); the Tier 1
      after-run's green named (`ats-saturated-after2.log`); the package
      green at `just testf` and in `just check`'s battery line.

- [x] 2. THE ISOLATION TEST'S WALL (zone E1, the same file,
      `TestOneSlowResultIsolation`): `Limits{Steps: 50000, ResultWall:
      30 * time.Second, JobBudget: 60 * time.Second}` (the step budget
      is the oracle and stays; the job budget twice the wall: the slot's
      deadline is taken at the batch's entry and the wall is armed per
      result, so at an equal 30 s the every-loop mutant read
      `slot_deadline`, the lane's reading of 2026-11-29), the batch's
      two-second runaway guard kept with its margin stated or widened
      with the same comment (widened to 10 s: at 2 s the battery's 1.52 s
      left 1.3x), by
      a recorded reading (quiet and under the load class). The
      assertions unchanged: the batch bound, the stats (499 keys, one
      breach, no script error, no missing key), `got[250]` a
      `step_budget` breach, no healthy result failed. READING: before,
      `engine_test.go:282 want breach step_budget, got result_wall`
      under the battery (the gate's log); after, the `step_budget`
      breach, twenty of twenty under the load class. ORACLE (law L4):
      the UNCOUNTED-LOOP mutant (the step statement dropped from every
      loop body, the case at `instrument.go:194`, in a scratch copy;
      the test unmodified) fails first at the batch bound with `the
      batch took 30.0xs: the spinner sank it`, and with that bound
      lifted in the same copy reads the before red's own line `want
      breach step_budget, got result_wall`; recorded; the
      STOP-AT-THE-FIRST-BREACH mutant (a scratch edit making
      `KeyBatch` return at the first error) fails the stats line; both
      recorded; the package green in `just check`'s battery line.

- [x] 3. THE LEASE LAW'S DRIVE (zone L1, `internal/live/lease_test.go`,
      `TestLeaseRefreshDelaysTimeoutFinish`): the creation backdated
      two windows; three rounds of a lease refresh and one run of
      `finishTimedOut`, each asserted live with no `testrun.finished`
      event; the lapse by a backdated stamp and one more sweep,
      asserted finished with `finish_reason = timeout` and exactly one
      finish event; the window at the sibling test's 10 s with its L3
      comment; no `time.Sleep` on the path of an assertion. The two
      facts unchanged, the premise stronger (design 4). READING:
      before, `lease_test.go:60 lifecycle = finished` under the
      battery (the gate's log, the harness's `timeout=400ms` line at
      07:04:19 beside it); after, live through every round and finished
      by timeout after the lapse, twenty of twenty under the load
      class. ORACLE (law L4): the LEASE-LEG mutant (the
      `COALESCE(lease_refreshed_at, 0)` line dropped from both dialect
      strings in a scratch copy) fails the first round with
      `lifecycle = finished`, recorded; the finisher's source untouched
      in the committed tree (a diff of zero lines); the package green
      in `just check`'s battery line.

- [x] 4. THE SEARCH BAR'S BUILD (zone F1, `internal/query/fts_test.go`
      plus the new `fts_race_test.go` (`//go:build race`) and
      `fts_norace_test.go` (`//go:build !race`), one constant between
      them): the non-race build asserts the 100 ms bar behind the
      quiet precondition as today; the race build logs its reading
      with the build's name and skips naming the reading, the build
      and the detector's overhead; the exactness and size legs assert
      in both builds; the comment at `fts_test.go:287` gains the
      ruling in place of "the owner's call, not ruled here".
      READING: the non-race QUIET reading recorded (the comment's
      record says 1.1 to 1.5 ms; the lane's run confirms it); above
      about 50 ms the reading is ROUTED to the search's owner as a
      product fix and the task says so instead of widening anything.
      ORACLE (law L4): the PLANTED-SLOW-SEARCH mutant (a scratch slowdown
      in the query's FTS path, a PRODUCT edit; the test unmodified)
      fails the bar in the non-race build on a quiet box and skips
      under the detector (both recorded, the second the ruling's known
      cost); the race build's skip line seen with `-v`; the package
      green in Tier 1 and in `just check`'s battery line, or, where
      the battery cuts the package at its ceiling, in the design 6
      reproduction with the cut named.

- [x] 5. THE STRATEGY PAGE (zone D1, one paragraph in the L3 section of
      `docs-site/docs/developers/test-strategy.md`, from design 5's
      ruling and the strategy spec's modified requirement; AFTER
      `fix-lint-gate` and `fix-race-battery-shape` have landed their
      paragraphs in the same file, design 7's order): a product time
      bar is asserted in the build that measures the product and
      recorded under the detector, with its grandfather (the race-build
      bars already in the tree are ledgered, not swept), with the search
      bar as its precedent (file and line). ORACLE: the paragraph is in the page;
      the strict docs build is green (`just _docs-build`, or the
      gate's run); the vocabulary gate; no em-dash in the added lines;
      the recipe and file names the paragraph cites exist (a grep,
      zero misses).
 (OWED to the page's order: THIRD, after the race battery's paragraph
      lands. The text to land, the implementer's, checked by the master
      against design 5:) A product time bar, a latency the product
      claims, is asserted in the build that measures the product: the
      non-race build (`just test`, Tier 1). A race build measures the
      detector's overhead, so a bar widened for it is an arbitrary
      number; under the detector the test records its reading with the
      build's name and skips, never passing on the unasserted bar. A
      non-race quiet reading above half the bar is the product's
      problem and goes to its owner as a product fix, never into a
      wider bar. The clause binds bars added or widened from
      `fix-load-class-reds` (2026-11-29) on; the race-build bars already in the tree (importfmt's
      perf smoke, the srv startup budget, the soaks) are ledgered, not
      swept. Precedent: `TestMessageSearchOwnerShapeEvidence`
      (`internal/query/fts_test.go:465`) reads its build from the race pair
      (`fts_race_test.go`, `fts_norace_test.go`) and asserts its 100 ms
      bar only where the detector is off. DEVELOPMENT.md gains the
      sentence: read the page before adding a timing bound, a wait, a
      kill or a product time bar: the bar asserts in the non-race build
      and is only recorded under the race detector (L3).

      (DONE 2026-11-30 by the master: the paragraph is in the page's L3
      section, the task's own text checked against design 5;
      DEVELOPMENT.md's sentence extended as the task asked. The strict
      docs build green; the vocabulary gate OK; no em dash on the added
      lines; the cited names exist (TestMessageSearchOwnerShapeEvidence
      at fts_test.go:465, the race pair, just test). The two paragraphs
      ahead of it in the page's order were landed by their changes (the
      lint gate's debt list, the battery's manifest and slots). ALL SEVEN
      TASKS DONE; the change archives.)
- [x] 6. THE AFTER RUN AND THE CODE REVIEW. The after run: the three
      packages green twenty of twenty under the load class, each
      test's quiet and loaded times recorded in the task's DONE note;
      `just check` on this box with its three packages' `ok` lines
      read from a run that may still cut the six packages of open
      question 14 (the sibling change's), the record saying so (where
      the battery cuts the query package, its line is the design 6
      reproduction's, the cut named). While the lint baseline is
      unborn (`fix-lint-gate` not landed), the lint leg of that run is
      read through `LINT_BASELINE=$TMPDIR/flc-baseline.txt`, never as
      a red of this change's. A
      fresh-context sonnet code review by mutation: each named mutant
      planted and red on the committed tree, the two facts of the
      lease test checked line by line against HEAD's with design 8's
      narrowing named (the sweep finishes it, not the loop), the race
      pair's constant read by the test and nowhere else; a fix round on a
      fix-first verdict. The master lands by strict pathspec; `just
      build`, `go vet`, gofmt, the vocabulary gate and
      `node scripts/docs-versions-check.mjs` on the committed tree;
      the ledger's entry "Three load-class reds in the lane gate's
      race battery" reads answered with the landing sha, and open
      question 15 of the archived change reads ruled (Q15, the
      advice's), the record in `openspec/FOLLOWUPS.md`. ORACLE: the
      review's verdict; the committed-tree battery's lines for the
      three packages.
 (DONE 2026-11-29. THE CODE REVIEW on the fallback (the Claude weekly
      quota being out), by mutation in a clone: never weaker, test by
      test; every mutant red on the design's line (M3 at `:349` first,
      M3b at `:355`, M4 at `:353`, M5 at `:115`, M6 in both builds, M1);
      the deviations ruled: the 60 s job budget ACCEPT (the slot's
      deadline at the batch's entry, the wall armed per result), the
      10 s bound NOT WEAKER (a runaway guard; the reviewer's own run
      under load read the old bound within 8 percent of its red), the
      comment fix ACCEPT (a ledger residual: the reference script's 28
      patterns under the production 20 ms now have no gate but the
      on-demand `BenchmarkKeyReference`), the stateful leg and M1's
      placement ACCEPT. FIX-FIRST on ONE item: the lease test's startup
      gap (between the backdate and the first lease write the run was
      stale on every leg, and the harness's 50 ms background finisher
      could finish it there under load); folded by the master as the
      reviewer wrote it (the lease FIRST, then the backdate); verified:
      non-race 3 of 3 in 0.54 s, race 2 of 2 at 4.8 s, M5 re-planted
      red at `:119` (`$TMPDIR/mvg-lease-verify.log`). LANDED `a7cc5a14`
      through the index, 5 paths, blobs compared. THE SONNET REVIEW IS
      OWED on the record.)

      (THE SONNET CODE REVIEW OF RECORD, 2026-11-30, by mutation in a
      clone at 53fc61c1 on the landed a7cc5a14: APPROVED, no fix-first
      item. Never weaker, test by test (the same assertions on wider
      clocks; the lease's two facts plus a no-finish-event check on each
      of three rounds and exactly one finish event; the search bar's
      exactness and size legs asserting in both builds, only its latency
      subtest skipping under race, named and logged). Six mutants red on
      the lines the design or the report names (M3, M3b, M4, M5 at
      lease_test.go:119, M6 non-race at fts_test.go:553, M1). Five
      deviations ACCEPTED with their reasons (the isolation job budget
      twice the wall; the batch bound 10 s a runaway guard; the regex
      oracle's comment; the stateful leg; M1's placement in classify).
      The gates: gofmt, go vet on three packages and with the race tag,
      no em dash, no launch, just lint green at 2487. Task 5's page
      paragraph waits the page's order behind the lint gate's and the
      battery's.)