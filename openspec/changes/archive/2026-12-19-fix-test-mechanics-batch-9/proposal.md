# Proposal: fix-test-mechanics-batch-9

<change type="fix-test-mechanics" scope="ingest, plugin, triage, web unit, web journey">Five test-mechanics items of one class in one change (A16): a package counter two parallel tests race on, a re-arm test whose two anchors — a wait's and a count's — can misread, a page-view pin gap on one guard phase, a drain whose three registrations no oracle holds, and a `document.open` mis-key no leg can see — each with its pin and its named mutant; no product code moves</change>

## Why

THE STANDING WORDS, carried verbatim from the ledger's Dec 17 beats:
**"Fix the open issues first .."** and **"Do next what Opus recommends .."**
Their reading here: the queue of test mechanics the ledger holds for
this batch — the beats of 05:43 on Dec 18 ("QUEUED for batch 9 (test
mechanics)"), of 13:45 on Dec 18 (the page-view wiring), of 19:59 on
Dec 17 (the drain's static pin, returned by batch 8) and of 03:04 on
Dec 18 (the `>=2` mis-key pin, queued from PR #31's review) — and one
flake that reached `main`'s battery on Dec 18 (the 01:38 beat of Dec
19): `TestDetectorRearmDisableEnableAtOnceIsNotACrash`, its "at the arm"
case, `timed out waiting for the previous enable's attach`. Five items
close together before anything new opens: one proposal, a section per
item, one lane, one review, one landing. No product code moves:
`internal/ingest`, `internal/plugin`, `internal/triage` and
`internal/reports` keep their non-test bytes; `web/src` keeps all of
its bytes — so the change owes the code review alone (A18, its proof
the empty diff under those paths).

THE PARENT: `559ed6a6` (`main`). THE LOGS: the readings under
`/home/tobias/.tmp-ci/batch9-spec-logs/` (every number below names its
file), the assembler and its gates under
`/home/tobias/.tmp-ci/batch9-logs/`.

THE READINGS' BOX: 20 cores, a one-minute load under 2 before each rig
run; the rig `scripts/stress-run.sh` with one hog per core (cpu-busy
99 %, peak-runnable 44 to 55); every Go run through `./devtool test` (the
focused runner's only mode is `-race`); every scratch probe an
untracked file, deleted after, its source kept under the logs
(`probes/`).

## Item 1 — `internal/ingest`: the `seedSeq` race

### The tree (symbols)

`seedDefect` (verdict_test.go) numbers the defect ids it inserts from
a package-level counter — `var seedSeq int`, then `seedSeq++` — so
that two seeds of one (state, level, fail) tuple in ONE database never
share an id (`badgeBoundaries` seeds the same tuple twice,
`badgeProbeSkips` four times, `badgeParity` twice;
`TestVerdictSnapshotBranches`'s table lets several defects target one
fail). Three of its callers are marked `t.Parallel()`:
`TestResolvedSinceFailsBatchParity` (through `badgeParity`),
`TestResolvedSinceFailsBatchBoundaries` (`badgeBoundaries`) and
`TestResolvedSinceFailsBatchProbeSkipsResults` (`badgeProbeSkips`) —
each on its own database, a fresh copy of the template
(`newBareService`). Two of them write the word with no ordering
between them. CI read it once: #33's `ci`, `Read at … seedDefect`
from the parity test against `Previous write at … seedDefect` from the
boundaries test; the rerun was green. The Postgres leg
(`verdict_postgres_test.go`) runs the same three helpers serially on
one service and writes the counter from one goroutine.

### The reading: the detector's red is probabilistic at every alignment

The detector reports the mutant — today's tree IS the plain counter —
only when the second increment lands inside the first goroutine's next
few sync operations (its clock history); a lock taken between two
increments orders them and the report is silent. Measured on the tip:

| the shape | runs | red | the log |
|---|---|---|---|
| the three parallel tests, quiet | 10 | 0 (`ok … 55.972s`) | `30-item1-tip-parallel-race-x10-v.log` |
| the three parallel tests, under the rig | 10 | 0 (`ok … 101.985s`; peak-runnable 55) | `34-item1-tip-trio-rig20-x10-v.log` |
| a tight loop: four parallel subtests, 40 seeds each | 3 | **1** | `31-item1-probe-tight-parallel-race-x3-v.log` |
| a wave: four parallel subtests, one seed each, released together by a barrier | 10 | **2** | `32-item1-probe-wave-race-x10-v.log` |

Every report carries the same two frames (`Read at … seedDefect`,
`Previous write at … seedDefect`), and the testing framework fails
the run ("race detected during execution of test"). A red under
repetition is evidence, never the oracle (law L4): the oracle is a
static read.

### The ruling

THE COUNTER IS MADE RACE-FREE: an atomic, or a value each test owns;
the ids stay unique within one database (nothing needs them unique
across databases: every parallel test owns its own). `seedDefect`'s
callers' shape is the implementer's (A4).

THE PIN: the package's focused run under `-race` green with the three
parallel tests concurrent — the law's behaviour.

THE DETERMINISTIC ORACLE (the house shape, `retriage_wait_pin_test.go`):
a static read of the package's test files by Go's parser holds the rule
— a package-level variable `seedDefect` writes is written through
`sync/atomic` (a method on an `atomic` type, or the first argument of
an `atomic` call), or `seedDefect` writes no package-level variable at
all (a per-test sequence). THE MUTANT: the plain increment restored —
reds the read on every run, naming the statement, and reds the detector
at the recorded rate. The read refuses a missing helper by name and
carries the re-anchor note (an equivalent rewrite updates it in the
same change): the record of a choice, not a ban.

## Item 2 — `internal/plugin`: the re-arm test's wait can never hold

### What the test waits for, and how it fails (both cases)

`TestDetectorRearmDisableEnableAtOnceIsNotACrash` (detector_rearm_test.go)
runs four shapes of twenty disable/enable cycles. Two of them — "at
the arm" and "held in its handshake" — share the ready hook `atTheArm`:
before each cycle after the first it polls (`waitUntil`, its own 5 s at
10 ms) for `h.SpawnEpoch(detPluginID) > prev`, "the previous enable's
attach". THE LOOP READS `prev` AFTER `EnablePlugin` RETURNS: the
assignment is the cycle's last statement. `EnablePlugin` (host_admin.go)
takes the re-arm's loop generation under the plugin's lock, starts the
supervise loop with `go p.supervise(gen)` and returns at once; that
loop's first acts are `beginSpawn`, then `spawnAndHandshake`:
`spawnProcess` (the fork and exec of the double), then
`attachIfCurrent`, which sets the epoch. When the test goroutine is
descheduled between the `go` statement and its own `SpawnEpoch` read
for longer than the spawn takes, THE ATTACH LANDS FIRST and `prev`
already holds it: the next cycle's wait compares the live epoch against
an anchor that already IS the attach it awaits, and nothing moves the
epoch before that wait ends — the wait is unsatisfiable AT ANY BUDGET.
It fails with CI's own line, `timed out waiting for the previous
enable's attach`, and the test's fixed five seconds only decide when.
The gated shape ("held in its handshake") is the same anchor: the
double's start gate holds the process inside `initialize`, which
FOLLOWS the attach, so the attach is observable and the same race
applies. The other two shapes have no such anchor ("no wait at all";
"at running pace" polls the state through `waitRunning`) and have
never flaked — the November flake (at a load of about 15) and
December 18's are exactly the two shapes that carry `atTheArm`.

### The readings

THE ATTACH after `EnablePlugin` returned, and the test's own read
after it (300 cycles; `11-` quiet, `13-` under the rig):

| | quiet | under the rig (20 hogs) |
|---|---|---|
| the attach lands | p50 572 µs, p90 913 µs | p50 6.8 ms, p90 13.1 ms |
| the test's `SpawnEpoch` read | p50 22 µs, p90 39 µs | p50 46 µs, p90 150 µs |
| THE ANCHOR RACE (the attach before the read) | **0 of 300** | **4 of 300 (1.3 %)** |

Each hit fails the NEXT cycle's wait. THE TIP'S TEST: quiet, 20 runs,
green (`15-item2-tip-quiet-x20.log`); under the rig, 12 runs, **2 red**
(`14-item2-tip-rig20-x12-v.log`) — once `held_in_its_handshake`, once
`at_the_arm`, the same line, 6.7 s a red run.

THE FORCED INTERLEAVING (the attach made to land before anything the
test reads after the enable — what a descheduled test goroutine does
naturally; `16-item2-probe-cure-and-tip-forced-v.log`): the tip's
anchor reds at cycle 2 in BOTH shapes (the plain shape with the plugin
`running`, the gated shape with it `starting`, the process attached and
held by the gate — `epoch` equal to the anchor both times); the cure,
the anchor read BEFORE the enable, is green 6 of 6 under the same
interleaving (twenty cycles in 34 to 39 ms).

THE DUMP AT THAT TIMEOUT (probe B, `11-item2-probe-anchor-quiet-v.log`):
the anchor equal to the live epoch; the plugin `running`; one process
attached and alive (pid named), negotiated API 1.2.0, no pending call,
attached 5.009 s earlier — the whole wait; one `supervise` frame and no
`spawnAndHandshake` frame against the baseline; the audit rows
`plugin.api_disabled`, `plugin.api_enabled`, `plugin.started`; one
child of the test process, the double. That is the anchor's signature.

### The third case — the loop count's baseline (the master's ruling on D1)

WHAT FAILS: the test's loop-count check, `a started plugin runs exactly
one supervise loop: 1 live, baseline 1` — the reviewer's rig run of the
tip read it once in 12 (in `held_in_its_handshake`); the author's 12
read the anchor's line twice and never this one. THE MECHANISM, read in
the source: each subtest reads `base := superviseFrames()` BEFORE it
starts its host, then checks `superviseFrames() == base+1` after the
start. The previous subtest's host was stopped by its cleanup, and
`Host.Stop` returns when its wait group releases — the loop's deferred
`Done` — BEFORE the goroutine's return completes; so the dying loop's
`(*pluginState).supervise(` frame is still on its stack for a few
instructions, and under the rig that goroutine is descheduled in
exactly that window: the next subtest's baseline counts it, and by the
check it is gone (`got == base`, red). The baseline is an anchor read
before an act that can move it — the first case's law — and the test's
own comment ("a loop another test left behind can never be blamed on
(or hide inside) this one") is false in that window. The real-crash test
of the same file counts loops the same way.

THE SHAPE, CHOSEN: THE COUNT IS BOUND TO THE LIVE FRAMES OF THIS
SUBTEST's HOST, and no baseline is read. The code allows it with no
product change: the two calls that begin a loop — `Host.Start` (through
`startDetectorHost`) and `Host.EnablePlugin` — are made on the test
goroutine, and a goroutine started inside `pprof.Do` inherits the labels
of its context (the `runtime/pprof` contract); so each subtest wraps
both in `pprof.Do(ctx, pprof.Labels("rearm", <its own name>), …)`, and
the count reads the goroutine profile at debug level 2, whose header
carries each goroutine's labels (`{rearm: "…"}`), counting the stacks
that hold a supervise frame AND this subtest's label. Measured (Go
1.27.5, with and without `-race`; `probes/labelprobe_main.go`): a loop
started under one label counts 1 for its owner and 0 for another; the
process-wide count reads both. WHY THIS SHAPE AND NOT A BASELINE TAKEN
LATER: a baseline read after the previous frame is gone would need the
previous subtest's cleanup to wait for its own loop to leave — lawful,
but it closes the window one level down only: the FIRST subtest's
baseline still faces the previous test's dying frame (every
host-starting test before it in the package's order), and each wait
adds a bound. The labelled count closes every window at once, by
construction — a frame of another owner, dying or alive, of a previous
subtest, a previous test or a parallel test's host, is invisible — and
keeps the law's oracle: a stale loop of THIS host is this subtest's own
labelled goroutine and stays counted. THE EDGE, named: the profile
prints labels under the module's own `go 1.27.5` directive and not under
an older one (measured: none under `go 1.24`), so the cell proves its
mechanics first — a labelled loop is seen, an unlabelled one is not —
and a mechanics drift reads as its own red, never as a green pin.

### The rulings

1. **THE ANCHOR PRECEDES THE ATTACH IT AWAITS.** The anchor is read
   before the `EnablePlugin` call whose attach the next wait awaits.
   The epoch is stable from the disable to the enable: the disable
   cleared the process and only a loop's attach moves the epoch; after
   the enable the re-arm's loop is the only spawner, and it moves the
   epoch exactly once per arm (the shape's own `exactSpawns` law).
   PIN P2-a, static (the house shape): in the test's cycle loop the
   assignment that feeds the ready hook's comparison precedes the
   iteration's `EnablePlugin` call in statement order. THE MUTANT M1:
   the assignment moved back after the call (the tip's shape) — reds
   the read naming the order; the behavioural evidence is the forced
   interleaving above; the rig's count with the cure is the lane's to
   record beside the tip's 2 of 12 (task 2.7).
2. **THE BUDGET IS NOT THE DEFECT AND IS NOT WIDENED.** Five seconds
   against an attach of p90 13 ms under the rig is a margin of about
   380; the wait keeps its bound and gains law L3's comment (measured
   quiet time 0.6 ms, the multiple, what it proves: the re-armed loop's
   first attach — the fork, the exec and `attachIfCurrent` of the
   double) or is declared through `wait.For` with the same three; the
   implementer's choice. ITS RELATION TO THE 200 ms METHOD TIMEOUT IS
   NONE: this test's host sets no per-call budget (`DefaultCallTimeout`,
   5 s, applies; `HandshakeTimeout` 5 s; `Backoff` 20 ms); the 200 ms
   `TimeoutError` rows in the flaky log belong to the hang and wedge
   rows (`TestDetectorAdversaryH1DetectNeverAnswers`,
   `TestDetectorAdversaryH4WedgedOnStdinKilledNoGoroutineLeak`, which
   set a 200 ms per-call budget) twenty seconds earlier in the same
   shard — the master's first reading, corrected by the re-confirmation;
   and the attach the wait is for precedes the first method call
   (`initialize`), so no method budget bounds it.
3. **A TIMEOUT DUMPS THE HOST's STATE BEFORE FAILING**, through ONE
   wait helper every wait for an attach in the file goes through. Per
   plugin: the state and its last error; the epoch against the anchor;
   the loop generation; the stopping mark; the attached process — its
   pid, dead or alive and its death cause, the negotiated API, the
   number of calls in flight; the attach's age; the restart and streak
   counters. Then the host's own counts of `supervise` and
   `spawnAndHandshake` frames — the labelled goroutine profile, ruling 4
   — with the process-wide count beside them; the
   children of the test process (Linux: `/proc`, by parent; elsewhere
   "not read", said); the audit rows since the last `api_enabled`, with
   their times; and the test's own facts — the shape, the cycle, the
   anchor, the budget and the elapsed. **The last method call and its
   timing:** the host records no per-call timing and this change adds
   no product seam (a dump is not worth a write on the call path); the
   phase markers stand in — the negotiated API (`initialize` answered),
   the described detectors (`detector.describe` answered), `running`
   (the spawn path complete) — each timed by the audit rows the test's
   sink already stamps (`AuditEvent.Time`).
4. **THE LOOP COUNT READS THIS SUBTEST's OWN LIVE FRAMES.** Every loop
   count in the file is the labelled count of the host under test
   (the third case's shape): exactly one after the start, exactly one
   after the cycles, exactly one after a crash; the baseline reads are
   gone. PIN P2-d: the cell proves its mechanics first (a loop started
   under this subtest's label is counted; a loop under another label,
   and an unlabelled one, are not), then the counts. THE HOLD AND THE
   MUTANT M5: a supervise frame of another owner held alive through the
   first read and released before the second (the house's test-only
   hold, parked on a throwaway host's loop); under the tip's
   process-wide baseline the check reds (`1 live, baseline 1`); under
   the labelled count it reads one, green.

THE THREE SIGNATURES the dump tells apart:

| at the timeout | the anchor past the attach | a slow spawn | a lost spawn |
|---|---|---|---|
| the state | `running`, or `starting` with the process attached (the gated shape) | `starting` | `loaded` or `starting` |
| the epoch against the anchor | EQUAL — the attach landed before the anchor was read | unchanged | unchanged |
| a process attached, a child alive | yes, attached when the wait began | maybe a child, none attached | none, none |
| a `spawnAndHandshake` frame | none | one (in the spawn) | none |
| the rows | through `plugin.started` after the last `api_enabled` | end at `api_enabled` | end at `api_enabled` |
| the verdict | the test's own race — the wait could never hold | the budget is the runner's | the loop never spawned or ended silently: a product defect to route |

The frame and the rows are the PLAIN shape's anchor: in the gated shape the loop sits inside its handshake, so the anchor's timeout reads ONE `spawnAndHandshake` frame and rows ending at `api_enabled`; the attached process and the epoch equal to the anchor are that shape's two discriminators (design §2.3).

PIN P2-b, behavioural: a cell holds the host in each phase through the
house's test-only holds (`supervise_window_test.go`) and asserts the
dump names that phase's facts — held before the attach
(`testHoldBeforeAttach`: `starting`, the epoch unmoved, a child present
and not attached, one `spawnAndHandshake` frame); attached and held in
its handshake (the double's start gate: `starting`, the epoch moved,
the process attached and alive, nothing negotiated); running
(`running`, the process attached, the rows through `plugin.started`).
PIN P2-c, static: every wait for an attach in the test file is the one
helper's call, and the helper's failing path names the dump. THE
MUTANTS, as the brief lists them: **the state dump dropped** — from the
helper's failing path, P2-c reds; a fact dropped from the dump, P2-b
reds at that fact; **the wait widened without the dump** — P2-c reds on
the missing dump, and P2-a on the anchor: widened or not, an anchor
read after the enable still reds under the forced interleaving, at any
budget (the 700 ms and the 5 s budgets read the same red at cycle 2).

## Item 3 — `web/tests/analytics.spec.ts`: the sixth P2 cell, and the app's own line

### The tree and the fifth cell's shape

The page-view law's P2 is five cells on a minimal real router, each
installing main.ts's own line, `router.afterEach(pageViewRoute)`, AFTER
the shape's own guard; the superseded cell holds `b` in a `beforeEach`
guard and lands `c`. The lane's record: the subscription wired to
`beforeEach` reds the superseded cell (`c, b`) — the pins tell
`afterEach` from `beforeEach`. The ledger's reading: from `beforeResolve`
alone. No `beforeResolve` guard exists under `web/src`; the deferred
action's guard (`useDeferredAction`, its `install`) is registered per
mounted component — AFTER the subscription — so a guard registered
after the subscription is a real order, not a hypothetical.

### The reading, measured (vue-router 4.6.5, vitest 4.1.12, jsdom; `21-item3-probe-table.json`, `23-item3-probe-vitest-cells-order.log`)

`navigate` runs the phases in order — leave guards, `beforeEach`,
`beforeRouteUpdate`, `beforeEnter`, `beforeRouteEnter`,
`beforeResolve`, then the finalization — and checks for a cancelled
navigation at the END OF EACH PHASE, never between a phase's guards; a
navigation cancelled while held in `beforeEach` never reaches
`beforeResolve`. Each guard is called with `(to, from, next)`, and a
guard declaring three parameters is a next-style guard to the router:
its return is ignored and the navigation waits for a `next` it must
call. MEASURED, the five standing shapes plus the sixth, under each
wiring (`sent`, or HANG where no navigation ever settled):

| the shape (the cells' own order: the shape's guard registered before the subscription; the sixth's hold after) | `afterEach(pVR)` (main.ts) | `beforeResolve(pVR)` raw | `beforeResolve((to) => pVR(to))` | `beforeEach((to) => pVR(to))` | `afterEach((to) => pVR(to))` |
|---|---|---|---|---|---|
| plain | `a, b` | HANG | `a, b` | `a, b` | `a, b` |
| superseded, held in `beforeEach` (the standing cell) | `c` | HANG | **`c`** | `c, b` | `c, b` |
| refused | `a` | HANG | `a` | `a` | `a, x` |
| duplicated | `a` | HANG | `a` | `a` | `a, a` |
| redirected | `a, z` | HANG | `a, z` | `a, z` | `a, z` |
| **the sixth: superseded, held in a `beforeResolve` guard registered after the subscription** | **`c`** | HANG | **`b, c`** | `b, c` | `c, b` |

THE FINDING: the `beforeResolve` wiring through a wrapper that hands
the route alone is GREEN on all five standing cells — and on P1 too
(the deep-link sequence's hold is also a `beforeEach` guard; measured,
`22-item3-probe-p1-beforeresolve-wrapper.log`). The pins tell
`afterEach` from `beforeEach` alone. The raw wirings (the function
itself) hang every navigation: a red by timeout in a cell, and a dead
app at the first navigation that any journey catches — recorded, not
pinned.

### The ruling

THE SIXTH CELL ("P2 superseded in a later guard"): the subscription
installed, THEN a `beforeResolve` guard that holds `b` until released;
`c` supersedes it; the list is `c` alone; the cell proves its shape
first (`cancelled`, by the router's own verdict). THE MUTANT M3-a: the
subscription wired to `beforeResolve` through the route-alone wrapper —
reds at `b, c`; the law's own M1 and M2 red here as on the standing
superseded shape.

ITEM 3b — THE APP's OWN LINE (the ledger's 13:45 beat of Dec 18, the
sonnet confirmation's F1: "the page-view WIRING in `web/src/main.ts`
is unpinned: rewired to `beforeEach` every test still passes (the pins
install their own subscription; nothing reads `main.ts`)"): the brief
does not name it; it is absorbed here as the same surface's second gap,
and the master may strike it at the review (one paragraph and one
scenario to delete). A SOURCE PIN reads the bootstrap's text WITH
COMMENTS DROPPED FIRST (`buttonLaw.spec.ts`'s precedent: a comment
cannot opt anyone in — the tiers clause of the very requirement item 1
appends to calls a regular expression over raw text "a window by another
name"), then: the page-view function is handed to exactly one router
hook, and that hook is `afterEach`, by name, bare —
`router.afterEach(pageViewRoute)`. THE MUTANTS M3-b: the line rewired
to `router.beforeEach(pageViewRoute)`, to
`router.beforeResolve(pageViewRoute)`, to either through the
route-alone wrapper, to `router.afterEach((to) => pageViewRoute(to))`,
and the live line gone while a comment still names it — each reds naming
the line.

## Item 4 — `internal/triage`: the three drain registrations, held by a static read

### The tree (the brief's `internal/server` is a slip: the constructors live in `internal/triage`)

Batch 8 landed `drainRetriageLanes` (matcher_test.go, a package
function over the service) and registered it in a `t.Cleanup` by each
of the three constructors that open a database and build the lane's
service: `newConsumerEnv` (consumer_test.go), `newDefectsEnv`
(defects_test.go) and `newStampEnv` (ingest_stamp_test.go) — each
registered AFTER its `t.Cleanup(func() { _ = d.Close() })`, so it runs
BEFORE the close (cleanups run last-registered first). The two
mid-test polls (`parkEnv.awaitNoRetriageLane`, the fingerprint hook
cell's loop) call the one definition and register nothing. Batch 8
returned this pin: under the hold the detector reported 7 of 10
processes, the silent three its own scheduler edges.

### The ruling

THE PIN (a static read by Go's parser, the shape of
`retriage_wait_pin_test.go`): in each of the three files, the named
constructor exists as a package function and its body holds EXACTLY ONE
call to the package function `drainRetriageLanes` — an identifier call,
never a method or a selector — inside a `t.Cleanup` call's function
literal, and that `t.Cleanup` statement stands AFTER the `t.Cleanup`
whose function literal closes the database. THE MUTANTS, each red
naming the constructor and its file: M4-a one registration removed
(each of the three alone); M4-b the drain's cleanup moved ahead of the
close's; M4-c a second registration; M4-d a method or a renamed copy in
its place. THE ORACLE HAS NOTHING TO CHECK: a constructor or a file
gone reds the read by name — never a silent pass.

## Item 5 — the two-argument `document.open` mis-key

### The tree

`openGuardBody` (internal/reports/shell.go) wraps `document.open` as
`(...args) => (args.length >= 3 && refused(args[0]) ? null :
nativeDocumentOpen.apply(document, args))`: the window-open form is
three or more arguments, the classic form fewer. Three Go pins read
the law strings of the served shell, `args.length >= 3` among them
(`assertOpenGuardBeforeBundle` in shell_open_guard_test.go, and the
export's and the server's own cells). The journey cell
`guard-reads-what-the-call-names` (web/tests/journey/awesome-trace-
opener.e2e.ts) runs P9 — three arguments, the host and the empty
string, refused — and P12 — the classic form in a window to the mount's
own document: `document.open()` with NO argument hands the document
back and a write lands.

### The reading

PR #31's review (its record, §F) and its spec review (round 2's
observations): a wrap keyed on TWO or more arguments would survive
every pin — it mis-reads only the two-argument classic form whose first
argument is empty, `about:` or the host (`refused` answers true for
each), and no leg calls `document.open` with two arguments; the
standing Go pins read the LETTER (`args.length >= 3` as a string), so
they red that spelling alone. The ledger queued the pin (03:04, Dec
18); a pin is an assertion, never a fold.

### The ruling

THE PIN: P12's window gains the leg `document.open('', 'replace')` —
the classic form with two arguments, an empty first argument, the
browser's own call to reopen a document for writing — after the
witness: it hands the document back (the return is the document, never
null), a write lands, no window opens, no request leaves the instance's
origin (the cell's request counter). THE MUTANT M9d: the key `>= 3` →
`>= 2` — the leg reds (`null`); the three Go pins red the letter too.
The leg lives in the journey because the law is Chromium's (jsdom's
`document.open` is not the browser's): the cell runs at the landing's
committed-tree check and in the quiet window, as every journey does.

## What does NOT change

- Product code: `internal/ingest`, `internal/plugin`, `internal/triage`
  and `internal/reports` keep their non-test bytes; `web/src` keeps all
  of its bytes — `git diff --quiet` on the paths: empty.
- No pixel, no interaction: no UI review is owed (A18); the web gates a
  landing under `web/` owes still apply (the token lint and the LAW
  specs by file).
- No bound added to an existing wait and none widened: the re-arm
  test's 5 s, 10 s and `waitRunning`'s budget stand; the drain's
  `retriageDrainBound` stands.
- No skip, no retry, no quarantine, no deleted test; no migration; the
  guard's body is byte-identical.

## Owner Requirements Table

| # | The brief's ask (verbatim) | Absorption |
|---|---|---|
| 1 | "The `seedSeq` race in `internal/ingest/verdict_test.go` (a package-level counter `seedSeq++` written by two parallel tests under the race detector): an atomic or a per-test value; the pin: the race detector green with the parallel tests; the mutant: the plain counter back reds under `-race`." | The counter race-free; the pin the package's `-race` run; the detector's red measured at its rates (0 of 20 on the real trio) and made deterministic by the static read (item 1) |
| 2 | "The plugin timing test, both cases: the fixed five-second wait and the handshake case: state what the test waits for and how it fails: on a timeout it DUMPS the plugin host's state (the process list, each plugin's phase, the last method call and its timing) before failing, so a real lost spawn is told from a slow runner by evidence; the wait's budget and its relation to the 200 ms method timeout (`internal/plugin`); the pins; the mutants (the state dump dropped; the wait widened without the dump)." | What it waits for and why it can never hold (the anchor read after the enable), measured; the anchor's ruling and its static pin; the budget kept with its L3 comment; the 200 ms rows attributed; the dump through one helper with its three signatures; the third case (the master's ruling on D1): the loop count bound to this subtest's own live frames (ruling 4); the pins P2-a, P2-b, P2-c, P2-d; the two mutants mapped; "the last method call and its timing": the host records no per-call timing and no seam is added — the phase markers, timed by the audit rows, stand in (ruling 3) (item 2) |
| 3 | "A sixth P2 cell for a `beforeResolve` guard: the pins (the web's `designSystemLaw.spec.ts` or the law's own cell) tell `afterEach` from `beforeEach` alone: latent, no such guard exists under `web/src` today: the cell pins that no hook named `beforeResolve` is registered outside the law's list (or whatever the ledger's item means once you read the fifth cell's shape): say precisely what is pinned and what mutant reds." | The ledger's meaning, measured: a `beforeResolve` subscription behind a route-alone wrapper survives every standing cell; the sixth cell (the hold in a `beforeResolve` guard after the subscription) reds it; the law's own cell is `analytics.spec.ts` (`designSystemLaw.spec.ts` carries none of the law); the static ban on a `beforeResolve` guard is REJECTED (it would ban a lawful guard, not the mis-wiring); 3b absorbs the main.ts source pin, the ledger's second line for this surface — comments dropped before it reads, the lingering-comment mutant among its five (item 3) |
| 4 | "A static pin on the three drain registrations: batch 8 landed `drainRetriageLanes` in the three triage test constructors (`internal/server`'s triage tests: read them): the pin: a static read (Go's parser) that each of the three constructors registers the drain exactly once; the mutant: one registration removed reds it." | The static read over the three constructors of `internal/triage` (the brief's `internal/server` corrected), with its order rule and four mutants (item 4) |
| 5 | "The `>=2` mis-key pin (queued from PR #31's review): read the ledger's line and the code it names; state the pin and its mutant." | P12's two-argument classic leg `document.open('', 'replace')`; the mutant `>= 2` reds it (item 5) |

## Spec deltas (the ruling)

Four requirements, each MODIFIED by scenarios only, its SHALL unmoved,
its letter carried whole from the main spec's own bytes (the rooted
assembler `batch9-logs/build-deltas.py`: `--check --root` rc 0,
`TOTAL lost words: 0`, `40-gate-deltas-build.log`,
`41-gate-deltas-check.log`):

- `test-strategy` :: "The tiers and what each may depend on" — one
  scenario appended (item 1: the `t.Parallel()` clause's letter already
  says a parallel test calls it "only when it owns all of that state";
  the scenario states the counter).
- `test-strategy` :: "No oracle waits on a transient state" — three
  scenarios appended (item 2: the anchor read before the act, and the
  dump on timeout; the third case: a count of what the test's own act
  started reads its own live frames; item 4: the drain's registration
  held by a static read — the batch-8 precedent's requirement, carried
  whole).
- `analytics` :: "Auto-pageview disabled, route names only
  (data-content ban)" — two scenarios appended (item 3 and 3b).
- `web-ui-reports` :: "Embedded Allure viewer" — one scenario appended
  (item 5).

No requirement's letter changes; no requirement is added. The dump's
rule is stated inside item 2's scenario; the master may lift it into a
requirement of its own the day a second wait needs it.

## Impact

- **Zone (4 test files edited, 4 or 5 new files, and the change's own
  files)**:
  `internal/ingest/verdict_test.go` and a new
  `internal/ingest/seed_seq_pin_test.go`;
  `internal/plugin/detector_rearm_test.go` and a new
  `internal/plugin/rearm_dump_test.go` (the dump helper, its cell, the
  static pin, the `/proc` reader behind a Linux build tag with its
  stub) and a new `internal/plugin/rearm_loop_count_test.go` (the
  labelled count's helper and its cell); `internal/triage/retriage_drain_pin_test.go` (new);
  `web/tests/analytics.spec.ts` and a new `web/tests/mainBootstrap.spec.ts`
  (the source pin; or the same file — the implementer's);
  `web/tests/journey/awesome-trace-opener.e2e.ts` (P12's leg);
  `openspec/changes/fix-test-mechanics-batch-9/{proposal.md,design.md,tasks.md,specs/test-strategy/spec.md,specs/analytics/spec.md,specs/web-ui-reports/spec.md}`.
  A file's name is the lane's default, never a ruling: the pins and the
  mutants are.
- **Production behaviour**: none changes.
- **Notes for the master, not this change's**:
  - The rig reproduces the re-arm flakes on this box (the author's 2 of
    12, both at the anchor's line; the reviewer's 2 of 12, one at each
    line) and the `seedSeq` report not at all (0 of 20): the first two
    are a scheduling race at a per-cycle rate of 1.3 % under load and a
    dying frame in a baseline window; the third a detector window CI's
    runners hit once in many runs.
  - Item 3b is absorbed from the ledger; strike it at the review if it
    belongs elsewhere.
  - The two `atTheArm` flakes (November's and December 18's) are one
    mechanism — the ledger's "widen or retire" reading of the first is
    corrected by the forced interleaving: no budget cures an anchor read
    after the attach; the baseline's line is a SECOND mechanism, and the
    third case cures it (the labelled count).

## The gates this change owes (evidence under the lane's logs)

The focused cells under `-race`: `internal/ingest` (the three parallel
tests and the new static pin), `internal/plugin` (the re-arm cells, the
dump's cell, the static pin, the labelled count's cell with its
mechanics proof, the window cells), `internal/triage` (the
new pin; the drain's own cells); the web unit cells by the recipe's own
line (`analytics.spec.ts`, the source pin's file); the journey cell by
the recipe's own line (one worker, its server started unslotted); every
mutant red at its pin, recorded; `dev lint` once at the end;
`./devtool typos`; the vocabulary gate; `openspec validate
fix-test-mechanics-batch-9 --strict` — each recorded in `tasks.md`.
