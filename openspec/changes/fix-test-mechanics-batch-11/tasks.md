# Tasks: fix-test-mechanics-batch-11

THE LAWS: the implementation pass's clone on branch
`fix-test-mechanics-batch-11` from `dc83bb1d` (that commit is `main`);
the shared worktree READ-ONLY (any git read against it carries
`GIT_OPTIONAL_LOCKS=0`); the spec pass's readings under
`~/.tmp-ci/test-mech-b11-logs/` (`01-`–`07-`, `10-`–`11-`, `probes/`,
`rigs/`, `build-deltas.py`), the implementation pass's logs under a
directory of its own; `TMPDIR=~/.tmp-ci`; the devtool built (go-1.27 first
on PATH — the system `go` is 1.18.1 and cannot parse the module's
directive; a background shell pins PATH and scrubs the `PASEO_*` vars: the
probe's recorded box anomaly); Go tests only `./devtool test '<Focus>'
'<pkg>'` under `scripts/compile-slot.sh`; never `pnpm install` under the
symlinked `web/node_modules` (the lane-worker skill's install law); never
two compile-heavy gates at once; every mutant in a scratch copy or by a
byte-restored edit, every red recorded in the handoff (A9); `dev lint`
ONCE, at the end. A4: the specs state what each test pins and which
mutant reds; the mechanics are the implementer's. The brief's words are
spec content, carried verbatim in the proposal. The design is
`design.md` (five sections).

THE ZONE (design §4): `internal/server/it_virtual_test.go`;
`internal/server/it_visibility_test.go` (item 1's SECOND FILE — the
sibling test, absorbed by round 1's D2); `internal/ops/jobs_test.go`
(item 2 — RETURNED in the second fix round, A16: the file is main's bytes,
no edit of this change's); `scripts/docs-hit-check.mjs`;
`openspec/changes/fix-test-mechanics-batch-11/**`. No product file
(`internal/live`, `internal/server`'s non-test bytes, `internal/ops/
jobs.go`, `internal/db/jobs.go`, `internal/ids`). The spec pass's fix
round is under `~/.tmp-ci/test-mech-b11-logs/fixround/` (`01-` the folds'
greps, `10-`–`14-` item 1's builds, `20-`–`24-` item 2's, `probes/`).

## 1. Item 1 — `internal/server`: the two SSE tests' marker, bound and pin

- [x] 1.1 THE ENVS' CADENCE STATED (proposal, ruling 2): the body's two env
  builders set `c.SSEPollInterval = 200 * time.Millisecond` themselves
  (the product default, now said) — `vtEnv`'s opts parameter or a sibling,
  and `itVisEnv`'s cast through an opts-bearing sibling the standing helper
  delegates to; the other virtual and visibility tests' envs unchanged.
  (DONE: `vtEnvWith(t, opts)` and `itVisEnvWith(t, opts)` — the standing
  `vtEnv`/`itVisEnv` delegate to them; each cast's env builder sets
  `c.SSEPollInterval = poll` through the opts, `sseProductPoll` = 200 ms
  stated at the standing invocations; the other tests' envs untouched.
  Evidence: the 46-test family `Virtual|Visibility|SSE` green under
  `-race` — `~/.tmp-ci/test-mech-b11-logs/impl/54-server-touched-family.log`.)
- [x] 1.2 THE BODY (rulings 1 and 4; design §1.1, §1.4): ONE function —
  connect (`openVisSSE`), pin (when stalled), seed, stall (when stalled,
  timed FROM THE SEED), wait — with the CAST as its parameter (the env
  builder with its cadence, the token and the topics, the marker run, the
  forbidden runs, the seed rows). The seeds minted by ONE
  `ids.EventSequencer`, the forbidden rows first, the marker LAST; the
  precondition asserts the marker sorts last; the 700 ms sleep and the
  post-marker drain are DELETED; every line the wait consumes is checked
  for the forbidden runs (the leak keeps its line `frame leaked through
  the virtual fan`).
  (DONE: `sseMarkerBody(t, cast, poll, polls, stall)` in
  `internal/server/it_virtual_test.go`, the cast type `sseCast`; the
  precondition finds the marker BY ITS RUN and checks its id against
  every forbidden row's — the first cut found it by POSITION and M1-c
  passed it green (`13-item1-m1c-marker-first-x2-POSITIONAL-PRECONDITION-GREEN.log`):
  the mutant red only after the fix (`13-item1-m1c-marker-first-x2.log`).
  Evidence: `15-item1-cure-final-x3.log`, 3/3.)
- [x] 1.3 BOTH TESTS ON THE BODY (round 1's D2): `TestVirtualSSEIT` (the
  virtual cast: `av-api`/`gv-1` forbidden, `av-web` the marker) and
  `TestVisibilitySSEIT` (the visibility cast: `run-elara` forbidden,
  `run-im910` the marker) are its two invocations with no stall at the
  product's cadence under the 100-poll bound; `sseReader.waitFor` and
  `r_lines` are REMOVED (no caller: the helper's shape is the
  swallowed-leak hole); `openVisSSE`, the `sseReader` type and its reader
  goroutine stay (the body reads `conn.lines`).
  (DONE: `TestVirtualSSEIT`, `TestVisibilitySSEIT` — the marker 40–294 ms
  after the seed on the virtual fan and 71–444 ms on the visibility
  boundary at the 200 ms cadence, 4 lines seen, none naming a forbidden
  run (`15-item1-cure-final-x3.log`, 3/3 each); the helper's removal read
  as `grep -c 'sseReader) waitFor\|r_lines' internal/server/
  it_visibility_test.go` = 0 (the package-level `waitFor` the export-job
  test calls at the file's end is another helper, untouched); the
  analytics stub's
  `waitFor` untouched.)
- [x] 1.4 THE WAIT THROUGH THE ONE HELPER (ruling 2; design §1.2):
  `wait.For` with `What` naming the marker fact, `Quiet` the cadence,
  `Multiple: 100`, the declaration's comment carrying the quiet
  measurement (inside one poll) and the multiple's reason; the predicate
  drains the reader without blocking and returns on the marker's DATA
  frame.
  (DONE: `wait.Bound{What: cast.what, Quiet: poll, Multiple: polls}` with
  `ssePollsBound = 100`; the predicate consumes `conn.lines` without
  blocking, returns on `"testrun":"<marker>"` + `testrun.finished`.
  Evidence: the record lines `wait: the marker frame av-web reaches
  project.<vp> on the virtual fan: 40.3ms of the 20s bound (quiet 200ms x
  100), 5 checks, margin=496.5x` — `15-item1-cure-final-x3.log`.)
- [x] 1.5 THE DUMP ON THE LIMIT (ruling 3; design §1.3): the predicate,
  called on the limit, first logs the outbox rows by id and run (the
  WRITE pool), the stream's state (`closed` or alive), the lines seen;
  the helper's failure line follows.
  (DONE: `dumpSSETransport` + `outboxRows` (the write pool), called from
  the predicate when the limit is reached; the helper's Fatalf follows.
  Evidence — the dump before the helper's line, on the mutant:
  `the transport at the limit: the stream is open (reader alive);
  outbox=[…:av-api …:gv-1 …:av-web] (err=<nil>); lines seen=1 [""];
  read pool InUse=8 WaitCount=3 MaxOpen=8` then `not met within the 500ms
  bound` — `16-item1-m1a-bound-below-stall-final-x3.log`, 3/3.)
- [x] 1.6 THE PIN, STANDING, THE BODY'S STALLED INVOCATION OVER THE VIRTUAL
  CAST (ruling 4; design §1.4 — THE ORDER: connect, THEN pin, THEN seed,
  the stall timed from the seed): a 100 ms cadence, its own declared bound
  (`Quiet: 100 ms × 20` — twenty polls since the code review's O1; ten at
  the first cut), the read pool's every connection pinned
  (`Stats().MaxOpenConnections`, concurrent pins, a bounded wait), the
  release at 750 ms by a timer armed as the seed's last write returns,
  stopped and idempotent, a cleanup releasing on a red; the record line on
  the green. THE DECLARATION'S COMMENT (round 1's O1, folded here): it
  says the record line's `margin<10x` marker is EXPECTED on every green
  run of the pin (≈2.5× since O1: the bound is the stall's own scale), so the
  nightly's reader does not count the pin among the tight bounds.
  (DONE: `TestVirtualSSEITUnderStalledPoll` (named to match the Focus
  `TestVirtualSSEIT`), the pin over `sseVirtualCast` at `ssePinPoll` = 100 ms
  × `ssePinPollsBound` = 20 since the fix round (O1: the post-release
  pipeline read 146 ms under a neighbour's load, the marker at 896 ms of a
  1 s bound — the code review's `10-`; at the 2 s bound the pin is green
  ×50, `fixround/impl-41-pin-x50-green.log`) with `ssePinStall` = 750 ms; `pinReadPool`
  pins `Stats().MaxOpenConnections` concurrently, its landing waited
  through `wait.For`, the release idempotent and registered as a cleanup.
  Evidence — the pin's record line: `the virtual fan: the marker av-web
  delivered 787ms … 789ms … 788ms after the seed (the bound 1s = quiet
  100ms x 10); the pins landed 393ms … 382ms … 334ms before the seed`, the
  helper's `margin=1.3x margin<10x` on every green run —
  `15-item1-cure-final-x3.log`, 3/3.)
- [x] 1.7 THE MUTANTS, each red at its pin, recorded: M1-a the pin's bound
  below the stall (`Multiple: 5`) — red every run with the dump before
  the helper's line (`16-item1-m1a-bound-below-stall-final-x3.log`, 3/3:
  `not met within the 500ms bound (quiet 100ms x 5), 50 checks`, the dump
  before each — and again on the final bytes after the lint fix,
  `18-item1-m1a-bound-below-stall-final2-x3.log`); M1-b the wait replaced
  by the fixed sleep — red at the stall, the two standing tests green
  under it (`17-item1-m1b-fixed-sleep-final-x3.log`: the pin 3/3
  `the marker was not on the wire 700 ms after the seed (the fixed sleep
  read before the stall ended)`, `TestVirtualSSEIT`/`TestVisibilitySSEIT`
  3/3 PASS); M1-c the marker seeded first — the precondition reds on
  BOTH casts AND the pin, naming the order
  (`13-item1-m1c-marker-first-x2.log`, 2/2 each: `precondition: the marker
  av-web (…0001) must sort after every forbidden row ([…0002 …0003])`;
  `run-im910 (…0001) … ([…0002])`); M1-d three `ids.New()` — the
  precondition's rate recorded (`14-item1-m1d-random-ids-x20.log`: 27 of
  40 — the virtual cast 16 of 20 (a third), the visibility cast 11 of 20
  (a half); a red under repetition is evidence, never the oracle). Every
  scratch edit byte-restored (`cmp`; the product files against
  `00-sha256-before.txt` — `65-sha256-after-final-mutants.txt`; each
  mutant's diff beside its log: `13-…x2.diff`, `14-…x20.diff`,
  `16-…x3.diff`, `17-…x3.diff`, `18-…x3.diff`). All under
  `~/.tmp-ci/test-mech-b11-logs/impl/`.
- [x] 1.8 THE CELLS: `./devtool test
  'TestVirtualSSEIT|TestVisibilitySSEIT' './internal/server -count=50'`
  (both tests on the body and the pin, all matching the Focus) green under
  `-race`; the record lines' margins from the run in the handoff (a red
  under repetition is evidence, never the oracle).
  (DONE: `50-item1-cell-x50.log` — `ok github.com/burgdev/testorama/internal/server
  117.149s`, rc 0 (all three tests match the Focus); the brief's repeat
  count on the same bytes: `52-item1-race-x200.log` — `ok … 423.651s`,
  200 iterations × 3 tests, 0 failures; the final bytes after the lint
  fix: `19-item1-cell-x50-final.log` and `19b-item1-cure-final2-x3.log`
  (the record lines' margins in the handoff).)

## 2. Item 2 — RETURNED to the queue as its own change `fix-job-lease-exclusive-test` (A16)

**RETURNED (the second fix round, 2026-12-20): item 2 OUTGREW this batch
— three spec rounds and two fix rounds, two NEW logic defects still at the
third round (D2: phase 2's wait fact stale on the phase-1-steal path; D3:
the dropped L1 read at the close) and the edge R1 (the K→R gap in
`readWindow`). The body is RESTORED to main's bytes (`git diff --exit-code`
against main's file: empty — `~/.tmp-ci/test-mech-b11-logs/fixround2/01-
body-restored-proof.log`); everything learned is the seed of
`fix-job-lease-exclusive-test`, kept in the proposal under "Returned: the
seed of fix-job-lease-exclusive-test". The tasks below stay ticked as the
record of what was built and measured — the SEED's evidence, not this
change's; no line of section 2 is a gate of this change.**


- [x] 2.1 THE LEDGER (proposal, ruling 1; design §2.2): every run entered
  (worker, real time, its registry's clock, the row as its entry read it)
  and exited UNDER THE LOCK; L1 (every overlap lawful: the later entry, by
  its registry's clock, at or past the earlier's `lease_until` plus the
  margin; an OPEN earlier run counts as in flight through now; a run
  dispossessed at entry recorded, unchecked), L2 (the dispossessed run's
  exit, waited through the one helper with a stated bound in beats), L3
  (one run in flight, the row names it); the handover takes the CURRENT
  holder.
  (DONE: `exclEntry`/`exclLedger` in `internal/ops/jobs_test.go` — `block`
  records the entry (the real time, the registry's clock, the row read on
  the read pool) and stamps the exit under the lock; `overlaps` reads L1
  (an open earlier run in flight through now; a run dispossessed at entry
  recorded in the lawful list, unchecked; an entry whose row read failed
  fails the reading); `checkL1`; L2 waited as `exitedBy(holder) >= 1`
  through `wait.For` (`Quiet: exclBeat × 15`); L3 read through
  `inFlightWorker` + `leaseRow`; the handover removes the CURRENT holder.
  Evidence: `66-item2-two-phase-final-x5.log`.)
- [x] 2.2 PHASE 1 — THE PLAIN CONTENTION, BOTH CLOCKS REAL (ruling 3;
  design §2.3): each registry's `RegistryOptions.Now` is a closure over a
  variable the test owns (zero here); the first claim waited for; the
  window (200 ms — the defect's opportunity, never the oracle) ; L1 read
  at its end (fail fast); THE COUNT CONSISTENT WITH THE LAWFUL STEALS READ
  (entered == 1 + steals; a lawful steal inside the window LOGGED as the
  load event it is), L2 waited for every dispossessed run's exit, exactly
  one run in flight, the row naming it; phase 2's holder is the run in
  flight (the fix round's D1, 2026-12-20).
  (DONE: `clockA`/`clockB` over `driftA`/`driftB` (zero in phase 1); the
  first claim waited through `wait.For` (quiet 125 ms × 10 — the measured
  94–123 ms); the 200 ms window; then `readWindow` at its end — THE FIX
  ROUND'S CURE (the code review's D1: the first cut's `entered == 1 &&
  exited == 0 && live == 1` whatever the laws read was itself a
  pace-dependent oracle that CI's stall reds): `checkL1` FIRST (M2-a reds
  there, deterministically — the later run's entry BEFORE the earlier's
  lease_until), a lawful steal read inside the window LOGGED as the load
  event it is, L2 waited for every dispossessed run's exit, then the count
  `entered == 1 + steals && exited == steals && live == 1`, the row naming
  the run in flight — phase 2's holder. Evidence: `fixround/impl-31-item2-
  cured-body-x5.log`, 5/5; and the reviewer's case — a deliberate lawful
  steal INSIDE the window, the holder's heartbeat stalled ≈500 ms — GREEN
  5/5 through the SAME `readWindow` (`fixround/impl-30-lawful-steal-in-
  window-x5.log`: `phase 1: a LAWFUL steal inside the window — the load
  event CI recorded …: [lawful steal: worker-a entered 104ms past
  worker-b's lease_until (>= the 100ms margin)]`, `2 runs entered, 1
  exited after 1 lawful steal(s) inside the window; one run in flight
  (worker-a holds)`, phase 2 from the in-flight run, `the whole body green
  under CI's stall`; a probe, its source kept as `fixround/impl-probe-
  ops_zz_b11_fr_probe_test.go`, not ruled into the tree). THE LANE'S OWN
  FINDING, cured in the body: on
  the cold first iteration (1 of 20, `51-item2-cell-x20.log`) the first
  claim landed 1.3 s after `ClaimJob` had sampled its `now` — the write
  pool's lazy first connection, its pragmas and the WAL are paid inside
  the first claim's write — so the lease was BORN EXPIRED under the 400 ms
  TTL and the challenger lawfully stole it inside the window (L1 held:
  `entered=2 exited=1 live=1`); the guard's law and a dropped guard read
  alike on such a run. One warm-up claim through the product's own path,
  deleted before the registries start, pays that cost outside the test's
  clock: the first lease is live when the challenger ticks on every run.
  Evidence: `56-item2-two-phase-warm-x5.log`, `66-item2-two-phase-final-x5.log`
  — `phase 1: one run in flight (worker-b holds; the challenger's five
  ticks skipped against the live lease); the row names worker-b`, 5/5.)
- [x] 2.3 PHASE 2 — THE STEAL THROUGH THE INJECTED CLOCK (ruling 3; design
  §2.3): the CHALLENGER's variable set to TTL + margin + 100 ms; its next
  tick steals — one lawful overlap (L1), the dispossessed run exits (L2,
  within a beat), the row names the challenger (L3); the variable back to
  zero, the challenger's first real-clock renewal waited for; then
  `RemoveJob` on the CURRENT holder: the takeover is BY THE LEASE'S
  EXPIRY (the release write rides the cancelled loop context and fails) —
  waited for with `Quiet: TTL + margin` and a stated multiple; the taker's
  entry, the row naming it, L1 over the whole ledger once more.
  (DONE: `TestEnsureJobLeaseExclusive` — `challengerDrift.Store(TTL +
  margin + 100ms)`; the steal at the challenger's next tick; `lawful
  steal: worker-a entered 492–494ms past worker-b's lease_until (>= the
  100ms margin)`; the dispossessed run exits 103–114 ms later; the row
  names the challenger; the drift to zero, the renewal on the real clock
  waited (22–24 ms); `RemoveJob`; the handover 513–522 ms after it (`quiet
  500ms x 4`, `margin=3.8x margin<10x` — expected: the wait's fact IS the
  expiry); the row names the former holder; L1 at the close. Evidence:
  `66-item2-two-phase-final-x5.log`, 5/5 — `the two-phase body green: 3
  runs entered in all; … the handover 522ms after RemoveJob (by the
  lease's expiry)`.)
- [x] 2.4 THE MUTANTS, each red at its pin, recorded: M2-a the claim's
  guard dropped (`internal/db/jobs.go`, the `WHERE … jobs.lease_until <=
  ? OR jobs.owner = excluded.owner` removed) — the test's OWN phase 1 reds
  at the window's end every run, both clocks real, no rig
  (`62-item2-m2a-claim-guard-dropped-final-x3.log`, 3/3: `lease not
  exclusive (the window's end): UNLAWFUL overlap: worker-b entered
  -218ms past worker-a's lease_until, before the 100ms margin`; re-run on
  the cured body, red at L1 in phase 1 BEFORE the count —
  `fixround/impl-42-m2a-guard-dropped-x3.log`, 3/3); M2-b the
  standing assertion in place of the ledger's reading after the PHASE-2
  steal (phase 2 alone since the fix round: phase 1 carries no
  first-holder assertion, its count agreeing with the steals read) —
  red with CI's line (`63-item2-m2b-standing-assertion-final-x3.log`, 3/3:
  `lease not exclusive: a=1 b=1`; `fixround/impl-43-m2b-standing-
  assertion-x3.log`, 3/3); M2-c the lost-lease abort removed
  (`cancel()` dropped in `internal/ops/jobs.go`'s heartbeat) — phase 2's
  L2 reds (`64-item2-m2c-abort-removed-final-x3.log`, 3/3: `the
  dispossessed run exits …: not met within the 1.999999995s bound`;
  `fixround/impl-44-m2c-abort-removed-x3.log`, 3/3). Both
  product files byte-restored (`sha256sum -c` against
  `00-sha256-before.txt`: `65-sha256-after-final-mutants.txt`; the diffs
  beside the logs: `62-…diff`, `63-…diff`, `64-…diff`; the first runs before
  the warm-up write: `21-`, `22-`, `23-`).
- [x] 2.5 THE CELLS: `./devtool test 'TestEnsureJobLeaseExclusive'
  './internal/ops -count=20'` green under `-race`.
  (DONE: `57-item2-cell-x20-final.log` — `ok … 28.465s`, rc 0; the brief's
  repeat count on the warmed body: `53-item2-race-x200.log` — `ok …
  223.903s`, 200 iterations, 0 failures; the jobs family
  `Job|Lease|Claim|Heartbeat|Registry` (14 tests): `55-ops-jobs-family.log`,
  rc 0. No Postgres leg exists for this test: `openOpsDB` is the SQLite
  dbtemplate copy — nothing to run on Docker.)

## 3. Item 3 — `scripts/docs-hit-check.mjs`: the needle and the sentinel

- [x] 3.1 THE NEEDLE (proposal, ruling 1; design §3.1):
  `settleBody.search(/^\s*await page\.waitForSelector\('html\[data-has-
  hydrated="true"\]'/m)`; the refusal line and the re-anchor note kept;
  the comment above the read says what the anchor closes (the un-awaited
  wait; a decoy comment).
  (DONE: `scripts/docs-hit-check.mjs` — the `search` with the `m` flag at
  the same place; the refusal line byte-identical; the comment names the
  un-awaited wait, the decoy comment, what still refuses loudly, and the
  two refused plainer pins.)
- [x] 3.2 THE SENTINEL (ruling 3; design §3.3): `settle` returns `null`
  on the never-signalled page; both judges return on it before the
  vacuous-pass fault; the header's exit-2 list unchanged (its fault
  classes are the same).
  (DONE: `return null // the sentinel: the list was NOT read` in `settle`'s
  catch; `if (all === null) return { env, rows: [] }` before
  `all.filter(...)` in `judgeCoarse` and `judgeFine`; the header's Exit
  list untouched. Evidence: `36-item3-b-CURE-never.log` — `3 harness
  fault(s)`, one per load, rc 2.)
- [x] 3.3 THE DEMONSTRATIONS, recorded (the rigs under the spec pass's
  logs, copied to the lane's; the build check before `main()` must pass,
  so every copy redirects BUILD/CONFIG to a fresh rig copy): M3-a the
  `await` dropped — exit 2 at the read, before any server or load (`10-
  item3-d-…log`), where the standing needle let the run proceed (`…c-…`);
  M3-b a decoy comment with the call un-awaited — the one-token needle
  passes (`…e-…`), the ruled needle refuses (`…f-…`); the never-signalling
  rig — ONE fault per load (`11-item3-b-…log`: 3 against the standing 6);
  M3-c the sentinel collapsed to `[]` — two per load again (red at the
  count). Each scratch copy deleted from `scripts/` after, kept under the
  lane's logs.
  (DONE: the rigs copied to `~/.tmp-ci/test-mech-b11-logs/impl/rigs-two-commit/`
  and `rigs-never-signal/` (mtimes refreshed); the copies built and run by
  `run-item3-demos.sh`, kept as `impl/rigs-<name>.mjs`, none left under
  `scripts/`. The lawful script through its own read on the two-commit
  rig: `30-item3-b-lawful-ruled-needle-two-commit.log` — `OK … 24 buttons
  judged`, rc 0. M3-a: the standing needle let the un-awaited wait through
  (`31-item3-c-unawaited-STANDING-needle-two-commit.log`: serving, 3
  loads, the floating promise dying `page.waitForSelector: Target page,
  context or browser has been closed`, rc 1); the ruled needle refuses
  before any server or load (`32-item3-d-unawaited-RULED-needle.log`: the
  P4-b line, rc 2). M3-b: the one-token needle passes the decoy comment
  (`33-item3-e-comment-ONETOKEN-needle-two-commit.log`: serving, rc 1);
  the ruled needle refuses (`34-item3-f-comment-RULED-needle.log`: the
  P4-b line, rc 2). The never-signalling rig: the STANDING script `6
  harness fault(s)` (`35-item3-a-STANDING-never.log`); the cure `3
  harness fault(s)` (`36-item3-b-CURE-never.log`); M3-c the sentinel
  collapsed back to `[]` — `6 harness fault(s)` again, red at the count
  (`37-item3-c-M3C-sentinel-collapsed-never.log`).)
- [x] 3.4 THE REAL RUN (the recipe's own lines, a clone with a lawful
  install): `just docs build` green; `just docs hit-check` green on the
  cured script — 71 buttons judged, exit 0; the script passes its own
  read on the lawful tree.
  (DONE: `40-docs-build.log` — the devtool's `just docs build` (the
  recipe's private `docs-site/` install; `web/node_modules` never
  installed), `[SUCCESS] Generated static files in "build"`, rc 0;
  `41-docs-hit-check.log` — `docs-hit-check: OK — 3 pages × 2 widths × 2
  pointers + the 14 px pass, 14 loads …, 71 buttons judged, every hit
  area 44 by 44 under a coarse pointer, none under a fine one`, rc 0.)

## 4. The spec (this pass)

- [x] 4.1 `proposal.md`: the records' queue lines verbatim; a section per
  item (tree, reading, ruling, acceptance, zone, delta); the returned
  list (the brief's two, this pass's one — the sibling ABSORBED by round
  1's D2); the Owner Requirements Table carrying the brief's asks verbatim;
  What does NOT change (the product bytes, the reader's type and connect,
  the one widened bound); the deltas; the gates.
- [x] 4.2 `design.md` (five sections; its line count re-read at each round — 400 or fewer); the deltas by the
  rooted assembler `~/.tmp-ci/test-mech-b11-logs/build-deltas.py`
  (`--check --root` rc 0, `TOTAL lost words: 0`).
- [x] 4.3 THE READINGS grounded before the writing: `01-item1-repro-
  count300.log` (300 iterations, 298 PASS, 2 FAIL — both `sse frame
  timeout`, iterations 1 and 105, 10.67 s cold and 5.78 s warm); `02-`/
  `03-` (the held-reader pole, the cure 3/3 at 783–791 ms of a 1 s bound
  over a 750 ms stall; the mutant 3/3 at the 500 ms bound with the dump);
  `04-` (CI's lines reproduced by the clock-drift steal, 3/3), `05-` (the
  ledger cure 5/5), `06-`/`07-` (M2-a, M2-c red 3/3); `10-item3-*` (the
  needle's four shapes), `11-item3-*` (6 faults → 3).
- [x] 4.4 `openspec validate fix-test-mechanics-batch-11 --strict`.
- [x] 4.5 The vocabulary gate over the change's files (the banned word's
  grep = 0 over `openspec/changes/fix-test-mechanics-batch-11/`);
  `./devtool typos` at the dictionary's recorded count.
- [x] 4.6 THE FIX ROUND (round 1, FIX-FIRST: the record
  `spec-review-fix-test-mechanics-batch-11.round1-prereview-glm54.md`):
  D1 — the pin's order rewritten in the proposal's ruling 4, the design's
  §1.4 and task 1.6 (connect, pin, seed, the stall from the seed), the
  claim true as built (`fixround/10-`: the cure 3/3 at 786–790 ms, the pins
  199–224 ms before the seed; `11-`: M1-a 3/3 red); D2 — the sibling
  ABSORBED as item 1's second file under the one body (the pin's cast is
  the virtual fan, ruled with its reason; the visibility cast's pin built
  as evidence only), `sseReader.waitFor` and `r_lines` RULED removed, the
  zone and the delta's scenario naming it (`fixround/10-`: the sibling
  green 3/3 on the body; `TestZZB11FrSwallowHole`: the hole shown at the
  helper's level); Q1 — the TWO-PHASE body ruled in the proposal's ruling
  3, the design's §2.3 and task 2.2–2.3 (`fixround/20-`: 5/5; `21-`–`23-`:
  M2-b, M2-a in the test's own phase 1, M2-c red 3/3; `24-`: the handover
  by expiry with the drift left on); F1, F2, F3 applied exactly
  (`fixround/01-folds-greps.log`: each grep 1 hit); O1 folded into task
  1.6; the deltas re-derived by the assembler (`--check --root` rc 0), the
  strict validate re-run.

## 5. The implementation pass's gates (the lane, 2026-12-20; logs under `~/.tmp-ci/test-mech-b11-logs/impl/`)

(Since item 2's return, 5.1's third Go file is main's again and 5.4's
`internal/db/jobs.go`/`internal/ops/jobs.go` lines are the seed's record;
the gates of THIS change are the server and script lines.)

- [x] 5.1 `dev lint` at the end: TWO runs in all (Go test files changed: 3 at
  the time — `internal/ops/jobs_test.go` is main's again since item 2's
  return) —
  the first found `rowserrcheck` + `sqlclosecheck` in the new dump
  (`70-dev-lint.log`: 2 issues); the dump's query moved into `outboxRows`
  (`defer Close`, `rows.Err` checked) and the second run is green
  (`71-dev-lint-after-fix.log`: `0 issues.`).
- [x] 5.2 `./devtool typos`: `typos: OK — 2 at or under the dictionary's
  recorded count 2` (`73-typos-openspec.log`; both findings pre-existing
  under `web/`). The vocabulary gate: `bash scripts/check-vocabulary.sh` —
  `vocab: OK — 3291 files walked, no stray L-word outside the 43
  allowlisted legitimate uses` (`61-vocab-gate.log`; the zone's own grep in
  `60-vocab-zone.log`: the banned word 0 over the change's files; the
  script's two Playwright browser-start calls are allowlisted uses).
- [x] 5.3 `openspec validate fix-test-mechanics-batch-11 --strict`: `Change
  'fix-test-mechanics-batch-11' is valid` (`73-typos-openspec.log`).
- [x] 5.4 No product path changed: `git diff --name-only -- web/src cmd
  docs-site/src` = 0 files; `git diff --name-only -- internal | grep -v
  _test.go` = 0 files; `internal/db/jobs.go` and `internal/ops/jobs.go`
  against `00-sha256-before.txt` after every mutant: OK
  (`00-sha256-after-mutants.txt`, `65-sha256-after-final-mutants.txt`).
  The whole web unit suite was not run: no file under `web/` changed.
- [x] 5.5 The lane's exe-checked stop: every server the lane started (the
  script's own loopback servers, closed on each exit path; the docs
  build's and hit-check's processes) has ended — no process's cwd or exe
  under the clone or the scratch root (`git status` of the clone: the five
  touched files and the pre-existing `web/node_modules` symlink alone).

## 6. The implementation's fix round (the code review's D1, 2026-12-20; logs under `~/.tmp-ci/test-mech-b11-logs/fixround/impl-*`)

**RETURNED with item 2 (A16, the second fix round): this round's body is
restored to main's bytes and its record is the seed's — the lines below
are the seed's evidence, not this change's gates.**

- [x] 6.1 D1 — THE SPEC'S OWN LOGIC DEFECT, cured the reviewer's way in the
  spec AND the body. THE SPEC, per file: `proposal.md` — Item 2's ruling 3
  ("the standing law stays in the tree" → "the count agrees with the lawful
  steals read": L1 first, a lawful steal inside the window logged as the
  load event it is, the count 1 + the steals read, L2 waited, the run in
  flight phase 2's holder; D1 named), the acceptance P2-a (the cured body
  5/5 and the reviewer's case GREEN through the same reading), the mutants
  (M2-a at L1 in phase 1; M2-b to phase 2 alone), "Returned to the queue"
  (the rig leg's fixture list from O5; the lease born expired from O4);
  `design.md` — §1.4 (the pin's bound, O1: twenty polls, ≈2.5×), §2.2's last
  sentence (the window's length decides nothing AT THE LAWS), §2.3 (the
  standing law with the count agreeing), §5 (this round's evidence; 398
  lines); `specs/test-strategy/spec.md` — the item-2 scenario's THEN (the
  first phase's laws and the logged steal; the first-holder assertion
  "after the second phase's steal"), the assembler's inline copy amended in
  step (`impl-build-deltas.py`, its `.orig` and `impl-01-assembler.diff`
  kept); `tasks.md` — 2.2, 2.4, 1.6, F1, this section. THE BODY
  (`internal/ops/jobs_test.go`): `exclLedger.overlaps` returns the count of
  DISTINCT later entries among the overlaps read (the steals) beside its
  lines; `checkL1` returns it; the new `exclLedger.readWindow` is phase 1's
  whole assertion (L1 → the steal logged → L2 waited → `entered == 1 +
  steals && exited == steals && live == 1` → L3), and `TestEnsureJobLeaseExclusive`
  calls it, phase 2 requiring the forced steal to be the one overlap more.
- [x] 6.2 The re-runs: the cured body 5/5 (`impl-31-item2-cured-body-x5.log`);
  the reviewer's case GREEN 5/5 and logged as a load event
  (`impl-30-lawful-steal-in-window-x5.log`); M1-a 3/3 red at the 500 ms
  bound (`impl-40-m1a-bound-below-stall-x3.log`); the pin ×50 green at the
  2 s bound (`impl-41-pin-x50-green.log`); M2-a 3/3 red at L1 in phase 1
  (`impl-42-m2a-guard-dropped-x3.log`: `lease not exclusive (the window's
  end): UNLAWFUL overlap: worker-b entered -398ms past worker-a's
  lease_until, before the 100ms margin`, before any count is read); M2-b
  3/3 (`impl-43-m2b-standing-assertion-x3.log`: phase 1 green, phase 2's
  `lease not exclusive: a=1 b=1`); M2-c 3/3 (`impl-44-m2c-abort-removed-
  x3.log`: phase 1 green, phase 2's `the dispossessed run exits … not met
  within the 1.999999995s bound`); the needle — the lawful copy through its
  own read `OK … 24 buttons judged` (`impl-60-needle-lawful-two-commit.log`),
  M3-a and M3-b refused at the read, rc 2, no server or load
  (`impl-61-needle-m3a-unawaited-ruled.log`, `impl-62-needle-m3b-decoy-
  comment-ruled.log`); the lease test ×200 under `-race`, 0 failures
  (`impl-50-item2-race-x200.log`); every mutant's edit restored byte for
  byte (`impl-45-restore.txt`, each `impl-4x-*.diff` ending RESTORED; the
  product files == HEAD).
- [x] 6.3 F1 applied exactly (the record's grep-after holds: ONE hit, the
  needle of task 1.3's rewritten line 74, the doubled backslash gone — the
  substance `grep -c` over `it_visibility_test.go` 0); F2 applied exactly
  (its grep-after: ONE hit, line 490 of `internal/server/it_virtual_test.go`;
  gofmt clean).
- [x] 6.4 O1–O6, one line each: O1 accepted and CURED (`ssePinPollsBound`
  20 — the spec's three statements and the declaration amended; the pin ×50
  and M1-a re-run); O2 accepted — F2 names the cap now, the later change
  QUEUED by name (`openVisSSE` taking the stream's life from the caller and
  the predicate failing at once on `conn.closed`: test mechanics, its own
  micro); O3 accepted as an observation (the pin proves the construction at
  its own scale by the spec's ruling; the old shape's guards are the
  helper's removal and the Bound's type; nothing to cure); O4 accepted —
  the product fact NAMED in the proposal's returned list (a lease born
  expired; a shared warm-up in `openOpsDB` the test-side shape), for the
  master's ledger; O5 accepted — the three shapes NAMED on the returned rig
  leg's fixture list in the proposal; O6 accepted as an observation (by the
  ruling that deletes the sleep and the drain, and design §1.1's theorem;
  nothing to cure).
- [x] 6.5 The gates: `openspec validate --strict`; the assembler's
  `--check --root` rc 0, `TOTAL lost words: 0` (`impl-00-assembler-after.log`);
  the vocabulary gate over the files written (`impl-70-gates.log`);
  `./devtool typos`; gofmt over the two Go files. `dev lint`: 0 runs — no
  non-test Go file changed.

## 7. The second fix round — item 2 RETURNED (A16; 2026-12-20; logs under `~/.tmp-ci/test-mech-b11-logs/fixround2/`)

- [x] 7.1 THE BODY RESTORED: `git checkout FETCH_HEAD -- internal/ops/
  jobs_test.go` with FETCH_HEAD = main `102c08a8` (fetched by URL through
  `gh`'s credential helper — the clone carries no remote; `00-fetch-main.log`),
  the index returned to HEAD for the path so the file sits unstaged like
  every other edit. THE PROOF: `git diff --exit-code FETCH_HEAD --
  internal/ops/jobs_test.go` rc 0 — and rc 0 against `9ab31859` (the main
  commit the branch merged) and the merge base `e3bf21b4`: main's blob
  `388d7d60dd57` is one across all three (main has not touched the file
  since the merge); the tip's was `413f531cecc4`
  (`01-body-restored-proof.log`). The standing test as main has it (its
  `aRuns.Load()+bRuns.Load() != 1` at line 695); none of the lane's
  symbols left in the file.
- [x] 7.2 THE SPEC, per file: `proposal.md` — the summary line and "Why"
  name two landed items and the return; item 2's section is a short
  POINTER; the seed is kept whole under "Returned: the seed of
  fix-job-lease-exclusive-test" (the proposal's item-2 section, the
  design's §2 and the delta's scenario as they stood at `ee3671ef`,
  verbatim — checked against the extracts `seed-*-at-tip.md` — then the
  body as built, D1/D2/D3/R1 with their cures and directions, the code
  re-check's and round 3's observations, the two-handle stalled-heartbeat
  construction and Q1, the product facts, the evidence); "Returned to the
  queue" opens with item 2's own return; the table's row 2 reads RETURNED;
  the deltas, the impact and the gates name items 1 and 3 only.
  `design.md` — §2 is a POINTER to the seed; the head, the zone map and §5
  say so; 294 lines. `specs/test-strategy/spec.md` — item 2's scenario
  REMOVED (13 scenarios: the main spec's 12 and item 1's); the assembler's
  inline copy amended in step, its before-copy kept
  (`build-deltas.py.before-return`, `02-assembler.diff`), `--check --root`
  rc 0, `TOTAL lost words: 0` (`03-assembler-check.log`). `tasks.md` —
  this section, THE ZONE's line, sections 2 and 6 marked RETURNED.
- [x] 7.3 THE FOLDS: the code re-check's F1 (the O2 queue bullet, "The
  stream's own life caps the wait's bound") and F2 (the item-1 ruling's
  "well inside the bound (1 s at the first cut; 2 s, twenty polls, since
  the code review's O1)") applied EXACTLY where they touch items 1 and the
  proposal (`grep -c "the stream's life is the caller's"` → 1;
  `grep -c "twenty polls, since the code"` → 1; `grep -c 'inside the 1 s$'`
  → 0 — `10-folds-greps.log`). Round 3's F1 and F2 patch
  `internal/ops/jobs_test.go` (the `fixround/30-` citation and the doc
  comment's "standing law stays in the tree") — they FALL AWAY with the
  restored file: the lines they patch are not in this tree (the file is
  main's); they belong to the seed's copy at `ee3671ef`.
- [x] 7.4 THE RE-RUNS on the final tree (logs `fixround2/`): item 1's pin
  ×50 GREEN (`20-item1-pin-x50.log`: `ok … 147.390s`; the marker 837–996 ms
  after the seed on a loaded box, `margin=2.0x`–`2.4x` — the worst run read
  995.284843ms of the bound, ~5 ms inside the first cut's 1 s (margin
  ≈1.0x, the tight-bound class, one loaded run from a red): O1's twenty
  polls live);
  M1-a 3/3 RED at the 500 ms bound with the dump before each
  (`21-item1-m1a-x3.log`; the edit restored byte for byte,
  `21-m1a-x3.diff`); the server family `Virtual|Visibility|SSE` (46 tests)
  GREEN (`25-server-family-rerun.log`: `ok … 50.784s`) — its first run
  (`22-server-family.log`) red 8 upload tests with `status 507 … storage
  disk over configured cap` (the box's `/home` at the product's 0.90 cap;
  none of this change's three among them; the lane then removed its own
  recipe-made docs install from its clone and the re-run is green);
  the jobs family on MAIN'S file `Job|Lease|Claim|Heartbeat|Registry` (14
  tests) GREEN (`23-ops-jobs-family-on-main.log`: `ok … 25.337s`) and the
  standing `TestEnsureJobLeaseExclusive` ×20 GREEN
  (`24-lease-standing-on-main-x20.log`: `ok … 33.944s`); item 3's demons
  on the final tree: the lawful copy through its own read `OK … 24 buttons
  judged` rc 0 (`30-needle-lawful.log`), M3-a and M3-b refused at the read
  rc 2, no server or load (`31-`, `32-`), the never-signalling page `3
  harness fault(s)` on the cure (`33-never-cure.log`) and `6` under M3-c
  (`34-never-m3c-sentinel-collapsed.log`).
- [x] 7.5 THE GATES (`40-gates.log`): `openspec validate --strict` valid;
  the assembler `--check --root` rc 0, `TOTAL lost words: 0`; gofmt clean
  over the zone's three Go files; the banned word 0 over the four files
  this round wrote; `check-vocabulary.sh` OK; `./devtool typos` OK (2, the
  recorded count); the design 294 lines. `dev lint`: 0 runs — no non-test
  Go file changed, and `internal/ops/jobs_test.go` is main's own bytes.

