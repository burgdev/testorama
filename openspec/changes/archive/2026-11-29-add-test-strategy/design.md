# Design: add-test-strategy (the third round of the test harness lane)

Status: SPEC, the opus review's FIX-FIRST verdict folded (section 16
maps each of its items to where it landed and lists the passages for
the re-check). The proposal (`proposal.md`) carries the why and the
evidence; this file carries the laws, the tiers, the contract and one
disposition per red. Where a real decision was open this file writes a
RULING with its why; section 12 lists them.

Line numbers into `justfile` are the working tree's at the time of the
fold, which carries the detector slice's uncommitted `_journey-serve`
edit (12 lines at `:1297` to `:1331`): sites above `_journey-serve` are
the same at HEAD, sites below it are 12 lines lower at HEAD.

## 1. Context: what exists, and what is missing

### 1.1 What exists (verified in the tree)

- The ladder. Three tiers through `just` (`justfile:28` to `:40`):
  Tier 1 `just test` (`:230`), Tier 2 `just check` (`_ci`, `:678`), Tier
  3 `just release` (`_ci-release`, `:706`). CI maps PRs to Tier 2 and
  pushes to main to Tier 3 (`.github/workflows/ci.yaml:40` and `:72`).
- Two manifests with drift guards. The smoke manifest
  (`scripts/server-smoke-it.txt`): a name that no longer exists fails
  the tier. The slow-family valve (`scripts/server-slow-it.txt`): a
  prefix that matches nothing fails the battery.
- The server battery's bounded parallelism: `SERVER_SHARDS` times
  `SERVER_SHARD_PARALLEL` "approximately the box's env budget"
  (`justfile:305`).
- The precedence of a widened clock that is not the oracle. The warm
  soaks' `soakLimits()` (`internal/script/worker_test.go:1262`) and
  the shipped-binary pin's "clock WIDE open"
  (`cmd/testorama/sandbox_worker_e2e_test.go:139`).
- The accounting invariant as an oracle. The shipped-binary pin:
  `Reused + Spawns == Jobs`, `Retired <= Spawns <= Retired + slots`,
  no death, no kill (`cmd/testorama/sandbox_worker_e2e_test.go:245`).
- The workload sized for a busy host. The same pin's twenty-key slices:
  "sixteen times that is about 96ms against half the retire line"
  (`:159` to `:183`), the archived `fix-sandbox-soak-pins` ruling 4.
- The measured-delivered budget. The importfmt lane's B6: "delivered
  over workers times an overhead plus slack", with its teeth proven by
  `TestPerfSmokeBudgetRedsOnSerialWalk` (`2026-11-10-add-test-strategy`,
  proposal).
- A `TestMain` that owns its directory on every exit path
  (`internal/plugin/host_test.go:32`): the exit code is computed first,
  the directory removed afterwards, a failed removal is the failure.
- The wait on a pass's state. `awaitRetriage`
  (`internal/triage/ingest_stamp_test.go:204`) polls
  `ReTriageStatusOf` (`internal/triage/retriage.go:326`).
- The serial fallback with a named cause. "Proven-unsafe families stay
  serial: its file is reverted to serial with a comment naming the
  shared state" (`openspec/specs/ci-release/spec.md`, "Parallel where
  isolated").
- A saturated-box rig, tonight, as a lane's scratch script
  (`~/.tmp-ci/pluginq-stress.sh`): busy-loop hogs with their pids
  recorded and killed through a trap on every exit path, the runnable
  count sampled from `/proc/loadavg`, one report line. It has defects of its own on a shared box,
  fixed in section 4.2: a fixed scratch-file name, a "peak" that is the
  last sample, and a CPU busy figure measured system-wide.
- An adversarial table as named tests (the detector protocol's design
  section 5: one failing test per row id) and planted mutants as
  proof (`~/.tmp-ci/pluginq-mut-*.log`: a named mutant, the oracle red).

### 1.2 What is missing

- No document states the tiers, what each may depend on, or the laws.
  `DEVELOPMENT.md`'s verification battery (`:56`) lists five layers
  with no rules for writing a test.
- No contract between a tier's parallelism and a test's budget. Tier 1
  runs every non-server package in one `go test` invocation
  (`justfile:235`), which starts up to `GOMAXPROCS` package processes
  at once; on a box shared by three lanes that is three full sweeps.
- No disposition for any journey red, and no quarantine mechanism in
  either web runner (no expected-failure annotation exists under
  `web/tests`).
- No gate a lane runs builds the docs, and no test compiles a
  generated page as MDX. The plugin reference's compile oracle is the
  detector protocol's, untracked tonight.
- Eight kills from a pidfile without a check; an e2e cleanup that
  deadlocks on a second `Wait()`; a build directory that leaks on a
  failed build; a seed guard that has been inert.

## 2. The tiers, and what each may depend on

The strategy document states this table. "Owns" means the test or its
recipe creates and destroys the resource inside the run.

| Tier | Runner | May depend on | Never depends on | Shape |
| --- | --- | --- | --- | --- |
| Unit (Go) | `go test`, in process | the package's own code, memory, `t.TempDir()` | the network, child processes, the wall clock, other tests' order | any parallelism |
| Integration (Go) | `go test`, the server battery, `t.TempDir()` | a SQLite file it owns (the per-process baseline copy), an `httptest` listener on an ephemeral port, a process it spawned, a container it started | a shared server, a fixed port, the demo's 8670 or `.demo/`, a sibling's state | `t.Parallel()` only when state is owned (`ci-release`, "Parallel where isolated") |
| Web unit (vitest) | `pnpm run test`, jsdom | fakes, the module graph, `tests/setup.ts` | a server, a browser | 20s test and hook timeouts (`web/vitest.config.ts:17`) |
| Journey (Playwright) | `just journey`, one seeded scratch server (`justfile:1304`) | the scratch server's seeded data, stated by the journey itself | a previous journey's remembered state, a fixed port other than the recipe's | `workers: 1`, `retries: 0`, 30s (`web/tests/journey/playwright.config.ts:28`) |
| Visual (Playwright) | `just visual`, the same scratch server (`justfile:1438`) | the frozen clock, reduced motion, UTC and en-US, committed baselines | the host's clock, locale or animations | `maxDiffPixelRatio` 0.001 (`web/tests/visual/playwright.config.ts:40`); baselines refreshed by hand |
| On demand | `just audit-frontend`, `just parity-capture`, the scale family | a seeded demo, a quiet main thread where the probe says so | nothing waits on them | never a gate (the audit recipe's comment, `justfile:1395`) |

Two families of tier sit on top of these: the recipe ladder (Tier 1, 2,
3) decides where a test runs and how often; the kinds above decide what
a test may touch.

THE KINDS ARE DEFINED BY WHAT A TEST DOES, NOT BY THE TIER THAT RUNS
IT. A test that starts a child process, opens a socket, reads a
database file or a container, or reads the wall clock as an input is an
integration test, whichever recipe runs it; a test that does none of
those is a unit test. Tier 1's Go sweep runs both kinds: it already runs
`cmd/testorama`'s e2e tests, `cmd/testorama-srv` and the
`internal/script` pool tests, all of which spawn children and are
integration tests by this definition. So the literal rule "a unit test
does not depend on a child process" holds because such a test is, by
definition, not a unit test, and nothing in Tier 1 is reclassified or
moved. The ladder's recipes are unchanged by the definition.

## 3. The laws, with their rationale

Each law is a requirement: L1, L3, L4 and L7 in
`specs/test-strategy/spec.md`, the concrete shapes of L2 and L5 in
`specs/test-harness/spec.md`, L6 in `specs/ci-release/spec.md`. Each
names the evidence that made it a law and the precedent already in the
tree.

**L1. No oracle waits on a transient state.** A test waits for a
stable fact: a row's value, a pass's state, a child's greeting, a
spawn epoch. Evidence: `TestDefectCaseRuns` inserted moments after a
confirm that starts a detached pass (ledger). The journeys that read
`scrollTop` after a fixed sleep. Precedent: `awaitRetriage`;
`awaitWalkDone` in `scale.e2e.ts:206` ("the container's data-loaded
reaches the match set's total"). SCOPE for journeys: the wait law binds
new code and the named rows (`ds-runs-live.e2e.ts:80`); the 32
existing `waitForTimeout` calls in 12 web test files are LEDGERED in
the proposal's follow-ups list (the master adds it to
`openspec/FOLLOWUPS.md`), not fixed here.

**L2. No test kills or waits by wall clock alone.** A kill is preceded
by a check that the process is the test's (a recorded pid, a verified
executable, a process group it created). A wait ends on a fact; the
clock only bounds how long the fact is awaited. A process is waited on
once. Evidence: the journey recipe's stale pid (ledger); the e2e
cleanup blocked eight minutes in a channel receive in `Wait()` because
a second `Wait()` ran beside the goroutine already waiting
(`master-battery.log` lines 5 to 92; the same hazard the file records
at `cmd/testorama/e2e_test.go:1233` as a data race); eight pidfile
kills unchecked (`justfile:811`, `:855`, `:882`, `:894`, `:927`,
`:1275`, `:1353`, `web/scripts/demo-seed.sh:51`). Precedent: the
port-holder branch that verifies `/proc/<pid>/cmdline` (`justfile:1357`;
a substring match, strengthened in 6.4); the one-wait helper
(`e2e_test.go:1228`); the plugin `TestMain`.

**L3. Every timing bound that is added or widened states its margin
and what it proves.** A bound is written as what it proves plus the
measured quiet time it is a multiple of. GRANDFATHER CLAUSE: the law
binds bounds added or widened from this change on; the Go tests hold
about 544 literal timing bounds without the comment (the review's
count), ledgered and not swept here. Evidence: `TestStackOracle` widened the result wall and
not the job budget (`engine_test.go:429`) and read a clock breach where
it meant to see a stack limit; the warm soak's reuse floor
(`worker_test.go:1210`) was a quiet host's number. Precedent: the B6
budget's header; `soakLimits()`'s comment; the security config's "150 s
covers the cold leg with margin" (`web/tests/security/playwright.config.ts:43`).

**L4. A gate or a security-critical oracle is proven red under a named
mutant.** The mutant is planted in the test or in a scratch copy, the
oracle fails naming it, and the red run is recorded in the change.
Evidence: "Red-probed with the exact historical defect" (the rebind
sweep); "Teeth proven by `TestPerfSmokeBudgetRedsOnSerialWalk`"; the
detector protocol's adversarial table and its `pluginq-mut-*` logs.
The vacuous-pass class this battery keeps fixing: a cgo soak that once
skipped itself on every host (`worker_test.go:101`), a walk with a sites
floor, a vocabulary gate that refuses an empty file list
(`scripts/check-vocabulary.sh:92`).

**L5. Fixtures own their resources.** A fixture that creates a
directory records it before the first fallible step and removes it on
every exit path of the package. A fixture that starts a process records
the pid, starts it in its own process group where it has children, and
ends the group within a stated bound. Evidence: the e2e build directory
leak (ledger); the e2e cleanup hang; the scratch seed refused by a
guard written for another directory (`~/.tmp-ci/plugins-journey-ab/serve-B2.log`).
Precedent: `internal/plugin/host_test.go:32`; the rig's trap.

