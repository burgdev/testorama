# Tasks: fix-test-mechanics-batch-9

THE LAWS: a private clone at `~/.tmp-ci/batch9-spec` on branch
`fix-test-mechanics-batch-9` from `559ed6a6` (that commit is `main`);
the shared worktree READ-ONLY (read with `git --no-optional-locks`); the
readings under `~/.tmp-ci/batch9-spec-logs/`, the assembler under
`~/.tmp-ci/batch9-logs/`, the implementation pass's logs under a
directory of its own; `TMPDIR=~/.tmp-ci`; the devtool built
(`just dev-build`); Go tests only through `./devtool test '<Focus>'
'<pkg> -count=N'` under the compile slot with `GOFLAGS=-p=4
GOMAXPROCS=4`; the web cells by the recipe's own line
(`pnpm exec vitest run <file> --maxWorkers=2`), the journey cell by the
recipe's line with one worker and its server started unslotted (the
lane-worker skill); never two compile-heavy gates at once; every
mutant in a scratch copy or by a byte-restored edit, every red recorded
in the handoff (A9); `dev lint` ONCE, at the end. A4: the specs state
what each test pins and which mutant reds; the mechanics are the
implementer's. The brief's words are spec content, carried verbatim in
the proposal. The design is `design.md` (seven sections).

