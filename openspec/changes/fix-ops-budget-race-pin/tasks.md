# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
(opus) before implementation; a fresh-context code review follows. The
implementer never commits; the master lands and re-checks the committed
tree. Commands go through `just`.

- [ ] 0. THE OPUS SPEC REVIEW of this change (the quota returned at
      23:00 Europe/Zurich on 2026-11-29): the reading, the shape (the
      search bar's landed precedent), the oracles and the one ADDED
      requirement in test-harness (its own name, no letter of another
      change modified).
      ORACLE: the review record; `npx --no-install openspec validate
      fix-ops-budget-race-pin --strict` passes.
- [ ] 1. THE PAIR AND THE TEST (zone: `internal/ops/usage_perf_test.go`,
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
- [ ] 2. THE CODE REVIEW (sonnet, fresh context, by mutation in a clone:
      M1, M2 and M3 re-planted (M3's non-race leg the master's); the
      skip's text and the log line read; the non-race build's assertion
      read). ORACLE: the review's verdict.
- [ ] 3. THE MASTER LANDS by strict pathspec, re-checks the committed
      tree (the ops package under the race build, alone), records the
      before and after readings on this task, and resumes the battery's
      evidence leg (fix-race-battery-shape task 5: the query row, the
      server battery, then the held leg at the master's next quiet block).
      ORACLE: the committed tree's ops row green alone; the non-race
      quiet reading recorded against the 2 s line (77.8 ms at the spec's
      writing); the evidence leg's log carries the query row and the
      server battery; the hand-off to the template fixture's lane 3
      recorded in its design 10.
