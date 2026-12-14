# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) before implementation; a fresh-context code review follows. The
implementer never commits; the master lands and re-checks the committed
tree. Commands go through `just`.

- [x] 0. THE OPUS SPEC REVIEW of this change (the quota returned at
      23:00 Europe/Zurich on 2026-11-29): the reading, the shape (the
      search bar's landed precedent), the oracles and the one ADDED
      requirement in test-harness (its own name, no letter of another
      change modified).
      ORACLE: the review record; `npx --no-install openspec validate
      fix-ops-budget-race-pin --strict` passes.

      (DONE 2026-11-29, opus, after the quota returned at 23:00: FIX-FIRST on nine items, folded at b90a1794; the design's rulings carried (M2 the gate's budget to 0; M3's non-race leg the guard's teeth; O3 and M3's non-race leg the master's stated exception; the hand-off of usage_perf_test.go recorded in the fixture's design 10).)

- [x] 1. THE PAIR AND THE TEST (zone: `internal/ops/usage_perf_test.go`,
      `internal/ops/usage_perf_race_test.go`, `internal/ops/usage_perf_norace_test.go`;
      design 2). ORACLE: O1 before (the master's, recorded in design 1), O2
      after under the race build (its skip text naming the read path's
      reading, the budget, the gate's reading and where the guard asserts;
      the log line before it), O3 after in the non-race build and M3's
      non-race leg as THE MASTER'S stated exception (design 4), M1 and M2
      in a scratch copy (design 4); the gate's race reading recorded and
      the 50 ms rule applied (design 2); the header and the two stale
      comments corrected; gofmt; `go vet ./internal/ops/` and
      with `-tags race`; `just testf '.' ./internal/ops -count=1` green
      under the race build (the package alone, quiet, inside a slot take);
      the vocabulary gate; no em-dash.

      (DONE 2026-11-29 by a GLM lane, in the worktree: the pair built (race false, non-race true); the header and the guard's comment corrected; the build's name from the constant; the log line before anything that can end the test; the skip in design 2's words after the gate and before the guard; the trailing log moved, not kept, since design 2 names none and both would log twice in the non-race build. O2 under race: the log line (the read path 5.31 s, the gate 561 micros), then the skip, SKIP after 292 s, PASS; the gate's race reading 561 micros, 89 times under the 50 ms rule, NO FIX ROUND; the package alone under race green in 1042 s; M1 red at the guard under race (4.50 s against 4 s); M2 red at the gate; M3 held under race. THE MASTER'S READINGS, the stated exception, the log $HOME/.tmp-ci/opin-o3.log: O3, the non-race build, PASS in 4.06 s, the read path 76.98 ms at 40k refs, the gate 82 micros; M3's non-race leg RED at the guard, 92.97 ms against the 0 s budget; the lane's clone restored. The file's top block folded by the master, its every-build claim retired. A lane finding: the justfile red at HEAD for about twenty minutes from the master's archive commit, ledgered at 7800f35a.)

- [x] 2. THE CODE REVIEW (sonnet, fresh context, by mutation in a clone:
      M1, M2 and M3 re-planted (M3's non-race leg the master's); the
      skip's text and the log line read; the non-race build's assertion
      read). ORACLE: the review's verdict.

      (THE SONNET REVIEW OF RECORD, 2026-11-29, by mutation in a clone at 7800f35a plus the patch: APPROVED, no fix-first item. O2 the log then the skip in design 2's words, SKIP, PASS (the read path 4.81 s, the gate 511 micros); O3 the non-race build PASS in 5.1 s, 84.0 ms, the gate 59 micros; M1 red at :196 (4.60 s); M2 red at :172 under race and red in the non-race build; M3 held under race and RED in the non-race build at :196 (92.3 ms against 0 s): the guard has teeth where it asserts; M4, the skip moved above the gate, SILENT under race (ledgered); M5, the constant renamed in the race half, go vet with the race tag red and the non-race build compiling; the order in the file read; the pair one form with the fts pair; gofmt and vet clean in three builds; the copy laws; just lint green at 2487 in 193. RULINGS A TO D ACCEPTED: the trailing log moved; the top block folded; the gate at 100 ms in both builds, 0.5 to 0.7 ms under the detector across four runs, no race budget owed; the Tier 1 sentence true of just test, whose sweep and server run plain. Stale citations folded by the master with this landing: M2 :172, M3 :196, the pre-edit lines marked, the fixture's two opens :101 and :206 and its hunk :160 to :197. The reviewer's logs kept under /tmp/rvkeep/.)

- [x] 3. THE MASTER LANDS by strict pathspec, re-checks the committed
      tree (the ops package under the race build, alone), records the
      before and after readings on this task, and resumes the battery's
      evidence leg (fix-race-battery-shape task 5: the query row, the
      server battery, then the held leg at the master's next quiet block).
      ORACLE: the committed tree's ops row green alone; the non-race
      quiet reading recorded against the 2 s line (77.8 ms at the spec's
      writing); the evidence leg's log carries the query row and the
      server battery; the hand-off to the template fixture's lane 3
      recorded in its design 10.

      (LANDED 2026-11-29 at 2058c413, its citations finished at 9c53e3d2:
      nine paths by equality, the code whole. THE FIRST COMMITTED-TREE
      CHECK, the log $HOME/.tmp-ci/opin-committed.log: just lint green
      against the baseline; the ops row under race NOT ALONE, the master's
      fault: three web lanes' unit suites held the box at a load of 17 to
      25, the package was cut at the focused recipe's 20 m ceiling
      (1200.2 s) with one red, TestRunOneShotPassSQLite at 30.08 s, and
      the pin's skip line never came up before the cut. The oracle says
      alone; the check is OWED AGAIN on a quiet box with the recipe's
      timeout widened past the row's 17.4 m alone reading. Two ledger
      lines follow: a focused recipe's default ceiling against a heavy
      row, and this test's red beside web lanes.)

      (DONE 2026-11-30: THE COMMITTED-TREE CHECK, ALONE, the log
      $HOME/.tmp-ci/quiet-ops.log: `just testf '.' './internal/ops
      -count=1' 30m` on 204681f6 with the box at rest (load 1.06 at the
      take): `ok github.com/burgdev/testorama/internal/ops 1119.161s`,
      the row alone under race in 18.65 min, inside its 25 m row at
      1.34x. The non-race quiet reading stands at 76.98 ms against the
      2 s line (O3, 2026-11-29). The evidence leg resumed behind it: the
      query row read alone at 849.669 s (the battery's task 5). ALL FOUR
      TASKS DONE; the change archives with its requirement in the main
      test-harness spec.)