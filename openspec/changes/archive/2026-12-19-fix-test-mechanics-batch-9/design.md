# Design: fix-test-mechanics-batch-9

Short by intent: five rulings, one per item, each with its reason, its
pin's observation and its edges (item 2 carries two: the wait's anchor
and the count's). The numbers are the proposal's; the logs are under
`/home/tobias/.tmp-ci/batch9-spec-logs/`.

## 1. Item 1 — the counter, and why the oracle is a static read

THE SHAPE. `seedDefect` numbers ids from `var seedSeq int` with
`seedSeq++`. Three parallel tests reach it; each owns its database, so
the ids need to be unique within ONE database only. The counter is
made race-free in either of two lawful shapes: an atomic (a variable
of an `atomic` type incremented through its method, or an integer
written only as `atomic.AddInt64(&x, 1)` and its kin), or a sequence
each test owns (a parameter, a value on the test's environment, a
derived id). `seedDefect`'s signature may change with it: the nine call
sites and the Postgres leg are the lane's to carry.

WHY NOT SERIAL. Dropping `t.Parallel()` from the three tests would
silence the detector too — by avoidance, not by closing: the shared
write stays a race the day a fourth test is marked parallel, and the
tiers clause asks a parallel test to own its state, not to stop being
one. Rejected.

WHY THE ORACLE IS STATIC. Go's detector (the ThreadSanitizer runtime
the toolchain ships) reports a pair of unordered writes only when the
second lands inside the first goroutine's next few sync operations:
each lock, unlock and channel operation advances a goroutine's epoch,
and an access older than its thread's clock history is read as
ordered. Between two `seedDefect` calls stand a dozen sqlite and
`database/sql` locks, so the real tests report once in many runs on
CI's runners and never on this box (0 of 20, quiet and rig); even a
barrier-released wave of single seeds reads 2 of 10. No alignment makes
the detector an oracle; law L4 names the alternative: a read of the
code.

THE READ (Go's parser, the package's `_test.go` files, parsed whole —
mode 0, never imports-only). It finds the package function `seedDefect`
and collects every write in its body, at any depth, to an identifier
declared at package level in the package's test files (`++`, `--`,
`=` and `op=`). Each such write must be the first argument of a call
to `sync/atomic` (the package imported under that path), or the
receiver of an `Add` method call; or the function's body must contain
none (the per-test shape). It refuses by name: the helper gone; an
`atomic` call through an alias whose import path is not `sync/atomic`;
a write through a pointer to the counter taken outside the helper (the
address-of operator on the package-level identifier anywhere in the
helper is a write site to read). THE RE-ANCHOR NOTE travels with every
failure: an equivalent shape (a sequence the test owns) updates the
read in the same change, under review.

THE PIN is still the behaviour: the package's focused run under
`-race`, the three parallel tests concurrent, green.

## 2. Item 2 — the anchor, the budget, the dump

### 2.1 The anchor's law

