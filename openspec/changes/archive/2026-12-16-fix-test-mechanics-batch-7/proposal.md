# Proposal: fix-test-mechanics-batch-7

<change type="fix-test-mechanics" scope="web, triage, tests">Two test-mechanics reds of main's push CI in one change: the pane-keys cell reads a polled focus behind a fixed delay, and a re-triage lane outlives its test into the next test's clock override</change>

## Why

THE OWNER'S STANDING WORDS, carried verbatim: **"Fix the open issues first .."**
Their reading here: two reds that `main`'s own push CI read on one run are
closed before anything new opens, and — being of one class, test flakes and
races of the test mechanics — they close together (A16: one proposal, a
section per item, one lane, one review, one landing). No product code moves:
`web/src` is byte-identical and `internal/triage` changes in its tests alone,
so the change owes the code review alone (A18, its proof the empty diff under
`web/src`).

THE RUN: `49864859666`, the push of `f1059352` (2026-12-16, 18:03 UTC). Its
`web` job (`153666001134`) failed one unit cell, and its `go race sweep (1/6)`
(`153666001144`) failed one Go test under the detector. Both logs are under
`/home/tobias/.tmp-ci/mech7-logs/` (`ci-49864859666-job-*.log`). The brief
also names run `49858854237` (the push of `05b01fc1`) for item 1: through the
API it reads `cancelled` with no job list, so its red was not re-read here;
the brief's reading is carried as the brief's.

## Item 1 — `web/tests/reportPaneKeys.spec.ts`: the focus read before the pane's restore lands

### The red

The cell "→ steps to the next row by a REPLACE and ← back (the history's
length unchanged): the titles' promise, dead on the tip (80 presses)", in the
describe "the pane's titled keys act FROM THE PANE (wide: the Defects detail
owning the plane)". The `web` job's own words:

```
 FAIL  tests/reportPaneKeys.spec.ts > ... > → steps to the next row by a REPLACE and ← back ...
AssertionError: the focus is inside the pane before ArrowLeft: expected false to be true // Object.is equality
 ❯ key tests/reportPaneKeys.spec.ts:338:114
 ❯ tests/reportPaneKeys.spec.ts:356:11
 ❯ tests/reportPaneKeys.spec.ts (8 tests | 1 failed) 3824ms
 × → steps to the next row by a REPLACE and ← back ... 887ms
```

