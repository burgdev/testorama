# Tasks: fix-label-leaf-hash-by-runs

Lane law (AGENTS.md): every command through the devtool (`dev test <Focus> <pkg>` focused,
`dev build`, `dev check`; `dev lint` ONCE, at the end). The implementer never commits; the
master lands by strict pathspec and re-checks the committed tree. Code by symbol; test
mechanics are the implementer's (A4). One zone: LLH-Q (design 5).

## 1. The fix (LLH-Q)

- [x] 1.1 In `compileLabelSetCmp` (`internal/query/compile.go`), the `sub` closure returns
      `SELECT DISTINCT tr.testrun_id FROM ...`: the one word, nothing else in the SQL text
      (the fence, the empty-literal union, the argument order and the `(NULL)` guard
      unchanged). The function's doc comment states why (the planner sizes the set by runs;
      the hash gate at about 150k rows) and names this change.
- [x] 1.2 Nothing else in `compile.go`; `fields.go`, `milestones.go` and `service.go`
      untouched (design 3 is the baseline, not work).

## 2. The pins (both engines)

- [x] 2.1 P1 (`internal/query/label_leaf_test.go`, `TestLabelLeafEvaluatedOnce`, the
      Postgres leg, design 4): a fixture of about 5k (result, `env`) pairs over a handful
      of runs; `SET LOCAL work_mem = '64kB'` for the probed statement (`hash_mem` 128 kB);
      the landed assertion kept on the list's shape over the forms the pin covers: every
      probe a `hashed SubPlan`, never a `(SubPlan n)`, never a `Semi Join`. The landed legs
      (default settings, the small seed) and the SQLite leg stay as they are.
- [x] 2.2 P2: `dev test LabelLeaf internal/query` green on both engines (docker up; the
      postgres legs run, no skip): `TestLabelLeaf` (the archived P1 to P5, P7),
      `TestLabelLeafParseOrderGuard` (P5b), `TestLabelLeafEvaluatedOnce` (P10, with P1's
      leg), `TestLabelLeafResultsAndScope` (P11).
- [x] 2.3 The mutant, logged (A9) under the lane's log directory: `DISTINCT` dropped reds
      P1 at `list label.env==linux` and `list label.env==''` (a `(SubPlan 1)` over a
      `Materialize` again); restored, green. The landed mutants re-run red as landed when
      re-run: the fence dropped (P10, Postgres), the re-correlated form (P10, both engines),
      the scope dropped (P11's leak leg, both engines).

## 3. The gates

- [x] 3.1 `dev build` and `dev check` (the lane gate) green.
- [x] 3.2 `openspec validate fix-label-leaf-hash-by-runs --strict` green.
- [x] 3.3 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files
      included; `testrun` / `testcase` in every new comment and test name.
- [x] 3.4 `./devtool typos` green.
- [x] 3.5 `dev lint`, once, at the end. (DONE: `dev lint` 0 issues.)

## 4. The landing (the master's)

- [x] 4.1 The spec's review is the opus record (design 7). The lane; then the code review (DONE: the security tier SOUND; the code review GREEN on the routine tier; sonnet re-confirms at the 06:20 reset.)
      (sonnet) and the security re-check (opus) in parallel on the lane's commit (A10); a
      fix round answers a fix-first. No UI review: no web file changes.
- [x] 4.2 Lands in any order (no shared file with any open change, design 5); the (DONE: the landing and the committed-tree check.)
      committed-tree check in the quiet window runs both engines.
- [x] 4.3 The ledger line in `openspec/FOLLOWUPS.md` (A12) carries the deferral verbatim (DONE: the ledger of 2026-12-08.)
      (`fix-query-deadline`; the bound with the owner's options; N1 optional: the
      proposal's Deferred), never dropped.
- [x] 4.4 Archive the change. (DONE: the archive at this landing.)
