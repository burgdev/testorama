# Proposal: fix-test-mechanics-batch-11

<change type="fix-test-mechanics" scope="test-strategy, docs gate">Three test-mechanics items of one class in one change (A16): two SSE integration tests' shared five-second wait starved under the race detector's load (their reader helper swallows a forbidden frame that arrives before the awaited one), a lease-exclusivity test whose assertion demanded the first holder always win (a lawful steal reds it), and a gate script's self-read pin that passes an un-awaited wait while a never-signalling page logs two faults per load — each read, ruled by construction and pinned with its named mutants; no product code moves; four items the brief or this pass names are RETURNED to the queue, said so</change>

## Why

THE STANDING WORDS, carried verbatim from the two records that queued
this batch:

- the runner-flakes probe (`readings-runner-flakes-1220.md`), test 1's
  reading: **"the test waits (≤5 s) for the `av-web` frame on the virtual
  SSE stream; delivery is the live manager's 200 ms outbox poll fanned to
  the subscriber. Under `-race` the whole per-iteration server (own DB,
  own manager, own poll goroutines) runs slow enough that the poll
  starves … So the mechanism is a SHARED DEADLINE flake (the 5 s `waitFor`
  vs a load-sensitive delivery pipeline), not a visibility defect"**;
  and its totals: **"test 1: 850 iterations (50 + 300 + 300 + 200), 1
  failure"**, **"Test 2: 950 iterations (50 + 300 + 300 + 300), 0
  failures."**
