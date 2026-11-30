# Design: the storage view's budget in the build that measures the product

## 1. The reading

`$TMPDIR/frb-quiet.log` (the pre-edit file's lines in this section's readings): `usage_perf_test.go:175: storage-view read path
at 40000 refs took 4.358943246s (budget 4s)`, alone, quiet, `-race`. The
zero-pinned gate at `:165` passed in the same run, but ITS RACE READING
WAS NEVER SEEN: the only `t.Logf` (`:178`) comes after the guard, so it
never ran in the red run (the spec review's item 2). The master's O1
(`$TMPDIR/opin-before.log`, alone, quiet, load 0.3): under the detector
4.38 s, red at `:175`; in the non-race build 77.8 ms, the zero-pinned gate
67 microseconds, PASS. Fifty-six times: the detector's overhead, far
under the clause's half-bar line of 2 s. The gate's race reading is read
by O2 after the fix.

## 2. The shape (the search bar's, landed)

- `usage_perf_race_test.go`: `//go:build race`, `const storageViewBudgetAsserted = false`.
- `usage_perf_norace_test.go`: `//go:build !race`, `const storageViewBudgetAsserted = true`.
- The test, after the 100 ms gate and before the guard: `t.Logf("read path at %d refs (%s): %s; zero-pinned gate %s (budget 100ms)", nRefs, build, elapsed, pinnedElapsed)` with `build` named from the constant as the fts precedent does, so the gate's race reading is on the record whether the skip or the guard follows; then `if !storageViewBudgetAsserted { t.Skipf("race build: the read path at %d refs read %s against the %s budget; the zero-pinned gate read %s; recorded and not asserted (a race build measures the detector's overhead, not the product); the guard asserts in the non-race build, Tier 1", nRefs, elapsed, budget, pinnedElapsed) }`; then the guard as it stands. The skip follows `fts_test.go:545`'s form. A plain run prints `SKIP` with the text; `-v` and `-json` carry the log line too.
- THE GATE'S RULE (the review's ruling (b)): if the gate's race reading at O2 is above 50 ms, half its budget, the gate moves into the same pair in a fix round; if it flakes later, the follow-up is a change that asserts the EXISTS gate's plan in both builds (SQLite's `EXPLAIN QUERY PLAN` shows no scan of `attachments`, with the Postgres plan), turning the timing proxy into a fact of the engine.

## 3. Never weaker

Before: the 4 s guard asserted in both builds (and red in the race build
on the evidence leg's reading). After: asserted in the non-race build
unchanged; in the race build recorded and skipped by name. The 100 ms
gate asserted in both, unchanged. The package's other tests untouched.

## 4. The oracles (law L4)

- O1 BEFORE, the master: `just testf '^TestStorageViewReadPathBudget$' './internal/ops -count=1 -v'` with the race build (testf runs `-race`): the red at `:175` (the pre-edit file) with its reading, or, if the reading is under 4 s this time, the pin's margin is under ten percent in the race build and the record says so; either way the skip is lawful by the clause.
- O2 AFTER, race build: `--- SKIP: TestStorageViewReadPathBudget` naming the reading, the budget and the reason; the 100 ms gate's `t.Logf` line present.
- O3 AFTER, non-race build (`GOFLAGS=` unset, `go test -count=1 -run '^TestStorageViewReadPathBudget$' -v ./internal/ops/`): the guard asserted, the test PASS.
- M1 the mutant: `storageViewBudgetAsserted = true` in the race half: the race run reads the guard asserted; red at the evidence leg's reading (4.38 s at O1), or, with a reading under 4 s, the mutant is indistinguishable in that run and the record says the reading; the mutant is still planted and reported.
- M2: the 100 ms gate's budget set to `0` (`pinnedElapsed > 0`), never to 1 ms (the non-race EXISTS early-out answers in 67 microseconds and a 1 ms mutant would survive there): red at `:172` in both builds.
- M3: the 4 s budget set to `0` in a scratch copy: the non-race run goes red at `:196` (the guard keeps its teeth where it asserts), the race run still skips (the guard is not asserted there).
- O3 and M3's non-race leg are THE MASTER'S READINGS, a stated exception: raw `go test` is forbidden in lanes and `just testf` forces `-race`, and no `just` recipe runs one test without the detector (a recipe gap, ledgered). The implementer's non-race green comes from `just test` (Tier 1, non-race, no `-short`, so the guard asserts).

## 5. The review

Spec: opus (the quota returned at 23:00). Code: sonnet, by mutation, in a clone.

## 6. Risks

The pin may be marginal in the race build by less than ten percent; the
skip stands by the clause either way, and the non-race build keeps the
guard. A non-race quiet reading above half the budget would be the
product's problem and goes to its owner as a product fix.
