# Add the test strategy: the laws, the load-class debts, the journey reds, the docs gate and the tier contract

## Why (the dispatch, 2026-11-27, in part verbatim)

"The head of the owner's standing queue ('test harness zone')". The
requirements come from the ledger and tonight's evidence: "where you
cannot ground a requirement in a ledgered item, a failing test, or a
recipe's behaviour, do not write it".

The ledger and tonight's reports show one shape in four places. On a
quiet box every gate is green. On the shared box (20 cores, several
lanes at once) Tier 1 goes red on tests whose packages are unchanged:
a budget sized for a quiet host ends a job before its oracle can see
anything, and the recipe that runs every non-server package in one
invocation, up to one process per core, assumes every core is free.
The ledger names it exactly: "the gate's parallelism and the tests'
budgets disagree". No document says what a
test may assume of the host, so each new budget is sized for a quiet
box again. The journey suite carries eighteen reds that predate the
detector protocol, none with a disposition. The docs site could not
build at HEAD twice on 2026-11-27 and no gate saw it, because the gate
a lane runs before its commit counts does not build the docs. The
fixtures that flake (a detached re-triage, a pidfile kill, an e2e
cleanup) each lack the deterministic shape the tree already holds a
precedent for.

This is the third round of the lane. The first
(`2026-11-05-add-test-strategy`) added the layers. The second
(`2026-11-10-add-test-strategy`) repaired the battery and split its
reds into harness defects and product regressions. This round writes
the laws down, pays the debts the ledger names with a disposition per
red, and closes the gate that let unbuildable docs through.

## What changes

1. THE STRATEGY DOCUMENT. A developer page,
   `docs-site/docs/developers/test-strategy.md`, linked from
   `DEVELOPMENT.md`'s verification battery, states the tiers (unit,
   integration, journey, visual), what each may depend on, and seven
   laws with their rationale. Design sections 2 and 3.
2. THE LOAD CONTRACT. Tier 1 promises correctness on a saturated box
   (Tier 2 joins the promise once it has a rig run of its own) and
   speed targets only on a quiet one. A recipe, `just test-saturated`,
   runs Tier 1 under one busy loop per core through a committed rig
   (`scripts/stress-run.sh`) and prints the load it produced. A serial
   manifest (`scripts/test-serial.txt`) names the packages that run one
   at a time after the parallel sweep, each with its reason, and
   admits a row only when the test is green in the serial leg under the
   rig. Design section 4.
3. THE LOAD-CLASS DEBTS. The sandbox pool tests, the serverless
   flavor's worker pin and the compare memory bound get oracles and
   budgets that hold under saturation, or a named place in the serial
   manifest. Design section 5.
4. THE FIXTURE DEBTS. The e2e harness waits on each process once (the
   double `Wait()` is the ten-minute hang), ends its process tree
   within a stated bound on every exit path, and owns its build
   directory on every exit path. `TestDefectCaseRuns` waits for the
   re-triage pass it starts. Every kill from a pidfile verifies the
   process first (eight sites; a ninth, `justfile:2030`, is ruled
   exempt). The journey recipe owns its scratch state, and the demo
   seed's owner-data guard is made to measure what it means to
   measure. Design section 6.
5. THE JOURNEY DEBTS. Each of the eighteen reds gets one of three
   dispositions (fix, quarantine with a reason and an owner, or
   delete); the ones the logs do not settle stay "not settled" and are
   isolated first. Journeys state their own preconditions and, in new
   code and the named rows, wait on stable facts. The scale family
   states its quiet-main-thread precondition. Design section 7.
6. THE WEB SPEC REDS. The four specs red at HEAD are reproduced in
   isolation and dispositioned the same way. Design section 8.
7. THE DOCS GATE. The strict docs build joins Tier 2 (`just check`)
   after `add-detector-plugin-protocol` lands (HEAD is red today), and
   the PR job gains the docs toolchain. Every generated reference page
   gains a compile-as-MDX oracle beside its generator, red-proven on a
   bare angle bracket. Design section 9.
8. THE ONE WAIT HELPER (2026-11-28). A test-only package,
   `internal/testutil/wait`, declares a bound as a quiet time times a
   multiple, records the measured time and never asserts it. New and
   widened waits go through it. Design section 17.1.
9. THE SLOTS (2026-11-28). The two heavy race batteries take a
   machine-wide slot before any work runs, so two of them stop
   thrashing the box; the count is the owner's call. Design section
   17.2.