- the same record, test 2's reading: **"the assert at jobs_test.go:696
  fires when `aRuns+bRuns != 1` after the 200 ms exclusivity window: CI
  saw `a=1 b=1` — BOTH registries ran the job once. The claim path is
  atomic (`ClaimJob`'s `INSERT … ON CONFLICT … WHERE jobs.lease_until <=
  stealAt OR jobs.owner = excluded.owner`), so exclusivity can only break
  by a legitimate STEAL"**; and: **"NOT reproduced locally: 950 race
  iterations incl. the two-loop contention leg, all green — the CI-side
  scheduling stall stays a CI-only reading (medium confidence on the
  exact stall, high confidence on the exclusivity-break-by-steal
  mechanism: both counters at 1 with the holder's lease-lost WARN before
  the assert admits no other path in the code)."**
- the batch-10 code review (`code-review-fix-test-mechanics-batch-10
  .prereview-glm54.md`), O1: **"P4-b passes an un-awaited wait. `main()`'s
  read … the needle … matches the call's text and order, not its `await`
  — proven green on the real build with the gate absent
  (`zz-cr-unawaited.log`). Direction (one token, an assertion's needle —
  never an A8 fold): the needle becomes `"await page.waitForSelector(…)"`. "**
  and O2: **"a never-signalling page logs two faults per load. `settle`
  faults and returns `[]`; `judgeCoarse` / `judgeFine` then add `no
  rendered button for … — the page has nothing to judge (no vacuous
  pass)` — misleading (the page may have buttons; the list was never
  read): 3 loads → `6 harness fault(s)` … The exit is right (2).
  Direction if wanted: `settle` returns a sentinel and the judges return
  before the vacuous-pass fault."**

Their reading here: three items the probe and the review left queued —
one proposal, a section per item, one lane, one review, one landing (A16).
All three are test mechanics; no product code moves: `internal/live`,
`internal/server`'s non-test bytes, `internal/ops/jobs.go`,
`internal/db/jobs.go` and `internal/ids` keep their bytes (the change
owes the code review alone — A18, its proof the empty diff under the
product paths). The brief's two returned items, this pass's
one own and the fix round's one product surfacing are named under
"Returned to the queue" below (A16: a batch names every
item it absorbs and every item it returns — the sibling SSE test, returned
by the first cut, is ABSORBED here as item 1's second file).

THE PARENT: `dc83bb1d` (`main`). THE LOGS: the readings under
`/home/tobias/.tmp-ci/test-mech-b11-logs/` (every number below names its
file), the probes' sources beside them (`probes/`), the scratch copies of
the script and the rigs under `rigs/`, the assembler
(`build-deltas.py`, re-cut from the tenth batch's).

THE READINGS' BOX: the clone `/home/tobias/.tmp-ci/test-mech-b11-spec`
on `fix-test-mechanics-batch-11`; Go tests only through `./devtool test
'<Focus>' '<pkg>'` under `scripts/compile-slot.sh` (the devtool's own
line) with `TMPDIR=~/.tmp-ci` and go-1.27 first on `PATH` (the system
`go` is 1.18.1 and cannot parse the module's directive); the scratch
probes untracked files, deleted after, their sources kept (`probes/`);
every mutant a byte-restored edit of a product file (`00-sha256-before.txt`,
`sha256sum -c` OK after each); the shared worktree read only (its
`_work/briefs/` — the two records), never written; `web/node_modules`
never installed — the clone's is the symlink the brief names, read and
executed (Playwright's import for the script's scratch copies), never
rewritten.

## Item 1 — `internal/server/it_virtual_test.go` and `it_visibility_test.go`: the shared five-second wait

### The tree (symbols)

`TestVirtualSSEIT` (it_virtual_test.go) builds `vtEnv(t)` — which calls
`newAuthEnv(t, nil)`: the SSE cadence is the product default, 200 ms,
INHERITED and unsaid (the package's other SSE tests set
`c.SSEPollInterval = 30 * time.Millisecond` themselves) — opens the stream
as `dev.web` on `project.<vp>` through `openVisSSE` (it_visibility_test.go;
its connect wait is its own 5 s), seeds three `event_outbox` rows with
`ids.New()` (RANDOM ids; the outbox's own law mints time-ordered ones —
`internal/ids/outbox_id_law_test.go` walks the non-test files only), then
awaits `av-web` through the reader's own helper
(`sseReader.waitFor`, it_visibility_test.go): one shared 5 s deadline, a bare `sse frame
timeout`; then `time.Sleep(700 * time.Millisecond)` and a non-blocking
drain that fails on any line naming `av-api` or `gv-1`. ITS SIBLING,
`TestVisibilitySSEIT` (it_visibility_test.go), is the same shape on another
cast: `itVisEnv(t)` → `newAuthEnv` with `c.Roles = config.RoleAPI` and NO
cadence (the same inherited 200 ms), the stream as `bounded.token` on
`project.alpha`, two seeds `ids.New()` (`run-im910` awaited, `run-elara`
forbidden), the same 5 s `waitFor`, the same 700 ms sleep and drain.
THE SHARED HOLE: `waitFor` CONSUMES the lines it does not match — a
forbidden frame arriving BEFORE the awaited one is swallowed unread, and
the drain judges only what follows the marker; with random seed ids the
delivery order is random, so half the orderings pass a leak. Measured at
the helper's own level, without a server (`fixround/10-item1-fr-cure-x3.log`,
`TestZZB11FrSwallowHole`, 3/3): the forbidden frame first — `waitFor
returned the marker … having consumed the forbidden line unread; the
post-marker drain read 0 line(s), leak caught: false`; the forbidden frame
last — `the drain catches the leak: true (half the orderings pass a leak)`.
The transport:
`live.Manager.Start` → `initCursor` (the outbox's max at boot: EMPTY here,
so `""`) → `tailLoop` (a ticker at `PollInterval`) → `tail` (one statement
per poll, `id > cursor ORDER BY id`, broadcast in that order) →
`handleEvents` (routes_live.go): the virtual topic expanded to
`project.alpha`/`project.beta` at subscribe (`expandVirtualTopics`,
virtual.go), the handler's FIFO loop over the subscriber's channel, the
`sseGate.allow` per frame (`RunVisible`, fail-closed, the verdict cached
per run id). `wait.For` (`internal/testutil/wait`) is the one wait helper:
`Bound{What, Quiet, Multiple}` — the bound IS the type, the record line on
every green run, the failure naming the fact.

### The reading: reproduced — 2 in 300, both the bare timeout

`01-item1-repro-count300.log`: `./devtool test 'TestVirtualSSEIT'
'./internal/server -count=300 -v'`, 300 iterations in 433.85 s under
`-race`, 298 PASS, 2 FAIL, both `it_virtual_test.go:469: sse frame
timeout`, zero `frame leaked` lines. Iteration 1 — the process cold
(`dbtemplate` built in the test binary: `10.67s`) — and iteration 105, warm
at **`5.78s`** (setup ≈0.8 s + the full 5 s wait: the probe's 5.79 s and
CI's 5.80 s band to 20 ms). The passing iterations: p50 1.29 s, p90 1.69,
p99 2.23 — the marker lands inside the first or second poll of its seed
on a quiet box. The box carried a neighbour lane's load (a headless
browser, a journey server; load average ≈4 of 20 cores) — a rate of
0.67 % against the probe's 0.12 % on a quiet one, the same message. THE
STANDING SLEEP'S OWN HOLE, read in the tree: `waitFor` CONSUMES the lines
it does not match, so a forbidden frame arriving BEFORE the awaited one is
swallowed unseen and the 700 ms drain judges only what follows the marker
— with random seed ids the delivery order is random, and the drain is a
guess at it (the probe's own note: the id smell). Candidate B (a leak) fired
nowhere in 1,150 recorded iterations: the gate's deny is deterministic. The
sibling has not flaked in the recorded runs — one topic and no fan do not
touch the shared-deadline mechanism — and its hole is the helper's.

### The ruling

1. **THE MARKER IS THE TEST'S OWN LAST-SEEDED FRAME, TIME-ORDERED, IN BOTH
   TESTS.** The seeded rows are minted by ONE `ids.EventSequencer` (the
   outbox id law's shape, followed by choice in a test file), the forbidden
   rows first (`av-api`, `gv-1`; `run-elara`), the awaited marker (`av-web`;
   `run-im910`) LAST with the greatest id; the body checks the precondition
   (the marker sorts last) before it waits. The marker's arrival on the
   wire PROVES the forbidden rows were broadcast before it and judged by the
   gate: a snapshot that holds the marker holds them (committed earlier,
   lower ids first in the batch), the handler's loop is FIFO, and the
   `project.activity` summary of a forbidden run rides the gate's cached
   per-run verdict (design §1.1). THE 700 ms SLEEP AND THE POST-MARKER DRAIN
   ARE DELETED (the test-strategy law: no read behind a fixed delay); every
   line the wait itself consumes is checked for a forbidden run id — a leak
   anywhere on the wire keeps today's line, `frame leaked through the
   virtual fan`, and the swallowed-leak hole closes with the helper (ruling
   4).
2. **THE WAIT GOES THROUGH THE ONE WAIT HELPER, ITS BOUND DERIVED FROM THE
   POLL INTERVAL BY TYPE**: `wait.Bound{What: "the marker frame <run>
   reaches <topic>", Quiet: <the cadence the test's env sets>, Multiple:
   100}`. The cadence is each test's own STATED number — the body's env
   builders set `c.SSEPollInterval` to the product default, 200 ms (the
   stream is judged at the cadence a deployment runs; the package's 30 ms
   convention is refused: the stall is load-induced in absolute time, and a
   shorter cadence with the same multiple would SHORTEN the absolute
   bound). The multiple is one hundred polls (20 s at 200 ms): the standing
   budget — 25 polls unsaid — was exceeded once in 300 here and once on
   CI's 4-vCPU shard; a hundred polls is a hundredfold slowdown of one
   pipeline, beyond any load the readings show, and costs nothing on a
   green run (the helper returns the moment the fact lands and RECORDS the
   measured time against the bound — the evidence the next bound reads,
   L3's shape). The declaration's comment carries the quiet measurement:
   inside one poll — the fix round's record lines read 21–104 ms warm and
   250 ms cold on the virtual fan, 42–104 ms on the visibility boundary
   (`fixround/10-`, `fixround/11-`: margins 83.9×–643.9× on the 20 s bound).
3. **THE FAILURE TELLS THE TRANSPORT'S LIVENESS APART FROM THE GATE'S
   VERDICT.** The helper's own line names the fact and the derivation
   (`wait: the marker frame av-web reaches project.<vp> on the virtual
   fan: not met within the 20s bound (quiet 200ms x 100), N checks`) — a
   TRANSPORT failure; the predicate, called once more exactly on the
   limit, first logs the transport's state: the outbox rows by id and run
   (the marker is there — the test's own write landed), the stream's state
   (open with its reader alive, or ended), the lines seen since the
   connect. The leak fault keeps its own line and names the forbidden run:
   the two can never be read as one.
4. **THE PIN IS STANDING, OVER THE ONE BODY BOTH TESTS RUN, AND ITS PINS
   ARE TAKEN BEFORE THE SEED.** The body's order is fixed: (i) the connect
   (`openVisSSE` — its gate's reads need the pool), (ii) THEN the read
   pool's EVERY connection pinned (`db.Open` gives it eight;
   `Stats().MaxOpenConnections` read at run time, the pins taken
   concurrently so every pin queues before any later reader), (iii) THEN
   the seed, (iv) the stall timed FROM THE SEED, (v) the wait. WHY THIS
   ORDER (round 1's D1): a tail tick whose query is issued between the
   marker's commit and the last pin's queuing finds a free connection,
   reads the marker and delivers it BEFORE any hold — the pin is then
   green without having stalled anything, and M1-a is green with it (the
   review measured it with a 150 ms late pin: the marker in 8–45 µs, the
   mutant 3/3 green). With the pins first, every earlier query's snapshot
   predates the seed and every later one queues behind the pins: no tick
   can read the marker before the release — deterministic, not near-true.
   MEASURED on the reordered body (`fixround/10-`, 3/3): the pins land
   199–224 ms before the seed (outside the wait's clock), the marker
   786–790 ms after the seed — the stall plus one poll — inside the 1 s
   bound. ONE BODY, BOTH TESTS: the cast is the body's parameter (the env
   with its cadence stated, the token and the topics, the marker run, the
   forbidden runs, the seed rows); `TestVirtualSSEIT` and
   `TestVisibilitySSEIT` are its two invocations with no stall at the product's
   cadence under the 100-poll bound — the cure and the pin are the same
   code for both (A16: one mechanism, one law, one pin). THE PIN'S CAST IS
   THE VIRTUAL FAN, RULED: the richer path — the topic expansion AND the
   per-frame gate — proves the construction once for both tests; a second
   standing pin over the visibility cast would double the pin's ≈1.3 s on
   every CI run for the same law. It was built in the fix round as
   evidence only (`TestZZB11FrPinVis`: green 3/3 at 786–790 ms, red 3/3
   under M1-a) and is not ruled into the tree. THE HELPER'S FATE:
   `sseReader.waitFor` has no caller once both tests run the body — it is
   REMOVED, with `r_lines` (the drains' adapter, whose only callers were
   the drains the cure deletes); its shape — a shared deadline that
   swallows the lines it does not match — is the defect's own, and a helper
   left in a test file is the next SSE test's reach (the law names ONE
   wait helper). The `sseReader` type, its reader goroutine and
   `openVisSSE` stay: the body connects and reads through them
   (`conn.lines`). The other `.waitFor(` in the package is the analytics
   stub's (`stub.waitFor`) — untouched. The standing tests' own 20 s bound
   is not stalled in the tree (a 19.5 s stall per CI run would cost the
   heavy server package that time on every run); the pin proves the
   construction — the same helper, the same body, the same law — at its
   own scale.

### The acceptance (the pin and its named mutants)

- **P1-a, behavioural (both tests, with no stall)**: green on the body at the
  product's cadence, no forbidden line ever seen — the fix round's record
  lines (`fixround/10-item1-fr-cure-x3.log`, 3/3 each): the marker
  21–250 ms after the seed on the virtual fan, 42–104 ms on the visibility
  boundary.
- **P1-b, behavioural (the pin, standing — the reordered pole)**: the pins
  land before the seed, the marker at the stall plus one poll inside the
  declared bound, with the record line — measured (`fixround/10-`, 3/3):
  the virtual cast `the marker delivered 789ms … 790ms … 789ms after the
  SEED (the bound 1s = quiet 100ms x 10) … the pins landed 222ms … 224ms
  … 220ms before the seed`; the visibility cast the same at 786–790 ms
  over pins 199–206 ms before the seed (the evidence build, not in the
  tree).
- **THE MUTANTS**, each red at its pin, recorded: **M1-a the pin's bound
  shortened below the stall** (`Multiple: 5` → 500 ms < 750 ms) — both
  pins red on every run (`fixround/11-item1-fr-m1a-bound-below-stall-x3.log`,
  3/3: `not met within the 500ms bound (quiet 100ms x 5), 50 checks`, the
  dump before it: `the stream is open (reader alive); outbox=[…:av-api
  …:gv-1 …:av-web] (err=<nil>); lines seen=1; pool InUse=8 WaitCount=3` —
  the tail's query queued behind the pins); **M1-b the wait replaced by
  the fixed sleep the cure deletes** (read after 700 ms) — both pins red
  (`fixround/12-…-m1b-fixed-sleep-x3.log`, 3/3: `the marker was not on the
  wire 700 ms after the seed (the fixed sleep read before the stall
  ended)`; the tests with no stall stay green under it — a fixed sleep passes
  when nothing stalls: the pins are the oracle); **M1-c the marker seeded
  first** (the lowest id) — every marker test on BOTH casts reds at the
  precondition, naming the order (`fixround/13-…-m1c-marker-first-x2.log`:
  `the marker (…0001) must sort after every forbidden row ([…0002
  …0003])`); **M1-d the sequencer replaced by three `ids.New()`** — the
  precondition reds by the random ids' coin flips: 24 of 40, twelve of
  twenty on each cast (`fixround/14-…-m1d-random-ids-x20.log`; a red under
  repetition is evidence, never the oracle — the precondition is the pin).
- **The standing defect's own rate** (2 in 300 under a neighbour's load,
  1 in 850 quiet, once on CI) is recorded, never the oracle: the pin is.

### The zone

`internal/server/it_virtual_test.go` (the body — the lane's default place
for it — `TestVirtualSSEIT` on it, the pin over the virtual cast, the env
helper's cadence) and `internal/server/it_visibility_test.go` (item 1's
SECOND FILE: `TestVisibilitySSEIT` on the body with its cast;
`sseReader.waitFor` and `r_lines` removed; `openVisSSE`, the `sseReader`
type and `itVisEnv`'s cast kept — the visibility cast reaches the body
through an opts-bearing sibling of `itVisEnv` that states the cadence, the
standing helper delegating to it). No product file.

### The delta

`test-strategy` :: **"No oracle waits on a transient state"** — one
scenario appended ("A frame the test itself seeds is awaited by a marker
ordered last, under a bound derived from the poll"), naming both tests and
the removed helper.

## Item 2 — `internal/ops/jobs_test.go`: what exclusivity means

### The tree (symbols)

`TestEnsureJobLeaseExclusive` (jobs_test.go) ensures the job `watch` on two
registries over one database (`RegistryOptions{LeaseTTL: 400 ms}`), each
run function `counter.Add(1); <-ctx.Done()`, then: `waitFor(… aRuns+bRuns
== 1)` (the legacy helper: a 10 ms poll, `condition not met within …`),
the holder read off the counters, `time.Sleep(200 * time.Millisecond)`
("the loser keeps ticking against the held lease"), **`if aRuns+bRuns != 1
{ t.Fatalf("lease not exclusive: a=%d b=%d", …) }`**, the row's owner must
be the FIRST holder, `holderReg.RemoveJob("watch")`, the challenger's entry
waited for, the row's owner must be the challenger. The product
(`internal/ops/jobs.go`, `internal/db/jobs.go`): `beat = LeaseTTL/3`
(133 ms), `JobStealMargin` capped at TTL/4 (100 ms), `ClaimJob`'s single
statement succeeds only `WHERE jobs.lease_until <= stealAt OR
jobs.owner = excluded.owner`, the heartbeat's `UPDATE … WHERE owner = ?`
returning false when the lease was lost → `WARN job lease lost — aborting
run` → `cancel()`; `RegistryOptions.Now` is the injected clock ("tests
inject short TTLs / clocks").

### The reading: the CI lines reproduced BY CONSTRUCTION, not by a stall

The record's 950 green iterations stand (this pass added none: a stall is
not the tool). The steal is FORCED instead: the challenger's clock ahead by
TTL + margin + 100 ms (600 ms) — the drift the margin bounds, exceeded on
purpose through the `Now` seam — so its first tick finds the holder's
lease lapsed and steals, lawfully. `04-item2-probe-forced-steal.log`, the
STANDING assertion under that steal, 3/3 FAIL with CI's own lines in CI's
own order: `WARN job lease lost — aborting run job=watch`, then
`lease not exclusive: a=1 b=1` (the round-1 probe's single-phase shape:
the challenger drifted from its construction; the ruled body is two-phase —
ruling 3). WHAT THE STEAL SHOWS: the holder's run
function is still in flight when the challenger enters (it exits at its
NEXT heartbeat, one beat later) — so "two run functions never in flight at
once" is NOT what a steal preserves; what it preserves is the LEASE's law:
no run BEGINS while another's lease is live (unexpired past the margin) —
the claim's own predicate — and the dispossessed run aborts. The standing
assertion demanded the first holder always win: a stall breaks that
legitimately (CI's case), and the `lease row must be held by <the first
holder>` line after it breaks twice.

### The ruling

1. **THE TEST MEANS THE LEASE'S INVARIANT, AND ITS ASSERTION STATES IT.**
   Every run records a LEDGER entry (its worker, the real time, its
   registry's clock, the jobs row as its own entry read it: the owner and
   `lease_until`) and, under the ledger's lock, its exit. THE LAWS:
   **L1 — no unlawful overlap**: for every two runs in flight at one
   instant (the earlier one not yet exited when the later entered), the
   later run's entry — by ITS registry's clock, the comparison the claim
   itself makes — is at or past the earlier run's `lease_until` (as the
   earlier run's own entry read it) plus the margin; an earlier run
   already dispossessed at its own entry (the row named another owner) is
   recorded and checks nothing here. **L2 — the dispossessed run ends**:
   every run that lost its lease has exited, waited as a fact through the
   one helper (the abort fires at the dispossessed's next heartbeat; the
   bound a stated number of beats). **L3 — one holder, and the row says
   so**: after L2, one run is in flight and the row's owner is that run's
   worker. The handover takes the CURRENT holder (the run in flight), not
   the first winner.
2. **THE WINDOW IS THE DEFECT'S OPPORTUNITY, NEVER THE ORACLE.** The 200 ms
   window stays (five of the challenger's 40 ms ticks against the held
   lease — a handed-to-both claim shows inside it); L1 is evaluated at its
   end (fail fast) and again at the close, over the whole ledger: the law
   holds or fails whenever it is read.
3. **THE BODY IS TWO-PHASE, AND THE STEAL IS FORCED THROUGH THE INJECTED
   CLOCK AFTER THE WINDOW.** Phase 1 is the plain contention with BOTH
   clocks real: each registry's `RegistryOptions.Now` is a closure over a
   variable the test owns (zero here), the window runs, L1 is read at its
   end, and THE COUNT AGREES WITH THE LAWFUL STEALS READ — exactly one run
   in flight, the row naming it; a lawful steal read INSIDE the window (CI's
   own stall: a heartbeat let lapse past its margin) is LOGGED as the load
   event it is, the count is 1 + the steals read, every dispossessed run's
   exit is waited for (L2), and the run in flight is phase 2's holder — the
   guard's law and a dropped guard still read apart at L1 (M2-a reds there,
   deterministically: the later run's entry BEFORE the earlier's
   lease_until). [D1's cure, the code review's finding of 2026-12-20: the
   first cut's standing count — `entered == 1` whatever the laws read — was
   itself a pace-dependent oracle that CI's stall reds, a NEW LOGIC DEFECT
   of this spec, named as such.] Phase 2 sets the CHALLENGER's variable
   past TTL + margin + ε (the drift the margin bounds, exceeded on
   purpose): its NEXT tick finds the holder's lease lapsed and steals,
   lawfully; the ledger shows ONE overlap more (L1), the dispossessed run
   exits (L2), the row names the challenger (L3). The variable returns to
   zero before the handover (one clock from there — design §2.3 says why).
   The test is thereby GREEN under the very steal that reds it on CI —
   inside the window (logged, the count agreeing) and after it (phase 2's
   forced steal) — the cure's proof, by construction, with no stall and no
   rig; and M2-a is caught by the test's OWN phase 1, both clocks real.

### The acceptance (the pin and its named mutants)

- **P2-a, behavioural (the two-phase body)**: green 5/5
  (`fixround/20-item2-fr-two-phase-cure-x5.log`): phase 1 — `one run in
  flight (worker-b holds; the challenger's five ticks skipped against the
  live lease); the row names worker-b`; phase 2 — the steal at the
  challenger's next tick (31–43 ms after the switch), `lawful steal:
  worker-a entered 547–559ms past worker-b's lease_until (>= the 100ms
  margin)`, the dispossessed run exits 104–114 ms later (one beat), the row
  names the challenger; the handover 513–526 ms after `RemoveJob` — by the
  lease's expiry (design §2.3). The record lines' quiet times are the
  declarations' (the first claim 155–174 ms — one tick plus the first
  write on a cold table under `-race`; the steal 31–43 ms; the exit
  104–114 ms; the handover's expiry 513–526 ms). THE FIX ROUND (D1's cure,
  2026-12-20): the cured body green 5/5 (`fixround/impl-31-item2-cured-
  body-x5.log`: `phase 1: one run in flight (worker-b holds; the
  challenger's five ticks skipped against the live lease); the row names
  worker-b`, `3 runs entered in all (0 lawful steal(s) inside the window,
  then the forced one)`); and UNDER THE REVIEWER'S CASE — a deliberate
  lawful steal INSIDE the window, the holder's heartbeat stalled ≈500 ms
  (two handles over the one file, the replica shape; the holder's own
  write pool pinned right after its first claim so its renewal write
  queues behind the pin while the challenger's claims ride its own handle;
  the window stretched to 700 ms as CI's ran ~3× long) — GREEN 5/5 through
  the SAME phase-1 reading, the steal logged as the load event it is
  (`fixround/impl-30-lawful-steal-in-window-x5.log`: `phase 1: a LAWFUL
  steal inside the window — the load event CI recorded (a heartbeat let
  lapse past its margin; …): [lawful steal: worker-a entered 104ms past
  worker-b's lease_until (>= the 100ms margin)]`, `2 runs entered, 1
  exited after 1 lawful steal(s) inside the window; one run in flight
  (worker-a holds); the row names worker-a`, phase 2's forced steal of the
  in-flight run, the handover 515–540 ms after `RemoveJob`, `the whole
  body green under CI's stall — 4 runs entered, 3 exited`). Evidence only,
  not ruled into the tree (a probe; its source kept as
  `fixround/impl-probe-ops_zz_b11_fr_probe_test.go`).
- **The round-1 record** (the single-phase probe the review re-ran — the
  same law in that shape): `lawful steal: worker-b
  entered 356–388ms past worker-a's lease_until (>= the 100ms margin)`,
  `2 runs entered, 1 exited; the row is held by worker-b`, the handover to
  worker-a, `3 runs entered in all` (`05-item2-probe-ledger-cure-x5.log`,
  5/5; the review's own build read 355–357 ms, its `32-`).
- **THE MUTANTS**, each red at its pin, recorded: **M2-a a lease handed to
  both** — the claim's guard dropped (`WHERE jobs.lease_until <= ? OR
  jobs.owner = excluded.owner` removed) — the test's OWN phase 1 reds at
  L1 at the window's end on every run, both clocks real, no rig
  (`fixround/22-item2-fr-m2a-claim-guard-dropped-x3.log`, 3/3: `UNLAWFUL
  overlap: worker-a entered -306ms past worker-b's lease_until, before the
  100ms margin`; re-run on the cured body, `fixround/impl-42-m2a-guard-
  dropped-x3.log`); **M2-b the first holder always wins** (the standing
  assertion in place of the ledger's reading after the PHASE-2 steal —
  phase 1 carries no first-holder assertion since D1's cure: its count
  agrees with the lawful steals read) — red with
  CI's own line (`fixround/21-item2-fr-m2b-standing-assertion-x3.log`, 3/3:
  `lease not exclusive: a=1 b=1`; the holder's lease-lost WARN follows
  within a beat in this body — in CI it preceded the assert because the
  stretched window let the heartbeat fire first); **M2-c the lost-lease
  abort removed** (`cancel()` dropped in the heartbeat) — phase 2's L2
  reds (`fixround/23-item2-fr-m2c-abort-removed-x3.log`, 3/3: `the
  dispossessed run exits …: not met within the 2s bound`). Both product
  files byte-restored (`fixround/00-sha256-before.txt`, `sha256sum -c` OK).

### The zone

`internal/ops/jobs_test.go` (the test, the ledger, the forced-steal phase,
the `wait` import). The legacy `waitFor` stays for its other callers in the
file (existing waits are ledgered, not swept).

### The delta

`test-strategy` :: **"No oracle waits on a transient state"** — one
scenario appended ("An exclusivity test counts the overlaps against the
lease's own law, never the first winner").

## Item 3 — `scripts/docs-hit-check.mjs`: the pin's needle and the single fault line

### The tree (symbols)

`main()`'s startup self-read (P4-b, batch 10's item 4): it reads its own
bytes (`fileURLToPath(import.meta.url)`), slices `async function settle(`
to the first column-0 `}`, and takes `wait = settleBody.indexOf(
"waitForSelector('html[data-hydrated=\"true\"]'")` (line 559) and
`firstRead = settleBody.indexOf('BUTTONS')`: the read passes when `wait`
precedes `firstRead` — the call's TEXT and ORDER, never its `await`.
`settle(page, sel, load)` waits the signal under `HYDRATION_SIGNAL_TIMEOUT`
(5 s) in a `try`, and in the `catch` faults (`the page never signalled
hydration … the button list is not read on an unhydrated page`) and
`return []`; `judgeCoarse` and `judgeFine` then read `rendered.length ===
0` and add `no rendered button for … — the page has nothing to judge (no
vacuous pass)`. A top-level block before `main()` checks the build (no
built site / stale build: exit 2).

### The reading: the needle's blind spots, measured on scratch copies

`10-item3-*.log`, copies under `rigs/`, the build redirected to the tenth
batch's two-commit rig (copied fresh): (c) the STANDING needle with the
`await` dropped — the read PASSES (the run serves and loads; the floating
promise then dies on an unhandled rejection, `page.waitForSelector: Target
page, context or browser has been closed`, exit 1 — the review's own
finding; on the real build the same shape is GREEN, the gate absent); (e)
the ONE-TOKEN needle (`indexOf("await page.waitForSelector(…")`) with a
COMMENT inside the body carrying the awaited text and the call un-awaited
— the read PASSES the same way: a comment stands in for the call. (d) and
(f): the ruled needle, the same two shapes — refused at startup. The
never-signalling rig (`11-item3-*.log`, `--pages /code/ --widths 390`,
three loads): (a) the standing script — `6 harness fault(s)`, two per
load; (b) the sentinel — `3 harness fault(s)`, one per load; exit 2 both.

### The ruling

1. **THE NEEDLE REQUIRES THE `await`, AT A STATEMENT'S START**:
   `settleBody.search(/^\s*await page\.waitForSelector\('html\[data-has-
   hydrated="true"\]'/m)` — `search` with the `m` flag returns the match's
   index or −1, so the order comparison is unchanged. The anchor is the
   reason for more than the review's one token: an un-awaited wait refuses
   (no line begins with `await`), and a comment carrying the call's text
   refuses too (`//` is not whitespace). A reformat that breaks the line
   (`await page` + newline + `.waitForSelector`) is refused LOUDLY — the
   read's one honest failure — and updates the needle in the same change
   (the re-anchor note stays).
2. **WHY NOT THE PLAINER PINS** (the review's O3): (i) the two-commit rig
   as a STANDING self-test leg of the check — the stronger, behavioural
   pin; it closes the whole class (deleted, moved, un-awaited, commented,
   re-anchored) by a count on a fixture — is a fixture and a leg on the
   DEPLOY gate: a harness feature outside this batch's class and size,
   NAMED and RETURNED (below); (ii) the read as a vitest spec, or a unit
   pin of `settle` with a fake page, under `web/tests/` needs the gate
   script importable behind a main guard — a path where a wrong guard
   turns the deploy gate into a silent no-op (exit 0, nothing judged):
   REFUSED for a gate script ("nothing it names deploys" must never rest
   on a guard's correctness).
3. **THE SINGLE FAULT LINE**: `settle` returns a sentinel (`null`) when
   the page never signalled, and both judges return on the sentinel BEFORE
   the vacuous-pass fault — the settle's own line already names the leg,
   the selector and the bound. A page that signalled and holds no rendered
   button keeps today's fault: that list WAS read.

### The acceptance (the pin and its named mutants)

- **P3-a, static (standing — it runs on every check)**: the needle
  requires the awaited statement at a line's start. THE MUTANTS: **M3-a
  the `await` dropped** — exit 2 at the read, before any server or load
  (`10-item3-d-unawaited-ruled-needle.log`: the P4-b line, rc 2), where
  the standing needle let the run proceed (`…c-…log`: serving, 3 loads,
  exit 1); **M3-b a comment carrying the awaited text, the call
  un-awaited** — the one-token needle passes it (`…e-…log`), the ruled
  needle refuses (`…f-…log`, rc 2). The lawful script passes its own read
  (copy b, which carries the ruled needle, served and judged).
- **P3-b, behavioural (the lane's demonstration on the rig, recorded — the
  standing leg returns with O3)**: a never-signalling page logs ONE fault
  per load — measured `11-item3-b-cure-never.log`: `3 harness fault(s)`,
  exit 2, against the standing `6` (`…a-standing-never.log`). THE MUTANT
  **M3-c the sentinel collapsed back to `[]`** — two faults per load
  again (6): red at the pin (the count).

### The zone

`scripts/docs-hit-check.mjs`.

### The delta

`docs` :: **"The landing carries the product"** — two scenarios appended
(item 3: the check's settle pin requires the awaited signal; a page that
never signals faults once per load).

## Returned to the queue (A16: named, never absorbed)

- **The devtool's refusal of an older `go`** (the brief's own return:
  tooling, its own micro): the probe's box anomaly — a second concurrent
  `./devtool test` resolved `go` to the inherited 1.18 and read the SHARED
  worktree's `go.mod` while the shell that started it had `go` 1.27
  and its cwd the clone (three of three times; `ops-count300-parB.log`,
  `srv-count300-parB.log`, `srv-count200-parB2.log`). This pass's
  background loop scrubbed `PASEO_AGENT_ID`/`PASEO_AGENT_CWD`/
  `PASEO_WORKSPACE_ID` and pinned `PATH` (the probe's own fix) and ran
  clean; the devtool should refuse a `go` that cannot parse the module
  before any test binary is built — a one-line tooling micro.
- **The construction making the request's context unreachable from the
  detached writes, and the scrub's `slog.LogValuer` gap** (the brief's own
  return: product code): the first is batch 10's item 1, ruling 3 (design
  §1.4 there: `detach` taking a function that takes no context) — ruled,
  queued by name, landing when product code moves; the second is the
  master's record's (not among this pass's two sources — said plainly),
  product code by the brief's word.
- **The two-commit rig as a STANDING self-test leg of the hit-area check**
  (this pass's return; the review's O3): the behavioural pin that closes
  the self-read's whole class and carries P3-b's single-fault pin into the
  tree — a fixture page and a leg on the deploy gate, its own change. ITS
  FIXTURE LIST, from the code review's O5 (2026-12-20): the deleted,
  moved, un-awaited, commented and re-anchored shapes, the multi-line
  block comment (round 1's O1), and the three shapes the ruled needle
  still passes — the detached async IIFE with the call on its own line
  (`void (async () => { await page.waitForSelector(…) })()`), the decoy
  awaited call at a line start above the real un-awaited wait, and the
  awaited wait whose `.catch(() => {})` swallows the timeout.
- **The release write riding the cancelled loop's context** (the fix
  round's surfacing; product code): `RemoveJob` cancels the job's loop
  context and the `ReleaseJob` write `RunOnce` then makes fails on it —
  the handover is by the lease's EXPIRY (513–526 ms measured, ≈1.05 s
  under the challenger's drifted lease), `RemoveJob`'s doc allowing
  either outcome. A product ruling (a fresh context for the release, or
  the expiry kept and said), its own change; this batch's tests state
  the expiry as it is.
- **A lease born expired: `db.ClaimJob` stamps `lease_until` from a clock
  sampled BEFORE its write** (the implementation's surfacing; the code
  review's O4; product code): the write pool opens its connection lazily
  (`MaxOpenConns(1)`, the lock-taking `auto_vacuum` pragma among its
  first statements), so a first write that lands 1.3 s late (the lane's
  `impl/51-item2-cell-x20.log`, 1 of 20 under `-race`) writes a lease
  already 0.9 s in the past under a 400 ms TTL — the challenger's next
  tick steals it lawfully, the dispossessed run aborts at its first
  heartbeat. Benign at the product's two-minute default; biting every
  short-TTL lease test on a cold pool. The batch's test warms its own
  pool (one claim through the product's path, deleted before the
  registries start); a SHARED warm-up in `openOpsDB` is the test-side
  shape, and whether `ClaimJob` should sample its clock after the write
  is a product ruling — its own change.

## What does NOT change

- Product code: `internal/live/manager.go` (the tail, its order and its
  cadence), `internal/server/routes_live.go` (the handler's loop and the
  gate), `internal/server/virtual.go` (the fan), `internal/ops/jobs.go`
  (the claim's caller, the heartbeat and its abort), `internal/db/jobs.go`
  (the claim's statement), `internal/ids/ids.go` — `git diff --quiet` on
  those paths: empty.
- `openVisSSE`, the `sseReader` type and its reader goroutine keep their
  bytes (item 1's second file changes only its test's body, the helper the
  body replaces and the drains' adapter); the ops file's legacy `waitFor`
  keeps its other callers.
- No skip, no retry, no quarantine, no deleted test; no migration.
- The hit-area check's judges, sweeps, taps, its settle's signal and belt
  (batch 10's rulings) and its exit classes stand; the build check before
  `main()` stands.
- ONE WAIT'S BUDGET IS WIDENED, and it is the cure: the SSE tests' 5 s
  (25 polls, unsaid) becomes 100 polls of a stated cadence, derived by
  the type and recorded on every green run (L3's law for a widened bound);
  the pin's own bound is new and declared the same way. No other budget
  moves.

## Owner Requirements Table

| # | The brief's ask (verbatim) | Absorption |
|---|---|---|
| 1 | "`TestVirtualSSEIT` (`internal/server/it_virtual_test.go`): REPRODUCED (one in 850 race iterations): `sse frame timeout` at 5.79 seconds. … Rule the cure by CONSTRUCTION (a wait keyed on the event the test itself triggers; a deadline derived from the poll interval and stated; the assertion told apart from the transport's liveness) and the pin (the test green under a deliberately stalled poll up to the stated bound; the mutant: the wait shortened below the poll: red)." | Reproduced again — 2 in 300 (`01-`: iteration 1 cold at 10.67 s, iteration 105 warm at 5.78 s); the cure RULED by construction (the marker last and time-ordered, the sleep and the drain deleted; `wait.For` with `Quiet` the stated cadence × 100; the failure's dump tells liveness from the gate's verdict); the pin STANDING over the ONE body both SSE tests run (the sibling `TestVisibilitySSEIT` ABSORBED as item 1's second file by round 1's D2 — its reader helper, which swallows a forbidden frame that arrives before the awaited one, removed with its last caller), its pins taken BEFORE the seed and after the connect, the stall timed from the seed (D1: `fixround/10-`: green 3/3 at 786–790 ms of a 1 s bound over a 750 ms stall, the pins 199–224 ms before the seed), its mutants red (`fixround/11-`–`14-`: M1-a 3/3 at the 500 ms bound, M1-b 3/3, M1-c on both casts, M1-d 24 of 40) — item 1 |
| 2 | "`TestEnsureJobLeaseExclusive` (`internal/ops/jobs_test.go`): CI's message `lease not exclusive: a=1 b=1` after a lease-lost warning; not reproduced in 950 iterations; the reading: an exclusivity broken by a LEGITIMATE STEAL when the runner stalls the holder's heartbeat past the lease and its slack. Decide what the test MEANS (that two holders never run at once: which a steal preserves; or that the first holder always wins: which a stall breaks) and rule: the assertion states the invariant (never two at once: count the overlaps, not the first winner), with its mutant (a lease handed to both: red)." | The MEANING decided and stated exactly: a steal preserves the LEASE's law (no run begins while another's lease is live; the dispossessed run aborts) — never "two run functions never in flight" (the abort lags one beat); the assertion is the LEDGER's three laws (L1 the overlaps against the lease's own arithmetic, L2 the dispossessed run's exit, L3 one holder the row names); CI's lines reproduced BY CONSTRUCTION (a clock-drift steal through the `Now` seam — `04-`, 3/3), the cure green under it (`05-`, 5/5; the ruled TWO-PHASE body — both clocks real, then the challenger's clock switched after the window, round 1's Q1 — `fixround/20-`, 5/5); the mutant M2-a (the claim's guard dropped) red in the test's own first phase 3/3 (`fixround/22-`), with M2-b (`fixround/21-`, CI's line) and M2-c (`fixround/23-`) red — item 2 |
| 3 | "`scripts/docs-hit-check.mjs`: its self-read pin passes an UN-AWAITED wait (`waitForSelector(...)` without `await`) and a never-signalling page logs two faults per load. Source: `code-review-fix-test-mechanics-batch-10.prereview-glm54.md`, O1 and O2. Rule the pin's cure (the needle requires the `await`, or a plainer pin: say which and why) and the single fault line." | The needle RULED: the `await` required at a statement's start (a comment cannot stand in for the call — measured, `10-item3-e` vs `-f`); the plainer pins REFUSED with their reasons (the standing rig leg returned as its own change; a main guard on a deploy gate refused); the single fault line RULED (the sentinel; `11-item3-`: 6 faults → 3, exit 2 both) — item 3 |
| — | "NOT in this batch (say so in the proposal's "returned" list): the devtool's refusal of an older `go` (tooling: its own micro); the construction making the request's context unreachable from the detached writes, and the scrub's `slog.LogValuer` gap (product code)." | Said so, under "Returned to the queue", with this pass's one own return (the standing rig leg); the sibling `TestVisibilitySSEIT`, returned by the first cut, is ABSORBED as item 1's second file by round 1's D2 (A16: one mechanism, one swallowed-leak hole) |

## Spec deltas (the ruling)

Two requirements, each MODIFIED by scenarios only, its SHALL unmoved, its
letter carried whole from the main spec's own bytes (the rooted assembler
`test-mech-b11-logs/build-deltas.py`: `--check --root` rc 0, `TOTAL lost
words: 0`):

- `test-strategy` :: "No oracle waits on a transient state" — two
  scenarios appended (item 1: a frame the test itself seeds is awaited by
  a marker ordered last, under a bound derived from the poll — both SSE
  tests, the reader helper removed, the pins before the seed; item 2: an
  exclusivity test counts the overlaps against the lease's own law, never
  the first winner — the two-phase body, the steal forced after the
  window).
- `docs` :: "The landing carries the product" — two scenarios appended
  (item 3: the check's settle pin requires the awaited signal; a page that
  never signals faults once per load).

No requirement's letter changes; no requirement is added.

## Impact

- **Zone (4 test/script files edited, and the change's own files)**:
  `internal/server/it_virtual_test.go`;
  `internal/server/it_visibility_test.go` (item 1's second file);
  `internal/ops/jobs_test.go`;
  `scripts/docs-hit-check.mjs`;
  `openspec/changes/fix-test-mechanics-batch-11/{proposal.md,design.md,tasks.md,specs/test-strategy/spec.md,specs/docs/spec.md}`.
  A file's name is the lane's default, never a ruling: the pins and the
  mutants are.
- **Production behaviour**: none changes.
- **Notes for the master, not this change's**:
  - The standing rig leg (O3) would carry P3-b's pin into the tree; until
    it lands, the single fault line is the lane's recorded demonstration.
  - The SSE tests' record line (`wait: … margin=…x`) is the evidence for
    the 100-poll multiple: a margin chronically above 50× on CI's shards
    would justify a lower multiple — a later reading, never this lane's.
  - The handover after a `RemoveJob` is by the lease's EXPIRY, in the
    product today: the release write `RunOnce` makes rides the loop's
    cancelled context and fails (`RemoveJob`'s own doc allows either —
    "the DB lease expires or is released by RunOnce"); the standing test's
    comment "graceful: … releases the lease" reads past it and its 2 s
    wait absorbed the ≈500 ms. A product observation, not owed here: the
    cured test states the expiry and waits on it.

## The gates this change owes (evidence under the lane's logs)

The focused cells under `-race`: `./devtool test
'TestVirtualSSEIT|TestVisibilitySSEIT' './internal/server -count=50'`
(both tests on the body and the pin; a red under repetition is evidence,
never the oracle — the pin is),
`./devtool test 'TestEnsureJobLeaseExclusive' './internal/ops -count=20'`
(both phases); every mutant red at its pin, recorded (M1-a, M1-b, M1-c,
M1-d's rate, M2-a, M2-b, M2-c, M3-a, M3-b, M3-c); the script's copies run
from the rigs under the lane's logs (the needle's four shapes; the
never-signalling page before and after); the real docs build and the
hit-area check green on the cured script (the recipe's own lines: `just
docs build`, `just docs hit-check` — 71 buttons, exit 0);
`dev lint` once at the end; `./devtool typos`; the vocabulary gate;
`openspec validate fix-test-mechanics-batch-11 --strict` — each recorded
in `tasks.md`.
