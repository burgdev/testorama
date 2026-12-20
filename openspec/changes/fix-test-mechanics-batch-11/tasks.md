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
sibling test, absorbed by round 1's D2); `internal/ops/jobs_test.go`;
`scripts/docs-hit-check.mjs`;
`openspec/changes/fix-test-mechanics-batch-11/**`. No product file
(`internal/live`, `internal/server`'s non-test bytes, `internal/ops/
jobs.go`, `internal/db/jobs.go`, `internal/ids`). The spec pass's fix
round is under `~/.tmp-ci/test-mech-b11-logs/fixround/` (`01-` the folds'
greps, `10-`–`14-` item 1's builds, `20-`–`24-` item 2's, `probes/`).

## 1. Item 1 — `internal/server`: the two SSE tests' marker, bound and pin

- [ ] 1.1 THE ENVS' CADENCE STATED (proposal, ruling 2): the body's two env
  builders set `c.SSEPollInterval = 200 * time.Millisecond` themselves
  (the product default, now said) — `vtEnv`'s opts parameter or a sibling,
  and `itVisEnv`'s cast through an opts-bearing sibling the standing helper
  delegates to; the other virtual and visibility tests' envs unchanged.
- [ ] 1.2 THE BODY (rulings 1 and 4; design §1.1, §1.4): ONE function —
  connect (`openVisSSE`), pin (when stalled), seed, stall (when stalled,
  timed FROM THE SEED), wait — with the CAST as its parameter (the env
  builder with its cadence, the token and the topics, the marker run, the
  forbidden runs, the seed rows). The seeds minted by ONE
  `ids.EventSequencer`, the forbidden rows first, the marker LAST; the
  precondition asserts the marker sorts last; the 700 ms sleep and the
  post-marker drain are DELETED; every line the wait consumes is checked
  for the forbidden runs (the leak keeps its line `frame leaked through
  the virtual fan`).
- [ ] 1.3 BOTH TESTS ON THE BODY (round 1's D2): `TestVirtualSSEIT` (the
  virtual cast: `av-api`/`gv-1` forbidden, `av-web` the marker) and
  `TestVisibilitySSEIT` (the visibility cast: `run-elara` forbidden,
  `run-im910` the marker) are its two invocations with no stall at the
  product's cadence under the 100-poll bound; `sseReader.waitFor` and
  `r_lines` are REMOVED (no caller: the helper's shape is the
  swallowed-leak hole); `openVisSSE`, the `sseReader` type and its reader
  goroutine stay (the body reads `conn.lines`).
  (DONE: — the lane's line: both tests' names, the marker's time after the
  seed on each cast, no forbidden line seen)
- [ ] 1.4 THE WAIT THROUGH THE ONE HELPER (ruling 2; design §1.2):
  `wait.For` with `What` naming the marker fact, `Quiet` the cadence,
  `Multiple: 100`, the declaration's comment carrying the quiet
  measurement (inside one poll) and the multiple's reason; the predicate
  drains the reader without blocking and returns on the marker's DATA
  frame.
- [ ] 1.5 THE DUMP ON THE LIMIT (ruling 3; design §1.3): the predicate,
  called on the limit, first logs the outbox rows by id and run (the
  WRITE pool), the stream's state (`closed` or alive), the lines seen;
  the helper's failure line follows.
- [ ] 1.6 THE PIN, STANDING, THE BODY'S STALLED INVOCATION OVER THE VIRTUAL
  CAST (ruling 4; design §1.4 — THE ORDER: connect, THEN pin, THEN seed,
  the stall timed from the seed): a 100 ms cadence, its own declared bound
  (`Quiet: 100 ms × 10`), the read pool's every connection pinned
  (`Stats().MaxOpenConnections`, concurrent pins, a bounded wait), the
  release at 750 ms by a timer armed as the seed's last write returns,
  stopped and idempotent, a cleanup releasing on a red; the record line on
  the green. THE DECLARATION'S COMMENT (round 1's O1, folded here): it
  says the record line's `margin<10x` marker is EXPECTED on every green
  run of the pin (≈1.3×: the bound is the stall's own scale), so the
  nightly's reader does not count the pin among the tight bounds.
  (DONE: — the lane's line: the pin's name, the delivered time, the pins'
  landing before the seed)
- [ ] 1.7 THE MUTANTS, each red at its pin, recorded: M1-a the pin's bound
  below the stall (`Multiple: 5`) — red every run with the dump before
  the helper's line (the spec pass: `fixround/11-`, 3/3); M1-b the wait
  replaced by the fixed sleep — red at the stall (`fixround/12-`, 3/3);
  M1-c the marker seeded first — the precondition reds on BOTH casts,
  naming the order (`fixround/13-`); M1-d three `ids.New()` — the
  precondition's rate recorded (24 of 40: `fixround/14-`). Every scratch
  edit byte-restored (`cmp`).
- [ ] 1.8 THE CELLS: `./devtool test
  'TestVirtualSSEIT|TestVisibilitySSEIT' './internal/server -count=50'`
  (both tests on the body and the pin, all matching the Focus) green under
  `-race`; the record lines' margins from the run in the handoff (a red
  under repetition is evidence, never the oracle).

## 2. Item 2 — `internal/ops`: the ledger and the two-phase body

- [ ] 2.1 THE LEDGER (proposal, ruling 1; design §2.2): every run entered
  (worker, real time, its registry's clock, the row as its entry read it)
  and exited UNDER THE LOCK; L1 (every overlap lawful: the later entry, by
  its registry's clock, at or past the earlier's `lease_until` plus the
  margin; an OPEN earlier run counts as in flight through now; a run
  dispossessed at entry recorded, unchecked), L2 (the dispossessed run's
  exit, waited through the one helper with a stated bound in beats), L3
  (one run in flight, the row names it); the handover takes the CURRENT
  holder.
- [ ] 2.2 PHASE 1 — THE PLAIN CONTENTION, BOTH CLOCKS REAL (ruling 3;
  design §2.3): each registry's `RegistryOptions.Now` is a closure over a
  variable the test owns (zero here); the first claim waited for; the
  window (200 ms — the defect's opportunity, never the oracle) ; L1 read
  at its end (fail fast); exactly one run in flight, the row naming it.
- [ ] 2.3 PHASE 2 — THE STEAL THROUGH THE INJECTED CLOCK (ruling 3; design
  §2.3): the CHALLENGER's variable set to TTL + margin + 100 ms; its next
  tick steals — one lawful overlap (L1), the dispossessed run exits (L2,
  within a beat), the row names the challenger (L3); the variable back to
  zero, the challenger's first real-clock renewal waited for; then
  `RemoveJob` on the CURRENT holder: the takeover is BY THE LEASE'S
  EXPIRY (the release write rides the cancelled loop context and fails) —
  waited for with `Quiet: TTL + margin` and a stated multiple; the taker's
  entry, the row naming it, L1 over the whole ledger once more.
  (DONE: — the lane's line: the test's name, the lawful-overlap line, the
  handover's time)
- [ ] 2.4 THE MUTANTS, each red at its pin, recorded: M2-a the claim's
  guard dropped (`internal/db/jobs.go`, the `WHERE … jobs.lease_until <=
  ? OR jobs.owner = excluded.owner` removed) — the test's OWN phase 1 reds
  at the window's end every run, both clocks real, no rig (`fixround/22-`,
  3/3); M2-b the standing assertion in place of the ledger's reading after
  the steal — red with CI's line (`fixround/21-`, 3/3); M2-c the
  lost-lease abort removed (`cancel()` dropped in `internal/ops/jobs.go`'s
  heartbeat) — phase 2's L2 reds (`fixround/23-`, 3/3). Both product files
  byte-restored (`sha256sum -c`).
- [ ] 2.5 THE CELLS: `./devtool test 'TestEnsureJobLeaseExclusive'
  './internal/ops -count=20'` green under `-race`.

## 3. Item 3 — `scripts/docs-hit-check.mjs`: the needle and the sentinel

- [ ] 3.1 THE NEEDLE (proposal, ruling 1; design §3.1):
  `settleBody.search(/^\s*await page\.waitForSelector\('html\[data-has-
  hydrated="true"\]'/m)`; the refusal line and the re-anchor note kept;
  the comment above the read says what the anchor closes (the un-awaited
  wait; a decoy comment).
- [ ] 3.2 THE SENTINEL (ruling 3; design §3.3): `settle` returns `null`
  on the never-signalled page; both judges return on it before the
  vacuous-pass fault; the header's exit-2 list unchanged (its fault
  classes are the same).
- [ ] 3.3 THE DEMONSTRATIONS, recorded (the rigs under the spec pass's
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
- [ ] 3.4 THE REAL RUN (the recipe's own lines, a clone with a lawful
  install): `just docs build` green; `just docs hit-check` green on the
  cured script — 71 buttons judged, exit 0; the script passes its own
  read on the lawful tree.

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
