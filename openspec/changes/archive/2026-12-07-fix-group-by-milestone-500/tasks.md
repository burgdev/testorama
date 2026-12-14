# Tasks: fix-group-by-milestone-500

Lane law (AGENTS.md): every command through the devtool (`dev test <Focus> <pkg>`
focused, `dev build`, `dev check`; `dev lint` ONCE, at the end). The implementer never
commits; the master lands by strict pathspec. Code by symbol; test mechanics are the
implementer's (A4).

## 1. The guard (M500-Q: `runGroupsCore` alone)

- [x] 1.1 In `runGroupsCore` (`internal/query/service.go`), the builtin branch (the
      `else` after `builtin := ok && def.kind != kProp && def.kind != kPropNum`; never
      before the property split, so the aliases `build_name` and `build_order` keep
      their `def.prop` path) admits the COLUMN kinds only (`kString`, `kNumber`,
      `kDateMs`, `kBool`, `kVocab`); a built-in of any other kind returns at once,
      inside the key loop, 400 `bad-group-by` naming the whole key (`%q`), with a
      guidance line naming what groups (a column field, a run property key, a
      `label.<kind>`) and what filters (`milestone==<name>`, `milestone.isnull==true`).
      The kind test may be a small predicate beside the function (design D1, D3). No
      other function of `service.go`; `fields.go`, `compile.go`, `milestones.go` and
      `dashboards.go` untouched.
- [x] 1.2 The property, alias and label paths byte-for-byte: `labelGroupKind`, the
      aliases' `def.prop` read, the CTE names, the LEFT JOINs, the coalesces and
      `groupOrderClause` unchanged (design D4).

## 2. The pins (both surfaces, both engines)

- [x] 2.1 `internal/query/group_by_refusal_test.go` (new): the fixture of design 4 (the
      fix-grouped-cte-join shape: four testruns of six results each; plus an open
      `milestones` row `v1.0`, kind milestone, one testrun assigned to it, a run property
      `milestone.note` on one testrun, `build.order` on the three that carry
      `build.name`) and the pins P1 to P7 through `ListTestRuns` and `WidgetData` (a
      runs counts-bar), the scenarios of the `api-query` delta one to one.
- [x] 2.2 The Postgres twin on `bootBadgePG` (the package's testcontainers harness; the
      loud skip when docker is absent).
- [x] 2.3 `dev test GroupByRefusal internal/query` green; the landed grouping pins green:
      `dev test "TestGroupedCTEJoin|TestNoValueGroups|TestGroupBy|TestWidget"
      internal/query`.
- [x] 2.4 The mutants red (design 4), run on the shared caches and logged under
      `$TMPDIR/<lane>-logs/`: the guard dropped (the base: P1 and P3 answer 500 again);
      the `expr == ""` guard (P2's `milestone.isnull` leg answers raw ids); an over-wide
      guard (P4's column rows); the list without kNumber (P4: `total`), without kDateMs
      (P4: `created`) and without kBool (P4: the synthetic entry); the guard hoisted
      above the property split (P4: `build_name`, `build_order`); the prefix guard
      `HasPrefix(k, "milestone")` (P5); a first-key-only guard (P2's position rows);
      the refusal written into the dispatch's `kSet` arm (P6: `milestone.status==open`).
      Revert each. P6 and P7 are base-green and must stay green under the fix.

## 3. The gates

- [x] 3.1 `dev build` and `dev check` (the lane gate) green.
- [x] 3.2 The vocabulary gate (`bash scripts/check-vocabulary.sh`) green over the staged
      tree, the change's own files included; `testrun` / `testcase` in every new comment
      and test name.
- [x] 3.3 `./devtool typos` green.
- [x] 3.4 `dev lint`, once, at the end.

## 4. The landing (the master's)

- [x] 4.1 The spec review (opus, round 1; round 2 APPROVED or APPROVED-WITH-FOLDS, A5), (DONE: rounds at the routine tier then APPROVED-WITH-FOLDS at the opus gate, 95a63bef.)
      then the lane; the code review (sonnet: product code) on the lane's tree; a fix
      round answers a fix-first. No UI review: no web file changes.
- [x] 4.2 Lands in any order against fix-label-leaf-expansion (no shared file, design 5); (DONE: landed at baa3b091 before fix-label-leaf-expansion, no shared file.)
      the committed-tree check in the quiet window runs both engines.
- [x] 4.3 The ledger line in `openspec/FOLLOWUPS.md` (A12: ten lines that link the (DONE: the ledger entries of 2026-12-07.)
      records) carries the deferral verbatim (design 7), BLOCKED on the owner's ruling;
      never dropped.
- [x] 4.4 Archive the change. (DONE: archived at this landing; the committed-tree check on a fresh clone: the pin table on both engines, the Group, Dash, WidgetData and NoValue families, dev build, just lint 0.)