10. THE FOCUSED RUN'S TIMEOUT (2026-11-28). `just testf` gains a
   positional timeout parameter; the gate's ceiling stays fixed; the
   slowest triage tests are made cheaper (task 3.7). Design section
   17.3.
11. THE LAST GATE (2026-11-28). The master's committed-tree battery
   gains a docs leg, `just battery-docs`, run after every landing.
   Design section 9.3.

No product API changes. Nothing is **BREAKING**.

## Capabilities

### New capabilities

- `test-strategy`: the strategy document and the laws it states (one
  requirement per law, and the focused run's timeout: a lane may
  widen its own run, a gate may not).
- `test-harness`: the load-class and fixture debts of the Go battery:
  the pool and memory-bound tests, the e2e fixture, the re-triage
  wait, the pidfile kill.
- `journey-battery`: the disposition of the journey reds, journey
  preconditions and waits, the quarantine ledger, the scale family's
  precondition.

### Modified capabilities

- `ci-release`: the requirement "Three-tier verify ladder" gains the
  serial leg in Tier 1, the docs build in Tier 2 and quiet-box
  targets. Six requirements are added: the docs build serialized
  across lanes, the load contract of a tier, the serial manifest, the
  saturated run, the heavy race batteries' slot, the committed tree as
  the last gate.
- `docs`: one requirement is added: a generated reference page
  compiles as MDX.

## The evidence

Every line below was read, not run: no suite was executed for this
spec. `~/.tmp-ci` is the justfile's `TMPDIR`. Each claim names its
source: the ledger (`openspec/FOLLOWUPS.md`), a log, the source at
HEAD, or a reading of the code (marked "by reading").

### 1. Tier 1 under saturation