The frames' lines are CI's, at the push's tree; the symbols stand beside
them below. The frame at line 356 is the cell's FIFTH press (its third
`key('ArrowLeft')`), the press right after the fourth (a suggestion →
defect step) with no assertion between the two. The job's own log lines
for the two kind crossings (each step's detail fetch, in its key's first
flush) are stamped 18:06:11.474 (to `dfc_2`) and 18:06:11.543 (to `dfc_1`);
the next cell's mount logged at 18:06:11.613. The same cell passed on
three pull-request runs and on `main` at `ad64bf40` the same day (the
brief's reading).

### The numbers (the probe, then the rates)

THE PROBE (untracked copies of the cell, run alone and deleted; the logs
`11-item1-probe-once.log`, `12-item1-probe-lean.log`, `13-*`): the cell's
own `press` was instrumented with a timestamp at the dispatch, a
`MutationObserver` for the moment the re-created bar is in the pane, a
wrapper on `HTMLElement.prototype.focus` for the pane's restore, and a
timestamp at `settle()`'s return.

| the press (a suggestion → defect step) | the key dispatched | the bar in the pane | the pane's `focus()` | `settle()` returned | the gap |
|---|---|---|---|---|---|
| the first kind crossing, a quieter box (`11-`) | +5253.9 ms | not read | +5328.0 ms (74.1 after the key) | +5333.7 ms | the restore 5.7 ms first |
| the second, the same run | +5378.3 ms | not read | +5415.0 ms (36.7) | +5419.7 ms | the restore 4.7 ms first |
| the first, load average 3 to 4 (`12-`) | +7029.7 ms | +7083.6 ms (D 53.9) | +7094.0 ms (64.3) | +7097.7 ms | the restore 3.7 ms first |
| the second, the same run | +7152.9 ms | +7210.2 ms (D 57.3) | +7221.1 ms (68.2) | +7232.3 ms | the restore 11.2 ms first |

After the key's first flush (11 to 12 ms after the dispatch) the probe read
`document.activeElement` as the BODY on every kind crossing: the old bar's
close verb was unmounted and the focus had fallen.

THE RATES AT THE TIP (the file alone, `-t` the cell, one vitest process per
run; `cell-rate.sh`):

| the regime | runs | red | the log |
|---|---|---|---|
| this box, quiet (load average 2.4 to 3.9 over it; the cell 2.7 to 2.9 s a run) | 100 | **0** | `20-baseline-quiet.summary` (863 s) |
| this box, the cell pinned to one P-core and to the P-core set, the probe aboard | 5 | 0 | `13-item1-probe-lean-pcore-*`, `13-item1-probe-lean-pcores-*` |
| this box, twelve repeats of the cell in ONE process (a warm JIT) | 12 | 0 | `14-item1-warm-repeat.log` |
| this box under the rig (one hog per core, cpu-busy 99 %; the cell's body 13 to 23 s a run against 2.8 s quiet) | 40 | **0 of the race** — 4 reds, every one the suite's own `Test timed out in 20000ms` | `65-m2-nowait-rig.summary` (2105 s) |

The tip did not red on this box in any regime tried. That is the finding,
not a failure to reproduce: the red's condition (below) is a step rendered
INSIDE the pane's poll interval, and this box renders it outside. Under the
rig the cell's body ran five to eight times slower and crossed the suite's
own 20 s timeout (`vitest.config.ts`'s `testTimeout`, set for loaded
machines) in 4 of 40 runs — a clock, never the race.

### The cause (symbols)

`onPanelKeydown` (TestRunReportView.vue) steps the pick with
`goDefectNeighbor` and, when the step found the focus inside the pane, calls
`restorePaneFocus`. On a suggestion → defect step `applyPickRow` changes the
subject at once and `DefectView`'s `kind` flips to `defect`: its template
renders the `detailLoading` branch ("loading defect…") until `loadDetail`
lands, so the `<template v-else>` that holds the bar — the focused close verb
included — unmounts in the key's first flush, and the focus falls to the
body. `restorePaneFocus` takes its first `attempt` on the tick after that
flush: the focus is on the body, the pane holds no `defect-close` yet, so it
arms `setTimeout(attempt, 25)`; the bar mounts behind the detail's fetch, and
the poll's next tick puts the focus on the new close verb (measured: 10 to
11 ms after the bar, on every probed run — the product publishes the fact).

The cell's `press` awaits `settle()`: `flushPromises()` (a `setImmediate`),
a `setTimeout(0)`, `flushPromises()` again — a fixed delay of two
event-loop turns after the step's microtask span. The cell then read
`document.activeElement` (the `key` helper's pre-check, the cell's own
assertions): a read of a state the delay was meant to reach. WHICH of the two
ends first is decided by how long the step's render keeps the microtask
queue busy: the pane's timer, armed about 25 ms after the key's first flush,
fires in the first timers phase at or after its due time, and the delay ends
two loop turns after the drain. A step that renders inside that interval
returns from `settle()` before the tick: the read finds the body, and the
pre-check reds. A slower step lets the tick land first. Load lengthens the
render for both alike and HIDES the red: an inverted load class, which is
why the rig cannot reproduce it and a fast runner did (CI's runner read the
whole cell in 887 ms; this box reads 2.7 to 2.9 s).

### The ruling: the test, not the product

The product does not drop the focus: `restorePaneFocus` put it back on every
probed run, on the first tick after the bar mounted, inside its ruled shape
(its own header: "only for a bounded wait: the new bar mounts behind its
detail's fetch"; the design of fix-phone-tier-report-and-picker-defects).
The cell read a transient state behind a fixed delay. The cure is the
cell's; `web/src` is not touched.

THE OBSERVATION, returned to the master and not absorbed: between the
unmount and the tick (one poll interval; measured 37 to 74 ms after the key)
a keydown reaches the body, not the pane. A person's key repeat delay (250 ms
and more on every desktop system) sits outside it; a synthetic double press
can land inside. Not this change's: it is the ruled design's own latency.

### The cure

The stable-fact law (test-strategy, "No oracle waits on a transient state";
the helper `web/tests/helpers/stableFact.ts`): a fact the component
publishes is WAITED for and read after. The spec gains `focusInPane` (the
fact: the focus sits inside the wide pane, never on the body, never on a
detached verb) and `awaitPaneFocus` (the fact through `waitForFact`), and
the wait sits at the two sites that read behind the delay:

- the `key` helper awaits the fact after each press, so every assertion that
  follows a step (the pre-check of the next press included) reads it once it
  holds; the pre-press assertion stays, it documents the posture (the keys
  come from ONE focus on the bar, no re-aiming);
- the sibling cell "THE FOCUS SURVIVES A KIND-CROSSING STEP" — the same
  read, one press after a kind crossing — awaits the fact before its oracle
  reads (the same race, the same file, the same class).

No bound is added or widened: the wait rides the helper's own
(`FACT_BOUND_MS`, its quiet measurement and multiple in its comment).

### The pins and their mutants (each a scratch copy, the tree restored byte for byte: `with-mutation.sh`)

| the copy | what it proves | the reading |
|---|---|---|
| the fixed cell, this box, quiet (load average 3 to 8) | the cure holds where the red lives | **0 of 100 red** (1097 s; `60-fixed-quiet.summary`) |
| the fixed cell under the rig (one hog per core, cpu-busy 99 %, peak-runnable 124) | the cure holds under load | **95 of 100 green**; the 5 reds are the suite's own `Test timed out in 20000ms` (bodies of 20.4 to 22.0 s where the passing runs read 13.0 to 19.8 s), none at the wait (0 `waitForFact` messages in 100 logs; `64-fixed-rig.summary`, 5099 s) |
| the fixed cell under HALF the rig (10 hogs of 20; cpu-busy 67 %, peak-runnable 34; the cell's body 5.2 to 9.6 s) | the cure holds under load within the suite's own clock | **0 of 40 red** (785 s; `68-fixed-halfrig.summary`) |
| THE HOLD: the product's poll at 250 ms (`setTimeout(attempt, 25)` → 250) × the cell WITHOUT its wait | the race, held open: the early read reds on every run | **20 of 20 red** (189 s; `61-hold-nowait.summary`), each at the second press's own read: "the focus stays on the bar (a suggestion → defect step RE-CREATES it …): expected null to be 'defect-close'" |
| THE HOLD × the fixed cell | the same copy, the wait aboard, stays green | **0 of 20 red** (152 s; `62-hold-fixed.summary`) |
| M1, the publication removed: the step's `restorePaneFocus()` call gone × the fixed cell | the wait is anchored on the product's publication: it times out naming the fact | **3 of 3 red** (31 s; `63-m1-norestore-fixed.summary`): "waitForFact timed out after 2000 ms: the focus is back inside the pane after ArrowRight (a kind-crossing step …). Last read: expected false to be true", at the `key` helper after the first kind crossing |
| M2, the wait removed: the two `await awaitPaneFocus` lines gone | the early read restored: the tip's own logic (the helper left unused) | quiet: the tip's own 0 of 100; under the rig: 0 of 40 of the race (4 at the suite's 20 s timeout, as the fixed cell's) |

The hold is the law's own oracle for a removed wait ("a hold point that
holds the window open"): it is the helper contract's second mutant (the
publication held back) run on the product's poll.

THE BRIEF'S "100 OF 100 UNDER LOAD" IS NOT MET IN ITS SHAPE, and the record
says why. The rig was asked for on the belief that load brings the race
out; the probe shows the opposite (load hides it), and on this box the
one-hog-per-core rig slows the cell's body five to eight times, to 13 to
23 s — within a factor of 1.5 of the suite's own 20 s `testTimeout` — so
that clock, not the race, ends the cell in about one run in twenty, for the
tip's logic (4 of 40) and the fix (5 of 100) alike. That clock is a
load-class finding in its own right (the timing-bound law: "a clock that
is not the oracle under test SHALL be set wide enough that it cannot be
the thing that ends the scenario on a saturated box"); it is not widened
here (the batch law: no widened deadline) and is RETURNED to the master
with these numbers. Under half the rig the fixed cell is 0 of 40.

## Item 2 — `internal/triage`: the lane that outlives its test

### The red

The `go race sweep (1/6)` job, 18:05:44 UTC, the package's verdict
`FAIL github.com/burgdev/testorama/internal/triage 326.406s`. The detector's
own words (the frames by symbol; the lines are the push's):

```
WARNING: DATA RACE
Write at 0x00000419ed10 by goroutine 297:
  triage.TestBreakerTripResetAudit()   breaker_test.go:41
Previous read at 0x00000419ed10 by goroutine 284:
  triage.nowMillis()                   events.go:43
  triage.(*Service).runReTriage.func1()   retriage.go:388
  triage.(*Service).runReTriage()          retriage.go:409
  triage.(*Service).runReTriageLane()      retriage.go:300
  triage.(*Service).kickReTriageLane.gowrap1()   retriage.go:266
Goroutine 284 (finished) created at:
  triage.(*Service).kickReTriageLane()          retriage.go:266
  triage.(*Service).StartFingerprintReTriage() retriage.go:243
  triage.(*Service).confirmSuggestion()        service.go:1247
  triage.(*Service).ConfirmSuggestion()        service.go:852
  triage.TestAssertionStrictRelatedAnchorProbesBottom()   assertion_strict_test.go:777
--- FAIL: TestBreakerTripResetAudit (0.15s)
    testing.go:1867: race detected during execution of test
```

### The cause (symbols)

`TestAssertionStrictRelatedAnchorProbesBottom` confirms two suggestions.
Each `ConfirmSuggestion` runs `confirmSuggestion`, which kicks the members
pass: `StartFingerprintReTriage` → `kickReTriageLane` →
`go s.runReTriageLane(context.Background(), kick)` — a goroutine detached
from the request, on a context nothing cancels. The cell ended with the
lane's passes still running. Its environment's cleanup (`newConsumerEnv` in
consumer_test.go: `d.Close()`) then closed the database under them; a pass
failed and its `fail` closure stamped `FinishedAt` through `nowMillis`,
which reads the package variable `nowFunc` (events.go). In file order the
next test is `TestBreakerTripResetAudit` (breaker_test.go follows
assertion_strict_test.go, and the leaking cell is the only test before it
that kicks a lane), which
reassigns that same variable for its frozen clock — in the tip six times,
the override, four moves and the restore — with no happens-before edge
between the lane's read and the test's write. In production `nowFunc` is
never reassigned: this is test hygiene that reds the battery at random.

THE SERVICE HAS NO STOP OR WAIT FOR THE LANE: `Service.Close` closes the JS
runtime alone, and the lane's `go` statement carries the lint directive that
names the gap ("the retriage lane outlives the request and ends with its own
pass, unreached by shutdown: the service has no root context at HEAD, so
the shutdown gap is named, not closed"). So the wait is the package's own:
`awaitRetriage` (matcher_test.go, the one definition, its bound
`retriageWaitBound`).

### The cure

- THE LEAKING CELL awaits its passes: `t.Cleanup(func() { awaitRetriage(t,
  e.svc, dA.DefectID) })` after the first confirm and the same for `dB`
  after the second. The cleanup is registered after the env's own (the
  database close, the template's temp dir), and testing runs cleanups
  last-registered first: the passes are idle before the database closes, on
  a green or a red (Go 1.27's `runCleanup` runs the remaining cleanups after
  a `FailNow` in one). The fact is stable: `ReTriageStatusOf` reads the
  pass's state under `retriMu`, after the pass's last clock read (its done
  write under the same lock), so that read is ordered before the cell's end.
- THE BREAKER CELL writes `nowFunc` at its two quiet points only: the
  override BEFORE `newParkEnv` (no goroutine of the test exists), the
  restore in the cleanup registered FIRST (which runs LAST, after the env's
  cleanups); in between the clock moves through `at`, an `atomic.Int64` —
  the `brdEnv` idiom (breaker_tx_audit_test.go) — never through the package
  variable.

No bound is added or widened; no skip, no retry.

### The pins and their mutants

| the run (the two tests in file order, `-race`, through `./devtool test`) | the reading | the log |
|---|---|---|
| the fixed pair, `-count=20`, quiet | `ok … 20.045s`, no report | `40-item2-fixed-pair-race-count20.log` |
| the fixed pair, `-count=20`, under the rig (20 hogs, cpu-busy 99 %, peak-runnable 41) | `ok … 121.173s`, no report | `43-item2-fixed-pair-rig-count20.log` |
| the whole package once, `-race`, through the devtool | `ok … 517.194s`, exit 0 | `44-item2-whole-package-race-once.log` |
| THE MUTANT, the two cleanup waits removed (`item2-mutant.sh`), `-count=20`, quiet | no report in 20 iterations (`ok … 19.079s`) | `41-item2-mutant-nowait-quiet-count20.log` |
| THE MUTANT, under the rig (cpu-busy 99 %, peak-runnable 69) | **1 report in 20**: `--- FAIL: TestBreakerTripResetAudit (1.44s)`, `FAIL … 136.428s` | `42-item2-mutant-nowait-rig-count20.log` |

The mutant's report is CI's race by shape: the write in
`TestBreakerTripResetAudit` (the override's first write), the read in
`nowMillis` from `runReTriage` ← `runReTriageLane` ← `kickReTriageLane` ←
`StartFingerprintReTriage` ← `confirmSuggestion` ← `ConfirmSuggestion` ←
`TestAssertionStrictRelatedAnchorProbesBottom` (this time the done write,
retriage.go's success path; CI read the `fail` closure). The detector names
a race once per process, so one `-count=20` process reports at most once:
1 of 20 iterations, as the brief's "at least 1 of 20". Quiet, the mutant
passed 20 of 20: the pass outran the next test on this box, as the brief
foresaw a probabilistic mutant.

### The class, returned (A16: an item that outgrows its brief returns with its shape)

`item2-audit.py` (`50-item2-audit-at-the-tip.txt`) reads every top-level
function of the package's test files that kicks the lane (`ConfirmSuggestion`,
`StartReTriage`, `StartFingerprintReTriage`, `confirmSuggestion`) and holds
no `awaitRetriage` in its own body: **61 functions in 23 files (56 tests, 5
helpers or methods)** — a static reading; a helper that awaits on a caller's
behalf is not seen. The `nowFunc` writers later in file order stand behind
them: `park_test.go` (39 such functions in the files before it) and the
three `plugindetector_*` files (48 each); `breaker_tx_audit_test.go` stands
behind none after this change. `retriage_wait_pin_test.go` names the gap
itself ("WHAT IT DOES NOT: that every caller waits before its write … open
question 12's whole case"). THE SHAPE OF THE FOLLOW-UP, one test-mechanics
change: either a cleanup await in each kicking test, or ONE drain in
`newConsumerEnv` registered after `d.Close` (a read of `retriLanes` under
`retriMu` until no lane runs) — a design ruling for the master, since the
package's one wait is pinned by shape (`retriage_wait_pin_test.go`) and a
second wait updates the pin in the same change.

## What does NOT change

- `web/src`: byte-identical to the parent (`git diff --stat -- web/src` is
  empty: A18's proof; no pixel, no interaction, no UI review owed).
- `internal/triage`'s non-test code: byte-identical. The lane stays
  detached, as its directive rules.
- No bound added or widened (`FACT_BOUND_MS`, `retriageWaitBound` stand);
  no skip, no retry, no quarantine, no deleted test; no migration.

## Owner Requirements Table

| # | The brief's ask (verbatim) | Absorption |
|---|---|---|
| 1 | "A16: two items of one class, test flakes and races found on `main`'s push CI, in ONE change with a section per item: spec-as-list, one lane, one review, one landing" | This proposal: a section per item, one lane, one record |
| 2 | "find the race in the TEST (a missing await after the key press or after the row change, a `nextTick`/`flushPromises`, a transition); fix the test (the product only if the product itself drops focus: say which with the evidence)" | The race: `settle()`'s fixed delay against the pane's own poll; the test's, with the probe's evidence; the product's restore landed on every run |
| 3 | "prove: the cell 100 of 100 under load; a mutant (the wait removed) reds at the measured rate" | Not in the shape the brief foresaw: the rig HIDES this race (the tip's logic 0 of 40 of the race) and on this box trips the suite's own 20 s timeout for tip and fix alike (the fix 95 of 100, its 5 reds that clock; the tip 36 of 40, the same clock); under half the rig 0 of 40; the mutant reds 20 of 20 under the hold; the suite's own 20 s clock under the full rig is returned as a finding |
| 4 | "Fix: the leaking test's cleanup waits for the lane to finish (read the service's stop or wait API: name the symbol; if none exists, the smallest one, in the test's reach); the breaker test's override set race-free (before any service starts, restored after every service stopped)" | No stop or wait exists (named); the smallest: `awaitRetriage` in a cleanup per confirm; the override at its two quiet points, its moves atomic |
| 5 | "Prove: the two tests in file order `-race -count=20` and the whole package once under `-race` through the devtool; a mutant (the wait removed) reds under `-race` (a probabilistic mutant: record the count, at least 1 of 20)" | The table above: green ×20 twice, the package once, the mutant 1 of 20 under the rig |
| 6 | "a delta only where a requirement's letter changes … likely none: carry the nearest requirement whole with one scenario per the two items … `--check --root` rc 0, 0 lost words" | `test-strategy` "No oracle waits on a transient state": the letter unmoved, carried whole, two scenarios; `--check --root` rc 0, 0 lost words |

## Spec deltas (the ruling)

- `test-strategy` :: "No oracle waits on a transient state" — MODIFIED by
  scenarios only: the requirement carried whole from the main spec's own
  bytes, its SHALL unmoved, one scenario appended per item ("A fact the
  product publishes behind its own poll is waited for, never read behind a
  fixed delay"; "A detached pass outlives its test into the next test's
  clock override"). Derived by the rooted assembler
  (`mech7-logs/build-deltas.py`, copied from the deps lane's): `--check
  --root` rc 0, 0 lost words (`71-gate-deltas-check.log`).
- `journey-battery`: no delta. None of its requirements bind a web unit
  cell or a Go package's tests; both were read.

## Impact

- **Zone (3 source files + the change's own files)**:
  `web/tests/reportPaneKeys.spec.ts`,
  `internal/triage/assertion_strict_test.go`,
  `internal/triage/breaker_test.go`,
  `openspec/changes/fix-test-mechanics-batch-7/{proposal.md,tasks.md,specs/test-strategy/spec.md}`.
- **Production behaviour**: none changes.
- **A note for the master, not this change's**: `cpu0`'s scaling governor read
  `powersave` during these runs (A3 says never while lanes run); the cell's
  wall time on this box (2.7 to 2.9 s) against CI's (887 ms) is consistent
  with it.

## The gates this change owes (evidence under `/home/tobias/.tmp-ci/mech7-logs/`)

`dev web test`; the triage package under `-race` (the pair ×20 twice, the
whole package once); `dev lint` once at the end; `./devtool typos`; the
vocabulary gate; `openspec validate fix-test-mechanics-batch-7 --strict` —
each recorded in `tasks.md`.
