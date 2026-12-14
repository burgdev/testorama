# Tasks — fix-grouped-cte-join

Lane law (AGENTS.md): every command through the devtool (`dev test
<Group> <pkg>` focused, `dev build`, `dev check`; `dev lint` ONCE, at the
end). The implementer never commits; the master lands by strict pathspec.
The reference fix and the confirmation test sit uncommitted in
`$HOME/.tmp-ci/cte-spec-clone` (`git -C $HOME/.tmp-ci/cte-spec-clone diff --
internal/query/service.go`; `internal/query/grouped_cte_join_test.go`) —
lift or rewrite them (A4: test mechanics are the implementer's).

## 1. The fix (CTE-Q: `runGroupsCore` alone)

- [x] 1.1 In `runGroupsCore` (`internal/query/service.go`), carry each
      CTE's declared name beside its body (appended at the two CTE sites:
      the label CTE and the property CTE) and make the join loop walk
      those names — `JOIN <name> ON <name>.testrun_id = l.id` — never the
      slice's position. The declared names (`g<key index>`) and the
      `gv<key index>` aliases stay. No other function, no other file of
      `service.go`.
- [x] 1.2 The inner join stays: the fix changes no count (design D2).

## 2. The pins (both surfaces, both engines)

- [x] 2.1 `internal/query/grouped_cte_join_test.go`: the fixture of four
      testruns (design D3) and the table of ordered groupings — the
      review's six and their reverses, `verdict,lifecycle` and
      `lifecycle,external_ref`, `verdict,label.env` and
      `label.env,verdict`, `PLATFORM,verdict,env.os` and
      `verdict,PLATFORM,env.os` — each row through `ListTestRuns` and
      through `WidgetData` (a runs counts-bar): no error, every group
      carries the grouping's keys, six results per testrun, the sums per
      the levels' laws, the buckets equal to the groups.
- [x] 2.2 The Postgres twin on `bootBadgePG` (the package's testcontainers
      harness; the loud skip when docker is absent). The rids are explicit
      integers (Postgres does not cast `random()` into BIGINT).
- [x] 2.3 `dev test GroupedCTEJoin internal/query` green; the existing
      grouping pins green (`dev test "TestGroupBy|TestWidget|TestDashboard"
      internal/query`).
- [x] 2.4 The mutants red (design §4), run on the shared caches and logged
      under `$TMPDIR/<lane>-logs/`: the join by position (the base; the
      nine rows a column level precedes), a join that keeps only the first CTE (the two
      three-level rows), a LEFT JOIN (sixteen rows). Revert each.

## 3. The gates

- [x] 3.1 `dev build` and `dev check` (the lane gate) green.
- [x] 3.2 The vocabulary gate (`scripts/check-vocabulary.sh`) green over
      the staged tree — the change's own files included; `testrun`/
      `testcase` in every new comment and test name.
- [x] 3.3 `dev lint`, once, at the end.

## 4. The landing (the master's)

- [x] 4.1 The spec review (opus, round 1; a second round only on a named
      logic defect — A5), then the lane; the code review (sonnet —
      product code) on the lane's commit; a fix round answers a fix-first.
- [x] 4.2 Lands FIRST, on the base, before improve-dashboards; the
      committed-tree check in the quiet window runs both engines.
- [x] 4.3 improve-dashboards rebases onto the landed tree (disjoint
      files) and its fix round re-runs the review's six orders on the
      demo as its F1 evidence.
- [x] 4.4 The ledger line in `openspec/FOLLOWUPS.md` (A12: ten lines that
      link the records) carries the deferral verbatim — "the 30 runs
      without the dimension vanish from every grouping that works" —
      BLOCKED on the owner's ruling (design §7); never dropped.
- [x] 4.5 Archive the change.