The ledger's entry ("The sandbox pool tests fail under `just test`'s
full parallel run", seen again at `f2a2a5f0`: "three lanes running
race-enabled suites; load 20 to 30 on 20 cores") matches
`~/.tmp-ci/master-battery.log` (2026-11-27, its last line written
09:30; the recipe's first line `test(T1): unit suites (no race)`): 53
packages ok, 5 packages failed, 8 tests red.

| Test | Where | Its own words, shortened |
| --- | --- | --- |
| `TestE2ECIUploadLive` (the package's timeout) | `cmd/testorama/e2e_test.go:334` | `panic: test timed out after 10m0s`, `running tests: TestE2ECIUploadLive (8m47s)`, the package at 600.309s |
| `TestSrvSandboxWorkerIsTheReExecdChild` | `cmd/testorama-srv/sandbox_worker_test.go:134` | `148 of 200 results ... the CPU-pool slot budget is spent` |
| `TestStackOracle` (two cases) | `internal/script/engine_test.go:411` | `want breach stack_overflow, got slot_deadline (the CPU-pool slot budget is spent)` |
| `TestPoolAnswersTheSpikeGoldenThroughChildren` | `internal/script/worker_test.go:945` | `job 0: ... 452 of 500 results ... the CPU-pool slot budget is spent` |
| `TestPoolMemoryLimitEndsTheAllocatingChild` | `internal/script/worker_test.go:1013` | `detector cpu-pool budget breach: 1 of 1 results ... RLIMIT_CPU` |
| `TestPoolWarmSoakHoldsItsHeadroom` | `internal/script/worker_test.go:1267` | `the soak must run on WARM children: {Jobs:40 ... Spawns:38 Reused:2 Retired:37}` |
| `TestPoolWarmSoakHoldsItsHeadroomInACgoBuild` | `internal/script/worker_test.go:1279` | `job 32: {OK:447 ... Breaches:53} ... RLIMIT_CPU: the worker spent its CPU time` |
| `TestCompareScanMemoryBounded` | `internal/query/compare_test.go:536` | `request retained +46436472 bytes ... (un-hashed WIP retained ~52MB)` against a 12MB bound (`:574`) |
| `TestDetectorAdversaryG16g...` | `internal/plugin` | the ledger: "NOT this class"; the detector protocol's lane owns the injection |

What the log corrects and adds:

- The ledger attributes the `cmd/testorama` timeout to "the sandbox
  worker's end-to-end tests" because that file holds the package's
  `TestMain`. The dump names the hung test and the place, and it is ONE
  hazard, the double `Wait()` deadlock. The test had already failed its
  own 20 second wait (`e2e_test.go:214`, called from `:369`) and was in
  its cleanup (`:355`), blocked about eight minutes in a channel
  receive at `os/exec/exec.go:995` (`return <-c.goroutineErr`; the
  channel holds one value, `exec.go:757`). The goroutine that `:358`
  starts (`exited <- cmd.Wait()`) is absent from the dump, so it had
  already returned and taken that one value. The only goroutine in
  `IO wait` copies into a raw `*bytes.Buffer`
  (`bytes.(*Buffer).ReadFrom`), which the file's `syncBuf` (Write and
  String only) cannot produce: it is the server's log buffer (`:119`),
  the server still alive because its cleanup runs later. Both waits
  passed `Process.Wait`; one consumed the copier's result and the
  other blocks forever, exactly the deadlock the comment at `:1233`
  describes. A grandchild holding the pipe is a hypothesis this
  evidence does not show. It is a fixture defect with a stated remedy
  (design section 6.1), not a load-class budget.
- Under the same load the five slowest green packages ran 235 to 442
  seconds each (`internal/db`, `internal/ops`, `internal/triage`,
  `internal/auth`, `internal/ingest`), against Tier 1's "<5 minutes"
  target for the whole tier. The slowest ran 442 s against the 600 s
  per-package timeout, a margin of 1.36x, with no hog per core added.
- The ledger's measurements stand: a 200-result job costs about 60 ms
  of CPU on a quiet host, 180 to 260 ms at load 20, 390 to 976 ms at
  load 24 to 27, and a second or more at load 49 to 64, against a
  child retirement line of 1 s of CPU.

### 2. The journeys at HEAD

The wiring lane's A/B (`~/.tmp-ci/plugins-journey-ab/full-B.log` at
15:45 and `full-A.log` at 16:19, 2026-11-27: the same binary and
bundle, the journey server started the HEAD way versus with a plugin
plane). Each leg: `Running 76 tests using 1 worker`. Leg B: 19 failed,
56 passed (30.6m). Leg A: 19 failed, 1 skipped, 3 did not run, 53
passed (24.3m). Eighteen lines are identical in both legs (the
ledger's list); the nineteenth differs per leg and is the scale
family's load-sensitive member. Each line's error is in design section
7's table.

### 3. The docs at HEAD

- `~/.tmp-ci/pluging-docs-build.log` (22:46):
  `docs-versions-check: FAILED`, `static/openapi-specs/2026-11-09.json
  differs from api/openapi-v1.json`. The lane's OpenAPI edit had not
  been recut into the dated spec.
- `~/.tmp-ci/pluging-docusaurus-build.log` (22:49): `Server: Compiled
  with some errors in 1.08m`, `Client: Compiled with some errors in
  2.09m`, `MDX compilation failed for file
  ".../docs-site/docs/reference/plugins.md"`, `Expected a closing tag
  for <slug> (47:177-47:183)`. The detector protocol's tasks record it:
  "it was red at HEAD from a bare `<slug>` in the generated reference,
  committed at a12bc8ce, and no test saw it" (its `tasks.md:219`).
- `~/.tmp-ci/pluginq-docsbuild3.out` (23:46): a build of a `git
  archive` copy fails on `An error occurred when trying to get the
  file last update date from Git` (exit code 128):
  `docs-site/docusaurus.config.ts:111` sets `showLastUpdateTime: true`,
  and an archive has no history. The committed-tree battery already
  keeps docs out for a second reason (`justfile:1453`: "a cold archive
  tree resolves the docs toolchain's node_modules from the network").
- `~/.tmp-ci/pluginq-docsbuild4.out` (23:49): the healthy build, 158
  seconds of wall on a quiet copy, 770 generated pages scanned, the
  versions check and the explorer-assets check green.
- Which gates build the docs today: Tier 3 (`_ci-release`,
  `justfile:706`), the legacy `just check full` (`_ci-full`,
  `justfile:444`) and `just docs build`. Tier 2 (`_ci`, `justfile:678`:
  `fmt lint _test-tier2 _web-vitest build _build-thin`), the catchup
  battery (`_check-committed-full`, `justfile:1459`) and the PR gate
  (`.github/workflows/ci.yaml:40`, `just check`) do not.
- The detector protocol's lane red-proved a compile oracle for the
  plugin reference (`~/.tmp-ci/pluginq-mdx2.log`, 23:32:
  `TestProtocolReferenceCompilesAsMDX` fails with the parser's own
  words on the unclosed tag). That oracle is untracked and in that
  change's zone; this change states the law for every generated page.

### 4. The fixtures

- The e2e cleanup hang: section 1, first row.
- The "e2e data race" the dispatch names is in the source, not the
  ledger: "a second concurrent cmd.Wait() races os/exec internals and
  can deadlock in wait4 (observed as a DATA RACE plus a 20-minute
  package hang under -race)" (`cmd/testorama/e2e_test.go:1233`). It is
  the hazard of section 1's first row. The one-wait shape is at the
  server helper (`:1228` to `:1241`, landed 2026-11-01); seven cleanup
  closures in six tests still call `Wait()` beside a goroutine already
  waiting (`:355`, `:419`, `:536`, `:757`, `:885`, `:908`, `:1139`).
- The e2e build directory leaks when its build fails (`cmd/testorama/
  e2e_test.go:51` creates it, `:59` returns on a failed build with
  `e2eBuild.bin` empty, so the `TestMain` at
  `cmd/testorama/sandbox_worker_e2e_test.go:59` skips the removal).
  Ledgered. The tree holds the fix: `internal/plugin/host_test.go:32`
  computes the exit code first and removes its directory on every exit
  path, and a failed removal is the run's failure.
- `TestDefectCaseRuns` can race its own insert against a detached
  re-triage (`internal/triage/pattern_preview_test.go:191`; the confirm
  at `:234`, the insert the ledger cites at line 255 now at `:258`).
  Ledgered: "seen once in ten whole-package passes ... not reproduced
  alone (3 of 3 pass)". The tree holds the wait: `awaitRetriage` polls
  `ReTriageStatusOf` (`internal/triage/retriage.go:326`) until the
  pass's state leaves `running`. It exists twice, as a method of
  `stampEnv` (`internal/triage/ingest_stamp_test.go:204`) and of
  `matchEnv` (`internal/triage/matcher_test.go:95`): two separate
  types, no shared env.
- The journey recipe kills a stale pid without checking whose it is
  (`justfile:1353`; the ledger: pid 2211916, "the pid was nobody's by
  luck"). Seven more sites read a pidfile and signal it unchecked:
  `justfile:811` and `:855` (`_demo-live`, `agent.pid`), `:882` (the
  SSE stop, `sse.pid`), `:894` (`_demo-stop`), `:927` (`_demo-clean`,
  a loop over three pidfiles), `:1275` (`dogfood-clean`) and
  `web/scripts/demo-seed.sh:51` (the reset mode). The port-holder
  branch beside the first already verifies the command line
  (`justfile:1357`) but greps `.journey/testorama` as a substring, so
  it also matches another worktree's server (the server runs as
  `./.journey/testorama`, a relative path). `justfile:2030` (a trap
  over a pidfile the same recipe wrote into a directory it had just
  recreated) is ruled in design section 6.4.
- The demo seed's guard is inert where it matters. `du -m
  "$GUARD_DIR/data"` prints one line per subdirectory with the total
  last (today `.demo/data` prints `1 .demo/data/tus-staging`, `1
  .demo/data/tmp`, `1335 .demo/data`), so the guard's `cut -f1` yields
  several lines, the comparison errors and the `if` is false. Seven of
  tonight's seed logs show it (`seed-A`, `seed`, `serve-B`,
  `serve-final`, `serve-final2`, `serve-final3`, `serve-final4` under
  `~/.tmp-ci/plugins-journey-ab/`); `serve-B2.log` shows the other
  face (the blob read printing `79` three times, and a refusal on the
  scratch database's 336 MB). The
  owner's `.demo` data is protected from a wipe by a guard that has
  been silently inert there as well as for `.journey`.

### 5. The web specs red at HEAD (ledger only)

`tests/defectsFrameV3.spec.ts` (16 tests, found 2026-11-26);
`navRailGeometry` (1), `navRailOwnerRound` (3) and `runGlobalsParity`
(1) (found 2026-11-26, "in the long-standing full-vitest red set").
The three classification-ledger laws in the same neighborhood were
resolved at `fef09d78` and are not counted. No log tonight measures
these four at a clean HEAD; the one that mentions them was a lane's
mid-work tree.

### 6. Read and not used

`~/.tmp-ci/pluginw-webgate.out` (2026-11-27 06:05, a lane's working
tree mid-change: 268 tests failed) shows the four specs above failing
at their ledgered counts and nothing else that can be used; its totals
are not a HEAD measurement. The "e2e data race" the dispatch names
has no ledger line; it is the comment at `cmd/testorama/
e2e_test.go:1233` (section 4).

## Open questions for the owner

1. The saturated run's standing. Tonight a lane proved its oracles
   with a private rig (20 hogs on 20 cores, then 60 for a 3 times
   oversubscribed round; each oracle `-count=40` under load, then
   `-race -count=10` idle). RULED BY THE REVIEW, carried as this
   change's content: the gate is one hog per core (the ledger's load
   20 to 30 on 20 cores); the 3 times round stays a lane's private
   probe. RULED BY THE OWNER (2026-11-28, on an opus advisor's advice):
   only the before-and-after of a load-class fix, run by the change
   that lands it; no scheduled run yet, in the owner's words "no
   nightly run (yet)"; no CI leg. The reviewer had recommended a
   schedule beside the before-and-after; the nightly shape is kept in
   design section 18 for the day the owner lifts the deferral. The
   spec requires the recipe and the before-and-after.
2. Tier targets under saturation. The ladder is worded here as
   "correct on a saturated box, the time targets on a quiet one".
   RULED BY THE REVIEW: the wording as written, with Tier 2 left out
   of the promise until it has a rig run (design 4.1); a per-package
   timeout that fires under saturation is filed as a budget defect.
3. The docs build on the committed tree. The catchup battery excludes
   docs for two reasons (the network install, and tonight's git
   last-update failure on an archive). Should the committed-tree
   battery gain a docs leg over a local clone with history, or does
   Tier 2 in the working tree plus Tier 3 on main suffice? RULED BY THE
   OWNER (2026-11-28): the committed-tree battery gains the docs leg
   (design 9.3, R15, task 7.3). With no pull request during the
   initial build, by the owner's choice, that battery is the last
   gate.
4. Five journey reds whose cause tonight's logs do not settle:
   `attachmentBack.e2e.ts:69`, `attachments.e2e.ts:51`,
   `audit-cells.e2e.ts:231`, `live-merge.e2e.ts:130` and
   `report.e2e.ts:49`. RULED BY THE REVIEW, carried as this change's
   content: row 1 is "not settled" (its testid is built dynamically
   and exists; the red is at `:69`, on `tree-group-by`), and row 16 is
   partly settled (the back button has no disabled binding, but the
   failing button reads "Back to the defects list", so the walk is not
   where the test thinks); the rest need task 5.1's isolated run.
5. The scale family. Its probe refuses by design when the main thread
   is busy ("box too busy to sample", `scale.e2e.ts:268`). RULED BY
   THE REVIEW: the family leaves the gate for its own recipe (the
   probe refuses by design, and a shared runner reports "not
   measurable"). RULED BY THE OWNER (2026-11-28): no scheduled
   quiet run yet ("no nightly run (yet)"); `just scale` runs by hand
   on a quiet box; the scheduled shape is kept in design section 18.
6. The true red on the defects surface (`audit-cells.e2e.ts:466`, the
   44px floor assertion; its test starts at `:441`; this change cites
   the failing assertion's line everywhere). RULED BY THE REVIEW:
   quarantine through `test.fail()`. The ledger says that fix
   "belongs to their own change". The two entries in the cell's list
   tonight that appear in no ledger line (`a 135x39`,
   `button[registry-help] 30x30`) go to the 44px change, which takes
   the whole list.
7. The quarantine mechanism. RULED BY THE REVIEW: in-file, with
   `test.fail()` in Playwright and `it.fails` in vitest (both run the
   test and fail the run when it passes), checked by one script.
8. The four web specs red at HEAD carry no root cause in the ledger.
   RULED BY THE REVIEW: task 6.1's work; the isolated run decides.
9. `TestCompareScanMemoryBounded`: the ledger reads the failure as a
   memory bound "read on a host whose available memory other processes
   were consuming"; by reading the test, the bound is a delta of the
   test binary's own heap across one call, taken in a `t.Parallel()`
   test (`compare_test.go:537`), so a sibling's allocations in the
   same window count. RULED BY THE REVIEW: parallel-unsafe by
   construction (a process-wide `HeapAlloc` read in a parallel
   package), so the test goes serial with a comment; task 3.5's bisect
   only confirms it.
10. Tests whose oracle is itself a time (a budget law such as "500
    results fit the default slot budget"). The importfmt lane's
    precedent is a measured-delivered budget (delivered time times an
    overhead plus slack). RULED BY THE REVIEW: per test for now, with
    a stated margin; a shared helper waits for a third user. KEPT AS
    THE OWNER'S if they want the shared helper now.
11. This change's tasks touch `internal/triage` and `internal/query`
    test files while `add-detector-plugin-protocol` holds triage source
    files. RULED BY THE REVIEW: the files are disjoint, so editing is
    free; task 4.3's `-count=200` oracle runs on the landed tree. The
    real overlap is the `justfile` (design section 10, zone J).
12. (2026-11-28, the review of task 4.3.) A HOLD POINT in the
    re-triage pass, nil in production, like the one the detector
    slice put in its plugin spawn: it would let one test hold the
    pass's window open on purpose, so that every test that waits
    for the pass is proved to wait, deterministically, instead of
    by a race that fires once in 140 to 800 iterations (the lane's
    and the review's readings). It is a product
    file, which this change may not edit (design section 10).
    OPEN, THE OWNER'S: allow the hold point as this change's one
    product-file exception (design 6.3 says what it would cost
    and prove), or leave the static pin (task 4.3b) as the
    change's whole answer. Until the owner rules, the static pin
    is the answer.
13. (2026-11-28, the review of the rig's first stage.) THE WEB
    RED SET'S HOME. `just test` promises a green Tier 1, and its
    web slice carries a long-standing red set at HEAD: 249 failed
    tests in 47 files in the web-specs lane's whole-suite run at
    `95338a07` with the four specs of task 6.1 already fixed
    (`~/.tmp-ci/ats-w-specs-evidence/suite-after.log`),
    against 267 failed in the rig lane's quiet baseline before that
    fix (`~/.tmp-ci/ats-j-rig-vitest-quiet.log`; the two differ by
    flakes the lanes named). This change's tasks do not cover the
    rest, so "the tier is green" waits on a sweep nobody has tasked.
    OPEN, THE OWNER'S, three options: (a) a change of its own after
    this one (the master's recommendation: a debt sweep in the
    journeys' manner, isolate first, disposition each, a mutant for
    each fix), with this change's archive carrying the OWED and the
    set ledgered as one row, fix owned by that change, so the seventh
    law is met at the set's level; (b) a zone added here; (c) a bulk
    quarantine here (`it.fails` on each, reason and owner,
    self-lifting when a test passes), which makes the tier green
    honestly now and leaves the sweep to the follow-up. Until it is
    ruled, task 2.3's clause "`just test` is green" is OWED, not met,
    and the record says so; the change does not archive with the set
    undispositioned.
14. (2026-11-29, task 3.7's table, its review; RESTATED by the final
    review, which found the question mis-scoped.) THE TRIAGE PACKAGE'S
    CEILING, IN BOTH TIERS. `internal/triage` under `-race` reads 36.3
    minutes on a QUIET box (366 tests, all green; the lane's log reads
    `wall=2177s` at load 1.6). `_test-tier2` runs that package at
    `-race -timeout 20m`: so THE LANE GATE, `just check`, CUTS THIS
    PACKAGE ON ANY BOX, not only `_test-full` under the rig, where 51 of
    366 finish in 20 m, about 7x slower; and Tier 1 under the rig cuts
    it at its 10 m sweep timeout too (the after-run). The cost is the
    fixture: a fresh database migration per test, 4.6 to 5.8 s each, 56
    percent of the package; the two files task 3.7 owns hold a tenth.
    OPEN, THE OWNER'S, three ways and not exclusive: (a) a WIDER
    PER-PACKAGE CEILING for `internal/triage`: in `_test-tier2` (about
    40 m today, about 25 m once the template fix lands) and in
    `_test-full` under the rig (hours without the fix); (b) the package,
    or `_test-full`, outside the saturation promise, as R1 already rules
    for Tier 2, with the last gate on a quieter box; (c) the two
    structural fixes, each a zone of its own: a once-migrated fixture
    template copied per test (about 14 min saved, which leaves about 22
    min quiet, still over 20 m) and a composite index for the seed pass's
    chunk scan (the seed pass's owner). The master's reading: the
    template is the real fix, the ceiling the honest interim in both
    tiers, and under the rig only (a) or (b) closes it at all. Until it
    is ruled, `just check` and `_test-full` cut this package at 20 m on
    a quiet box and under the rig alike, `just test-saturated` at 10 m,
    and the record says so. (WIDENED AGAIN by the lane gate's own run,
    2026-11-29, `$TMPDIR/ats-gates-check.log`: the race battery runs
    every package twenty-wide at `-race`, and on this box it cut SIX
    packages at the 20 m ceiling, not one: `internal/auth`, `internal/db`,
    `internal/ingest`, `internal/ops`, `internal/query`, `internal/triage`;
    52 packages green. So the lane gate, every lane's own gate, cannot go
    green on this box at its parallelism whatever the triage fixture
    gets. Option (a) is therefore a ceiling for the battery or a
    parallelism for it (`RACE_-p`), not a per-package figure; the
    structural fixes still stand on their own.)
15. (2026-11-29, task 3.8 and its review.) THE SEARCH BAR UNDER THE
    RACE DETECTOR. `TestMessageSearchOwnerShapeEvidence` pins a search
    under 100 ms; on a quiet box under `-race` it reads 70 to 93 ms,
    1.1x to 1.4x inside the bar, and a box that reads only 10 percent
    busy has shown 93. The quiet line stays at 50 percent (it
    separates three hogs, which assert, from the rig, which skips).
    OPEN, THE OWNER'S: a bar under a `//go:build race` tag, or a
    wider one for the detector's leg, or the bar as it is with its
    margin known thin. Until it is ruled the bar stands at 100 and
    the record says its margin.

## The owner's decisions of 2026-11-28, and the advisor's advice

The owner asked for an opus advisor's view on the questions kept for
the owner, then ruled, verbatim: "Do the opus advices, but no nightly
run (yet)." And on the process, verbatim: "Currently we are building
the initial version, therefore it is okay to not have a PR for all
changes. Commits are needed. When everything is good we merge into
main. But first finish all open tasks and then we start with
refactoring and bugfixes".

THREE FACTS the advice rests on, checked in the tree on 2026-11-28:

1. CI has never gated this work. No pull request exists, of any state,
   and no workflow run; `main` holds one commit and this branch about
   1,348. The workflow triggers on pull requests and on pushes to
   `main` only. The two docs reds passed the LOCAL Tier 2.
2. The pull-request job could not run the gate as written. `_ci` calls
   `_web-vitest` (`justfile:680`), but the job installs pnpm, node and
   the web dependencies only after its gate step, and only on push
   (`.github/workflows/ci.yaml:38` to `:66`). Removing the conditions
   is not enough: the install steps move above the gate, and the web
   install joins them (task 7.1).
3. Five wait helpers already exist with three signatures
   (`internal/auth/store_test.go:170`, `internal/ops/jobs_test.go:670`,
   `internal/triage/plugindetector_main_test.go:201`,
   `internal/server/it_tus_test.go:239`,
   `internal/server/it_triage_test.go:240`), and a sixth was being
   written in the detector slice's fix round.

WHAT THE DECISION CHANGES in this change (design sections 17 and 18,
rulings R13 to R17):

- The saturated run keeps only the before-and-after of each load-class
  fix (tasks 2.4 and 3.6). No nightly run, no CI leg.
- The docs gate stays in Tier 2, and the pull-request job's edit stays
  in task 7.1 for the merge, with the step-order correction above. It
  has no effect until a pull request exists.
- The committed-tree battery of the master is the LAST GATE, by the
  owner's process decision, and gains a docs leg over a local clone
  with history (design 9.3, task 7.3).
- One test-only wait helper carries law L3 in its type: a bound is a
  quiet time multiplied by a margin; it records the measured time and
  never asserts it (design 17.1, R13, task 3.0).
- The two heavy race batteries take one of two machine-wide slots
  (design 17.2, R14, task 2.6). Tier 1 and the focused run stay
  unlocked.
- The focused run, `just testf`, gains an optional `TIMEOUT`; the
  gate's ceiling stays fixed; the slowest tests are made cheaper and
  routed (design 17.3, R17, task 2.5).
- The scale family's scheduled quiet run, the nightly saturated run and
  its owner are deferred with the owner's wording; their shapes are
  kept in design 18.

The standing order at the head of `openspec/FOLLOWUPS.md` carries the
process decision: commits to this branch, a merge to `main` when
everything is good, every open task before any refactoring or bugfix.

## Impact

- Documents: `docs-site/docs/developers/test-strategy.md` (new, joins
  the Developers sidebar and so the docs build),
  `DEVELOPMENT.md` (one link), this change's own files.
- Recipes and scripts: `justfile` (`test`, `_ci`, `testf`,
  `_test-tier2`, `_test-full`, `_check-committed-full`, a new
  `test-saturated`, a new `battery-docs`), `scripts/stress-run.sh` (new),
  `scripts/test-serial.txt` (new), `scripts/check-quarantine.sh` (new),
  `scripts/stop-recorded-pid.sh` (new), `_journey-stop`, `_demo-stop`,
  `_demo-live`, `_demo-clean`, `dogfood-clean`,
  `web/scripts/demo-seed.sh` (the pidfile verification and the guard),
  `.github/workflows/ci.yaml` (the PR job's docs toolchain).
- Go tests: `internal/script/engine_test.go`, `internal/script/
  worker_test.go`, `cmd/testorama-srv/sandbox_worker_test.go`,
  `internal/query/compare_test.go`, `cmd/testorama/e2e_test.go`,
  `cmd/testorama/sandbox_worker_e2e_test.go`,
  `internal/triage/pattern_preview_test.go`, `internal/triage/
  plugindetector_trigger_test.go` and `internal/triage/seed_job_test.go`
  (task 3.7), a new test-only package `internal/testutil/wait`, and
  a compile oracle in `cmd/gendocs-cli` (the CLI and config references).
- Web tests: `web/tests/journey/*.e2e.ts` (the ten files named in
  design section 7), the journey Playwright config, the four web specs
  red at HEAD.
- No migrations, no API change, no product code except where a
  journey red is routed to its owner (never cross-edited here).
- Gate cost: Tier 2 gains about 160 seconds of docs build on a quiet
  box (tonight's measurement); Tier 1 gains the serial leg only for
  the packages the manifest names. The committed-tree battery gains
  about three minutes of docs leg on a quiet box (an estimate; task
  7.3 prints the measured time).

## Follow-ups to ledger (for the master to add to `openspec/FOLLOWUPS.md`)

The journey wait law (design section 3, L1) binds new code and the
named rows. The 32 existing `waitForTimeout` calls in 12 web test files
are ledgered, not fixed here; each is a candidate for the
wait-on-a-fact shape the day its file is next edited:

- `web/tests/journey/ds-runs-live.e2e.ts:80` (a named row, fixed by
  task 5.3)
- `web/tests/journey/scale.e2e.ts:357`, `:372`, `:392`
- `web/tests/journey/audit-cells.e2e.ts:150`, `:164`, `:406`, `:411`,
  `:430`, `:445`
- `web/tests/journey/listsMobile.e2e.ts:115`
- `web/tests/journey/mobileDefectsComments.e2e.ts:102`, `:168`, `:227`
- `web/tests/journey/ds-nav-back-race.e2e.ts:56`, `:80`
- `web/tests/journey/nav.e2e.ts:197`, `:329`, `:379`
- `web/tests/security/security.e2e.ts:95`, `:101`, `:157`, `:188`
- `web/tests/visual/perf.vis.ts:102`, `:108`, `:111`, `:116`, `:122`
- `web/tests/visual/helpers.ts:93`
- `web/tests/visual/styleguide.vis.ts:41`
- `web/tests/visual/a11y.vis.ts:103`, `:108`

Also ledgered: the Go tests hold about 544 literal timing bounds without
the margin comment law L3 asks for; L3 binds bounds added or widened
from this change on.

Ledgered with the owner's decisions of 2026-11-28:

- The detector protocol's two end-to-end oracles with a 20 second
  bound (`internal/server/it_plugin_seed_trigger_test.go`,
  `internal/server/it_plugin_detectors_test.go`) move to the helper of
  task 3.0 the day their file is next edited; they belong to that
  slice's zones.
- The triage package's plugin and seed tests take 20 to 45 s each
  under `-race` on a loaded box, and one of them,
  `TestSeedScanCostPerThousandProjects`, is a time oracle that fails
  there (measured 2026-11-28): a load-class budget defect, task 3.7
  (design 17.3): the pin keeps its assertion behind a quiet
  precondition, and the tests are made cheaper, never weaker.
