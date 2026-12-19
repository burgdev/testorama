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

- [x] 1.1 THE COUNTER made race-free (design §1): an atomic or a
  sequence each test owns; the ids unique within one database; the
  nine call sites and the Postgres leg carried; no product file.
  As built: `var seedSeq atomic.Int64` and `seq := seedSeq.Add(1)` in `seedDefect` (verdict_test.go) — the TYPE is atomic, so no helper can write or read it plainly; the nine call sites and the Postgres leg unchanged (the type closes the read too: `go vet`'s copylocks refuses a bare use).
- [x] 1.2 THE PIN: `./devtool test 'TestResolvedSinceFailsBatch'
  './internal/ingest -count=10 -v'` green under `-race`, the three
  parallel tests concurrent (`ok`, no `WARNING: DATA RACE`).
  Evidence: `~/.tmp-ci/batch9-logs/impl-logs/``10-item1-pin-and-trio-race-x10-v.log` — the trio (Parity, Boundaries, ProbeSkipsResults) and the Postgres leg ×10 under `-race`: 40 PASS of those four, 0 FAIL among them, 0 `WARNING: DATA RACE`; the same log holds the then-draft static read's 10 FAILs (the blank-identifier slip, the handoff's decision 7), cured before `11-`.
- [x] 1.3 THE STATIC READ (design §1's rules): `TestSeedDefect…` in
  `seed_seq_pin_test.go` — green on the cure; the helper gone, an
  aliased atomic, an address-of outside the helper each red by name.
  As built: `TestSeedDefectWritesItsCounterRaceFree` (seed_seq_pin_test.go) — the helper, no plain write, the pointer shape resolved by import path, the type shape, no plain read; green ×3: "seedDefect (verdict_test.go): seedSeq (atomic.Int64, seedSeq.Add) — race-free" (`~/.tmp-ci/batch9-logs/impl-logs/``11-item1-pin-green-x3-v.log`). The refusals are exercised by the mutants below (the address handed outside sync/atomic, the copy form, the bare read); the helper-gone path is its `Fatalf` by name.
- [x] 1.4 THE MUTANT: the plain increment restored (a scratch copy of
  `verdict_test.go`): the static read RED naming the statement on
  every run (1 of 1, `12-item1-mutant-a.log`); the detector RED at its recorded rate (the
  proposal's table: 0 of 20 on the real trio of this box; a barrier
  wave of single seeds 2 of 10) — evidence, never the oracle; the
  file restored byte for byte (`cmp`).

## 2. Item 2 — `internal/plugin`: the re-arm test's wait

  Evidence (`~/.tmp-ci/batch9-logs/impl-logs/``12-item1-mutants.run.log`, each restored sha256 981cd993… == before): I1-a the plain increment → RED "seedDefect increments the package-level seedSeq with a plain statement (seedSeq++)"; I1-b `+= 1` → RED; I1-c `bump(&seedSeq)` → RED "hands the address of seedSeq to bump, which is not sync/atomic"; I1-d the copy form → RED "calls seedSeq.Add on the package-level seedSeq, declared seedCounter"; I1-f the bare read beside `atomic.AddInt64` → RED "reads the package-level seedSeq bare"; I1-e the lawful pointer shape → PASS. The detector's rate on the plain counter is the spec pass's (the real trio 0 of 20; a barrier wave 2 of 10), reproduced by round 1's R3 — evidence, never the oracle.
- [x] 2.1 THE ANCHOR read before the `EnablePlugin` call whose attach
  the next cycle's wait awaits (design §2.1), in both shapes that
  carry `atTheArm`; `prev` no longer read after the call.
  As built: `prev = h.SpawnEpoch(detPluginID)` stands after the disable and before `enablePluginLabelled(…)` in the cycle loop (detector_rearm_test.go); the ready hook `atTheArm` waits through `waitAttach`.
- [x] 2.2 THE BUDGET kept (5 s) with its law L3 comment — quiet box:
  the attach 0.6 ms after `EnablePlugin` returned (the proposal's
  table), what it proves, the multiple — or declared through
  `wait.For` with the same three; nothing widened; the 200 ms rows
  attributed in the comment (other tests' per-call budgets).
  As built: `rearmAttachBound` (5 s) with its law L3 comment at the definition (rearm_dump_test.go): quiet 0.6 ms (p50; p90 0.9 ms), rig p50 6.8 / p90 13 ms, what it proves, the multiple (about 380 of the rig's p90), the 200 ms rows attributed; nothing widened.
- [x] 2.3 THE DUMP through ONE wait helper (design §2.3): the facts of
  the table, the phase markers for the method call and its timing, the
  `/proc` children reader behind a Linux build tag with its stub; the
  helper's failing path dumps, then fails.
  As built: `waitAttach` (the ONE wait; failing path: the dump, then the Fatal), `rearmHostState` (the facts of the design's table as key=value lines), `auditRowsSince`, `childrenOfThisProcess` — the /proc reader reads or says `not read (/proc: …)`: no build tag and no stub (a runtime fact, not a platform one — the decision recorded in the handoff).
- [x] 2.4 P2-b, THE DUMP's CELL: the host held before the attach
  (`testHoldBeforeAttach`), held in its handshake after the attach (the
  double's start gate), and running — the dump names each phase's
  facts; green.
  Evidence: P2-b `TestRearmDumpNamesEachPhase` PASS under `-race` (`~/.tmp-ci/batch9-logs/impl-logs/``22-item2-cells-race-v.log`): held before the attach (`state=starting`, `epoch=0 epoch-anchor=0`, `attached=false`, own frames `supervise=1 spawnAndHandshake=1`); attached and held in its handshake (`starting`, `epoch-anchor=1`, `attached=true`, `pending=1`, `negotiated=""`, own `supervise=1 spawnAndHandshake=1`); running (`running`, `negotiated="1.2.0"`, `pending=0`, own `supervise=1 spawnAndHandshake=0`, rows `plugin.api_enabled` then `plugin.started`).
- [x] 2.5 THE STATIC PINS P2-a and P2-c (design §2.4): the anchor's
  assignment precedes the `EnablePlugin` call; every wait for an
  attach in the file is the helper's call and the helper's failing path
  names the dump; green.
  Evidence: P2-a `TestRearmAnchorIsReadBeforeTheEnable` PASS — "the anchor prev is read after the ready hook's call and before the enable" — the cycle loop's `prev = h.SpawnEpoch(…)` between its `shape.ready(…)` call and its `enablePluginLabelled(…)` call; P2-c `TestRearmWaitsForAnAttachThroughTheDumpingHelper` PASS — "waitAttach's failing path: the dump, then the Fatal" — its `t.Log(rearmHostState(…))` before its `t.Fatalf(…)` (`~/.tmp-ci/batch9-logs/impl-logs/``22-item2-cells-race-v.log`).
- [x] 2.6 THE MUTANTS, each red at its pin, recorded: M1 the anchor's
  assignment moved after the call → P2-a red; under the forced
  interleaving (the attach waited for after the enable, before the
  read) the moved anchor reds at cycle 2 in both shapes and the cure is
  green (the proposal's 6 of 6); M2-a the dump dropped from the
  failing path → P2-c red; M2-b a fact dropped from the dump → P2-b red
  at that fact; "the wait widened without the dump": the same M2-a,
  and M1 red under the forced interleaving at the widened budget too.
  Evidence (`~/.tmp-ci/batch9-logs/impl-logs/``23-item2-mutants.run.log`, `23-item2-mutants-b.run.log`; every restore sha256-equal: rearm 7193a345…, dump ad08fe5d…, count 5a5df4fb…): M1 the anchor moved after the enable → P2-a RED "the anchor prev is read AFTER the enable" (`23-item2-mutant-M1-static.log`); under the forced interleaving → RED at cycle 2 in BOTH `atTheArm` shapes, CI's line `timed out waiting for the previous enable's attach`, the dump logged (`23-item2-mutant-M1-forced.log`); the cure under the same interleaving → PASS 5 of 5 (`M1-converse-forced`); M2-a the dump dropped from the failing path → P2-c RED "waitAttach fails without the host's state" (`M2a-dump-dropped`); M2-b `epoch-anchor` dropped → P2-b RED `lacks "epoch=0 epoch-anchor=0"`, the frames line dropped → RED at the frames fact (`M2b-epoch-dropped`, `M2b-frames-dropped`); M2-c an inline wait planted → P2-c RED "beside waitAttach" (`M2c-inline-wait`); "the wait widened without the dump" is M2-a on the dump and M1 on the anchor — red under the forced interleaving at any budget (the spec pass read 700 ms and 5 s alike).
- [x] 2.7 THE CELLS: `./devtool test 'TestDetectorRearm'
  './internal/plugin -count=20'` green quiet; once under the rig
  (`scripts/stress-run.sh 20 …-count=12`): **0 red, by construction** —
  both of the tip's lines are closed by construction (the anchor's
  order, 2.1; the labelled count, 2.8), where the tip read 2 of 12
  (the reviewer's rig: one at each line); `supervise_window_test.go`'s
  cells green (the holds shared).
  Evidence: quiet ×20 of the re-arm and P2 cells `ok … 25.202s` (`~/.tmp-ci/batch9-logs/impl-logs/``60-item2-cells-quiet-x20.log`); THE RIG ×12: **0 FAIL of 12** — neither of the tip's lines appears (cpu-busy 99 %, peak-runnable 60; `62-item2-tip-cells-rig20-x12-v.log`), where the tip read 2 of 12 (the author's and round 1's); the window cells `TestSupervise(Window|Rows)` 15 PASS, `ok` (`61-item2-window-cells-v.log`).
- [x] 2.8 THE THIRD CASE (design §2.5): every loop count in the file is
  the labelled count of the host under test — the two calls that begin
  a loop (`Host.Start` through `startDetectorHost`, `Host.EnablePlugin`)
  wrapped in `pprof.Do` with the subtest's own label; one helper counts
  the stacks with a supervise frame and that label, from the goroutine
  profile at debug level 2; the baseline reads gone (the re-arm test's
  four shapes and the real-crash test's two); P2-d's cell proves its
  mechanics first (its own labelled loop counted; another label's and
  an unlabelled loop not), then reads exactly one after the start,
  after the cycles and after a crash; green.
  As built: `startDetectorHostLabelled`, `enablePluginLabelled` (the two loop-beginning calls wrapped in `pprof.Do` with the subtest's label), `labelledLoopFrames` over the goroutine dump (`headerHasLabel` reads the label PAIR — the dump prints `{rearm: TestX}` bare and `{rearm: TestX/at_the_arm}` quoted), `processLoopFrames` for the context; `settleLoops` replaces `settleAfterCycles`; the baselines gone in the re-arm test's four shapes and the real-crash test's two. P2-d `TestRearmLoopCountReadsThisSubtestsOwnFrames` PASS under `-race`: "labelled 1 under the hold and 1 after it; the process-wide count 3 -> 4 -> 3 — the baseline shape reads base=4 at the first read and got=3 at its check" (`22-item2-cells-race-v.log`).
- [x] 2.9 THE HOLD AND THE MUTANTS of the third case: a foreign supervise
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

  Evidence (`~/.tmp-ci/batch9-logs/impl-logs/``23-item2-mutants.run.log`, `23-item2-mutants-b.run.log`): M5 the process-wide count → P2-d RED "a loop under another label counts for this one: 2 live …, want 1" (`M5-process-wide-count`); M5-a the start's wrap → "a started plugin runs exactly one supervise loop: 0 live, want 1" at the first check, in all four shapes and the real-crash test (`M5a-label-dropped-from-start`); M5-a the enable's wrap → "supervise loops for the plugin after the cycles: 0, want exactly 1" at the settle's (`M5a-label-dropped-from-enable`); the ORACLE — a second loop of this host planted under the subtest's own label → "supervise loops for the plugin after the cycles: 2, want exactly 1: a stale loop survived the re-arm" in all four shapes (`M-oracle-a-second-loop-of-this-host`); the dump carries both counts (2.3).
- [x] 3.1 THE SIXTH CELL (design §3): the subscription installed, then
  a `beforeResolve` guard holding `b`; `c` supersedes; `cancelled`
  proved by the router's verdict; the list `c`; green.
  As built: the sixth cell `P2 superseded in a later guard` in analytics.spec.ts (`shapedRouter` gained an `after` hook, registered after the subscription); green (`~/.tmp-ci/batch9-logs/impl-logs/``30-item3-cells.log`: analytics 14 passed, mainBootstrap 2 passed).
- [x] 3.2 THE MUTANT M3-a: the install line wired to
  `router.beforeResolve((to) => pageViewRoute(to))` in the cell (a
  scratch copy of the install) → RED at `b, c`; the standing cells
  GREEN under the same copy (the gap the cell closes); the law's M1
  and M2 red on the sixth cell as on the standing one; restored.
  Evidence (`~/.tmp-ci/batch9-logs/impl-logs/``31-item3-mutant-*.log`, colours stripped in the reading; analytics.ts restored == HEAD): M3-a the install line wired to `r.beforeResolve((to) => pageViewRoute(to))` → ONLY the sixth cell reds (`expected [ 'b', 'c' ] to deeply equal [ 'c' ]`), the five standing cells green — the gap the cell closes; M1 the failure check removed → the standing superseded, refused and duplicated cells and the sixth red (`[ 'c', 'b' ]`); M2 inverted → 8 reds, the sixth among them.
- [x] 3.3 ITEM 3b, THE SOURCE PIN (design §3): `main.ts`'s text read
  with comments dropped first (`buttonLaw.spec.ts`'s precedent) —
  exactly one router-hook call names `pageViewRoute`, and it is
  `afterEach` with the bare identifier; green.
  As built: web/tests/mainBootstrap.spec.ts reads main.ts with comments dropped by the TypeScript scanner (the non-trivia tokens); green (2 cells).
- [x] 3.4 THE MUTANTS M3-b: `router.beforeEach(pageViewRoute)`,
  `router.beforeResolve(pageViewRoute)`, either through the
  route-alone wrapper, `router.afterEach((to) => pageViewRoute(to))`,
  the line gone, and the live line gone while a comment still names
  `router.afterEach(pageViewRoute)` — each RED naming the line, in a
  scratch copy of `main.ts`; `web/src/main.ts` restored byte for byte
  (its md5 before and after equal: the A18 proof).
  Evidence (`~/.tmp-ci/batch9-logs/impl-logs/``31-item3-mutant-M3b-*.log`; main.ts restored == HEAD): `router.beforeEach(pageViewRoute)` → RED "expected 'beforeEach' to be 'afterEach'"; `router.beforeResolve(pageViewRoute)` → RED; `router.beforeResolve((to) => pageViewRoute(to))` → RED; `router.afterEach((to) => pageViewRoute(to))` → RED "the subscription is the bare pageViewRoute … expected '(to)=>pageViewRoute(to)'"; the line gone → RED "exactly one: expected [] to have a length of 1"; the line gone behind a comment naming it → RED the same; the CONVERSE (a comment naming it beside the live line) → PASS.
- [x] 3.5 THE CELLS by the recipe's line: `analytics.spec.ts` and the
  source pin's file green; `spaceRouting.spec.ts` and `errors.spec.ts`
  green (the page-view change's own neighbours).

## 4. Item 4 — `internal/triage`: the static read on the three drain registrations

  Evidence: analytics.spec.ts + mainBootstrap.spec.ts 16 passed (`~/.tmp-ci/batch9-logs/impl-logs/``30-item3-cells.log`); spaceRouting.spec.ts + errors.spec.ts 25 passed (`33-item3-neighbours.log`).
- [x] 4.1 THE READ (design §4's rules) in `retriage_drain_pin_test.go`:
  the three constructors, each exactly one identifier call to
  `drainRetriageLanes` inside a `t.Cleanup` function literal, that
  cleanup after the database's close; green on the tip.
  As built: TestRetriageDrainIsRegisteredByEveryEnvironment (retriage_drain_pin_test.go); green on the tip — the three registrations logged, each after its close (`~/.tmp-ci/batch9-logs/impl-logs/``40-item4-pin-green-v.log`).
- [x] 4.2 THE MUTANTS, each in a scratch copy and red naming the
  constructor and its file: M4-a one registration removed (each of the
  three alone); M4-b the drain's cleanup moved ahead of the close's;
  M4-c a second registration; M4-d a method form or a renamed copy.
  Evidence (`~/.tmp-ci/batch9-logs/impl-logs/``41-item4-mutants.run.log`; consumer d21a815c…, defects da91a3d8…, stamp 54cc8c4e… restored == before): M4-a each registration removed → RED "<file>: <ctor> never calls drainRetriageLanes" (×3); M4-b the cleanup moved before the close's → RED "registers the drain's cleanup … BEFORE the database close's"; M4-c a second registration → RED "calls drainRetriageLanes 2 times"; M4-d a renamed copy → RED "never calls drainRetriageLanes".
- [x] 4.3 THE CELLS: `./devtool test 'TestRetriage.*Pin|TestRetriageWait'
  './internal/triage'` green beside `retriage_wait_pin_test.go`'s two;
  the drain's own cells green.

## 5. Item 5 — the two-argument `document.open` mis-key

  Evidence: the new pin beside retriage_wait_pin_test.go's two — 3 PASS, `ok` (`~/.tmp-ci/batch9-logs/impl-logs/``40-item4-pin-green-v.log`); the drain's own cells untouched by this change (no drain code moved).
- [x] 5.1 THE LEG (design §5) in P12's window, after the witness:
  `document.open('', 'replace')` returns the document, a write lands,
  no popup, no request off the origin; the cell green by the recipe's
  line.
  As built: the leg `document.open('', 'replace')` in P12's window after the witness (awesome-trace-opener.e2e.ts), its three observables read; green — 1 passed (`~/.tmp-ci/batch9-logs/impl-logs/``52-item5-journey-cell-green.log`).
- [x] 5.2 THE MUTANT M9d: the key `>= 3` → `>= 2` in a scratch copy of
  `openGuardBody` → the leg RED at the return (`null`); the three Go
  pins red the letter (`shell_open_guard_test.go`,
  `internal/offline/export_test.go`, `internal/server/it_reports_test.go`);
  `internal/reports/shell.go` restored byte for byte (`cmp`).
  Evidence: M9d `>= 2` in shell.go → the journey RED at the leg, received {isDocument: false, wrote: true} against {true, true} — the RETURN is the oracle, the write alone proves nothing (`~/.tmp-ci/batch9-logs/impl-logs/``53-item5-journey-cell-M9d.log`); the three Go pins red the letter: TestShellOpenGuardBeforeBundle both shapes (`54-item5-m9d-go-pins-reports.log`), TestExportWritesStaticReport (`54-item5-m9d-go-pins-offline.log`), TestReportViewerOpenGuard both mounts (`54b-item5-m9d-go-pin-server-openguard.log`); shell.go restored sha256 2fbcd8b6… == HEAD; the cell green again on the rebuilt lawful binary (`56-item5-journey-cell-green-after-restore.log`).
- [x] 5.3 The journey cell by the recipe's line (one worker; its server
  started unslotted, its pid recorded, stopped at the end); the cell's
  header comment gains the leg and its mutant.

## 6. The spec (this pass)

  Evidence: the cell by the recipe's own pieces — the two binaries built under the compile slot, the server started through `_journey-serve` with TESTORAMA_COMPILE_SLOTS=0 on the private port 18891 (pid 956610 recorded in .journey/serve.pid, no slot fd inherited), stopped by `_journey-stop` (port free; `~/.tmp-ci/batch9-logs/impl-logs/``51-`, `55-`, `57-`); the cell's header comment gains the leg and M9d.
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

- [x] 7.1 The focused cells of 1.2, 2.7 to 2.9, 3.5, 4.3 and 5.3.
  Evidence: 1.2, 2.4 to 2.9, 2.7's quiet ×20 and rig ×12, 3.5, 4.3, 5.3 — each logged above.
- [x] 7.2 `./devtool lint` once, at the end: `0 issues`, exit 0.
  Evidence: `dev lint` on the final tree — lint-directives green (1302 Go files walked), `0 issues.`, exit 0 (`~/.tmp-ci/batch9-logs/impl-logs/``71-dev-lint-final-tree.log`); the first read (`70-dev-lint.log`) found one staticcheck line (QF1001, a De Morgan in the dump cell's process-list assertion), rewritten — the final read is the record.
- [x] 7.3 `./devtool typos`: the dictionary's recorded count, exit 0.
  Evidence: `typos: OK — 2 at or under the dictionary's recorded count 2` (both the tree's own; none in this change), exit 0 (`~/.tmp-ci/batch9-logs/impl-logs/``72-typos.log`).
- [x] 7.4 `bash scripts/check-vocabulary.sh`: `vocab: OK`.
  Evidence: `vocab: OK — 3261 files walked` (`~/.tmp-ci/batch9-logs/impl-logs/``73-vocab.log`); 0 L-words over the nine touched files and the change's, grepped by hand (the gate walks tracked files alone).
- [x] 7.5 No pixel moves: `git diff --stat -- web/src` is empty, and
  the non-test bytes of `internal/ingest`, `internal/plugin`,
  `internal/triage` and `internal/reports` are identical to the parent
  (`git diff --quiet` on the paths); at the landing the web gates a
  change under `web/` owes: `bash scripts/token-lint.sh` and the LAW
  specs by file.

## 9. The fix round (the code review's round 1: D2 to D6 cured, F1 to F5 applied; logs `~/.tmp-ci/batch9-logs/impl-logs/fix1/`)

- [x] 9.1 D2 — `seed_seq_pin_test.go`, THE POINTER SHAPE: every address-of on a
  package-level identifier in `seedDefect`, wherever it stands, is lawful
  only as a `sync/atomic` call's first argument; `p := &seedSeq; *p++` →
  RED "seedDefect takes the address of the package-level seedSeq outside a
  sync/atomic call: the address reaches a write site the plain-write rule
  cannot see" (`20-item1-mutant-x-alias.log`); I1-a, b, c, d, f still RED,
  I1-e still PASS (`20-item1-mutants.run.log`; restored sha256
  981cd993… == before).
- [x] 9.2 D3 — P2-c (`rearm_dump_test.go`): the dump must be LOGGED — the
  `rearmHostState` call among the arguments of a `Log`/`Logf` call on the
  test, before the failing call; a call elsewhere in the helper reds.
  `_ = rearmHostState(…)` → RED "waitAttach computes the host's state and
  discards it" (`21-item2-mutant-X1-dump-computed-and-discarded.log`); M2-a
  → RED "fails without logging the host's state".
- [x] 9.3 D4 — P2-c: every `SpawnEpoch` read in the re-arm test file is an
  assignment's right-hand side or a `waitAttach` argument; any other
  occurrence reds as a wait's predicate. The hand-rolled poll → RED
  "a SpawnEpoch read that is no assignment's right-hand side and no
  waitAttach argument — a wait's predicate beside the helper"
  (`21-item2-mutant-X2-handrolled-poll-beside-the-helper.log`); M2-c → RED
  by the same rule (`21b-item2-mutants.run.log`).
- [x] 9.4 D5 — P2-b's phases 2 and 3 (`rearm_dump_test.go`): the reading
  WAITS for its fact — `awaitInFlight` polls, bounded, the process's calls
  in flight under its lock (`inFlightCalls`) until the initialize call is
  written (1) and until it is answered (0) — no unheld read behind the
  attach. Under the code review's forced interleaving (a scratch product
  mutant in `host.go`, 30 ms between the attach and the handshake) P2-b and
  the re-arm cells are GREEN 10 of 10
  (`21-item2-mutant-X3-CONVERSE-phase2-under-the-forced-interleaving.log`);
  the same interleaving with `pending` dropped from the dump → P2-b RED
  `lacks "pending=1"` (`21b-item2-mutants.run.log`); `host.go` restored
  sha256 d740bb99… == before.
- [x] 9.5 D6 — `retriage_drain_pin_test.go`, THE ORDER: the drain's cleanup
  is compared against the LAST `t.Cleanup` whose literal closes THE
  DATABASE — `.Close` on the identifier the constructor's `db.Open` call
  assigns (`d`), never the first `.Close` of any kind. The file's close
  registered first, then the drain, then the database's → RED "registers
  the drain's cleanup … BEFORE the database close's (…, closing d)"
  (`23b-item4-mutant-X4.run.log`); M4-a ×3, M4-b, M4-c, M4-d still RED
  (`23-item4-mutants.run.log`).
- [x] 9.6 F1 to F5 applied verbatim, each verified by round 1's own grep
  at its site — the master re-runs them at the landing; the commands live
  in the review record, not quoted here (a quoted needle is a match that defeats
  the two `→ 0` greps): F1 → 1, F2 → 0, F3 → 1, F4 → 1 and 0, F5 → 0.
- [x] 9.7 Every pin of the batch on the cured tree: ingest ×3 under `-race`
  15 PASS, 0 race (`10-pins-ingest-race-x3.log`); triage 3 PASS
  (`11-pins-triage-v.log`); plugin (re-arm, P2, the window cells) 28 PASS,
  0 race (`12-pins-plugin-race-v.log`); the web cells 41 passed over four
  files (`13-pins-web-cells.log`); the journey cell 1 passed
  (`32-item5-cell-green.log`).
- [x] 9.8 Every earlier mutant still red at its pin: item 2's M1-static,
  M1-forced (cycle 2, both shapes), the converse PASS, M2-a, M2-b ×2, M2-c,
  M5, M5-a ×2, the oracle (`21-item2-mutants.run.log`,
  `21b-item2-mutants.run.log`; rearm 7ade3200…, dump ee60cf5b…, count
  5a5df4fb…, host d740bb99… restored == before); item 3's M3-a (ONLY the
  sixth cell), M1, M2, M3-b ×6, the converse PASS (`22-item3-mutants.run.log`;
  analytics.ts 883e7c0f…, main.ts c1347c55… == before); item 5's M9d — the
  journey RED at the leg (`isDocument: false`), the three Go pins red the
  letter (`33-item5-cell-M9d.log`, `34-m9d-go-pin-{reports,offline,server}.log`);
  shell.go restored == HEAD, the lawful binary rebuilt, the server stopped,
  `.journey/` removed.
- [x] 9.9 THE RIG once: 0 FAIL of 12, neither of the tip's lines (cpu-busy
  99 %, peak-runnable 42; `40-rig20-x12-v.log`).
- [x] 9.10 `dev lint`, this round: TWO reads, owned — the first
  (`50-dev-lint.log`) red on one leftover of the P2-c rewrite (`exprText`
  unused), deleted; the plugin pins green again after the deletion (13
  PASS, `13b-pins-plugin-after-the-cleanup.log`); the final tree's read
  `0 issues.` (`52-dev-lint-final-tree.log`). FOUR reads in all for the
  change (two in the implementation pass, two here) against THE BOX's
  "ONCE".
- [x] 9.11 The gates on the final tree: gofmt empty over the changed Go
  files; typos at the recorded count (`54-typos.log`); the vocabulary gate
  (`53-vocab.log`, 0 L-words over the touched files by hand);
  `openspec validate --strict` valid (`51-validate.log`); the assembler's
  `--check --root` rc 0, 0 lost words (`52-deltas-check.log`; the deltas
  untouched this round).

## 10. The fix round (the code review's round 2: D7 cured, F6 applied; logs `~/.tmp-ci/batch9-logs/impl-logs/fix2/`)

- [x] 10.1 D7 — `rearm_dump_test.go`, P2-c's marking: the walks that mark
  an assignment's right-hand side and the helper's arguments STOP at a
  function literal (`markCalls` returns false at a `*ast.FuncLit`): an
  assigned or composite-literal closure's body is a new statement context,
  not the assignment's expression, so a SpawnEpoch predicate inside the
  file's own `atTheArm := func(…){…}` hook is no assignment's right-hand
  side; `e0 := h.SpawnEpoch(…)` (the RHS IS the call) stays lawful. The
  pin's doc states the closure rule.
- [x] 10.2 THE NEW MUTANT, the poll inside `atTheArm` → P2-c RED "a
  SpawnEpoch read that is no assignment's right-hand side and no waitAttach
  argument — a wait's predicate beside the helper" at the hook's own line
  (`10-d7-D7-poll-inside-the-assigned-atTheArm-hook.log`).
- [x] 10.3 The rule's earlier mutants still red at P2-c: X2 the poll at
  statement level, M2-c the inline waitUntil beside the helper, and the
  composite-literal site (`10-d7-*.log`; the re-arm file restored sha256
  7ade3200… == before).
- [x] 10.4 The lawful shape green: the plugin family ×3 under `-race` —
  84 PASS, 0 FAIL, 0 race (`11-plugin-family-race-x3.log`).
- [x] 10.5 THE RIG once: the plugin family ×12 — 0 FAIL, 0 race; the re-arm
  test 12 of 12 PASS; neither of the tip's lines (cpu-busy 99 %,
  peak-runnable 43; `20-rig20-x12-v.log`).
- [x] 10.6 F6 applied: the 9.6 entry no longer quotes the F4/F5 needles —
  `grep -c '40 PASS, 0 FAIL' tasks.md` → 0, `grep -c '3 of 3' tasks.md` →
  0, the record's third grep → 1; the record's replacement breaks its third
  line inside that proof phrase (`… a match that` / `defeats …`), so the
  break sits one word later here — the words are the record's, verbatim.
- [x] 10.7 `dev lint` once this round, on the final tree (five reads in all
  for the change: two in the implementation pass, two in round 1's fix,
  one here) — see 10.8.
- [x] 10.8 The gates: gofmt empty over the changed Go files; typos at the
  recorded count; the vocabulary gate; `openspec validate --strict`; the
  assembler's `--check --root` (the deltas untouched).

## 8. The record

  Evidence: `git diff --stat -- web/src` empty; the non-test bytes of internal/ingest, internal/plugin, internal/triage and internal/reports identical to the parent (`git diff --quiet`); the three product files the mutants touched (shell.go, analytics.ts, main.ts) sha256-equal to HEAD's; the web gates at the landing are the master's.
- [ ] 8.1 The commit by strict pathspec, as the bot; the tip and the
  parent in the handoff reply (a commit cannot carry its own hash).
