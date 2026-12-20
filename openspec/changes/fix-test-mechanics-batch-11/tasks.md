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
`internal/ops/jobs_test.go`; `scripts/docs-hit-check.mjs`;
`openspec/changes/fix-test-mechanics-batch-11/**`. No product file
(`internal/live`, `internal/server`'s non-test bytes, `internal/ops/
jobs.go`, `internal/db/jobs.go`, `internal/ids`) and not
`it_visibility_test.go`.

## 1. Item 1 — `internal/server`: the SSE test's marker, bound and pin

- [ ] 1.1 THE ENV'S CADENCE STATED (proposal, ruling 2): the SSE test's
  env sets `c.SSEPollInterval = 200 * time.Millisecond` itself (the
  product default, now said) — `vtEnv`'s opts parameter or a sibling
  helper; the other virtual tests' envs unchanged.
- [ ] 1.2 THE MARKER LAST AND TIME-ORDERED (ruling 1; design §1.1): the
  three seeds minted by ONE `ids.EventSequencer`, the forbidden rows
  first, the marker (`av-web`) LAST; the precondition asserts the marker
  sorts last; the 700 ms sleep and the post-marker drain are DELETED;
  every line the wait consumes is checked for `av-api`/`gv-1` (the leak
  keeps its line `frame leaked through the virtual fan`).
- [ ] 1.3 THE WAIT THROUGH THE ONE HELPER (ruling 2; design §1.2):
  `wait.For` with `What` naming the marker fact, `Quiet` the cadence,
  `Multiple: 100`, the declaration's comment carrying the quiet
  measurement and the multiple's reason; the predicate drains the reader
  without blocking and returns on the marker's DATA frame.
- [ ] 1.4 THE DUMP ON THE LIMIT (ruling 3; design §1.3): the predicate,
  called on the limit, first logs the outbox rows by id and run (the
  WRITE pool), the stream's state (`closed` or alive), the lines seen;
  the helper's failure line follows.
- [ ] 1.5 THE PIN, STANDING, THE SIBLING OF ONE BODY (ruling 4; design
  §1.4): the body parameterized by the cadence, the bound and the stall;
  `TestVirtualSSEIT` with no stall; the pin at a 100 ms cadence, its own
  declared bound (`Quiet: 100 ms × 10`), the read pool's every connection
  pinned right after the seed (`Stats().MaxOpenConnections`, concurrent
  pins, a bounded wait), released at 750 ms by a timer that is stopped and
  idempotent, a cleanup releasing on a red; the record line on the green.
  (DONE: — the lane's line: the two tests' names, the delivered time)
- [ ] 1.6 THE MUTANTS, each red at its pin, recorded: M1-a the pin's bound
  below the stall (`Multiple: 5`) — red every run with the dump before
  the helper's line (the spec pass: `03-`, 3/3); M1-b the wait replaced by
  the fixed sleep — red at the stall; M1-c the marker seeded first — the
  precondition reds naming the order; M1-d three `ids.New()` — the
  precondition's rate recorded (two in three). Every scratch edit
  byte-restored (`cmp`).
- [ ] 1.7 THE CELLS: `./devtool test 'TestVirtualSSEIT' './internal/server
  -count=50'` (the standing test and the pin, both matching the Focus)
  green under `-race`; the record line's margins from the run in the
  handoff (a red under repetition is evidence, never the oracle).

## 2. Item 2 — `internal/ops`: the ledger

- [ ] 2.1 THE LEDGER (proposal, ruling 1; design §2.2): every run entered
  (worker, real time, its registry's clock, the row as its entry read it)
  and exited UNDER THE LOCK; L1 (every overlap lawful: the later entry, by
  its registry's clock, at or past the earlier's `lease_until` plus the
  margin; a run dispossessed at entry recorded, unchecked), L2 (the
  dispossessed run's exit, waited through the one helper with a stated
  bound in beats), L3 (one run in flight, the row names it); the
  handover takes the CURRENT holder.
- [ ] 2.2 THE WINDOW KEPT AS THE OPPORTUNITY (ruling 2): 200 ms; L1 read
  at its end (fail fast) and at the close.
- [ ] 2.3 THE FORCED STEAL (ruling 3; design §2.3): the challenger's clock
  ahead by TTL + margin + 100 ms through `RegistryOptions.Now`, the
  holder's entry waited for first; the ledger shows one lawful overlap,
  L2 and L3 hold, the handover lands — green.
  (DONE: — the lane's line: the test's name, the lawful-overlap line)
- [ ] 2.4 THE MUTANTS, each red at its pin, recorded: M2-a the claim's
  guard dropped (`internal/db/jobs.go`, the `WHERE … jobs.lease_until <=
  ? OR jobs.owner = excluded.owner` removed) — L1 reds at the window's
  end every run (the spec pass: `06-`, 3/3, `−92 ms … before the 100ms
  margin`); M2-b the standing assertion restored — the forced steal reds
  with CI's lines (`04-`, 3/3); M2-c the lost-lease abort removed
  (`cancel()` dropped in `internal/ops/jobs.go`'s heartbeat) — L2 reds
  (`07-`, 3/3). Both product files byte-restored (`sha256sum -c`).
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
  list (the brief's two, this pass's two); the Owner Requirements Table
  carrying the brief's asks verbatim; What does NOT change (the product
  bytes, the sibling, the one widened bound); the deltas; the gates.
- [x] 4.2 `design.md` (five sections, 292 lines); the deltas by the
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
- [ ] 4.6 THE FIX ROUND, if round 1 asks: the folds folded, the deltas
  re-derived by the assembler (`--check --root` rc 0), the strict validate
  re-run.

## 5. The gates (the implementation pass's, each once, at the end)

- [ ] 5.1 The focused cells of 1.7 and 2.5; the demonstrations of 1.6,
  2.4 and 3.3; the real run of 3.4.
- [ ] 5.2 `./devtool lint` once, at the end: `0 issues`, exit 0.
- [ ] 5.3 `./devtool typos`: the dictionary's recorded count, exit 0.
- [ ] 5.4 `bash scripts/check-vocabulary.sh`: `vocab: OK`.
- [ ] 5.5 No pixel moves: `git diff --stat -- web/src` is empty, and the
  product paths untouched — the proof A18's code-review-alone stands on.

## 6. The record

- [ ] 6.1 The commit by strict pathspec, as the bot; the tip and the
  ledger line by the master.