**L6. Tier 1 is green on a saturated box.** Correctness is promised
under one busy loop per core; the time targets are a quiet box's. The
promise is Tier 1's (the Go sweep, the server slice and the vitest
slice `just test-saturated` runs); Tier 2 joins it only once it has a
rig run of its own (4.1). Evidence: section 1 of the proposal. The
proof is the saturated run (section 4). WHERE IT RUNS: the shared box
only (a CI runner's few cores make one hog per core a different load).
WHAT A TIER MAY ASSUME of the host: the per-package timeout (600 s)
and nothing else.

**L7. No red stays without a disposition.** A red at HEAD carries one
of three dispositions in a committed place before the suite is called
green: fix (this change, with its task), quarantine (with a reason and
an owner, lifted the moment the test passes), or delete (with the
ruling that retired the assertion). Evidence: eighteen journey reds
with none; four web specs "in the long-standing full-vitest red set".
Precedent: the 2026-11-10 round's split into harness defects and routed
product regressions.

## 4. The load contract, the rig and the serial manifest

### 4.1 The contract (RULING R1, reviewed)

A tier promises two different things and says which is which:

- Correctness on a saturated box, for Tier 1. Every test in Tier 1
  passes while one busy loop per core runs for the whole run. A test
  that fails only there is a load-class defect of the test (its budget
  or its oracle), never "the box was busy", and gets a disposition in
  the change that finds it. Tier 1 includes the vitest slice (20 s
  test and hook timeouts), which has never been measured under load:
  the first rig run measures it, and a red there is a load-class defect
  like any other. Tier 2 is NOT in the promise yet: `just
  test-saturated` runs Tier 1 only, so Tier 2's promise waits for a rig
  run of its own (a `check-saturated` recipe, a later change's work).
- Speed on a quiet box. Tier 1's "<5 minutes" and Tier 2's "15 to 20
  minutes" hold when the box is quiet. On a saturated box only the
  per-package timeouts are promised, and one that fires is a failed
  budget to disposition (tonight's fired on a fixture defect, section
  6.1).

WHERE THE CONTRACT RUNS: the shared box only. A CI runner has a few
cores, so one hog per core is a different load there (heavier per
test, lighter in total) and its result is not comparable; the rig is
not a CI leg. WHAT A TIER MAY ASSUME of the host: the 600 s per-package
timeout, and nothing else (no free core, no quiet clock).

Why not bound the gate's own parallelism instead: three lanes cannot
coordinate a shared `-p`, and a test that needs a quiet box is red
every time another lane runs. Why one hog per core and not three: the
ledger's saturation was "load 20 to 30 on 20 cores", which the
one-per-core rig reproduces; the 3 times round stays a lane's private
probe (open question 1, ruled).

REVISED BY R14 (2026-11-28, on an opus advisor's advice the owner
took): the gates CAN now coordinate, not through a shared `-p` but
through `$TMPDIR`, as R12's lock already proved. The two heavy race
batteries, `_test-tier2` and `_test-full`, each take a machine-wide slot
before any work runs (section 17.2; how many slots exist is the
owner's call, pending). What this does
not change: Tier 1 and `testf` stay unlocked, so the saturation
promise above and law L6 are untouched, and a lane's focused run is
never queued behind a gate. The evidence for the revision: two race
suites beside each other turned a five-minute suite into a
fifteen-minute crawl, and the box's load reached 31 on 20 cores
(2026-11-28): the contention class this change exists to remove.

### 4.2 The rig

`scripts/stress-run.sh N <command...>` is the lane's script
(`~/.tmp-ci/pluginq-stress.sh`) with the prefix removed and the changes
demanded by L4 and L5 and by sharing the box with other lanes, whose
hogs are the same `sh -c 'while :; do :; done'`:

- The hogs' pids are recorded and killed through a trap on `EXIT`,
  `INT` and `TERM` (kept). After the stop the script checks THE
  RECORDED PIDS only (`kill -0` on each) and fails when one is left.
  It never counts busy loops by command line: another lane's hogs
  share the box and the same command line, so a command-line count
  fails a clean run on a shared box.
- The saturation check refuses on the COUNT OF LIVE HOGS, never on
  system-wide CPU. CPU busy is measured system-wide, so other lanes'
  load makes a run with no hog of its own look saturated: a run whose
  recorded hogs are not all alive after the settle sleep is refused
  (`stress: refused, <k> of <n> hogs alive`, nonzero exit). The CPU
  busy percent stays in the report as information, never as the gate.
- The report line is kept: CPU busy percent over the run from
  `/proc/stat`, the peak runnable count from `/proc/loadavg`, the load
  average at both ends, the exit code. The peak is a RUNNING MAXIMUM
  (the sampler compares each sample with the maximum so far; the lane's
  script overwrote the file each sample, so its "peak" was the last
  sample). The recipe prints it; a log without the line did not run
  under the rig.
- The scratch file is made by `mktemp` under `TMPDIR` with the script's
  name as the template, never a fixed name (two rigs on one box
  collided on `pluginq-stress.running`).

`just test-saturated` runs `just test` under the rig with `N` equal to
the core count. A change that lands a load-class fix runs the named
tests under the rig before the fix (the red recorded) and after (the
green recorded), then at `-race` on an idle box: the plugin lane's
battery shape (`~/.tmp-ci/pluginq-before-heavy.sh`,
`pluginq-after-battery.sh`).

The rig's own oracles (L4): with the trap removed, an interrupted run
leaves a hog and the script fails (mutant: the stop function emptied;
the check reads the recorded pids, so a second lane's hogs do not
change the verdict); a run that started no hog (mutant: the spawn loop
emptied) is refused on its live-hog count, whatever other lanes load
the box with.

THE RIG'S SIGNAL PATHS, CORRECTED (2026-11-28, the review of stage 1,
by measurement): the project's own procedure is "start the rig in the
background, signal the pid the shell hands back", and on that path the
first shape did nothing until its command ended. Bash defers a trap
while a foreground child runs, so a TERM to the rig alone left every
hog burning for the command's remaining time (up to twelve minutes of
a tier); an INT alone was swallowed, four runs of four ending with
exit 0; a HUP alone stopped the hogs but orphaned the command and
printed a false `rc=0`. RULING: the command runs in the BACKGROUND, in its own process
group, and the rig blocks in `wait`, which a trapped signal
interrupts (the group alone does not cure the deferral; a `wait` a
trap interrupts returns 128 plus the signal, so the trap waits again
for the command's true status after its forward); the recorded
leader pid is verified to be the group leader (`ps -o pgid=` equals
the pid; `setsid` without `--fork` from a non-interactive script,
or `set -m` for a background child, gives that). The `INT`, `TERM`
and `HUP` traps forward the signal to that group by its recorded
leader pid at once, wait a stated bound (law L3's comment form), then
exit `130`, `143` or `129` through the finisher; a command that
outlives the bound is KILLED by its recorded leader pid, in a line.
A KILL of the rig itself, the one signal no trap covers, is closed
from the other side (the amendment's review): each hog checks once a
second that the rig is alive and ends itself when it is not, so
every exit path ends the hogs (oracle: KILL the rig's pid alone, no
recorded hog alive within two seconds; the check does not change the
load contract, one core each). The oracles: each signal
sent to the rig's pid alone with a 30 s command, red on the first
shape (the rig alive five seconds after the TERM, the hog's CPU time
grown; the INT run exit 0; the command's parent become 1), green with
the forward; the forwarding itself has a mutant (the forward removed,
the rest kept), which is the first shape.

Four smaller rulings from the same review: `N` is capped at the core
count (the contract is one hog per core; a by-hand 200 would fork 200
loops); in the stop, a recorded pid whose parent is no longer the
script is not killed (a reused pid would be a stranger), and is named
in a line; alive means the pid exists and is not a zombie, which the
admission needs too (a hog that died unwaited keeps its pid); the
report line is the last line THE RIG prints, and on a red run `just`
adds its own one-line trailer after it, which the recipe's comment
says. No CI guard: nothing invokes the recipe, so its scope lives in
its comment.

PROCEDURE NOTE (the fix round's review): start the rig in the
foreground or under job control; a rig backgrounded with `&` from a
NON-interactive shell ignores INT by POSIX and cannot trap it back,
while TERM and HUP reach it. The script's header says so, and the
lane docs carry the line (section 8's page, task 1.1's paragraph).

### 4.3 The serial manifest (RULING R2, reviewed)

`scripts/test-serial.txt` names Go packages that run one at a time
after Tier 1's parallel sweep, in the manifest's order. The shape
follows the two existing manifests:

- One package path per line; a line that names no directory fails the
  tier; a comment above each entry states the load sensitivity the
  package cannot shed (the oracle is a time; or, by task 3.8's two rows of
  2026-11-29, a COST the package cannot shed, every test migrating a fresh
  database, which the row's reason says in so many words) and cites the saturated
  run that showed it.
- The manifest starts EMPTY. A row is added only by a change that
  shows the test red under the rig after the shapes of section 5 were
  applied, and removed by the change that makes it hold.
- No test is skipped by the manifest: the package runs in full, alone.
- Three definitions the first stage had to choose (ruled by its
  review): an entry is the package's directory from the repo root,
  exactly as `go list ./...` prints it without the module prefix,
  and the recipe prefixes `go list -m` for the exact match; the
  REASON is the block of comment lines directly above the entry with
  no blank between, the header (everything before its first blank
  line) is never a reason and a bare `#` is not one, the guard
  checks the reason's PRESENCE and its content (the load
  sensitivity, the cited run) is enforced in review; an entry the
  parallel sweep does not run (`internal/server`, which has its own
  slice) fails the tier, since the sweep could not drop it and the
  row would run beside another leg; a duplicate entry fails the
  tier (entries compared without their trailing blanks or a carriage
  return; a leading blank still fails the tier at the exact-match
  step, so nothing runs twice).

WHAT THE SERIAL LEG CAN DO, STATED HONESTLY. Under `just
test-saturated` the hogs run for the whole run, serial leg included.
The leg therefore removes only the gate's own parallel sweep (the
other packages competing for the cores); a test whose oracle is a time
still sees a box saturated by the hogs. So the ADMISSION TEST FOR A
ROW is "green in the serial leg under the rig": a package that is red
under the rig even alone is not a manifest row, it is a budget defect
to fix (a manifest row that cannot be proven green hides a red). A
package that is green only on a quiet box does not belong in a tier
that promises saturation.

Why a manifest and not a wider `-timeout`: a timeout hides a budget
that disagrees with the box; the manifest says which budget and why.

### 4.4 Tier 1's recipe

`just test` gains one step after the parallel sweep and before the
server slice: the manifest's packages, each `go test -count=1 -timeout
10m`, serially. Three details, each a RULING:

- THE PACKAGES RUN ONCE. Today the sweep is `go test $(go list ./... |
  grep -v '/internal/server$' ...)` (`justfile:235`); the design never
  removed a manifest package from it, so a row would run twice. The
  sweep's list also drops every package the manifest names, by an
  ANCHORED EXACT MATCH on the full import path (`grep -vxF`, the
  manifest's entries as the pattern file, built after its drift
  guard): an unanchored `grep -v` on an entry like `internal/query`
  would drop its subpackages too.
- NO `-p 1`. For one package `-p` is a no-op, because it bounds how
  many packages build and run at once; the package's own `t.Parallel`
  tests still fan out inside it. `-parallel 1` is NOT meant either: it
  would hide an in-package race that a manifest row is not the cure
  for. A test that is parallel-unsafe by construction is made serial in
  its own file with a comment (5.3), not by a flag. "Alone" means no
  other package runs at the same time.
- ONLY `just test` CHANGES. The manifest is a Tier 1 mechanism; Tier 2
  (`_test-tier2`, at `-race`) does not read it in this change, so the
  phrase "in every tier" is dropped from the spec. Tier 2 gets its own
  leg with its own rig run when it joins the contract (4.1).

The step prints "test(T1): serial packages: none" when the manifest is
empty, so a reader can tell an empty manifest from a broken one.

## 5. The load-class debts, one by one

### 5.1 Three shapes of fix

- (a) Widen the clock that is not the oracle. The test observes a
  breach kind, a key, a greeting; the job budget, the result wall and
  the grace are set wide, as `soakLimits()` does.
- (b) Assert the accounting invariant, not a count that depends on the
  host's speed. "Reused at least half the jobs" and "no retirement" are
  quiet-host numbers; "every spawn explained by a lawful retirement,
  no death, no kill" holds on any host.
- (c) Size the work for a busy host, or make the limit under test the
  only one that can end the job. The shipped-binary pin's slices are
  the precedent.

### 5.2 The rows

| Test | Tonight's words | What it means to observe | Shape |
| --- | --- | --- | --- |
| `TestStackOracle` (`engine_test.go:411`) | `slot_deadline` on two cases | the breach kind `stack_overflow` | (a): widen the job budget too; `stepOracleLimits` (`:300`) is the in-file precedent |
| `TestPoolAnswersTheSpikeGoldenThroughChildren` (`worker_test.go:945`) | 452 of 500 not run | the golden answers byte for byte through children, the spawn off the clock | (b) for the correctness leg; the claim "500 results inside the default slot budget" becomes a stated budget (open question 10) |
| `TestPoolMemoryLimitEndsTheAllocatingChild` (`:1013`) | `RLIMIT_CPU` on the lawful 150MB job | the address-space ceiling: a 150MB string lives, a 1e9 repeat dies | (c): the warm-up's CPU tally rides the child; order or size the jobs so the CPU limit cannot be what ends the lawful one |
| `TestPoolKeepsAWarmChildPerSlot` (`:1083`) | red on 2026-11-26 (the ledger's "warm-child") | the job after the first needs no spawn or handshake | (b): the invariant in place of `Retired != 0` (`:1108`); (a) for the clock |
| `TestPoolWarmSoakHoldsItsHeadroom` and the cgo soak (`:1267`, `:1279`) | `Reused:2` of 40; `RLIMIT_CPU` at job 32 | a warm worker keeps its headroom and does not creep within one life | (b): the invariant in place of `Reused >= Jobs/2` (`:1210`); (c): the sliced workload, so several jobs share one life and the creep oracle keeps its samples |
| `TestSrvSandboxWorkerIsTheReExecdChild` (`sandbox_worker_test.go:134`) | 148 of 200 not run | this flavor's binary started under its ceiling and served | (a): the wide clock its sibling soak uses |
| `TestCompareScanMemoryBounded` (`compare_test.go:536`) | +46MB against 12MB | the digest boundary retains no body text | bisect first (below) |
| `TestE2ECIUploadLive` (the package timeout) | the cleanup hung 8m47s | a fixture, not a budget | section 6.1 |
| `TestDetectorAdversaryG16g...` | the injection lost a race | not this class (the ledger) | routed: the detector protocol's lane makes it deterministic |

Each row's mutant (L4): for (b), a pool whose warm path ends its child
after one job must fail the invariant (already the sandbox soak spec's
scenario "The warm path breaks"); for `TestStackOracle`, a budget at
the default must read the clock breach again (the red run recorded).

### 5.3 The compare memory bound

The ledger reads it as a memory bound "read on a host whose available
memory other processes were consuming". By reading the test, the bound
is a delta of the test binary's own heap across one call
(`compare_test.go:574`), taken in a `t.Parallel()` test (`:537`), so a
sibling test's allocations in the same window count; the same log shows
siblings tearing down ("sql: database is closed") beside it. RULED BY THE
REVIEW: it is parallel-unsafe by construction (a process-wide
`HeapAlloc` read in a parallel package), so the ci-release precedent
applies without waiting for a bisect: the test goes serial with a
comment naming the shared state (the test binary's heap). Task 3.5's
bisect (alone and in parallel under the rig) only confirms it. If it
fails alone too, the digest boundary is leaking and the finding is
routed to the compare's owner with the number.

## 6. The fixture debts

### 6.1 The e2e cleanup deadlocks on a second `Wait()` (RULING R10)

ONE hazard. What the dump says (`~/.tmp-ci/master-battery.log` lines 5
to 92; Go's own `os/exec/exec.go` at about `:757` and `:995`): the test
had failed its own 20 second wait (`e2e_test.go:214` from `:369`) and
was in its cleanup (`:355`), blocked about eight minutes on a channel
receive at `exec.go:995` (`return <-c.goroutineErr`; the channel is
made with a buffer of one value at `exec.go:757`). The goroutine
started at `:358` (`exited <- cmd.Wait()`) is absent from the dump, so
it had returned and taken that one value. The only goroutine in `IO
wait` copies into a raw `*bytes.Buffer` (`bytes.(*Buffer).ReadFrom`),
which the file's `syncBuf` (Write and String only) cannot produce: it
is the server's log buffer (`:119`), the server still alive because its
cleanup runs later. Both waits passed `Process.Wait`; the first
consumed the copier's result and the second blocks forever. That is
exactly the deadlock the comment at `:1233` describes: "a second
concurrent cmd.Wait() races os/exec internals and can deadlock in wait4
(observed as a DATA RACE plus a 20-minute package hang under -race)".
It has no ledger line, only this comment, and it is the "e2e data
race" the dispatch names. The package then sat until the 600 s timeout
took every test in it down.

Seven cleanup closures in six tests carry the hazard (`e2e_test.go:355`,
`:419`, `:536`, `:757`, `:885`, `:908` and `:1139`, each beside a
goroutine already waiting; the tests are `TestE2ECIUploadLive`,
`TestE2EWatchLive`, `TestE2EWatchSIGTERMMidBatch`,
`TestE2ECIUploadWatchRetriesDeadServer`, `TestE2EWatchJournalRestart`
twice and `TestE2ECIUploadWatchDuringContinuousWrites`), and the
server's own cleanup (`:125`) is a single `Wait()` with no goroutine, so
it is not the hazard but takes the same helper for the bound.

THE SHAPE, one helper for every site: exactly ONE goroutine waits on
the command and closes a done channel; the cleanup signals and then
only OBSERVES the done channel, under a stated bound (the one-wait
shape already at the server helper, `:1228` to `:1241`, landed
2026-11-01). That is the remedy for the finding. Two further lines are
DEFENCE IN DEPTH, labelled as such and not as the remedy: the command
starts in its own process group (`SysProcAttr.Setpgid`) and the cleanup
signals the group with `SIGKILL`, so a child of the script ends with it;
and `Cmd.WaitDelay` bounds the wait for I/O after the exit. Both are
standard library. They answer a hypothesis, "a grandchild holds the
pipe", that the evidence above does not show: the dump has one
goroutine in IO wait and it is the server's, not a script's.

Oracle (L4), the named mutant: THE CONCURRENT SECOND `Wait()`. The
test kills the command while its waiting goroutine waits, then calls
`Wait()` again on a test-side bound (the deadlock cannot be asserted
otherwise); at HEAD's shape the second call does not return inside the
bound (red recorded), with the helper no site calls it. THIS MUTANT IS NOT
DETERMINISTIC (corrected twice on 2026-11-28: by the lane that
implemented task 4.1, then by its review, which read the runtime's
source): the hang is a RACE between the second caller and the first's
exit from the wait's internals. Both callers must enter that wait while
its error channel is still non-nil; the copying goroutine's one send
then goes to one of them and the other parks for good (at `exec.go:995`
with no wait delay, at `:1015` one delay later); the caller that loses
the reap reads "no child processes" at once and overwrites the process
state with nil, which is the second data race. A late second caller
returns at once. Reproduced ten of ten by the lane on its scratch test,
five of ten and two of twelve by the review, the wait delay making it
rarer; which call loses varied. This is recorded as evidence, not
asserted as a test: the oracle is the static one, that no site calls
`Wait()` twice. The quoted lines stay as the evidence of the original
dump. With the helper a STATIC oracle reads the fixture's own source
and fails on any `Wait()` outside the helper's one site. THE SAME SHAPES
SIT OUTSIDE THIS ZONE, found by the same lane and sorted by its review;
task 4.1b converts them, and the static oracle takes a list of files. A
second, defence-in-depth oracle: a script that spawns
a `sleep` inheriting its output and ignoring `SIGTERM`; the cleanup
returns within the stated bound and no process of the group remains.
And a `-race` run of the package shows no data race in a cleanup.

### 6.2 The e2e build directory

`testoramaBin` (`e2e_test.go:48`) creates the directory at `:51` and
returns on a failed build at `:59` with `e2eBuild.bin` empty, so the
package's `TestMain` (`sandbox_worker_e2e_test.go:59`) skips the
removal. The shape is the plugin `TestMain`'s: record the directory in
the package variable before the build; the `TestMain` removes it
whenever it is non-empty, on every exit path; a failed removal fails
the run.

Oracle: a mutant build command that always fails leaves no
`testorama-e2e-bin-*` directory under `TMPDIR` (counted before and
after).

### 6.3 The detached re-triage (RULING R5)

`TestDefectCaseRuns` confirms a suggestion (`pattern_preview_test.go:234`),
which starts the detached members pass, then inserts an occurrence the
pass also attaches (`:258`). The ledger offers two shapes: wait for the
pass to settle, or make the fixture not match. RULING: wait on the
pass's state through the house `awaitRetriage`, made a package function
over `*Service` (there is no shared env: `matchEnv`,
`matcher_test.go:20`, and `stampEnv` are separate types, each with its
own copy of the method at `matcher_test.go:95` and
`ingest_stamp_test.go:204`, and both copies call the service's
`ReTriageStatusOf`); the test's intent is the base resolution
over matching occurrences, so an un-matching fixture would test
something else. The wait is on a stable fact (L1): the state leaves
`running` (`retriage.go:76`).

Oracle: the mutant is the wait removed; the test is run `-count=200`
under the rig and must stay green with it, and is allowed to show the
`UNIQUE constraint` without it (the ledger's one-in-ten shape).

THE ORACLE, CORRECTED (2026-11-28, the review of `d17182fe`, by
mutation): the `-count=200` red is EVIDENCE, not the oracle. Without
the wait a run of 200 is green three times in four (the lane: 7 of 7
runs red, 10 of 1,400 iterations; the review: 0 of 200, 1 of 600), and
with the wait anchored on the wrong fact, the kick's registration
(`!= ReTriageIdle`) instead of the pass's completion, 200 of 200 pass.
No repeat count makes an oracle of a probabilistic red; law L4's "fails
naming it" means deterministically. RULING, by 4.1's: the pin is
STATIC (task 4.3b), a test that reads the helper's own code: its
`wait.For` closure calls `ReTriageStatusOf` and compares `.State` with
`ReTriageRunning`. In a widened window (a 20 ms scratch sleep before
the pass's first scan) the wrong anchor is 18 of 20 red and the landed
wait 20 of 20 green, at load 40: the wait is load-bearing and rightly
anchored; the window it closes is the few milliseconds between the
result row and the occurrence row, which the pass (11 to 19 ms)
normally finishes first. The bound is right: 5 s leaves a margin of 8.7
under `-race` at load 14, where the design example's 2 s would have
left 3.5. The static pin proves the helper's ANCHOR; that every
caller waits before its write has no oracle, which is open question
12's whole case (ruled lawful under law L4 by the amendment's review,
with this scope said).

OPEN QUESTION 12 (for the owner, at this amendment's review): a HOLD
POINT in `retriage.go`, nil in production, like the plugin slice's in
`spawnAndHandshake`, would let one behavioural oracle cover every
detached-pass test in the package deterministically. It is a product
file, read-only under section 10, so it is not done here. Its case, the
review's: every one of the 29 callers reaches the wait with the pass
still in flight (a 1 ms bound fails all 18 tests), but for 21 calls in
11 tests the wait is house discipline against a race that did not fire
in one run (a shim that waits for nothing leaves them green); a hold
point is what would let one test hold that window open on purpose.

### 6.4 The pidfile kills (RULING R11)

THE INVENTORY. Eight sites read a pidfile and signal the pid with no
check:

| # | Site | Pidfile | What the pid should be |
| --- | --- | --- | --- |
| 1 | `justfile:811` (`_demo-live`, the stale watcher) | `.demo/agent.pid` | `./.demo/testorama`, argv `watch` |
| 2 | `justfile:855` (`_demo-live`, the watcher after its cycle) | `.demo/agent.pid` | the same |
| 3 | `justfile:882` (the SSE stop in `demo`) | `.demo/sse.pid` | `curl`, argv `/api/v1/events` |
| 4 | `justfile:894` (`_demo-stop`) | `.demo/serve.pid` | `./.demo/testorama`, argv `serve` |
| 5 | `justfile:927` (`_demo-clean`, a loop over three pidfiles) | the three above | one expectation per pidfile |
| 6 | `justfile:1275` (`dogfood-clean`) | `.dogfood/serve.pid` | `./bin/testorama`, argv `serve` |
| 7 | `justfile:1353` (`_journey-stop`) | `.journey/serve.pid` | `./.journey/testorama`, argv `serve` |
| 8 | `web/scripts/demo-seed.sh:51` (the reset mode) | `.demo/serve.pid` | `./.demo/testorama`, argv `serve` |

The ninth, `justfile:2030` (the security recipe's trap), is RULED
EXEMPT: its `$work` directory is removed and recreated at the start of
the recipe (`rm -rf "$work"; mkdir -p "$work"`), the pid is the `$!` of
the recipe's own subshell, and the trap runs in the shell that started
it, so no earlier run's pidfile can be read there. The exemption is
stated in the requirement, not left to the word "every". (The demo
recipe's sites 2 and 3 also read a file written moments earlier by the
same run, but in a directory that persists across runs; they take the
check because it is cheap and keeps the rule one rule.)

THE CHECK. The port-holder branch (`justfile:1357`) greps `.journey/
testorama` as a substring of the command line, and the server runs as
`./.journey/testorama`, a relative path, so its command line names no
worktree: the match is true of any worktree's journey server. The check
that can actually tell "this worktree's" is the process's executable,
not its argv: `readlink /proc/<pid>/exe` (with a trailing ` (deleted)`
stripped, because the recipe rebuilds the binary over the same path and
a stale server then reads as a deleted inode), compared with
`$(pwd)/.journey/testorama` (or the site's own path). There is NO
`/proc/<pid>/cwd` fallback: a cwd match is true of every process
started from the worktree root (the user's shell, an editor, `go test`,
another lane's recipe), so a stale pidfile naming a reused pid would
justify a signal, the failure this section exists to prevent. It is
never needed either: for the user's own processes the executable is
readable, and it is unreadable only for another user's processes, whose
cwd is unreadable too. A pid whose executable is unreadable is
somebody else's and is left alone.

One script, `scripts/stop-recorded-pid.sh <pidfile> <expected-exe>
[<argv-marker>]`, takes a PER-SITE EXPECTED COMMAND, because the
watcher and the SSE capture are not servers: the watcher is the same
binary with `watch` as its first argument (the argv marker, read from
`/proc/<pid>/cmdline`) and the SSE capture is `curl` (its expected exe
is `readlink -f "$(command -v curl)"`) WITH the argv marker
`/api/v1/events`, because "the exe is curl" alone matches any `curl`
on the shared box. It signals only on a match,
otherwise prints that the pid is somebody else's and leaves it, and
exits 0 so a recipe continues to its port-holder check where one
exists. The port-holder branch of sites 4 and 7 takes the same
executable check in place of its substring grep.

Oracle (L4, a destructive path): a pidfile naming a sleeping process
whose executable is not the site's; the script must not signal it and
must say so, at each of the eight sites. The mutant: the check
removed from one site shows the sleeper signalled (the red recorded).

### 6.5 The journey scratch state and a seed guard that has been inert (RULING R9)

Two findings from the A/B logs, both in `web/scripts/demo-seed.sh`'s
guard (`:1` to `:13`) as the journey recipe calls it (`justfile:1331`,
with `DEMO_DIR=.journey`):

- The guard measures the wrong number. `du -m "$GUARD_DIR/data"`
  prints one line per subdirectory with the total LAST (today
  `.demo/data` prints `1 .demo/data/tus-staging`, `1 .demo/data/tmp`,
  `1335 .demo/data`), so `cut -f1` yields several lines and the
  comparison errors (`line 8: [: 1` then `1: integer expression
  expected`), which made the `if` false and the guard pass silently.
  Seven of tonight's logs show it (`seed-A`, `seed`, `serve-B`,
  `serve-final`, `serve-final2`, `serve-final3`, `serve-final4`). A
  one-line read by `head -1` is NOT the fix: it would compare a
  subdirectory's size (the first line); `serve-B2.log` shows the
  blob read printing `79`, `79`, `79` on three lines (subdirectories).
  The fix is `du -sm`, one line, the total. The
  guard protects the OWNER'S `.demo` data from being wiped, and it has
  been silently inert there too, not only for `.journey`; the fix
  restores a protection the owner thought they had.
- The database read is a single file and is right: the same guard
  refused the scratch seed on it ("carries 336MB db + 79 ...",
  `serve-B2.log`). The scratch directory is the recipe's own and grows by
  design ("data kept", `justfile:1365`), so a guard written for the
  owner's `.demo/` data eventually fires on it. Its message also names
  `.demo` whatever directory it measured.

The shape: the journey recipe owns its scratch state (L5) and passes
`DEMO_FORCE=1` to the seed for `.journey/`, with a comment saying why
no owner data can be there; the guard's size reads use `du -sm` and its
message names the directory it measured.

## 7. The journey debts

### 7.1 The eighteen, and the family's nineteenth

From `full-A.log` and `full-B.log` (design reads each error; "source"
means a grep of `web/src` at HEAD). Classes: shared state, stale spec,
true red, wall-clock read, not settled, precondition. A row the logs
and the source do not settle is "not settled": isolate first, edit
nothing, and never guess a class. Failing-line convention: every row
and every citation of a journey names the line of the FAILING
assertion (row 4 is `:466`; its test starts at `:441`).

| # | Journey | Tonight's error, shortened | Class | Disposition | Ground |
| --- | --- | --- | --- | --- | --- |
| 1 | `attachmentBack.e2e.ts:69` | `waiting for getByTestId('tree-group-by')`, 30s timeout | not settled | isolate first, no edit | log; source: the red is at `:69`, on `tree-group-by`, which exists; `:70`'s `tree-group-suite` is NOT stale, the testid is built dynamically (`tree-group-${g.value}`, `ResultsTreeSidebar.vue:1236`) and the value `suite` exists (`:185`) |
| 2 | `attachments.e2e.ts:51` | `[data-testid^="att-chip-"]` never visible | not settled (the testid exists, `AttachmentChip.vue:728`) | isolate first | log; source |
| 3 | `audit-cells.e2e.ts:231` | `.rp-statusrow` rung `1`, expected `2` at 390 | not settled (the cell's own premise, `:226`) | route after isolation: the frontend audit's owner | log; source |
| 4 | `audit-cells.e2e.ts:466` | under-44 boxes on the defects surface | true red (the ledger's smaller controls) | quarantine, reason and owner (the 44px change) | log; ledger |
| 5 | `ds-runs-live.e2e.ts:82` | `scrollTop` 123, expected above 300, after `waitForTimeout(400)` | wall-clock read | fix: wait on the scroll position as a fact | log; source `ds-runs-live.e2e.ts:80` |
| 6 | `hiding.e2e.ts:54` | `.rp-confirm, [aria-labelledby="rp-hide-title"]` not found | stale spec | fix: the dialog's current selector | log; source: no `rp-hide-title` |
| 7 | `listsMobile.e2e.ts:167` | `.pop.menu.teleported` not found | stale spec | fix: the menu's current selector | log; source: `class="pop menu"` |
| 8 | `live-merge.e2e.ts:130` | `tree-node-streamed_case_15` never visible | not settled (a remembered grouping suspected) | isolate first | log; `attachmentBack.e2e.ts:67` |
| 9 | `nav.e2e.ts:73` | URL expected `/projects/demo/testruns`, received `.../projects/audit-pills/testruns` | shared state | fix: the journey states its project | log; source |
| 10 | `nav.e2e.ts:82` | the same, `testcases` | shared state | fix | log |
| 11 | `nav.e2e.ts:93` | the same, `defects` | shared state | fix | log |
| 12 | `nav.e2e.ts:105` | the same, `dashboards` | shared state | fix | log |
| 13 | `nav.e2e.ts:139` | `a.ref ci-nightly#1` never visible | shared state | fix | log |
| 14 | `nav.e2e.ts:253` | aria-label expected `Test runs (N new test runs?)`, received `Test runs, 1 new test run` | stale spec | fix | log; source: `navBadges.ts:128` |
| 15 | `nav.e2e.ts:333` | the same, the bottom bar | stale spec | fix | log; source |
| 16 | `report.e2e.ts:49` | `report-back-btn` expected disabled | not settled | keep "not settled" until isolation explains the defect selection; no edit | log; source: there is no disabled binding (`onBackButton` falls through to the runs list, `TestRunReportView.vue:793`), but the failing button reads "Back to the defects list", which `backLabel` produces only when `selectedDefectId` is set (`:807` to `:809`, `:816`), so the walk is not where the test thinks; a rewrite to "enabled" alone would hide that |
| 17 | `report.e2e.ts:258` | `localStorage 'tor.report.treeWidth'` expected `560`, received null | stale spec (the key maps to `split.report`, `prefs.ts:170`) | fix: read the preference, or keep `:260`'s reload assertion | log; source |
| 18 | `scale.e2e.ts:151` | `Test timeout of 900000ms exceeded`, 15.0m in both legs | precondition (two `go run` compiles, 10k results; its note says 1 to 3 minutes) | fix (RULING R7): the seed leaves the timed test for the recipe | log; source `:146` |
| 19 | `scale.e2e.ts:495` (leg A), `:571` (leg B) | `probe: box too busy to sample (idle floor 67.59ms > 22ms)` | precondition (`:268`, by design) | route to its own recipe with the precondition stated (RULING R6, FOR REVIEW) | log; source |

None is deleted. Every journey exists for a regression that shipped
(its own header says so); a journey whose assertion a ruling retired
would be the only lawful delete, and no such ruling is in the ledger.

THE ISOLATED RUN (2026-11-28, task 5.1: a `git archive` copy on a quiet
box, each of the ten files alone against a freshly seeded server; the
full table with its sources is the lane's evidence, kept under the temp
root as `ats-w-evidence/TABLE.md`). Every "not settled" row is settled:

| # | Settled by the run | Now |
| --- | --- | --- |
| 1 | not state: a stale spec, the tree head is folded at 390 (`ResultsTreeSidebar.vue:245`, `:1204`) | task 5.7 |
| 2 | not state: a stale selector, the Summary step list renders a hidden twin and `.first()` lands on it | task 5.7 |
| 3 | not state: the cell's premise, full numerals fit at rung 1 now | routed to the frontend audit |
| 4 | not state: a true red | quarantined by task 5.5: the file alone 4 passed, 1 failed (row 3), 1 expected-failure; the suite reads true; the planted pass fails naming the test |
| 5 | not the clock: the precondition, the fresh list scrolls 123 px so `> 300` is unreachable | fixed by task 5.3 |
| 6, 7, 14, 15, 17 | not state: stale specs and selectors, source lines cited in the tests | fixed by task 5.4 |
| 8 | not a remembered grouping: stale by ruling, the new-items law holds the arrival in the pill | task 5.7 |
| 9, 11, 12, 13 | green alone, red only in the suite: the mechanism of 7.2 | fixed by task 5.2 |
| 10 | red alone at another line: the mechanism, plus the virtual cases window | fixed by task 5.2 |
| 16 | red alone with another label: the back button is never disabled, and the suite's "Defects" label is the defects tab's own pick (`:1868`) | task 5.7 |
| 18 | not state: the seed sits inside the timed test | task 5.6 |
| 19 | leg A green alone (floor 16.61 ms); leg B is row 18's consequence | task 5.6 |

Two rows red only ALONE, both state dependent and both outside the
eighteen, were settled in the same run and fixed with task 5.2:
`report.e2e.ts:78` (the grouping tabs walk depends on the pick it finds)
and `report.e2e.ts:297` (the tag popup on its second open). The suite,
serial, went from 55 of 76 passing in 27 minutes to 66 of 71 in 5.5
minutes with the scale family set apart; the five that remain are rows
1, 2, 3, 8 and 16, and the scale family's are 5.6's.

### 7.2 Preconditions (the shared state class)

THE MECHANISM IS SETTLED (2026-11-28, by task 5.1's isolated run), and
it is NOT a preference on either side. The leak is the PROJECTS
LISTING'S ORDER plus the shell's fallback: the server lists ungrouped
projects by id (`internal/query/service.go:2041`); `audit-cells` seeds a
dedicated project `audit-pills`, which sorts before `demo` (the listing
goes from `['demo', 'mobile']` to `['audit-pills', 'demo', 'mobile']`);
on the global overview (`/projects`) the rail's section links fall back
to the first known project (`App.vue:321`), so in a fresh, empty-storage
context the rail's links already read
`/spaces/general/projects/audit-pills/...`, the preferences API answers
an empty list, and `nav` run after `audit-cells` reds on those URLs (6
passed, 7 failed). The first reading, refuted before the run confirmed
it (the shell remembers the last project as a preference), does not
hold:
`_lastProject` lives in the DEVICE bucket (`web/src/stores/prefs.ts:68`,
`setLastProject` at `:548` to `:552`), which is per-browser storage,
and every journey runs in a fresh Playwright context (no
`storageState`), so it cannot carry `audit-pills` from one test to the
next. The leak, if the logs' URL is the leak, must be SERVER-SIDE: an
account-bucket preference on the shared anonymous principal (the
journey server runs `auth=none`), or a server default. A comment
already in the tree says a server-side memory exists for another pick
("the grouping pick is remembered server-side", `attachmentBack.e2e.ts:66`).
`audit-cells` seeds and walks into its own project
(`audit-cells.e2e.ts:77`, "a DEDICATED audit-pills project, never
demo"); `nav.e2e.ts`'s journeys click a sidenav item from `/projects`
without walking into `demo` first; `nav.e2e.ts:17` to `:24` already
normalizes one such preference (the rail's collapsed state) for the
same reason. Task 5.1's isolated run settles the mechanism; THE REMEDY
HOLDS WHATEVER IT IS.

The shape: every journey's `beforeEach` states the world it needs
(the project, the rail, the grouping) and sets it, or the journey walks
in by URL. `helpers.ts` gains one helper, "enter project `<id>` by
URL", used by the journeys that assume `demo`.

### 7.3 Waits

`ds-runs-live.e2e.ts:80` sleeps 400ms and reads `scrollTop`. The shape
is L1: `expect.poll` on the scroll position, and the row-count
precondition stated (a list long enough to scroll). The wait law is
scoped to new code and the named rows: the 32 other `waitForTimeout`
calls in 12 web test files (the proposal's follow-ups list) are
ledgered, not fixed here, so the other journeys are NOT said to "already
wait on facts".

### 7.4 The quarantine (RULING R3, reviewed)

- A quarantined test carries an in-file expected-failure annotation
  naming the reason and the owner, and the mechanism is the form that
  RUNS the test and fails the run when it passes: `test.fail()` in
  Playwright, `it.fails` in vitest. `test.fixme` is NOT a quarantine:
  it skips the test, so it never runs and can never report an
  unexpected pass, which is the self-expiry this ruling promises. The
  gate does not count a quarantined test as red, and a run in which it
  passes is a FAILED run that names it, so the quarantine is lifted.
- `scripts/check-quarantine.sh` walks both runners' trees for the two
  forms it greps for (`test.fail(` in `web/tests/**/*.ts`, `it.fails(`
  and `test.fails(` in `web/tests/**/*.spec.ts` and `web/src/**` specs)
  and fails on one without a reason or an owner on the marker comment
  beside it; it also fails on any skip that carries a quarantine
  marker, a skip is not a quarantine: both fixme forms
  (`test.fixme(`, `test.describe.fixme(`), `.skip(` and its `skipIf`
  and `skip.each` forms, and `todo(`; a blank before the parenthesis
  is the same call (the fix round `8fe505da` and the re-check's
  conditional skip, `63525941`); it prints the count.
  It runs in `just check`'s web slice beside the vocabulary gate, whose
  rule it copies: keep the list short; an entry dies when its reason
  does (`scripts/check-vocabulary.sh:26`).
- The ledger of record is design section 7.1's table until each row is
  lifted; the annotation carries the row's number.

Why in-file and not a manifest the runners read: a manifest needs
code in both configs to skip by list; the annotation is the runners'
own contract and sits beside the test it silences.

### 7.5 The scale family (RULINGS R6 and R7, FOR REVIEW)

- The probe is honest by design: it refuses to measure when the idle
  floor exceeds 22ms (`scale.e2e.ts:268`). In an always-on gate that
  refusal reads as a product failure. The family leaves the journey
  gate for `just scale`, which measures the floor first and reports
  "not measurable on this box now" with the load, and fails only on a
  measured breach. RULED BY THE REVIEW (open question 5): leave the
  gate; the probe refuses by design and a shared runner reports "not
  measurable". A scheduled quiet run stays the owner's call.
- The seed is a fixture: it moves to the recipe (idempotent, as
  `seed-journey.sh` is), with its own bound and a progress line, so no
  timed test waits on two compiler invocations.

## 8. The web specs red at HEAD

| Spec | Red | The ledger's line | Disposition |
| --- | --- | --- | --- |
| `tests/defectsFrameV3.spec.ts` | 16 | "fails 16 tests at pure HEAD" (2026-11-26) | STALE SPEC, fixed `b3ddedf0`: a group-by dropdown retired at `21f196f4` for the button rail (`RegistryLane.vue:1434`), and a list width under a key the settings redesign retired for `split.defects` (`useSplitWidth.ts:55`, `:107`); one intra-file spy leak fixed by L1 |
| `tests/navRailGeometry.spec.ts` | 1 | expects `--tor-nav-rail-w: 56px` in the token block | STALE SPEC, fixed `b3ddedf0`: the token sheet split at `dcdd7d9c`, the width in the second root block (`tokens.css:256`) |
| `tests/navRailOwnerRound.spec.ts` | 3 | the popover's `.nav-info-tip` expected `position: absolute`; two empty wrappers (both the tip, `:203` and `:233`: a correction) | STALE SPEC, fixed `b3ddedf0`: the tip on the popover's body-level layer since `635e4877` (`NavInfoItem.vue:79`, `layers.ts:28`) |
| `tests/runGlobalsParity.spec.ts` | 1 | a computed reads `route.query` with no route in the mount | STALE SPEC, fixed `b3ddedf0`: the fold given `useOverlayRoute` at `580c649a` (`RunGlobalsFold.vue:98`); pinia for the theme |

Task 6.1 runs each alone at the next quiet battery. A spec that passes
alone and fails in the file set is an order dependency (L1); one that
fails alone is either a stale spec (fix, red then green, as the icon
ledgers were at `fef09d78`) or a product red (route with the evidence).
None is deleted without the ruling that retired its assertion.

## 9. The docs gate

### 9.1 The docs build joins Tier 2 (RULING R8)

`_ci` gains `_docs-build` (`justfile:633`): the versions check, the
strict Docusaurus build, the explorer-assets check. Cost: 158 seconds
on a quiet box tonight, against Tier 2's 15 to 20 minutes.
`_docs-install` self-heals a fresh clone. `just check fast` (the lane
inner loop) is unchanged.

Why Tier 2 and not only Tier 3: Tier 2 is the gate a lane runs and CI's
PR gate; Tier 3 runs on main, after the red has landed. Tonight's two
reds sat in a committed tree for hours with every Tier 2 gate green.

THREE CONSTRAINTS, from the review:

- SEQUENCING. HEAD is red today: `docs-site/docs/reference/plugins.md:47`
  carries the bare `plugin:<slug>`, and the fix is in the detector
  slice's uncommitted tree. Task 7.1 runs AFTER
  `add-detector-plugin-protocol` lands; a gate added before it fails
  `just check` on a page this change does not own. Section 7 of the
  tasks is therefore not independent of the rest.
- THE PR JOB CANNOT BUILD DOCS TODAY. `.github/workflows/ci.yaml` installs
  pnpm, node and the docs-site dependencies only `if: github.event_name
  == 'push'` (`:51` to `:66`); the PR job runs `just check` without
  them. RULED: the workflow joins zone J, and those three install steps
  run on pull requests too (the cost is one install per PR job, cached
  by the `cache: pnpm` already configured); the PR claim in the
  ci-release scenario stays. The alternative, dropping the claim, would
  leave the gate local-only and the PR gate the very place the
  unbuildable docs got through.
  CORRECTED (2026-11-28, on the advisor's reading of the job): moving
  the three install steps is not enough. They must also move ABOVE the
  Tier 2 step (`:38` to `:41`), and the web install joins them, because
  `_ci` calls `_web-vitest` (`justfile:680`), which needs pnpm and the
  web dependencies. AND the job has never run: no pull request has
  been opened and no workflow run exists (`main` holds one commit),
  so the two docs reds passed the LOCAL Tier 2. By the owner's process
  decision (section 9.3) the edit stays in this change for the merge
  and has no effect until a pull request exists; its oracle reads the
  step order from the file.
- THE GATE WRITES TRACKED FILES. `_docs-build`'s prerequisites include
  `_docs-changelogs`, `_docs-api` (which writes
  `static/openapi-specs/current.json` from an in-flight
  `api/openapi-v1.json`) and `_docs-cli` (which writes `docs/reference`).
  RULED: TIER 2 REGENERATES BY DESIGN, and no non-writing variant is
  built. The why: the failure class this gate exists for is a
  generator emitting a page that does not compile, so the build must
  compile what the generators emit NOW; a non-writing variant would
  build the committed copy and miss exactly that. The writes are
  tracked-file churn in the lane's own worktree, never a landed change
  by themselves: the master lands by strict pathspec, so a regenerated
  file enters a commit only when the change owns that generator or
  that spec; a regeneration that differs from HEAD is the drift gate's
  finding for the owner of the generator (rule 3 is about who edits a
  file, and the gate edits generated files only).
  THE LANES SHARE THE WORKING TREE (`justfile:1451`: "never the working
  tree (lanes share it)"; this tree holds the detector slice's
  uncommitted files beside this change's own), so the writes are NOT
  harmless on their own: two lanes running `just check` at once both
  regenerate `docs/reference/{cli,config}.md`, the changelog and spec
  copies, and both run Docusaurus, two writers on
  `docs-site/.docusaurus` and `docs-site/build`, with spurious reds from
  a gate clobbering itself, the contention class this change exists to
  remove. RULED (R12): the `_docs-build` recipe ITSELF takes an exclusive,
  descriptor-held `flock` on `$TMPDIR/testorama-docs-build.lock` before
  its first step (not only when `_ci` calls it: a lane that runs `just
  docs build` by hand writes the same files). The lock is held on an open
  descriptor (`flock -x 9` with `9>file`, or `flock file cmd`), never
  judged by the file's existence, so the kernel releases it on any exit,
  `SIGKILL` included. The descriptor is inherited by the build's
  children on purpose, as 17.2's slots are: the lock frees when the
  holder's whole process tree has ended, so a build whose shell is
  killed while its generators still run keeps the lock until they end.
  No recipe removes the lock file, for the reason 17.2 gives for slot
  files: a deleted file is a new inode, and two builds would run under
  one lock. `TMPDIR` is one directory for every worktree of
  this machine, so separate worktrees wait on each other too: that is
  conservative and intended. The second lane WAITS rather
  than clobbers, and the wait is printed. ALTERNATIVE NOT TAKEN: a
  per-run output directory (`docusaurus build --out-dir "$(mktemp -d)"`)
  removes the build-directory writer but not the tracked regenerated
  files, and risks a stale or shared generated cache
  (`docs-site/.docusaurus`) leaking between runs; the lock covers both
  writers.

### 9.2 Every generated page compiles as MDX

The docs spec's drift gate checks that names are present, not that the
page compiles (the detector protocol lane's finding). The law: each
generator package carries a compile oracle for its page beside its
drift test, in Tier 1: the dependency-free scanner (no bare `<` outside
a code span, a fence or a comment) always, and the docs site's own
`@mdx-js/mdx` with the loader's plugins when the toolchain is
installed. The plugin reference's oracle is the detector protocol's
(`internal/plugin/docs_mdx_test.go`, untracked tonight); this change
adds the CLI and config references' in `cmd/gendocs-cli`.

Oracle (L4): the mutant is a bare `<slug>` in a scratch copy of the
page; the scanner and the compiler both fail naming the line.

### 9.3 The committed-tree battery is the last gate, and gains a docs leg (RULING R15)

The committed-tree battery, the master's catchup after each landing on
a pristine copy of HEAD, kept docs out (`justfile:1453`) for two
reasons: the network install, and `showLastUpdateTime: true`
(`docs-site/docusaurus.config.ts:111`), which needs history an archive
lacks. RULED BY THE OWNER (2026-11-28): the battery gains a docs leg,
and it is the LAST GATE. The owner's process decision, verbatim and
whole (the final review found it truncated here):
"Currently we are building the initial version, therefore it is okay
to not have a PR for all changes. Commits are needed. When everything
is good we merge into main. But first finish all open tasks and then
we start with refactoring and bugfixes" So no pull request exists and CI is
dormant by choice; nothing checks a committed tree except this
battery, and a pathspec landing can leave the committed tree without
a regenerated file the working tree had. A Tier 2 green in the working
tree does not prove the commit builds.

THE SHAPE: one recipe, `just battery-docs [SHA]` (task 7.3), which
`just check committed-full` (`_check-committed-full`, `justfile:1461`)
invokes outside its archive subshell, which has no `.git`, with the
sha passed in, and which the master runs by hand after a
landing that touches no Go. It makes a `git clone --local` of the
repository under `$TMPDIR`, checked out at the named sha (the default
is the caller's `git rev-parse HEAD`: the landed commit, never "the
branch", which another lane's commit can move), installs the web and
docs-site dependencies there with `pnpm install --offline
--frozen-lockfile` from the machine's shared store (hard links, no
network; an offline install that misses the store FAILS naming the
install and never falls back to the network), and runs `_docs-build`
WHOLE, its generators included: a fresh clone lacks the gitignored
generated inputs (`docs-site/api/`, `static/schemas`, the changelog
pages, the explorer copy, the CLI staging), so the three build steps
alone would fail for the wrong reason. The generators rewrite the
tracked reference pages in the clone, so the build compiles what the
commit's GENERATORS emit; and because that regeneration would also
repair a page the landing forgot to regenerate, the leg's last step
fails on any tracked-file drift in the clone (`git status --porcelain`
not empty), naming the file. Cost: three to four minutes, measured under load 6 to 12 (2026-11-29, `056a4cd9`: 173 to 216 s; the first figure, about three minutes, was a quiet-box estimate)
(the advisor's estimate; the task prints the measured time). It runs
after EVERY landing: a docs-only landing, a guide page with a broken
link, is exactly where the leg matters.

Why a local clone and not the working tree: the working tree holds
other lanes' uncommitted files; the clone holds exactly the commit.
Why not simply open a pull request: the owner's call, deferred with
the merge; the pull-request job's edit (task 7.1) stays in this change
so the job is right the day the pull request is opened.

## 10. The zone map (one owner per file while this change is in flight)

- Zone D, docs: `docs-site/docs/developers/test-strategy.md` (new),
  `docs-site/sidebars.ts` (one item), `DEVELOPMENT.md` (one link).
- Zone J, recipes: `justfile` (`test`, `_ci`, `testf` and the two
  race batteries `_test-tier2` and `_test-full` for tasks 2.5 and 2.6,
  `test-saturated`, `battery-docs` (new, task 7.3),
  `_demo-live`, `_demo-stop`, `_demo-clean`, `dogfood-clean`,
  `_journey-stop`, `_journey-serve`'s seed line, a new `scale`),
  `scripts/stress-run.sh` (new), `scripts/test-serial.txt` (new),
  `scripts/check-quarantine.sh` (new), `scripts/stop-recorded-pid.sh`
  (new), `web/scripts/demo-seed.sh` (the guard and the pidfile kill),
  `web/tests/journey/seed-journey.sh` (the scale seed, if R7 holds),
  `.github/workflows/ci.yaml` (the PR job's docs toolchain, 9.1).
  ZONE J OPENS AFTER `add-detector-plugin-protocol` LANDS: the
  `justfile` is shared with that slice's uncommitted `_journey-serve`
  edit, and a shared file has exactly one owner at a time (AGENTS.md
  rule 3), so this is a sequencing constraint, not a split.
- Zone P, the pool: `internal/script/engine_test.go`,
  `internal/script/worker_test.go`,
  `cmd/testorama-srv/sandbox_worker_test.go`. Test files only.
- Zone Q: `internal/query/compare_test.go`. Test file only.
- Zone S (task 3.8): `cmd/testorama-srv/startup_test.go` and the
  test files of `internal/auth` and `internal/ingest` that 3.8's
  disposition names (test files only; the lane names each file in its
  record before it edits, and the master checks that no live lane
  holds it), and `internal/query/fts_test.go` (3.8's row by the pool fix
  round's finding, 2026-11-28).
- Zone E: `cmd/testorama/e2e_test.go`,
  `cmd/testorama/sandbox_worker_e2e_test.go`, and by task 4.1b the six
  more e2e files that carry the same shapes:
  `cmd/testorama/testo_e2e_test.go` (the double wait),
  `cmd/testorama/tus_e2e_test.go` (an unbounded observe and a single
  unbounded wait), `cmd/testorama/autodiscovery_e2e_test.go`,
  `cmd/testorama/configfile_e2e_test.go`,
  `cmd/testorama/upload_url_e2e_test.go` and
  `cmd/testorama/mcp_e2e_test.go` (a single unbounded wait each).
  Test files only.
- Zone T: `internal/triage/pattern_preview_test.go`,
  `internal/triage/ingest_stamp_test.go`,
  `internal/triage/matcher_test.go` (the helper becomes a package
  function over `*Service`, so all three files edit). Task 3.7 adds
  `internal/triage/plugindetector_trigger_test.go` and
  `internal/triage/seed_job_test.go` (the seed tests under load),
  AFTER `add-detector-plugin-protocol` archives: they are that
  slice's files until then. The files are
  disjoint from `add-detector-plugin-protocol`'s source files, so
  editing is free (open question 11, ruled). Task 4.3b (2026-11-28,
  the slice ARCHIVED, so its two files are free too) adds the seven
  files that hold the 29 callers of the shim: `categories_test.go`,
  `custom_patterns_test.go`, `detector_fixround_test.go`,
  `detector_test.go`, `lifecycle_codereview_test.go`,
  `subject_runs_test.go`, `suggestions_lifecycle_test.go` (all under
  `internal/triage/`, test files only). Task 4.3b adds
  `internal/triage/retriage_wait_pin_test.go` (new, the static pin).
- Zone W: `web/tests/journey/*.e2e.ts` (the ten files of section
  7.1), `web/tests/journey/helpers.ts`,
  `web/tests/journey/playwright.config.ts`, `web/tests/journey/scale.e2e.ts`
  (the family; how its runner is split from the journeys is the
  implementer's choice), the four web specs of section 8.
- Zone G: `cmd/gendocs-cli` (the compile oracle for the CLI and config
  references).
- Zone H, the one wait helper (R13): `internal/testutil/wait`, a new
  test-only package, its source and its tests (task 3.0). It is its
  own zone because zones P, Q, E and T import it while it is written.

READ-ONLY: every product file (`web/src/**`, `internal/**` and
`cmd/**` non-test, EXCEPT zone H's package `internal/testutil/wait`,
a test-only package that ships no product code); `internal/plugin/` in full (the detector protocol's
zone P, its compile oracle included); THE JOURNEY RECIPE'S PLUGIN PLANE
only (the `.journey/plugins` and `.journey/conf` build and write steps
and the `TESTORAMA_CONFIG_DIR` env of `_journey-serve`, `justfile:1312`
to `:1318`, the detector protocol's task 10); the `_ci-release` battery
beyond what section 9 adds. The range is narrowed from the whole
`_journey-serve` recipe (`:1304` to `:1337`) because task 4.5 edits the
seed line inside it (`justfile:1331`, `DEMO_FORCE=1` for `.journey/`);
that line is not part of the plugin plane, and zone J's sequencing
above keeps the edit off the detector slice's uncommitted lines.

## 11. Goals and non-goals

Goals: the laws written and checked; a disposition per red; Tier 1
green on a saturated box (Tier 2 once it has a rig run); the docs unbuildable at HEAD never
green again.

Non-goals: fixing the product reds the journeys and specs found (they
are routed with their evidence); re-tuning the server battery's shard
shape; the CI runner's size; any change to what the journeys assert
about the product.

## 12. The rulings, for review

- R1 The contract: correctness under saturation for Tier 1, speed
  targets on a quiet box, Tier 2 out of the promise until it has a rig
  run (4.1).
- R2 The serial manifest starts empty; a row is admitted only when
  green in the serial leg under the rig; manifest packages leave the
  parallel sweep; no `-p 1`, no `-parallel 1`; Tier 1 only (4.3, 4.4).
- R3 The quarantine is an in-file `test.fail()` (Playwright) or
  `it.fails` (vitest) checked by one script; never `test.fixme` (7.4).
- R4 A true red is quarantined with its reason and owner, never left
  red and never deleted (7.1, row 4).
- R5 `TestDefectCaseRuns` waits on the pass's state (6.3).
- R6 The scale family leaves the journey gate for a recipe that states
  its precondition (7.5).
- R7 The scale seed leaves the timed test for the recipe (7.5).
- R8 The docs build joins Tier 2 (9.1).
- R9 The journey recipe forces its own scratch seed; the guard reads
  `du -sm` and names the directory it measured (6.5).
- R10 The e2e cleanup waits once (the double `Wait()` is the hang) and
  bounds the wait; the process group and `WaitDelay` are defence in
  depth (6.1).
- R11 Every pidfile kill verifies the executable through one script
  with a per-site expectation; `justfile:2030` is exempt (6.4).
- R12 The docs gate: Tier 2 regenerates by design; `_docs-build` itself takes a descriptor-held `flock` on `$TMPDIR/testorama-docs-build.lock` (one lock per machine, by design)
  because the lanes share the working tree (the lock, not a per-run
  output directory, whose generated-cache risk is the alternative not
  taken); the PR job gains the
  docs toolchain; task 7.1 waits for the detector slice (9.1).
- R13 One test-only wait helper carries law L3 in its type: a bound is
  a quiet time multiplied by a margin; it records the measured time
  and never asserts it; new and widened waits only, no sweep (17.1).
- R14 The two heavy race batteries, `_test-tier2` and `_test-full`,
  each take a machine-wide slot before any work runs, whichever slot
  is released first; the count is the owner's call, two until ruled;
  Tier 1 and `testf` take none (17.2).
- R15 The committed-tree battery is the last gate after every landing
  and gains a docs leg over a local clone at the landed sha: the whole
  docs build, then a drift check; no pull request is required during
  the initial build, by the owner's process decision (9.3).
- R16 No scheduled run yet, in the owner's words "no nightly run
  (yet)": the saturated run's standing is the before-and-after of each
  load-class fix; the scale family runs by hand on a quiet box; the
  nightly shapes are kept for later (18).
- R17 `just testf` gains a positional timeout parameter; Tier 2's ceiling stays
  fixed; per-package ceilings and a partitioned package are rejected;
  the slowest tests are made cheaper and routed (17.3).

## 13. Risks and trade-offs

- [Tier 2 grows by the docs build, and on a fresh clone by a network
  install] The measured 158 seconds is inside the tier's budget; the
  install is a one-time step per worktree.
- [The saturated run is long and noisy to run by hand] It is a recipe
  with one report line; a log without the line is not evidence.
- [A quarantine hides a true red] The checker forces a reason and an
  owner, and a passing run is reported so the quarantine is lifted;
  the count is printed at every Tier 2 run.
- [Widened clocks hide a real slowdown] The clock that is widened is
  never the oracle; a budget law keeps its own test with a stated
  margin (L3) or a place in the serial manifest.
- [The process-group kill reaches a process the test did not start]
  The group is created by the fixture for that command alone; nothing
  else joins it.
- [The saturation promise has thin margin on the slowest package]
  Tonight's slowest package ran 442 s against the 600 s timeout, a
  margin of 1.36x, with no hog per core added; the rig adds load to a
  package that already uses three quarters of its timeout. The first
  rig run may fire a timeout, and the answer is a budget defect of that
  package (L6), not a wider timeout. Tier 2 is outside the promise
  until it has a rig run, and the vitest slice (20 s timeouts) has
  never been measured under load.
- [The serial leg under the rig still sees the hogs] See 4.3: the leg
  only removes the gate's own parallel sweep, so the admission test is
  green in the leg under the rig.
- [The docs gate writes tracked files] See 9.1: by design, landed only
  by pathspec.
- [R6 removes a measurement from an always-on gate] The measurement
  was not measurable on a busy box; `just scale` keeps it where it is
  honest, and the owner ruled on 2026-11-28 that no scheduled quiet
  run exists yet (section 18).
- [A slot queues a gate behind another's] The wait is printed with
  the holder's pid, and a lane's focused runs never queue. The
  alternative was measured on 2026-11-28: two heavy race suites side
  by side thrash, five minutes becoming fifteen, slower for both than
  a queue. The count is the owner's call (17.2): the advice says two,
  the only measurement says one. With one slot a gate may wait a whole
  battery, visibly; with two, a third waits.
- [The wait helper records but never asserts] A recorded margin is
  evidence for the next bound, not an oracle; a helper that failed a
  slow, passing wait would be the load-class defect it exists to
  remove.
- [CI is dormant by the owner's choice] The committed-tree battery is
  the last gate, and it is only as good as its recipes: the docs leg
  (task 7.3) is what stands in for the missing pull-request gate. The
  pull-request job's edit is untested until the merge.
- [No scheduled run means nothing warns early] Until the owner lifts
  the deferral (R16): a newly landed load-fragile test is seen only
  when some lane's Tier 1 goes red on the shared box, because the
  saturated run runs only for a load-class fix; Tier 2 and the vitest
  slice under load are measured once (task 2.2) and never again; the
  scale surfaces have no regular measurement at all (R6 took them out
  of the gate and R16 gave them no schedule), so a scale regression is
  seen only by a by-hand `just scale`; and the pull-request job's edit
  is untested. Each is accepted by the owner's ruling, not overlooked.
- [The last gate can time out on triage, and its fix must not be
  parked] `_test-full` runs the triage package at `-race -timeout 20m`
  (`justfile:296`); a loaded box cuts that package at the ceiling, and
  one of its tests, a time oracle, fails there (both measured on
  2026-11-28). The standing order parks ledger lines while any change
  has an open task, so the fix is a TASK of this change, not a ledger
  line: task 3.7 turns the scan's cost pin into a record and makes the
  seed tests cheaper. When the timeout fires before 3.7 lands, the
  disposition is that task: a rerun is not a disposition.
- [An orphan holds a slot] An orphan leaked by a battery (a test
  server that outlived its test, say) holds the slot until it ends.
  That is law L5's defect made visible, which is the point: the wait
  names the holder's pid, and a pid that is gone is reported as a
  process tree, never as a stale file to delete.

## 14. Migration and rollback

No product behaviour changes and no data changes. Rollback is a revert
of the change's commits. The quarantine annotations, the manifest and
the rig are additive files and recipe lines.

## 15. Open questions

The proposal's list, "Open questions for the owner", was the source;
the review ruled most of it, and the owner ruled the rest on 2026-11-28
(the proposal's section of that date). Four are open: 12, the hold
point in the re-triage pass (design 6.3), put to the owner at this
amendment's review, where the static pin of task 4.3b is the answer
until it is ruled; and 13, the web red set's home (249 red tests
in 47 files at `95338a07`, `ats-w-specs-evidence/suite-after.log`,
outside this change's tasks), for which task 2.3's
second oracle stays OWED; and 14, the triage package's ceiling
(36.3 min under `-race` on a quiet box, about 7x slower under the
rig; task 3.7's table), for which `_test-full` cuts the package at
20 m until the owner rules (RESTATED by the final review: the package
reads 36.3 min under `-race` on a quiet box, so the LANE GATE cuts it
at 20 m on any box, the full battery under the rig, and Tier 1 under
the rig at 10 m); and 15, the search bar's margin under the
race detector (70 to 93 ms against 100 ms on a quiet-looking box), a
`//go:build race` bar or a wider one being the owner's call.

## 16. The review's FIX-FIRST verdict: where each item landed

| Review item | Landed in |
| --- | --- |
| 1 The e2e hang is the double `Wait()` deadlock | proposal "What changes" 4 and evidence 1 (second bullet) and 4; design 3 (L2), 6.1, R10; tasks 4.1; test-harness "The e2e fixture waits once..." |
| 2 The demo-seed guard fix is `du -sm` | proposal evidence 4 (last bullet); design 6.5, R9; tasks 4.5; journey-battery "The journey recipe owns its scratch state" |
| 3 Two journey dispositions were guesses (rows 1, 16) | design 7.1 rows 1 and 16; tasks 5.4, 5.7; proposal open question 4 |
| 4 The shared-state mechanism is unconfirmed | design 7.2; tasks 5.1, 5.2; journey-battery "A journey states its own preconditions" |
| 5 `test.fixme` contradicts self-expiry | design 7.4, R3; tasks 5.5; journey-battery "Quarantines are explicit..."; test-strategy "No red stays..." |
| 6 The pidfile inventory and the worktree check | proposal "What changes" 4 and evidence 4; design 3 (L2), 6.4, R11; tasks 4.4; test-harness "A kill from a pidfile verifies the process first" |
| 7 The rig breaks its own L2 and L5 | design 4.2; tasks 2.1, 2.2; ci-release "The saturated run" |
| 8 The serial manifest cannot do what 3.6 relies on | design 4.3, 4.4, R2; tasks 2.3, 3.6; ci-release "The serial manifest" and the MODIFIED ladder |
| 9 L6 promises Tier 2 with nothing to prove it | design 3 (L6), 4.1, R1, 13 (risks); tasks 2.2; ci-release "The load contract of a tier" |
| Round 2a The `cwd` fallback and the SSE marker | design 6.4 (cwd fallback deleted; `/api/v1/events` marker); tasks 4.4; test-harness pidfile requirement |
| Round 2b The shared working tree and the docs lock | design 9.1 (third constraint), R12; tasks 7.1; ci-release "The docs build is serialized" |
| Round 2c The anchored sweep exclusion | design 4.4; tasks 2.3 |
| 10 The docs gate's sequencing and zones | design 9.1, 10, R12; tasks 1.1, 7.1, the order paragraph; proposal "What changes" 7; ci-release MODIFIED scenarios |
| Smaller citations (`:234`, no shared env, `:466` vs `:441`) | design 6.3 and 7.1 (failing-line convention); proposal evidence 4 and open question 6 |
| The laws (kinds by what a test does; L3 grandfather; journey wait scope; the load contract's where and what) | design 2 (the definition), 3 (L1, L3, L6), 4.1; test-strategy requirements; proposal follow-ups list |
| Zones (J after the detector slice; the read-only range) | design 10; tasks order paragraph |
| The open questions | proposal "Open questions for the owner" (each marked RULED BY THE REVIEW or KEPT AS THE OWNER'S) |
| Amendment of 2026-11-28 (the re-triage wait's review): the static pin, the callers, the `GOFLAGS` trap, the autodiscovery test's scratch directory | proposal open question 12; design 6.3 (the corrected oracle, open question 12), 10 (zone T widened); tasks 2.5 (the guard), 4.3 (ticked), 4.3b, 4.6 |
| Amendment of 2026-11-28, second half (the rig's first-stage review, and the opus review of both halves) | proposal open questions 12 (the two readings of the race) and 13 (three options, the counts with their runs); design 4.2 (the signal ruling corrected, the mechanism named, the KILL path, four smaller rulings), 4.3 (three definitions, two scenarios), 6.3 (the pin's scope), 10 (zone S, the pin's file), 15, this table; tasks 2.2 (the rig's last line), 2.2b, 2.3 (two oracles, OWED), 2.5 (the guard widened to the flags it sets), 3.8, 4.3b (precise, three mutants), 4.6 (feasible: a scratch repository), the order paragraph; ci-release "The serial manifest" and "The saturated run"; test-strategy "The wait is removed, or anchored too early" and "A flag the recipe sets arrives in GOFLAGS"; test-harness "The wait is anchored on the kick" |
| Round 3 (2026-11-28): the owner's decisions and an opus advisor's advice | proposal "The owner's decisions of 2026-11-28" and open questions 1, 3, 5; design 4.1 (R14 revisits the parallelism paragraph), 9.1 (the step order), 9.3 (R15), 12 (R13 to R17), 13, 17, 18; tasks 0, 1.1, 2.5, 2.6, 3.0, 7.1, 7.3, 8.2, the order paragraph; test-strategy "Every timing bound states its margin and what it proves" and "A focused run may widen its own timeout; a gate may not"; ci-release "The saturated run", "The heavy race batteries take a machine-wide slot", "The committed tree is the last gate" |

### SPOT list: the passages for the re-check

- design 6.1 (the one-hazard restatement and the mutant) against
  `master-battery.log` lines 5 to 92 and `os/exec/exec.go` `:757`,
  `:995`.
- design 6.4 (the inventory table, the `/proc/<pid>/exe` check with the
  deleted-inode suffix, the per-site expectations, the `justfile:2030`
  exemption).
- design 6.5 (`du -sm`, the seven logs, the inert guard on `.demo`).
- design 7.1 rows 1 and 16; 7.2 (unconfirmed mechanism); 7.4
  (`test.fail()` and `it.fails`).
- design 4.2 (the rig: recorded pids, live-hog count, running maximum,
  `mktemp`), 4.3 (admission test) and 4.4 (the sweep exclusion, no
  `-p 1`, Tier 1 only).
- design 3 (L6) and 4.1 (Tier 1 only; where it runs; the 600 s
  assumption).
- design 6.4 (no `cwd` fallback; the SSE argv marker) and 9.1's third
  constraint (the `flock`, the corrected sentence, the alternative not
  taken); design 4.4's `grep -vxF`.
- design 9.1 (sequencing, the PR job, the writing gate) and 10 (zone J
  after the detector slice; the narrowed read-only range).
- design 2 (the definition of the kinds) and 3 (L1 scope, L3
  grandfather).
- tasks: 1.1 last in the order, 4.1's mutant, 4.4's eight sites, 5.4
  and 5.7's row lists, 7.1's sequencing, the order paragraph.
- every spec delta's changed requirement text, read against design.
- design 17.1 (the helper: record, never assert), 17.2 (two slots;
  Tier 1 and the focused run unlocked), 17.3 (the focused run's
  timeout; the gate's fixed), 18 (the deferred nightly: the owner's
  wording, and the orchestrator's part in the window).

## 17. Three mechanisms (RULINGS R13, R14 and R17, 2026-11-28)

An opus advisor's advice on the questions the owner kept; the owner
took it whole, minus every scheduled run (section 18).

### 17.1 The one wait helper (RULING R13)

Law L3 asks every bound added or widened to state its margin and what
it proves, in a comment. Five wait helpers already exist with three
signatures and a sixth was being written, so the precedent is
splitting; and the two 20 second oracles that failed on 2026-11-28
under load carried quiet margins of 74 to 10,000 times, which shows a
quiet multiple alone does not predict a loaded run.

THE SHAPE: one test-only package, `internal/testutil/wait`.

    wait.For(t, wait.Bound{What: "the pass leaves running",
        Quiet: 40 * time.Millisecond, Multiple: 50}, cond)

- The bound is `Quiet` multiplied by `Multiple`. A bound cannot be
  written without its measurement and its multiple: L3 moves from a
  comment into the type, and the compiler keeps it.
- `Quiet` says where it was measured: a comment states whether the
  quiet time is the quiet box's or the rig's, because the evidence
  below says the two differ.
- A `Bound` with a zero `Quiet` or a `Multiple` below one is refused:
  `For` fails the test at once, naming the field.
- On failure the message names what it waited for, the bound, the
  quiet time and the multiple.
- On success it logs the measured time against the bound, and prints a
  greppable `margin<10x` line when the bound divided by the measured
  time is below ten (the measured time above a tenth of the bound).
- IT RECORDS AND NEVER ASSERTS. Checking the measured multiple at run
  time would turn a wait into a time oracle, the load-class failure
  this change exists to remove. The record is evidence: greppable by
  hand, and read by the deferred nightly run (section 18.1), which
  names the ten smallest margins. No recipe of this change reads it.

SCOPE: new and widened WAITS only. A non-wait bound (a job budget, a
pool limit) keeps L3's comment form, and open question 10's time
oracles stay per test, as ruled: `wait.For`, which never asserts,
cannot express them. L3's grandfather clause stands. Tasks 4.1's
two-second cleanup bound and 4.3's wait (the example above is that
wait) go through the helper, so task 3.0 precedes both. The five
existing helpers migrate when their file is next edited; there is no
sweep. The detector protocol's two 20 second end-to-end oracles move
the same way (its zones, its files).

COST: about one hundred lines and its own tests (law L4): the refused
`Bound`, the failure message's four parts, the `margin<10x` line.

### 17.2 Two machine-wide slots for the heavy race batteries (RULING R14)

Section 4.1 rejected bounding the gate's parallelism because three
lanes "cannot coordinate a shared `-p`". R12 has since shown they can
coordinate through `$TMPDIR`, one directory for every worktree of the
machine. The evidence for acting on it: two race-detector suites beside
each other turned a five-minute suite into a fifteen-minute crawl, and
the load reached 31 on 20 cores (2026-11-28).

THE SHAPE: `_test-tier2` and `_test-full`, the two heavy race
batteries, each take a slot before any of their work runs. For
`_test-tier2` that is before its first step. For `_test-full` it is
BEFORE its dependency: the recipe is `_test-full: test-server`
(`justfile:294`), and a just dependency runs before the recipe's
body, so the heaviest part, the sharded server battery at `-race`,
would run unslotted; the dependency moves into the body after the
lock. `just test-server` run by itself stays unslotted, because
`_test-tier2` calls it nested and a recipe cannot lock itself twice.
A recipe that holds a slot never invokes the other slotted battery:
nested holders would deadlock. That holds at HEAD (`_ci-full` and
`_ci-release` each reach one battery), and task 2.6's oracle keeps it
true.

A slot is an exclusive `flock` on `$TMPDIR/testorama-race-slot.<n>`,
held on an open descriptor for the work's life. The descriptor is
INHERITED by the battery's children on purpose: the slot stays taken
while any of the holder's work still runs and frees only when the
holder's whole process tree has ended, by any path. The descriptor is
opened without truncation (`9<>`), and the holder writes its pid into
the slot file after it acquires it, because `flock` reports no holder:
a waiter prints that pid, and a waiter whose printed pid is gone says
so: "holder <pid> has ended; its process tree still holds the slot".
NO RECIPE REMOVES a slot file, and none removes the R12 docs lock
file: a deleted file gives the next opener a new inode, and two
batteries would run on one slot. A run that finds every slot taken takes
WHICHEVER SLOT IS RELEASED FIRST and prints that it waits; the
mechanism is the implementer's (a `flock -n` poll over the slots,
which ends on a fact and so stays inside law L2).

WHAT STAYS UNLOCKED: Tier 1 and `just testf`. Law L6's saturation
promise is that a test holds whatever else runs; a gate that emptied
the box would hide the load-class defects it exists to find. The slots
remove one contention only: the gate's own timing, which today means
nothing when two gates run at once.

THE COUNT IS THE OWNER'S CALL (the review's item 1, 2026-11-28): the
only measurement says two heavy race suites beside each other already
thrash (five minutes became fifteen), which is a case for ONE slot;
the advisor's two was an allowance for a box with two to five lanes,
unmeasured. The recipes take the count from one variable, so the
ruling is a one-line change. The owner adopted the advice, so the
recipes ship with TWO slots until the owner rules otherwise, and the
measured case for one is put to the owner as a question; task 2.6's
oracle runs with one and with two. WHY NOT A QUEUE PER PACKAGE: the battery is one run; splitting it
re-creates the coordination the slots replace.

THE LANDED SHAPE AND THE REVIEW'S RULINGS (2026-11-28, `482215e9`):
the slot descriptor is `exec {fd}<>` (fd 10 and 11), the same shape as
the `9<>` above (no truncation, inherited, held for the script's life)
with the number dynamic so the count stays one variable; the waiter
asks every slot once a second and has no timeout, the wait ending on
the lock (law L2), and a heartbeat line every 60 rounds would be a
courtesy, not owed; `RACE_SLOTS` is env-overridable and every run prints
`took slot n of N`, so an override is auditable (if the owner wants the
count enforced, AGENTS.md says so rather than the variable going); a
waiter may briefly print a recycled pid as the holder, or the previous
holder's in the instant after a take, misprints both. The review's
mutants: a release between polls is taken on the next round; two
waiters never both take one freed slot; an exec in the body keeps the
slot; a holder killed while its child lives keeps it; the count refuses
0, a letter and a negative.

### 17.3 The focused run's timeout, and the gate's (RULING R17)

`just testf` runs with a fixed `-timeout 20m`, and on 2026-11-28 the
triage package's plugin subset alone took 906 s under `-race` on a
loaded box; the whole package did not close inside the ceiling, and a
lane finished it by partition. Three answers were considered.

- REJECTED: per-package ceilings in Tier 2. Section 4.3 already says
  it: "a timeout hides a budget that disagrees with the box". A Tier 2
  timeout on a package is a budget defect to disposition (R1's
  wording).
- REJECTED: partitioning the package. It churns the product's package
  structure to buy gate time.
- RULED: (a) `just testf` gains a third, positional parameter, the
  timeout, defaulting to `20m` (`just testf '^TestX' ./internal/x 30m`:
  just 1.40 takes recipe arguments by position only) (task 2.5). It is the lane's inner loop, not a gate: a lane widening
  its own focused run hides nothing. (b) Tier 2 keeps `-timeout 20m`.
  (c) The slowest tests are made cheaper, never weaker, and a budget
  oracle that fires under load keeps its assertion and gains a quiet
  precondition: it skips under load, reporting its measurement, and
  asserts on a quiet box (R6's shape, open question 10's margin). The ledger's entry
  on the triage package carries the measurement of 2026-11-28: the
  cost spread across the plugin and seed tests, 20 to 45 s each under
  `-race` on a loaded box, and one time oracle,
  `TestSeedScanCostPerThousandProjects`, failing there (15.88 s against
  its 15 s pin at a load of 30). It is task 3.7 of this change (zone T
  gains the files; see the risk on the last gate), not a ledger line:
  the standing order parks ledger lines while any change has an open
  task.

## 18. The nightly run, deferred (the owner's ruling of 2026-11-28)

The advisor recommended two scheduled runs. The owner ruled, verbatim:
"no nightly run (yet)". Both are deferred with that wording; their
shapes are kept here so the day the owner lifts the deferral starts
from the advice, not from nothing.

### 18.1 The saturated run as a nightly early warning

- THE OBLIGATION STAYS WHAT IT WAS: the before-and-after of each
  load-class fix (tasks 2.4 and 3.6). The nightly run would add an
  early warning that can never block.
- A MEASURED PRECONDITION, not a clock: the run starts only when the
  one-minute load average is below 2 (a tenth of the cores) and no
  other `go test`, compile or `node` process has run for 60 s. The rig
  then adds one hog per core, so the measured load is the contract.
- A DEDICATED CHECKOUT: a detached worktree of the branch's committed
  HEAD, refreshed each night, never the shared working tree, which
  holds lanes' uncommitted files.
- AN ADMISSIBILITY RULE: if the report line's peak runnable count goes
  above 1.5 times the cores (a lane started mid-run), a green still
  counts and a red is "inadmissible, rerun next night". Only a red at
  contract load is a finding.
- SUITES: `just test-saturated` only (Tier 1), until a
  `check-saturated` exists.
- A WINDOW: try at 02:00 and every 30 minutes until 06:00; a box that
  never goes quiet records "skipped: load X", which is not a red.
- A RED'S ROUTE: never a block. The recipe writes its verdict and log
  under `$TMPDIR/nightly/` and notifies; the master ledgers it, and it
  owes a disposition under L7. The scheduled job never writes a
  tracked file.
- THE OWNER: a cron or systemd timer the owner installs, running one
  `just nightly` recipe; not an agent per night.
- WHAT THE ADVICE MISSED, recorded on 2026-11-28: the box did not go
  quiet between 02:00 and 08:30 that night (loads of 10 to 31: lanes
  work around the clock). The window needs the orchestrator to dispatch
  no heavy lane inside it, or the run is skipped every night.

### 18.2 The scale family's quiet run

- In the same nightly run, BEFORE the saturated one: `just scale`
  first, on the quiet box, because the rig would make its probe refuse.
- The probe's "not measurable on this box now" is a skip, recorded
  with the idle floor (task 5.6 says so already); only a measured
  breach is a red.
- A red goes to the ledger and a notification, never a block: a
  landing gate a lane cannot reproduce on demand only stalls lanes.
- The same surface red on two consecutive admissible nights becomes a
  must-disposition item before the next change touching that surface
  lands.
- Until then `just scale` runs by hand, on a quiet box, when wanted.

## 19. The archive notes (2026-11-29)

### 19.1 The rulings, as finally ruled

Each ruling of section 12 as it stands on the branch, with what review
changed:

- R1 The contract, correctness under saturation for Tier 1 and speed
  for Tier 2: as ruled.
- R2 The serial manifest starts empty and admits a row only when green
  in the serial leg under the rig: as ruled; its first rows are COST
  rows (`internal/auth`, `internal/ingest`, task 3.8, "cost, not a time
  oracle"), and the serial leg's first real run under the rig is owed
  (19.3).
- R3 The quarantine is an in-file `test.fail()` with its marker: as
  ruled; the checker `scripts/check-quarantine.sh` runs in Tier 2, the
  web gates and the committed-tree battery (the final review's third
  finding).
- R4 A true red is quarantined with its reason and owner, never left:
  as ruled.
- R5 `TestDefectCaseRuns` waits on the pass's state: as ruled.
- R6 The scale family leaves the journey gate for a recipe that states
  its precondition: as ruled; the precondition became the quiet-fact law
  (a probe of its own, independent of the path under test; the final
  review's fourth finding).
- R7 The scale seed leaves the timed test for the recipe: as ruled
  (`SCALE_SERIES`, task 4.7).
- R8 The docs build joins Tier 2: as ruled; `_ci` runs `_docs-build`.
- R9 The journey recipe forces its own scratch seed and the guard reads
  `du -sm`: as ruled, with the review's correction.
- R10 The e2e cleanup waits once and ends its tree within a stated
  bound: as ruled (the double `Wait()` was the hang).
- R11 Every pidfile kill verifies the executable through one script: as
  ruled (`scripts/stop-recorded-pid.sh`, eight sites).
- R12 The docs build is serialized by a descriptor-held lock: as ruled,
  amended by the final review's second finding: the battery's clone takes
  its own lock at `<clone>/.git/leg.lock`, and its sweep removes only
  unlocked clones, never a live leg.
- R13 One test-only wait helper carries law L3 in its type: as ruled
  (`wait.For`); the static pin (task 4.3b) proves its anchor, and the
  hold point of open question 12 is the rest.
- R14 The two heavy race batteries take a machine-wide slot: as ruled
  (`race_slots`, ships at two; the oracle is written for one and two).
- R15 The committed-tree battery is the last gate after every landing:
  as ruled; it includes the docs leg (`battery-docs`). Its last reading
  at this archive is RED, at the lint (19.2).
- R16 No scheduled run yet, in the owner's words "no nightly run (yet)":
  as ruled by the owner (section 18).
- R17 `just testf` gains a positional timeout and Tier 2's ceiling stays
  20 m: as ruled, with the GOFLAGS refusal in every spelling.

### 19.2 The gates at the archive, every reading whole on its task

- The saturated after-run (task 3.6, `$TMPDIR/ats-saturated-after2.log`):
  57 packages ok, one red (the detector slice's ledgered gate flake), the
  change's own packages green and faster; the legs after the sweep not
  reached.
- The lane gate (task 8.1, `$TMPDIR/ats-gates-check.log`): RED. The race
  battery, twenty-wide under `-race`, cut six packages at the 20 m
  ceiling (the battery's ceiling on this box, open question 14 as
  widened) and reddened four tests under load (three outside this
  change's zones, ledgered; the fourth this change's own, fixed
  `84291c69`); the legs after the battery did not run; the lint recipe
  fell through to vet and hid the lint block, 332 findings printed and
  more (ledgered with its fix; the count corrected the same day).
- The committed-tree battery (task 8.2, `$TMPDIR/ats-battery-final.log`):
  build green, vet green, LINT RED at that block, every one older than
  this change; stopped there, no test run in it.
- This change's own oracles are green on the record: every task's DONE
  note carries its lines, and each landing had its review by mutation.

### 19.3 Owed at the archive, none dropped

- Open question 13, the web red set's home (249 tests in 47 files):
  tasks 2.3, 3.6, 8.1.
- Open question 14, the triage package's ceiling, widened by the lane
  gate's run to the battery's (six packages cut at twenty minutes):
  tasks 3.6, 8.1.
- The serial leg's first real run under the rig: tasks 2.3, 3.6.
- The lint recipe's fall-through to vet, with its 332 findings and more:
  the ledger, the first item of the gates' own defects.
- Three load-class reds outside the zones (the engine's goja golden and
  its isolation test, the live package's lease test): the ledger.
- Task 3.0: a fixture test of the walk leg on a build-ignored file,
  owed on the next touch of zone H.
- Task 4.6: a removed file reported as "content changed", owed at the
  file's next touch.
- The detector slice's load-sensitive gate flake, and the six quiet-only
  pins that skip silently without `-v`: the ledger.

### 19.4 The open questions, in the owner's wording

The proposal's section "Open questions for the owner" carries each
question whole; none is ruled by this archive. Still open: 12 (the hold
point in `retriage.go`; the static pin is the answer until ruled), 13
(the web red set: a change of its own, a zone here, or bulk quarantine),
14 (the triage ceiling, widened to the battery's: a per-package ceiling,
a ceiling or a parallelism for the battery, or the structural fixes), 15
(the search bar under `-race`, 70 to 93 ms against 100 ms), and 16 (the
`audit-pills` fixture: re-tune or retire it for `statusCountsRung.spec.ts`;
in the ledger). With them the owner's other open calls: the slot count
(one or two), the docs include, R9b (BLOCKED), the stub at the worktree's
root, the old `/tmp` scratch copies, and whether the compare scan's serial
form is owed a static pin.

### 19.5 The owner's standing order, verbatim

"Currently we are building the initial version, therefore it is okay
to not have a PR for all changes. Commits are needed. When everything
is good we merge into main. But first finish all open tasks and then
we start with refactoring and bugfixes" (2026-11-28; the head of
`openspec/FOLLOWUPS.md` carries it, with "no nightly run (yet)" and "Use
glm 5.4"). This archive follows it: the change lands as commits on the
branch with no pull request; its open tasks are finished, or owed on
the owner's own questions and written so; every ledger item stands
behind the open tasks of every change.

### 19.6 The follow-up after the final review

The lane gate's own finding on the pool's overrun test (the breaker's
kill under load, admitted by the shape; `84291c69`, the note on task
3.2), its fix round reviewed by mutation and approved. The ledger holds
this change's residuals and product findings under dates.
