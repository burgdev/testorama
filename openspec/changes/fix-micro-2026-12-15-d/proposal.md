# Proposal: fix-micro-2026-12-15-d

<change type="fix_micro" scope="test-strategy">The micro of 2026-12-15 (d): one test-mechanics item in the server's live family, found on `main`'s push CI on the cut head — `TestSSEResumeReset` raced its own tiny retention window against its own large first upload; the first upload is sized to the prune threshold and the test states its precondition before the reconnect</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, no design, one lane that also implements, one review, one
landing) for the comment, doc, citation and config fixes of the day; test
mechanics ride it by the master's dispatch (A4: the spec states what a
test pins and which mutant reds). Zero `web/src`; zero product code.

THE OWNER'S WORDS (Dec 15), the standing ruling of today's micros,
verbatim:

> "Do what you recommend .."

The master's recommendation the owner thereby endorsed: remove the race
in the test's own design — never in product code — and make the test
state its precondition.

### The red (main `365cb980`, the push CI run 49651070631, shard 3 of 4)

`--- FAIL: TestSSEResumeReset (5.30s)` in the job `go race server (3/4)`
(207 tests, `parallel=2`, 21:35:22Z; `ci-49651070631-log-failed.txt`).
The test is pin S2 of the archived `fix-live-stream-resume-reset` (the
below-window reset: the name `resume:reset`, and a later event riding the
same connection); its FIRST-UPLOAD lines predate that change. An earlier
record read it as a load flake (`openspec/FOLLOWUPS.md`: "three load
flakes (… `TestSSEResumeReset`: green in isolation on both trees)",
routed to `fix-server-red-set-2`); the measure below shows otherwise.

### The measure (this lane, on `365cb980`, the test unchanged)

- **Alone under `-race`, `-count=30`: 6 of 30 FAIL**, every one at the
  FIRST wait, on the first connection —
  `it_live_test.go:309: timed out waiting for SSE event "project.created"`
  (`before-count30-race.log`, 54.9 s). The master's own measure on the
  same commit: **11 of 30**. Not a load class: the box was quiet (load
  average 0.6).
- **Under `scripts/stress-run.sh` (20 hogs), `-count=30`: 3 of 30 FAIL**,
  the same line (`before-stress-count30.log`; `stress: cpu-busy=99%
  peak-runnable=38 … rc=1`).
- **The probe** (scratch, `zz_scratch_probe_test.go`, not committed;
  `probe-before-12.log`, 12 runs): with `EventWindow = 8` the outbox
  always holds the newest 8 rows after the first upload
  (`result.ingested, batch.ingested, testrun.finished,
  testcase.status_changed, attachment.stored ×4`); in 1 of 12 runs the
  rows already pruned included `project.created`, `testrun.started` and
  the two `testcase.first_seen`, and the stream never saw them (11 of 12
  saw `project.created`). The master's probe: 3 of 12 lost, 9 of 12 saw.

### The mechanism (read and confirmed; no product line changes)

`(*Manager).pruneOutbox` (`internal/live/finisher.go`) returns while
`COUNT(*) <= Window + Window/4` and otherwise DELETEs every row outside
the newest `Window`; `(*Manager).Start` (`internal/live/manager.go`)
runs `sweepOnce` — the finisher, then the prune — on the manager's sweep
ticker, and `(*Manager).tail` (the same file) reads `id > cursor` on its
own poll ticker. The test sets
`EventWindow = 8` so that pruning kicks in early for its resume part
(threshold 10), and its FIRST upload used `allureFixture`, which writes
**14 outbox rows** (`project.created, testrun.started,
testcase.first_seen ×2, result.ingested ×3, batch.ingested,
testrun.finished, testcase.status_changed, attachment.stored ×4` —
measured with the sweep off, 12 of 12 runs). When the sweep's DELETE
(50 ms ticker) lands before the tail's poll (30 ms ticker) has read the
oldest rows, `project.created` — the oldest row, the test's stale resume
marker — is gone before it is broadcast, and the first wait times out.
A race in the TEST's design between its own tiny window and its own
large first upload; latent until today's timing exposed it (the lane
that wrote pin S2 and two reviewers ran it green a handful of times).

### The production loss window — a QUEUE NOTE, not this change

