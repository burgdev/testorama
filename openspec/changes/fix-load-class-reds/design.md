# Design: the lane gate's load-class reds, and the search bar's build

## 1. Context: the battery's load, and the class of these reds

Three facts, checked in the tree and in `~/.tmp-ci` on 2026-11-29 (the
advice's F3, the archived change's 4.1 and 17.2):

- Tier 1 runs without `-race` (`justfile`, the `test` recipe: the unit
  sweep, no race). Tier 2's `_test-tier2` runs every non-server
  package in ONE `go test -race -count=1 -timeout 20m` at the default
  `-p` (GOMAXPROCS, twenty on this box), and each test binary runs its
  `t.Parallel` at GOMAXPROCS twenty as well. With `race_slots` at two,
  two batteries mean up to forty race binaries on twenty cores.
- That load is every lane's ordinary gate load on this box. It is not
  the rig (`scripts/stress-run.sh`, one hog per core, Tier 1's
  saturation promise): the rig is a different class, and R1 rules that
  Tier 2 makes no promise under it. But the lane gate itself runs at
  this load, so a test red only there is red at every lane's gate.
- The three files are unchanged between the gate's tree (`1974fc75`)
  and HEAD (`48949ef6` when this was re-read at the spec fix round;
  the review read `26e62889`, the same tree for these files): `git log
  1974fc75..HEAD -- <the three files>` is empty. The fourth red of that run, `TestPoolSlotOverrunIsNeverACancel`
  (`worker_test.go:2041`), is not this change's: `84291c69` fixed it.

The class of each red, by the test strategy's section 5:

| Test | The log's words | What it means to observe | Shape |
| --- | --- | --- | --- |
| `TestEngineMatchesSpikeGojaGolden` (`engine_test.go:124`) | `result 169: ... detector budget breach (result_wall)`, then `1 of 1000 keys differ` | the 1,000 keys byte for byte, the 270 distinct | (a): the wall and the match timeout set wide beside the job budget |
| `TestOneSlowResultIsolation` (`engine_test.go:263`) | `want breach step_budget, got result_wall` | WHICH budget ends the spinner: the step budget | (a): `stepOracleLimits`' wall, the in-file precedent |
| `TestLeaseRefreshDelaysTimeoutFinish` (`lease_test.go:60`) | `lifecycle = finished`, the harness's `timeout=400ms` line at 07:04:19 | a refreshed lease delays the finish; a lapsed lease finishes by timeout | (b) and L1, L2: the finisher's own sweep, driven by the test |
| `TestMessageSearchOwnerShapeEvidence` (`fts_test.go:442`) | not in that log (the package was cut); 70 to 93 ms against 100 under `-race` | the product's latency | Q15's ruling: the bar asserted in the non-race build only |

The laws that bind the fixes: L3 (every bound added or widened states
its margin and what it proves), L4 (each oracle is proven red under a
named mutant), L1 and L2 (no oracle waits on a transient state; no
test waits by wall clock alone), and R6 as its F4 landed it (a quiet
precondition, where one is taken, is a probe of its own, independent
of the path under test).

## 2. The golden: the clocks that are not the oracle, set wide

THE READING BEFORE. The test builds the engine with
`Limits{JobBudget: 2 * time.Minute}`; the per-result wall and the match
timeout stay at their defaults (100 ms and 20 ms, `limits.go`), and the
reference detector spends about 1,000 steps on a 900-byte result. Under
the detector at the battery's load one result of the 1,000 crossed the
wall: result 169 answered an empty key with the `result_wall` breach
(`engine_test.go:141`), and the count line followed (`:146`). The same
shape reached the pool's soak once through the match timeout (the
saturated sweep read `regex_timeout` on a lawful pattern of
`reference.js`, which is why `soakLimits()` widened it to 2 s).