THE SEQUENCE of one cycle, in the two shapes that carry `atTheArm`:
`DisablePlugin` (marks stopping, writes `disabled`, clears the
process, kills it — the epoch unmoved) → `EnablePlugin` (writes
`loaded`, resets the streaks, takes the next loop generation under the
plugin's lock, `go p.supervise(gen)`, returns) → the test goroutine
reads `prev` → next cycle: the ready hook polls `SpawnEpoch > prev`.
The new loop, on its own goroutine: `beginSpawn` → `spawnAndHandshake`
→ `spawnProcess` (fork, exec) → `attachIfCurrent` (the process becomes
the plugin's and the epoch moves, in one locked step) → the handshake.

THE DEFECT: the anchor `prev` is read AFTER the call that produces the
fact it will await. The read is 22 µs of work after the `go` statement
(150 µs at p90 under the rig); the attach is 0.6 ms quiet and 7 to 13
ms under the rig; under load a descheduled test goroutine waits
millis, and 1.3 % of the rig's cycles read the anchor after the attach
had landed. Then `SpawnEpoch > prev` asks for an epoch ABOVE the one
the next enable will produce — nothing can satisfy it before that
enable, which comes after the wait.

THE LAW: the anchor is read before the enable. Between the disable and
the enable the epoch is stable by construction — `attachIfCurrent`
refuses while the state is `disabled` or `stopped` and while the loop
generation has moved, and the disable has taken the process away; after
the enable the re-arm's loop is the only spawner and attaches exactly
once per arm. So "the anchor precedes the attach" is true by
construction, not by timing, and the wait's predicate is false at the
worst for the attach's own duration.

### 2.2 The budget

Five seconds against a p90 of 13 ms under the rig: a margin of about
380. The bound stays; its comment gains law L3's three (quiet box: the
attach 0.6 ms after `EnablePlugin` returned, measured; what it proves:
the re-armed loop's first attach; the multiple) — or the wait is
declared through `wait.For` with the same numbers and records its
measured time per cycle. THE 200 ms ROWS: the hang and wedge rows'
per-call budget (`setDetTimeout(o, 200ms)` in `detector_adversary_
test.go`), twenty seconds earlier in the same shard's log; this test's
host sets no per-call budget; the attach precedes the first method
call, so no method budget can bound the wait.

### 2.3 The dump

ONE HELPER waits for an attach in the file; its failing path dumps,
then fails. The dump reads only what the host already holds, under the
locks it already has (the plugin's, the process's, the host's), and
the operating system:

| the fact | from |
|---|---|
| the shape, the cycle, the anchor, the budget, the elapsed | the test |
| the state, the last error, the epoch, the loop generation, the stopping mark, the restarts, the streaks, the attach's age | `pluginState` under `mu` |
| the process: pid, dead or alive, the death cause, the stop cause, the negotiated API, the calls in flight | `proc` under `mu` |
| the frames: `(*pluginState).supervise` and `(*pluginState).spawnAndHandshake`, the host's own (the labelled goroutine profile, §2.5), the process-wide count beside them | the goroutine profile at debug level 2 |
| the children of the test process: pid, state, command line | `/proc`, by parent (Linux; elsewhere the line says "not read") |
| the audit rows since the last `api_enabled`, with their times | the test's sink (`AuditEvent.Time`) |

THE PHASE MARKERS stand where a per-call record would: the negotiated
API is `initialize` answered; a non-nil detector set is
`detector.describe` answered; `running` is the spawn path complete.
Their times are the rows' (the sink stamps each row) and the attach's
age. No per-call timing exists in the host, and none is added: a write
on the call path for a test's dump is product code, not test mechanics.

THE THREE SIGNATURES (the proposal's table) read off these facts: the
anchor's (attached, the epoch equal to the anchor, no
`spawnAndHandshake` frame, the rows through `started`); the slow spawn's
(`starting`, the epoch unmoved, no attached process, a
`spawnAndHandshake` frame, the rows ending at `api_enabled`); the lost
spawn's (no attached process, no child, no frame, the rows ending at
`api_enabled`). The gated shape's reading: an attached process in
`starting` is the NORM there (the gate holds the handshake), so the
anchor's signature in that shape is "attached AND the epoch equal to
the anchor".

### 2.4 The pins and their mutants

| # | the pin | reds when |
|---|---|---|
| P2-a | static: the assignment feeding the ready hook's comparison precedes the iteration's `EnablePlugin` call, in the test's cycle loop | the anchor's assignment moved after the call (M1: the tip's shape), named with its statement order; the loop or the hook gone, by name |
| P2-b | the dump's cell: the host held before the attach, held in its handshake after the attach, and running; the dump names each phase's facts | a fact dropped from the dump (M2-b), at that fact; a phase held wrong, at the cell's own proof |
| P2-c | static: every wait for an attach in the file is the one helper's call; the helper's failing path names the dump | the dump dropped from the failing path (M2-a); an inline wait planted beside the helper (M2-c) |
| P2-d | the labelled count's cell: a loop started under this subtest's label is counted; one under another label, and an unlabelled one, are not; then the host's counts read exactly one after the start, after the cycles and after a crash | a label dropped from either loop-beginning call (the loop unlabelled, 0: M5-a); the count reading the process-wide frames again (M5: under the hold, a foreign supervise frame held alive through the first read and released before the second, reds `1 live, baseline 1`); a stale loop of this host planted (the window cells' mutants) still reds |
| the law | the re-arm cells green under `-race`; the rig's 2 of 12 become 0 BY CONSTRUCTION — both of the tip's lines (the anchor's and the baseline's) are closed by construction, the anchor's order and the labelled count | — |

THE MUTANTS, as the brief lists them: "the state dump dropped" is M2-a
(and M2-b per fact); "the wait widened without the dump" is M2-a on
the dump and M1 on the anchor — the forced interleaving reds the moved
anchor at a 700 ms and at a 5 s budget alike.

### 2.5 The third case: the loop count bound to this subtest's live frames

THE DEFECT (the reviewer's R2, read in the source): `base :=
superviseFrames()` before the host starts, `superviseFrames() == base+1`
after it. `Host.Stop` returns at its wait group's release — the loop's
deferred `Done` — before the goroutine's return completes, so a dying
loop's frame can sit on its stack while the next subtest reads its
baseline; under the rig it does. The same law as §2.1: an anchor read
before an act that can move it.

THE SHAPE, CHOSEN (the master's ruling offered two): the count is bound
to the live frames of THIS subtest's host and no baseline is read.
The two calls that begin a loop, `Host.Start` and `Host.EnablePlugin`,
are made on the test goroutine; a goroutine started inside `pprof.Do`
inherits its context's labels (`runtime/pprof`'s contract); the goroutine
profile at debug level 2 prints each goroutine's labels in its header
(`{rearm: "…"}`). One helper counts the stacks that hold a supervise
frame and this subtest's label. Measured with Go 1.27.5, with and
without `-race`: a loop under one label counts 1 for its owner, 0 for
another. WHY NOT A BASELINE TAKEN LATER: it would close the window one
level down only (the first subtest still faces the previous test's
dying frame) and add a bound per subtest; the labelled count closes
every window by construction and keeps the oracle — a stale loop of
this host carries this subtest's label and stays counted. THE EDGE: the
profile's label printing answers to the module's own `go` directive
(none under `go 1.24`, measured) — hence P2-d proves its mechanics
first; a mechanics drift is its own red.

THE HOLD: a foreign supervise frame held alive through the first read
and released before the second — a throwaway host's loop parked on the
house's test-only hold (`testHoldBeforeAttach`: the frame is on the
stack while the loop sits in `spawnAndHandshake`). THE MUTANT M5: the
process-wide baseline restored — reds under the hold at the first
check; the labelled count reads one under the same hold. The dump
(§2.3) carries both counts.

## 3. Item 3 — the phase argument, and the app's own line

THE PIPELINE (vue-router 4.6.5, `navigate`, read in the installed
package): leave guards, `beforeEach`, `beforeRouteUpdate`,
`beforeEnter`, `beforeRouteEnter`, `beforeResolve`, the finalization —
and after EACH phase a cancelled-navigation check, never between two
guards of one phase. A navigation superseded while held in a
`beforeEach` guard never reaches `beforeResolve`; one superseded while
held in a `beforeResolve` guard registered AFTER the subscription was
already seen by that subscription. Every guard is called as
`(to, from, next)`, and a guard that declares three parameters is
next-style to the router: its return is ignored and the navigation
waits for a `next` — so `pageViewRoute` handed raw to `beforeEach` or
`beforeResolve` hangs every navigation (measured: HANG on every shape;
a dead app at the first navigation). The silent mis-wiring is the
wrapper that hands the route alone.

THE SIXTH CELL installs the subscription, then a `beforeResolve` guard
holding `b`; `c` supersedes; the list is `c`. Under the
`beforeResolve` wrapper the subscription runs for `b` BEFORE the hold
(the phase's guards run in registration order), so `b` is counted
though cancelled: `b, c`. Under main.ts's line: `c`. The cell proves
its shape by the router's verdict (`cancelled`) before it reads the
list, as the standing cells do.

WHY NOT A STATIC BAN ON `beforeResolve` GUARDS (the brief's tentative
reading): it would forbid a lawful guard — the day the app registers
one, the pin is wrong, not the app — and would say nothing about the
mis-wiring when no guard exists, which is today. The behavioural cell
is true under both.

THE APP's OWN LINE (3b). The cells install the subscription themselves;
nothing reads `main.ts` (it boots the app at import and cannot be
imported). A source pin reads its text WITH COMMENTS DROPPED FIRST
(`buttonLaw.spec.ts`'s precedent — "comments cannot opt anyone in";
the tiers clause of the requirement item 1 appends to calls a regular
expression over raw text "a window by another name": a comment naming
`router.afterEach(pageViewRoute)` would satisfy a raw read with the
live line gone): exactly one router-hook call names `pageViewRoute`,
and that call is `afterEach` with the bare identifier as its sole
argument. It reds on `beforeEach` or `beforeResolve` (raw or wrapped),
on an `afterEach` wrapper that drops the failure, on the line gone, and
on the live line gone behind a lingering comment that still names it.
Unit cells reading `web/src` as text are the house precedent (the
parity and law cells).

## 4. Item 4 — the static read's rules

Three files, three constructors: `newConsumerEnv` (consumer_test.go),
`newDefectsEnv` (defects_test.go), `newStampEnv` (ingest_stamp_test.go).
Per file, parsed whole:

- THE CONSTRUCTOR EXISTS as a package function of that name (no
  receiver); gone, the read fails naming it.
- EXACTLY ONE call to `drainRetriageLanes` in its body, at any depth,
  whose function is the bare identifier — never a selector (a method
  on the environment) and never another name (a copy).
- THE CALL SITS INSIDE a function literal passed to `t.Cleanup`
  (a call whose function is the selector `Cleanup`).
- THE ORDER: that `t.Cleanup` call's position follows the `t.Cleanup`
  whose function literal holds the database's close (a call of
  `.Close` on the database identifier) — cleanups run last-registered
  first, so the drain runs before the close, against an open database.

THE MUTANTS: a registration removed; the drain's cleanup moved ahead
of the close's; a second registration; a method or a renamed copy. THE
NOTHING-TO-CHECK RULE: a missing file or constructor is a red by name.
The two mid-test callers (`parkEnv.awaitNoRetriageLane`, the
fingerprint hook cell) are not registration sites and are not read.

## 5. Item 5 — the leg and its mutant

THE GUARD: `(...args) => (args.length >= 3 && refused(args[0]) ? null :
nativeDocumentOpen.apply(document, args))`. THE LEG: in P12's window,
after the witness, `document.open('', 'replace')` returns the document
(not null) and a write lands; the cell's popup and request counters
read zero. UNDER THE MUTANT (`>= 2`): the call has two arguments and
`refused('')` is true (`target === ""`), so the wrap answers `null` and
the document is never reopened — the leg reds at the return. The three
Go pins red the letter `args.length >= 3` too; the journey leg is the
law's oracle (the behaviour, in the browser). The return is read, never
a landed write alone (design §7 of the hardening change: a write opens
a loaded document natively).

## 6. The zone map

| the file | the item | the owner |
|---|---|---|
| `internal/ingest/verdict_test.go`, `internal/ingest/seed_seq_pin_test.go` (new) | 1 | this lane alone |
| `internal/plugin/detector_rearm_test.go`, `internal/plugin/rearm_dump_test.go`, `internal/plugin/rearm_loop_count_test.go` (new, or folded into the dump file) | 2 | this lane alone |
| `web/tests/analytics.spec.ts`, `web/tests/mainBootstrap.spec.ts` (new, or folded into the first) | 3, 3b | this lane alone |
| `internal/triage/retriage_drain_pin_test.go` (new) | 4 | this lane alone |
| `web/tests/journey/awesome-trace-opener.e2e.ts` | 5 | this lane alone |
| `openspec/changes/fix-test-mechanics-batch-9/**` | the change | this lane alone |

No product file; no file another open change names (the master's
roster decides at the dispatch). File names are defaults: the pins,
the mutants and the zones' disjointness are the rulings.

## 7. Risks and limits, bounded

- **The detector's rates are this box's.** The re-arm flake reproduces
  under the rig (2 of 12); the `seedSeq` report does not (0 of 20). The
  oracle of item 1 is the static read; the detector's count is
  recorded as evidence.
- **The rig is heavy** (one hog per core, 99 % busy): each reading ran
  once, short, under the box's rules; the implementation pass owes no
  rig run beyond the re-arm cells' before-and-after (A17's focused
  cells).
- **The `/proc` reader is Linux-only**; elsewhere the dump says "not
  read". CI's runners and the box are Linux.
- **The journey cell costs a battery's shape**: one cell by the
  recipe's line in the lane (one worker, the server started unslotted
  — the lane-worker skill's rule), the battery at the landing.
- **Every static pin is a record of a choice**: each carries the
  re-anchor note, so an equivalent rewrite updates the pin in the same
  change instead of being refused.
- **The labelled count leans on the runtime's profile format**: the
  labels print under the module's `go 1.27.5` directive (none under
  `go 1.24`, measured); the module's directive only rises, and P2-d
  reads the mechanics before the counts.
- **A slip of this fix round, owned**: one scratch probe was written
  into the shared worktree's root by a failed `cd` (`main.go`, an
  untracked file; removed at once; `go.mod` and `go.sum` there were
  never touched — the worktree's own, unmodified in its status).