In production the defaults are `EventWindow = 4096`, the sweep every
30 s, the tail's poll every 200 ms (`internal/config/config.go`,
`internal/live/manager.go`; the notify bridge wakes the tail at once on
Postgres). The same unordered pair exists there: a row is lost to the
stream when it is committed and the sweep's DELETE — keeping the newest
4096 — lands before the tail's next read. That needs more than 4096
outbox rows committed within one poll interval AND a sweep tick inside
that interval (one 200 ms window in every 30 s, about 0.7 % of the
time): derived from the code's constants, not measured, and rare enough
to queue, not to open. The candidate remedy, for whoever takes it: the
prune and the tail are not ordered — the prune could be held to rows
the tail has already broadcast (or the tail's cursor advanced first).
Returned to the queue below, named.

## Spec deltas (the ruling)

- **`test-strategy`, `No oracle waits on a transient state`: the body
  keeps its letter; ONE scenario is added.** The sentences read: "A test
  SHALL wait for a stable fact (a row's value, a pass's state, a
  child's greeting, a spawn epoch, an element's attribute) and SHALL NOT
  read a state that a fixed delay was meant to reach. The clock SHALL
  bound only how long the fact is awaited." and the scenario `The wait
  is removed, or anchored too early`: "THEN a deterministic oracle fails
  naming it …; a red under repetition is evidence, never the oracle".
  The change brings one test under the law as it stands — the
  precondition (no row with an id at or below the marker remains) is a
  stable fact the test now waits for, the clock only bounding the wait,
  where the old poll fell through after its deadline and left the reset
  to chance — so no sentence changes. The acceptance is stated as the
  requirement's last scenario, `A resume test's stale id is pruned by
  the window before the reconnect` (OpenSpec refuses a change without a
  delta). Assembled by the rooted assembler
  `~/.tmp-ci/micro-1215d-logs/build-deltas.py` (kept in the logs folder,
  not committed) from the main spec's own bytes: `--check --root` exit 0,
  zero `CHECK FAILED`, `TOTAL lost words: 0` (227 words in, 358 out).
  No other open change exists (`openspec/changes/` holds `archive/`
  alone).
- **`journey-battery` was read and does not bind**: `A journey states
  its own preconditions`, `A journey waits on a stable fact` and `The
  scale family states its precondition` bind the Playwright journeys and
  the scale family, not a Go server integration test; the nearest
  requirement is `test-strategy`'s above. `Every timing bound states its
  margin and what it proves` was read too: the red here is not the load
  class that requirement's scenario names (it reproduces alone on a
  quiet box), no bound is added or widened, and the rig runs are the
  master's requested proof, recorded under The pins.

## What Changes

THE LIST. One item, one zone (`internal/server/it_live_test.go`), one
lane. The scenario is kept — an id OLDER than the retained window — and
the race is removed.

1. `TestSSEResumeReset`, the FIRST upload (the one whose
   `project.created` id becomes the stale resume marker) uses
   `minimalFixture(t)`: it writes exactly **10 outbox rows**
   (`project.created, testrun.started, testcase.first_seen ×2,
   result.ingested ×3, batch.ingested, testrun.finished,
   testcase.status_changed` — measured with the sweep off, 12 of 12
   runs), which is the prune threshold itself at window 8
   (`8 + 8/4`); the sweep prunes only ABOVE it, so nothing of this
   upload can be deleted before the tail has read it. (The master's
   "under the threshold" is, measured, AT it: safe by the strict
   inequality, with a margin of zero — hence item 2.)
2. The sizing is observed, not trusted: after the first wait, an
   observation floor of ten sweeps (`tenSweeps`, the file's own floor —
   a floor on what the sweep had time to do, never a deadline to beat),
   the test reads through the database that the upload's oldest row is
   still retained and the outbox holds no more than `window + window/4`
   rows; a first upload that outgrows the threshold reds HERE by name
   (`precondition of the first wait: …`), never as a race again.
3. The two later uploads keep `allureFixture` (11 rows each on this
   project, measured with the sweep off — no `project.created`, the cases
   already seen: `testrun.started`, three `result.ingested`,
   `batch.ingested`, `testrun.finished`, `testcase.status_changed`,
   `attachment.stored ×4`): they push the outbox past the threshold
   (10 + 11 = 21) so the sweep prunes to
   the newest 8 and the first id falls out of the window.
4. The test STATES ITS PRECONDITION before the reconnect: a bounded
   poll on the fact that no row with `id <= first.id` remains in
   `event_outbox` (the sweep runs on its own ticker; the existing poll's
   shape, its 50 ms pace kept, never a bare sleep); the clock bounds the
   wait (3 s) and a fact that never holds fails naming itself
   (`precondition: N row(s) with id <= "…" remain in event_outbox (M
   rows total …): the sweep has not pruned the first upload out of the
   window`). The old poll waited for `COUNT(*) <= 8` and fell through
   silently after its deadline.
5. `c.EventWindow = 8` becomes the named constant `window` (8), so the
   threshold in the assertions reads by name. Nothing else moves: the
   reconnect, the reset frame's pins (the name, no id line, the action,
   the reason) and the later event on the same connection are pin S2's,
   untouched.

## The pins and the mutants (each red, then restored)

All runs through `./devtool test` (`-race` is the recipe's; the repeat
count travels in the package argument), logs under
`~/.tmp-ci/micro-1215d-logs/`.

- **After, alone, `-count=50 -race`: 50 PASS, 0 FAIL** (1.12–1.17 s a
  run; the first 5.60 s is the binary's first env boot)
  (`after-count50-race.log`).
- **After, under `scripts/stress-run.sh` (20 hogs), `-count=20`: 20
  PASS, 0 FAIL** (`stress: cpu-busy=99% peak-runnable=37 … rc=0`; 5.8–11.5
  s a run, the first 35.5 s) (`after-stress-count20.log`).
- **The three SSE pins together, `-count=10`:** `TestSSEResumeReset`
  10/10, `TestSSEResumeResetAboveNewest` 10/10, `TestSSEStreamAndResume`
  10/10 (`after-three-pins-count10.log`).
- **M1 — the first upload back to `allureFixture`** (line 321, one word),
  `-count=30 -race`: **30 of 30 FAIL** — 14 at the first wait's timeout
  (`it_live_test.go:322: timed out waiting for SSE event
  "project.created"`) and 16 at the precondition of the first wait, by
  name (`it_live_test.go:336: precondition of the first wait: the first
  upload left 8 row(s) (its oldest "…" retained: 0); it must write at
  most window + window/4 = 10 rows, or the wait races the sweep's DELETE
  against the tail's poll`) (`mutant-M1-first-upload-allure-count30.log`).
  The race's own rate on this pass: 14 of 30 (the master asked for at
  least 1 of 30; the sizing observation of item 2 turns the other 16
  from silent passes into named reds); restored.