THE FIX, shape (a). The oracle is the keys; no clock is. The wall and
the match timeout are set wide beside the job budget, by `soakLimits()`
(`worker_test.go:1901`: wall 10 s, match timeout 2 s) or a wider
figure the lane measures, and each carries the L3 comment: the quiet
reading (the sweep's quiet time on this box, and the battery's 29.33 s
for the whole test), the multiple, and what the clock proves (nothing:
it must never be the thing that ends a result). The regex oracle's own
test, `TestRegexTimeoutOracle`, pins the DEFAULT match timeout with its
own `Limits`, so the regex oracle is not weakened; one incidental
proof is lost: the golden no longer runs the reference script's 28
patterns under the production 20 ms, ledgered in `openspec/FOLLOWUPS.md`
("The reference script's 28 patterns have no gate under the production
match timeout"), its only cover the on-demand `BenchmarkKeyReference`.

NEVER WEAKER. The assertions are the same four: 1,000 results; every
key equal to the golden's with no error; the count of mismatches zero;
270 distinct keys; the instrumentation counts. The mutant that proves
the test still has teeth after the change is a PRODUCT mutant: a
scratch edit to the engine that alters one key's bytes (the lane names
the edit it planted: for example the stack-frame normalization of the
purity layer dropping its last frame) must redden it with
`N of 1000 keys differ`, and the red run is recorded. The wall back at
its default under the battery's load is the BEFORE red, on record in
`ats-gates-check.log`; the lane reproduces it under the load class
where it can, and cites the log where it cannot.

THE SIBLING WITH THE SAME SHAPE, widened in the same edit.
`TestShuffledSecondPassAgrees` (`engine_test.go:163`) builds the
engine exactly as the golden does (`Limits{JobBudget: 2 * time.Minute}`:
the default 100 ms wall and 20 ms match timeout) and runs the corpus
TWICE (the first pass and the shuffled, re-chunked second pass), so its
exposure to the same wall is the golden's doubled. It was not red in the
gate's run (`ats-gates-check.log` names it nowhere), and that is luck,
not margin: its oracle is the two passes' agreement and the stateless
script's `#1` suffix, no clock, so the law's own sentence binds it (a
clock that is not the oracle SHALL be set wide enough that it cannot
end the scenario on a saturated box). It takes the golden's two wide
clocks with the same L3 comment (the quiet reading the lane measures;
the multiple against the golden's 29.33 s on the same corpus; the
oracle is the agreement); the lane's run records its own battery time,
which the gate's log does not hold. Its BEFORE red: none, and the record
says so (not red in that log; widened by the law's sentence, not by a
red). Its teeth (law L4) are its own: a PRODUCT mutant, a scratch edit
letting state survive a result (one runtime reused across results),
reds the stateful leg with `state survived a result` and may redden the
shuffled pass (recorded); a loop mutant cannot redden it, as it cannot
the golden (a counter changes no key).

## 3. The isolation test: the wall takes the step oracle's figure

THE READING BEFORE. The test builds the engine with
`Limits{Steps: 50000, JobBudget: 30 * time.Second}`, the wall at its
default of 100 ms, and its comment already says the slot budget was
widened because 500 fresh runtimes can outrun it. A step costs 50 to
100 ns quiet (`limits.go`) and about 5 µs under the detector on a
loaded host (the comment above `stepOracleLimits`,
`engine_test.go:292`); the 50,000-step spinner costs a few
milliseconds quiet and about 250 ms there, so under the detector at
load the default wall wins the race: `:282 want breach step_budget,
got result_wall`. This is the reading that comment was written for, and
the shape it prescribes: a step budget with the wall cap and the slot
budget widened far past it.