THE ZONE (design §6): `internal/ingest/verdict_test.go` and a new
`seed_seq_pin_test.go`; `internal/plugin/detector_rearm_test.go` and a
new `rearm_dump_test.go` (the dump helper, its cell, the static pin,
the `/proc` reader behind a Linux build tag with its stub) and a new
`rearm_loop_count_test.go` (the labelled count's helper and its cell —
or the dump file: the lane's); `web/tests/analytics.spec.ts` and a new
`mainBootstrap.spec.ts` (or the first alone); a new
`internal/triage/retriage_drain_pin_test.go`;
`web/tests/journey/awesome-trace-opener.e2e.ts`;
`openspec/changes/fix-test-mechanics-batch-9/**`. No product file.

## 1. Item 1 — `internal/ingest`: the `seedSeq` race

- [ ] 1.1 THE COUNTER made race-free (design §1): an atomic or a
  sequence each test owns; the ids unique within one database; the
  nine call sites and the Postgres leg carried; no product file.
- [ ] 1.2 THE PIN: `./devtool test 'TestResolvedSinceFailsBatch'
  './internal/ingest -count=10 -v'` green under `-race`, the three
  parallel tests concurrent (`ok`, no `WARNING: DATA RACE`).
- [ ] 1.3 THE STATIC READ (design §1's rules): `TestSeedDefect…` in
  `seed_seq_pin_test.go` — green on the cure; the helper gone, an
  aliased atomic, an address-of outside the helper each red by name.
- [ ] 1.4 THE MUTANT: the plain increment restored (a scratch copy of
  `verdict_test.go`): the static read RED naming the statement on
  every run (3 of 3); the detector RED at its recorded rate (the
  proposal's table: 0 of 20 on the real trio of this box; a barrier
  wave of single seeds 2 of 10) — evidence, never the oracle; the
  file restored byte for byte (`cmp`).

## 2. Item 2 — `internal/plugin`: the re-arm test's wait

- [ ] 2.1 THE ANCHOR read before the `EnablePlugin` call whose attach
  the next cycle's wait awaits (design §2.1), in both shapes that
  carry `atTheArm`; `prev` no longer read after the call.
- [ ] 2.2 THE BUDGET kept (5 s) with its law L3 comment — quiet box:
  the attach 0.6 ms after `EnablePlugin` returned (the proposal's
  table), what it proves, the multiple — or declared through
  `wait.For` with the same three; nothing widened; the 200 ms rows
  attributed in the comment (other tests' per-call budgets).
- [ ] 2.3 THE DUMP through ONE wait helper (design §2.3): the facts of
  the table, the phase markers for the method call and its timing, the
  `/proc` children reader behind a Linux build tag with its stub; the
  helper's failing path dumps, then fails.
- [ ] 2.4 P2-b, THE DUMP's CELL: the host held before the attach
  (`testHoldBeforeAttach`), held in its handshake after the attach (the
  double's start gate), and running — the dump names each phase's
  facts; green.
- [ ] 2.5 THE STATIC PINS P2-a and P2-c (design §2.4): the anchor's
  assignment precedes the `EnablePlugin` call; every wait for an
  attach in the file is the helper's call and the helper's failing path
  names the dump; green.
- [ ] 2.6 THE MUTANTS, each red at its pin, recorded: M1 the anchor's
  assignment moved after the call → P2-a red; under the forced
  interleaving (the attach waited for after the enable, before the
  read) the moved anchor reds at cycle 2 in both shapes and the cure is
  green (the proposal's 6 of 6); M2-a the dump dropped from the
  failing path → P2-c red; M2-b a fact dropped from the dump → P2-b red
  at that fact; "the wait widened without the dump": the same M2-a,
  and M1 red under the forced interleaving at the widened budget too.
- [ ] 2.7 THE CELLS: `./devtool test 'TestDetectorRearm'
  './internal/plugin -count=20'` green quiet; once under the rig
  (`scripts/stress-run.sh 20 …-count=12`): **0 red, by construction** —
  both of the tip's lines are closed by construction (the anchor's
  order, 2.1; the labelled count, 2.8), where the tip read 2 of 12
  (the reviewer's rig: one at each line); `supervise_window_test.go`'s
  cells green (the holds shared).
- [ ] 2.8 THE THIRD CASE (design §2.5): every loop count in the file is
  the labelled count of the host under test — the two calls that begin
  a loop (`Host.Start` through `startDetectorHost`, `Host.EnablePlugin`)
  wrapped in `pprof.Do` with the subtest's own label; one helper counts
  the stacks with a supervise frame and that label, from the goroutine
  profile at debug level 2; the baseline reads gone (the re-arm test's
  four shapes and the real-crash test's two); P2-d's cell proves its
  mechanics first (its own labelled loop counted; another label's and
  an unlabelled loop not), then reads exactly one after the start,
  after the cycles and after a crash; green.
- [ ] 2.9 THE HOLD AND THE MUTANTS of the third case: a foreign supervise
  frame held alive through the first read and released before the
  second (a throwaway host's loop parked on `testHoldBeforeAttach`):
  M5 the process-wide baseline restored → RED at the first check (`1
  live, baseline 1`, the reviewer's line); the labelled count green
  under the same hold; M5-a the label dropped from one of the two
  calls → the count reads 0 for the unlabelled loop and reds at
  the first check that reads it (the start's check when the start's
  wrap lost its label, the settle's when the enable's did); the window
  cells' stale-loop mutants still red through the labelled count (the
  oracle intact); the dump carrying both counts (2.3).

## 3. Item 3 — `web/tests/analytics.spec.ts`: the sixth cell, and the app's own line

- [ ] 3.1 THE SIXTH CELL (design §3): the subscription installed, then
  a `beforeResolve` guard holding `b`; `c` supersedes; `cancelled`
  proved by the router's verdict; the list `c`; green.
- [ ] 3.2 THE MUTANT M3-a: the install line wired to
  `router.beforeResolve((to) => pageViewRoute(to))` in the cell (a
  scratch copy of the install) → RED at `b, c`; the standing cells
  GREEN under the same copy (the gap the cell closes); the law's M1
  and M2 red on the sixth cell as on the standing one; restored.
- [ ] 3.3 ITEM 3b, THE SOURCE PIN (design §3): `main.ts`'s text read
  with comments dropped first (`buttonLaw.spec.ts`'s precedent) —
  exactly one router-hook call names `pageViewRoute`, and it is
  `afterEach` with the bare identifier; green.
- [ ] 3.4 THE MUTANTS M3-b: `router.beforeEach(pageViewRoute)`,
  `router.beforeResolve(pageViewRoute)`, either through the
  route-alone wrapper, `router.afterEach((to) => pageViewRoute(to))`,
  the line gone, and the live line gone while a comment still names
  `router.afterEach(pageViewRoute)` — each RED naming the line, in a
  scratch copy of `main.ts`; `web/src/main.ts` restored byte for byte
  (its md5 before and after equal: the A18 proof).
- [ ] 3.5 THE CELLS by the recipe's line: `analytics.spec.ts` and the
  source pin's file green; `spaceRouting.spec.ts` and `errors.spec.ts`
  green (the page-view change's own neighbours).

## 4. Item 4 — `internal/triage`: the static read on the three drain registrations

- [ ] 4.1 THE READ (design §4's rules) in `retriage_drain_pin_test.go`:
  the three constructors, each exactly one identifier call to
  `drainRetriageLanes` inside a `t.Cleanup` function literal, that
  cleanup after the database's close; green on the tip.
- [ ] 4.2 THE MUTANTS, each in a scratch copy and red naming the
  constructor and its file: M4-a one registration removed (each of the
  three alone); M4-b the drain's cleanup moved ahead of the close's;
  M4-c a second registration; M4-d a method form or a renamed copy.
- [ ] 4.3 THE CELLS: `./devtool test 'TestRetriage.*Pin|TestRetriageWait'
  './internal/triage'` green beside `retriage_wait_pin_test.go`'s two;
  the drain's own cells green.

## 5. Item 5 — the two-argument `document.open` mis-key

- [ ] 5.1 THE LEG (design §5) in P12's window, after the witness:
  `document.open('', 'replace')` returns the document, a write lands,
  no popup, no request off the origin; the cell green by the recipe's
  line.
- [ ] 5.2 THE MUTANT M9d: the key `>= 3` → `>= 2` in a scratch copy of
  `openGuardBody` → the leg RED at the return (`null`); the three Go
  pins red the letter (`shell_open_guard_test.go`,
  `internal/offline/export_test.go`, `internal/server/it_reports_test.go`);
  `internal/reports/shell.go` restored byte for byte (`cmp`).
- [ ] 5.3 The journey cell by the recipe's line (one worker; its server
  started unslotted, its pid recorded, stopped at the end); the cell's
  header comment gains the leg and its mutant.

## 6. The spec (this pass)

- [x] 6.1 `proposal.md`: the standing words verbatim; a section per
  item with the tree, the readings, the cure, the pins and their
  mutants; the delta ruling; the zone; the brief's five asks verbatim
  in the owner-requirements table (3b named as absorbed).
- [x] 6.2 `design.md` (seven sections, under 400 lines); the deltas by
  the rooted assembler (`batch9-logs/build-deltas.py`):
  `specs/test-strategy/spec.md` (two requirements, three scenarios),
  `specs/analytics/spec.md` (two scenarios), `specs/web-ui-reports/
  spec.md` (one scenario); `--check --root` rc 0, `TOTAL lost words: 0`
  (`40-gate-deltas-build.log`, `41-gate-deltas-check.log`).
- [x] 6.3 `openspec validate fix-test-mechanics-batch-9 --strict`.
- [x] 6.4 The vocabulary gate over the change's files; `./devtool
  typos`; no `file:line` citation in the change's files.
- [x] 6.5 THE FIX ROUND (round 1's D1, D2, F1, F2): the third case
  stated with its mechanism, its chosen shape (the count bound to this
  subtest's live frames — measured with and without `-race`,
  `probes/labelprobe_main.go`), its pin P2-d and its mutants M5, M5-a
  (`test-strategy`, a third scenario under "No oracle waits on a
  transient state"); 3b drops comments before it reads and gains the
  lingering-comment mutant (`analytics`); F1 and F2 applied verbatim
  (`grep -c 'records no per-call timing' proposal.md` → 2;
  `grep -c 'the PLAIN shape' proposal.md` → 1); "one mechanism"
  corrected to two; every gate re-run (`50-`/`51-` the assembler,
  `52-` validate, `53-` vocab, `54-` typos, under `batch9-logs/`).

## 7. The gates (the implementation pass's, each once, at the end)

- [ ] 7.1 The focused cells of 1.2, 2.7 to 2.9, 3.5, 4.3 and 5.3.
- [ ] 7.2 `./devtool lint` once, at the end: `0 issues`, exit 0.
- [ ] 7.3 `./devtool typos`: the dictionary's recorded count, exit 0.
- [ ] 7.4 `bash scripts/check-vocabulary.sh`: `vocab: OK`.
- [ ] 7.5 No pixel moves: `git diff --stat -- web/src` is empty, and
  the non-test bytes of `internal/ingest`, `internal/plugin`,
  `internal/triage` and `internal/reports` are identical to the parent
  (`git diff --quiet` on the paths); at the landing the web gates a
  change under `web/` owes: `bash scripts/token-lint.sh` and the LAW
  specs by file.

## 8. The record

- [ ] 8.1 The commit by strict pathspec, as the bot; the tip and the
  parent in the handoff reply (a commit cannot carry its own hash).