- **M2 — the two later uploads removed** (`for i := 1; i < 1`, line
  343; the outbox stays at 10 rows, under the threshold), `-count=3`:
  **3 of 3 FAIL by name** at `it_live_test.go:363: precondition: 1
  row(s) with id <= "…" remain in event_outbox (10 rows total, err
  <nil>): the sweep has not pruned the first upload out of the window`
  (`mutant-M2-later-uploads-removed-count3.log`); restored.
- **The families, `-race`, once:** `./internal/server`'s live family by
  name (`^(TestSSE|TestHeartbeat|TestLive)`): 21 PASS, 0 FAIL
  (`gate-server-live-family-race.log`); `./internal/live` whole: 30
  PASS, 0 FAIL (`gate-live-whole-race.log`).

## Returned to the queue (named, never dropped)

- **The production loss window** (above): the prune and the tail are not
  ordered, so a burst of more than `EventWindow` (4096) outbox rows
  inside one poll interval that ends on a sweep tick drops the oldest
  rows before the stream carried them — derived, not measured; a product
  ruling for the owner (order the prune behind the tail's cursor, or
  advance the cursor first), never widened into this micro.
- **The test's window of one row over the threshold**: the first upload
  sits AT the prune threshold (10 of 10). A larger margin would need a
  window change (`EventWindow = 12`: threshold 15, `minimalFixture` 10
  under it by five, `allureFixture` 14 still under it alone and 21 over
  it after the second upload — the scenario's shape unchanged, "the
  newest 8" in the ruling's words changed to 12); left as the master
  ruled, with item 2 as the guard.