THE FIX, shape (a). The test takes `stepOracleLimits`' wall for its
spinner: `Limits{Steps: 50000, ResultWall: 30 * time.Second, JobBudget:
60 * time.Second}` (the step budget stays 50,000: it is the oracle; the
job budget twice the wall: the slot's deadline is taken at the batch's
entry and the wall is armed per result, so at an equal 30 s the
every-loop mutant read `slot_deadline`, the lane's reading of
2026-11-29),
with the L3 comment stating the readings (a step's quiet cost and its
cost under the detector, the battery's 1.52 s for the whole test) and
what the wall proves (nothing). The batch's two-second bound is a
runaway guard, not the oracle (widened to 10 s by the lane's reading:
at 2 s the battery's 1.52 s left 1.3x): the lane measures the batch's time
quiet and under the load class and either keeps it, with its margin
stated, or widens it with the same comment.

NEVER WEAKER. The assertions are the same: the batch under its bound;
`stats` with 499 keys, exactly one breach, no script error, no missing
key; `got[250]` a `step_budget` breach; no healthy result failed. Two
mutants: (i) AN UNCOUNTED LOOP: the step statement dropped from EVERY
loop body (the instrumentation's one case for for, for-in, for-of,
while and do-while together, `instrument.go:194`) in a scratch copy of
the instrumentation, THE TEST UNMODIFIED. A removal from `while`
bodies alone is vacuous and is not the oracle's: the spinner is
`for (;;) {}` (`engine_test.go:268`) and `reference.js` holds zero
`while` and six `for`, so both tests stay green under it. Under the
every-loop mutant no step is counted and the spinner runs until a clock
ends it; the widened 30 s wall lets it run, so the test fails FIRST at
its two-second batch bound (`engine_test.go:276` to `:278`), reading
`the batch took 30.0xs: the spinner sank it` (recorded); with that
bound lifted in the same scratch copy, the kind line reads the before
red's own line, `want breach step_budget, got result_wall` (recorded).
The golden is not part of this mutant: a counter changes no key, so its
teeth are its own key-bytes scenario (section 2). (ii) A BATCH THAT
STOPS AT THE FIRST BREACH, a scratch edit making `KeyBatch` return at
the first error, reds the stats line (`want 499 keys and exactly one
breach`), recorded.

## 4. The lease law: driven by the finisher's own sweep

THE MECHANISM OF THE RED. The harness boots the manager with a 400 ms
window and a 50 ms sweep interval (`newVolumeCore`, `volume_test.go:52`).
The test refreshes the lease stamp in a loop of `time.Sleep(120ms)`
for 1.2 s, then asserts the testrun is still live. Under the
battery's load a timer's wake-up lands late: the gap between two
stamps crossed the window, the sweep's cutoff (`now` minus 400 ms,
`finisher.go:89`) passed the last stamp, and the finisher finished
the testrun (`auto-finished stale live testRun ... timeout=400ms`,
07:04:19). The test then read `lifecycle = finished` (`:60`). For its
first 400 ms the testrun was live by its creation alone; after that
the lease carried it, through the timer.

THE FIX, shape (b) with L1 and L2: the law is asserted as a fact, and
no clock races it.

1. The testrun's creation is backdated two windows (the precedent in
   the same file: `TestClaimRespectsLateRefresh` backdates `created_at`
   by 2 s). From then on the lease is the testrun's ONLY activity: the
   predicate's other legs (creation, batches, heartbeat) all read old.
2. Three rounds, each: refresh the stamp; run the finisher's own
   sweep, `finishTimedOut`, the function the background loop runs, in
   the test's goroutine; assert the testrun is live and the outbox
   holds no `testrun.finished` event for it.
3. The lapse: backdate the stamp past the window; run the sweep once
   more; assert the testrun is finished, `finish_reason` is `timeout`,
   and the outbox holds exactly one `testrun.finished` event.
4. The window takes the sibling test's figure (`TestHeartbeatRefreshesOpenLease`:
   10 s, "no finisher race"), so that no descheduling under the
   battery's load can make a fresh stamp read stale between the
   refresh write and the sweep's cutoff. The background finisher keeps
   running (the harness starts it): it reads the same stamps, and the
   claim's own predicate (`finisher.go:133`) makes the finish once,
   whoever runs it.

NEVER WEAKER, AND STRONGER. The two facts are HEAD's two facts (live
while refreshed; finished by `timeout` once lapsed), now on a premise
HEAD did not have: at HEAD a fresh `created_at` kept the testrun live
for the first window whatever the lease did; here the lease alone
keeps it through every round. ONE NARROWING, recorded: the second fact
is THE SWEEP FINISHES IT (the test runs `finishTimedOut`, the function
the background loop runs, in its own goroutine; `finisher_test.go:86`
and `:108` call it the same way), where at HEAD it was the loop
finishes it; the loop's own wiring stays covered where it is driven
for real (`finisher_test.go:155`, `volume_test.go:293`, both `pollFor`
on the running loop). The mutant: THE LEASE LEG REMOVED FROM
THE PREDICATE (a scratch edit dropping the `COALESCE(lease_refreshed_at,
0)` line from both dialect strings, `finisher.go:67` and `:77`) makes
the first round's sweep finish the testrun, and the first assertion
reads `lifecycle = finished` (recorded).

THE SHAPES NOT TAKEN, and why. A wider window with the timer loop kept
(shape (a)) would need a margin over a wake-up latency the lane cannot
measure on demand (the gate's whole run is the only reading: 46.80 s
for the test); the margin would be a guess. A quiet precondition with
a probe (R6 as F4 landed it) would SKIP the test under the very load
the gate runs at: the leg would never assert in the gate. The
deterministic drive asserts everywhere, and it is shorter.

## 5. The search bar: asserted in the build that measures the product

