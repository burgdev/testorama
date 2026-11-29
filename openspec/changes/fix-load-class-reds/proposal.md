# Fix: the lane gate's load-class reds, and the search bar's build

## Why

The lane gate's race battery (`just check`, its `_test-tier2`: every
non-server package in one `go test -race` at the default parallelism,
twenty-wide on twenty cores, beside the server battery) reddened four
tests under its load on a clone of the committed tree `1974fc75`
(2026-11-29, `$TMPDIR/ats-gates-check.log`, the test strategy's task
8.1), while each is green in the Tier 1 after-run
(`$TMPDIR/ats-saturated-after2.log`). The fourth, the pool's overrun
test, was fixed by the test strategy's own follow-up (`84291c69`).
The other three are outside that change's zones and sit in the ledger
("Three load-class reds in the lane gate's race battery, outside the
test strategy's zones"), and a fourth question, the search bar's
margin under the race detector, is open question 15 of the archived
change. Their lines, from that log:

- `TestEngineMatchesSpikeGojaGolden` (`internal/script/engine_test.go:124`):
  `:141 result 169: want key "6:failed53:...", got "" (err detector
  budget breach (result_wall): the per-result wall cap is spent)`, then
  `:146 1 of 1000 keys differ from the spike's goja golden` (29.33 s).
  One key in a thousand answered a wall breach where the golden has
  the real one.
- `TestOneSlowResultIsolation` (`engine_test.go:263`): `:282 want breach
  step_budget, got result_wall (the per-result wall cap is spent)`
  (1.52 s). Under the detector at load the 50,000-step spinner meets
  the default 100 ms per-result wall before its step budget.
- `TestLeaseRefreshDelaysTimeoutFinish` (`internal/live/lease_test.go:60`):
  `refreshed lease must delay the timeout finish, lifecycle = finished`
  (46.80 s). The harness's own line above it reads `auto-finished stale
  live testRun (heartbeat timeout) testrun=run_01M8JYEXMEYGMMASR2GCZCWTNP
  timeout=400ms` at 07:04:19: the finisher's sweep found the lease
  stamp older than its window while the test was still refreshing it.
- The search bar, `TestMessageSearchOwnerShapeEvidence`
  (`internal/query/fts_test.go:442`): not red in that log (the query
  package was cut at the 20 m ceiling, open question 14), and red by
  its record: on a quiet box under `-race` the search reads 70 to 93 ms
  against the 100 ms bar, 1.1x to 1.4x inside it, and 93 ms on a box
  that reads only 10 percent busy (the test strategy's task 3.8). The
  bar is a flaky oracle under the detector.

The three files are unchanged since that tree (`git log 1974fc75..HEAD`
names none of them), so the reds stand at HEAD.

The owner delegated the open questions to an opus advisor on
2026-11-29, verbatim: "Keep finishing all open tasks, use opus advisor
if u have questions." (the rest of that sentence concerns the UI
lanes). The advice (`_work/advice-2026-11-29-open-questions.md`, Q14
step 2 and Q15, and the ledger's order item 2) rules these: the three
tests take the house shapes of the test strategy's design section 5
(the clocks that are not the oracle set wide, or the law driven by a
fact instead of a timer), and the search bar's 100 ms, a PRODUCT
claim, is asserted only in the build that measures the product, the
non-race build (Tier 1), while the race build records its reading and
never asserts. This change carries that advice as its content.

Review tier: sonnet (the code review, by mutation; the spec review is
opus, as the pipeline law rules).

## What changes

1. THE GOLDEN'S CLOCKS ARE SET WIDE (shape (a) of design 5.1).
   `TestEngineMatchesSpikeGojaGolden` keeps every assertion: the 1,000
   keys byte for byte, the 270 distinct keys, the reference script's
   instrumentation. The clocks that are not its oracle, the per-result
   wall and the match timeout, are set wide beside the job budget it
   already widens, by `soakLimits()`'s precedent, each with the comment
   law L3 asks for: the quiet reading, the multiple, and what the
   clock proves (nothing: the oracle is the keys). Its sibling with the
   same shape, `TestShuffledSecondPassAgrees` (the same limits, the
   corpus twice, not red in that log), takes the same two wide clocks
   in the same edit: its oracle is the two passes' agreement, and the
   law's sentence binds it before the next gate run does.
2. THE ISOLATION TEST'S WALL IS SET WIDE (shape (a)).
   `TestOneSlowResultIsolation` keeps every assertion: the spinner's
   `step_budget` breach, 499 healthy keys, the stats, the batch bound.
   Its per-result wall takes `stepOracleLimits`' figure, the in-file
   precedent written for exactly this reading, with the L3 comment; the
   batch's runaway guard keeps or widens its bound by a recorded
   reading.
3. THE LEASE LAW IS DRIVEN BY THE FINISHER'S OWN SWEEP (shape (b), and
   laws L1 and L2). `TestLeaseRefreshDelaysTimeoutFinish` keeps its two
   facts (a refreshed lease delays the timeout finish; a lease that
   stops lapses into the honest timeout, reason `timeout`) and gains a
   stronger premise: the testrun's creation is backdated past the
   window so the lease is its only activity, the refresh and the
   finisher's sweep are run by the test in three rounds, and the lapse
   is driven by a backdated stamp. No timer races the window.
4. THE SEARCH BAR IS ASSERTED IN THE BUILD THAT MEASURES THE PRODUCT
   (Q15, as the advice rules it). A `//go:build race` pair in the
   query test package (`fts_race_test.go` and `fts_norace_test.go`,
   the importfmt package's precedent) carries one constant. In the
   non-race build the leg asserts the 100 ms bar behind its quiet
   precondition, as today. Under the race detector the leg reads its
   five reads, logs the reading with the build's name, and skips
   naming the reading and the reason; it never asserts and never
   passes silently. The advice's "what would change my mind" is
   carried as law: a non-race quiet reading above about 50 ms makes
   the margin the product's problem, and a product fix is owed.
5. THE STRATEGY PAGE gains the L3 paragraph (a product time bar is
   asserted in the build that measures the product), and the strategy
   spec's requirement gains the same law, grandfathered as L3's own
   clause grandfathers the 544 bounds: it binds product bars added or
   widened from this change on, and the race-build bars already in the
   tree (importfmt's perf smoke, the srv startup budget, the soaks) are
   ledgered, not swept (the Follow-ups).

Nothing in a product file changes. The pool's `worker_test.go` is not
in this zone: its red was fixed by `84291c69`.

## Capabilities

### Modified capabilities

- `test-harness`: three requirements are added: the engine's golden,
  shuffled second pass and isolation oracles under the race battery,
  the lease law driven by the finisher's own sweep, and the search
  bar's build.
- `test-strategy`: "Every timing bound states its margin and what it
  proves" is modified by two sentences and two scenarios: a product time
  bar is asserted in the non-race build only, recorded under the race
  detector, grandfathered as the clause says, and its spent margin is
  routed as a product fix.

## Impact

- Test files only: `internal/script/engine_test.go`,
  `internal/live/lease_test.go`, `internal/query/fts_test.go`, and two
  new files in the query package's test set,
  `internal/query/fts_race_test.go` and `internal/query/fts_norace_test.go`.
- Docs: one paragraph in `docs-site/docs/developers/test-strategy.md`
  (the L3 section).
- No migration, no API change, no change to the server binary.
- Gate cost: the lease test loses its 1.2 s of sleeps and its wait of
  up to 10 s for the lapse; the other four tests cost what they cost
  today on a quiet box.
- Zones: disjoint from the sibling changes `fix-lint-gate` and
  `fix-race-battery-shape` (the advice's Q14 step 1), which own the
  `justfile`, the manifest script and the lint files, and from
  `quarantine-web-red-set`, the web lane that runs beside it. The
  strategy page is claimed by four changes in flight; the order is the
  gate changes' own (`fix-lint-gate`, then `fix-race-battery-shape`),
  then this change's L3 paragraph, then the quarantine change's L7
  paragraph: one owner at a time.

## Follow-ups to ledger

- THE RACE-BUILD BARS ALREADY IN THE TREE assert a widened bar under
  `-race`: the importfmt perf smoke (`parallel_perf_race_test.go`, its
  budget asserted by `parallel_perf_test.go:118` to `:120`), the srv
  startup budget and the soaks. The L3 clause this change adds binds
  bars added or widened from this change on; these are ledgered here by
  the clause's own grandfather, not swept.
- THE QUIET-ONLY SKIP IS INVISIBLE IN AN `ok` LINE (the advice's order
  item 9). Under the race detector the search leg is one more skip that
  `go test`'s `ok` line hides; the `go test -json` recipe that prints
  the skips per package is that item's change, not this one. Until it
  lands the leg's skip line is read with `-v`.
- THE LANE GATE'S OWN RUN is the evidence run of this change, on this
  box, beside the six packages the battery cuts at its ceiling (open
  question 14, the sibling change's): this change's record reads its
  three packages' lines from that run, not the run's verdict.