THE RULING (Q15, the advice's). The 100 ms bar is a PRODUCT claim. A
race build measures the detector's overhead, not the product: the
search reads 1.1 to 1.5 ms quiet without the detector and 57 to 81 ms
quiet with it, the detector's fiftyfold (`fts_test.go:287`). A widened
race bar
would be an arbitrary number, and the bar as it stands is a flaky
oracle under the detector: it fails on a box that reads only 10
percent busy. So the bar is asserted in the non-race build only.

THE GRANDFATHER CLAUSE, as L3's own. The clause binds product bars
ADDED OR WIDENED FROM THIS CHANGE ON. Race-build bars already in the
tree assert a widened bar under `-race`, and they are the precedent
this clause now rules against for new bars: the importfmt perf smoke
(`parallel_perf_race_test.go` widens its budget for the race build, and
`parallel_perf_test.go:118` to `:120` asserts it under `-race`), the srv
startup budget and the soaks. They are LEDGERED, not swept (the
proposal's Follow-ups), exactly as the 544 literal bounds are by L3's
own clause. Of the two ways the review offered, the grandfather is
taken over a narrowing to "a bar whose non-race reading is the claim":
it is the law's own shape, and it keeps the existing race bars on the
record instead of outside the law.

THE MECHANISM. The importfmt package's precedent: a `//go:build race`
file and a `//go:build !race` file in the test package carry the
build-dependent constants (`parallel_perf_race_test.go` and
`parallel_perf_norace_test.go`). Here: `fts_race_test.go` and
`fts_norace_test.go`, one constant between them (for example
`ftsLatencyBarAsserted`, false under the race tag, true without it).
Both are `_test.go` files, so nothing ships.

THE LEG, IN EACH BUILD. The exactness leg (the listing equals the
independently computed expectation, id for id) and the size leg (the
dictionary and the FTS index in KBs) are facts of the engine and assert
in both builds. The latency leg:

- Non-race build (Tier 1): as today. The five reads, the box read
  before and after them, the bar asserted where the box is quiet (the
  busy line at 50 percent), a skip under load that names every figure
  (law L4).
- Race build: the five reads, the log line with the reading and the
  build's name, then a SKIP that names the reading, the build and the
  reason (the detector's overhead, not the product's latency). It
  never asserts, and it never passes on an unasserted bar: a skip is
  visible in the result, a silent pass is not (law L4's vacuous-pass
  class).

WHAT WOULD CHANGE MY MIND, carried as law. A non-race QUIET reading
above about 50 ms (half the bar) makes the margin the product's
problem: the reading is routed to the search's owner with its
evidence, and a product fix is owed. The task's oracle records the
non-race quiet reading (the comment's record says 1.1 to 1.5 ms; the
lane's run confirms it or routes it).

THE KNOWN COST, recorded. Under the race detector the leg is blind to a
breach: a planted slow search skips there instead of reddening. The
build that gates the product's latency is Tier 1, where every lane
runs daily (`just test`) and where the mutant is proven. The skip's
visibility inside an `ok` line is the ledger's item 9 (the `go test
-json` recipe), not this change's.

THE MUTANT. A planted slow search is a PRODUCT edit: a scratch
slowdown in the query's FTS path (the search's own query function, a
sleep or a doubled scan), THE TEST UNMODIFIED under the mutant. It is
RED in the non-race build on a quiet box (the bar fails), and skips
under the detector (both recorded: the second is the cost above,
shown). A doubling of the leg's cost in the test itself would be the
self-referential class (the test measuring its own edit) and is not the
mutant.

## 6. The evidence run: the battery's load class

Each fix's oracle runs under the load class that reddened it, never
under the rig alone:

- THE LOAD CLASS is the lane gate's race battery on this box: `just
  _test-tier2` (every non-server package in one `go test -race` at the
  default `-p`, beside the server battery; with two slots, up to forty
  binaries). Where the battery cannot be run whole (it cuts six
  packages at its ceiling until `fix-race-battery-shape` lands, open
  question 14), the class is REPRODUCED, and the reproduction is this,
  not a package-wide one: the package's own `go test -race -run <the
  named test> -count=20` (the test alone, twenty times; a package-wide
  x20 is infeasible: the script package ran 223 s and the query package
  was cut at 20 m in the gate's log) beside SIX packages' `-race` runs,
  the heavy manifest's six (`internal/triage`, `internal/auth`,
  `internal/ingest`, `internal/db`, `internal/ops`, `internal/query`:
  the six the battery cuts), each a `-run` of one cheap test of that
  package so its binary is load and not a second 20 m wait, their pids
  recorded in the log before and after. The reproduction runs INSIDE A
  `race_slots` TAKE (the slot `_test-tier2` takes, `justfile:414`: a
  third race load beside two slot-holding batteries would break R14's
  two-heavy-lane limit) or inside the gate's own battery, which takes
  the slot itself. The rig (`scripts/stress-run.sh`,
  one hog per core, no detector) is Tier 1's class and may be added,
  never substituted.
- THE BEFORE REDS are the gate's own lines (`ats-gates-check.log`,
  `1974fc75`): `:141` and `:146` for the golden, `:282` for the
  isolation test, `:60` for the lease test. They are recorded, never
  asserted: a lane reproduces one where it can and cites the log where
  it cannot.
- THE AFTER READINGS: each test green at twenty runs under the load
  class, its quiet time and its loaded time recorded, and the Tier 1
  after-run's green named for each (`ats-saturated-after2.log`).
- THE MUTANTS: section 2's two product mutants (the golden's key
  bytes; the shuffled pass's surviving state), section 3's two, section
  4's predicate mutant, section 5's planted slow search, each red
  where it must be, each recorded (law L4).

Logs land under `$TMPDIR` with this change's prefix (`flc-`), never a
bare `/tmp` name.

## 7. The zone map (one owner per file while this change is in flight)

- Zone E1: `internal/script/engine_test.go` (three tests and their
  comments: the two cross-engine oracles, the golden and the shuffled
  second pass, and the isolation test). Test file only.
- Zone L1: `internal/live/lease_test.go` (one test). Test file only.
  The finisher's source is READ-ONLY: the predicate mutant is a scratch
  copy, never a committed edit.
- Zone F1: `internal/query/fts_test.go`, `internal/query/fts_race_test.go`
  (new), `internal/query/fts_norace_test.go` (new). Test files only.
- Zone D1: `docs-site/docs/developers/test-strategy.md`, one paragraph
  in the L3 section.

READ-ONLY: every product file (`internal/**` and `cmd/**` non-test,
`web/**`); `internal/script/worker_test.go` (`84291c69`'s file, the
pool's); the `justfile`, `scripts/` and the lint files (the sibling
changes `fix-race-battery-shape` and `fix-lint-gate` own them);
`internal/testutil/wait` (zone H: no bound here is declared through the
helper, the lease test no longer waits).

THE PAGE'S SEQUENCING: `docs-site/docs/developers/test-strategy.md`
is a shared file with one owner at a time (AGENTS.md rule 3), and
four changes in flight want a paragraph in it. The order follows the
gate changes' own: `fix-lint-gate` lands first (its gates table and its
lint section), `fix-race-battery-shape` second (its tiers table, slots
section and load contract paragraph), this change's L3 paragraph
third, and `quarantine-web-red-set`'s L7 paragraph fourth. This
change's code zones do not wait on the page: tasks 1 to 4 land when
their oracles are met; task 5 waits its turn.

## 8. Risks and trade-offs

- The lease test's rewrite changes its MECHANISM, not its facts, with
  one narrowing: the second fact moves from THE LOOP FINISHES IT to THE
  SWEEP FINISHES IT (the test runs `finishTimedOut` itself, the
  function the loop runs; the loop's wiring stays covered by
  `finisher_test.go:155` and `volume_test.go:293`, which poll on the
  running loop). The review checks the two facts line by line against
  HEAD's with that narrowing named, and the stronger premise (the
  backdated creation) is the review's first question: without it the
  mutant has no teeth.
- The shuffled second pass is widened WITHOUT a before red: the review
  checks that its comment says so (not red in the gate's log; widened
  by the law's sentence) and that its mutant is a product one.
- The golden's wider match timeout could be read as a weaker regex
  oracle: the regex oracle is not weaker (`TestRegexTimeoutOracle` pins
  the default with its own `Limits`), but the always-on proof that the
  reference script's 28 patterns finish under the production 20 ms is
  gone; it is ledgered, a gate owed in the engine tests' owner's change.
- The race pair adds two build-tagged files to one package: a constant
  unused in one build is legal Go; the review checks the constant is
  read by the test and nowhere else.
- A slow-but-idle runner is no concern here: no quiet precondition is
  added; the one that exists (the search leg's, non-race) keeps its
  absolute line and its recorded readings.
