# Tasks: fix-run-switcher-spec-spy-leak

Lane law (AGENTS.md): every command through the devtool (`just dev ...`, or `./devtool` after `just dev-build`); the spec file runs by hand in the lane-worker law's form (`cd web && pnpm run test tests/reportV3RunSwitcher.spec.ts --maxWorkers=2`, its flags after it), never two compile-heavy gates at once; `dev lint` ONCE, at the end. The lane works in its own clone (`web/node_modules` a symlink to the worktree's: never an install through it). The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; the test mechanics are the implementer's (A4). ONE zone, ONE file (design 5). The unit tier alone: no server, no journey. No spec delta (the proposal's Capabilities): `openspec validate` refuses it by design.

## 1. The before, on the tip (scratches in the lane's clone, each applied, run, restored; the checksum logged)

- [ ] 1.1 The K5 cell with its opening block gone (the six lines), the file otherwise as the tip: run ALONE (`-t 'U2 \(K5\)'`), then whole in the file's order. ORACLE: alone 1 passed; whole 1 failed, 38 passed (K5, on its `document.activeElement` assertion: a `div` received where the quick filter's `input` was expected; design 3, hazard 1).
- [ ] 1.2 The leak, probed: a scratch cell appended to the file asserting `document.documentElement.clientWidth` reads 0, run after the popover-390 cells, then alone. ORACLE: red after them ("expected 390 to be +0"), green alone. The scratch cell is DELETED before the handoff: it is no pin (the guard of 2.3 is).

## 2. SSL-Z: the one file (`web/tests/reportV3RunSwitcher.spec.ts`)

- [ ] 2.1 The popover-390 `it.each` cell holds its spy (design 2, D1): `const clientWidth = vi.spyOn(document.documentElement, 'clientWidth', 'get').mockReturnValue(390)`; the cell's body, from `mountSwitcher()` to `w.unmount()`, inside `try { … }`; `clientWidth.mockRestore()` in the `finally`; a comment of one to three lines states the law. ORACLE: the diff re-indents that body and adds the spy's binding, the `try`, the `finally` and the comment; no assertion moved or edited.
- [ ] 2.2 The K5 cell's opening block goes whole (D2): its five comment lines and its un-stub statement; nothing else in the cell moves. ORACLE: the diff is six deleted lines in that cell.
- [ ] 2.3 The guard (D3): the popover-390 describe's own `afterEach` asserts `document.documentElement.clientWidth` is 0, with a message and a comment carrying the law. ORACLE: one hook, one assertion. (Struck by one word with the guard's legs of 3.3 and 4.1, if the master rules the brief's two pins enough.)
- [ ] 2.4 The whole diff: ONE file; `git diff --numstat` reads the two edits and the hook alone (the brief's fix measures +14 / −16 on the tip `fc337c23`, without the hook).

## 3. The pins and the mutant (logged under the lane's log directory)

- [ ] 3.1 P1: the K5 cell alone (`-t 'U2 \(K5\)'`): 1 passed; the file whole in its own order: 39 passed.
- [ ] 3.2 P2: `--sequence.shuffle=true --sequence.seed=<n> --reporter=verbose`, at least four seeds: 39 passed each; two of them read, in the verbose reporter's order, the row-semantics cells BEFORE the popover-390 ones (seeds 12 and 13 on vitest 4.1.12; other seeds after a vitest bump): the seeds, the versions and the order named in the record.
- [ ] 3.3 M1, the mutant: `clientWidth.mockRestore()` dropped (the `finally` kept), applied by exact single replacement. ORACLE: the file's order 3 failed (both popover-390 cells by the guard, K5 on `document.activeElement`), 36 passed; the two seeds of 3.2: 2 failed (the guard alone), 37 passed. Restored; the checksum read before and after, equal.
- [ ] 3.4 (Only if 2.3 is struck.) M1 without the guard, run in the FILE's ORDER (its one killable order): 1 failed (K5), 38 passed; the two seeds of 3.2 pass: recorded as the order's limit, never as a kill.

## 4. The lane's gates

- [ ] 4.1 The file whole, by hand (`--maxWorkers=2`): 39 passed, with the guard; the record names the vitest and jsdom versions.
- [ ] 4.2 `dev check` (the lane gate: its vue-tsc reads the spec through `tsconfig.vitest.json`) green.
- [ ] 4.3 `openspec validate fix-run-switcher-spec-spy-leak --strict`: it REFUSES, by design ("Change must have at least one delta"), and reports NOTHING ELSE: any other line is this change's defect. Reported as read, never repaired by a delta.
- [ ] 4.4 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [ ] 4.5 `./devtool typos` green (the count at or under the maximum).
- [ ] 4.6 `dev lint`, once, at the end.

## 5. Reviews and landing (the master)

- [ ] 5.1 The spec's review (opus, round 1; re-checks on sonnet, A6) before any implementation; then the code review (GLM, a fresh context) on the lane's commit, by mutation (A9); one fix round to the same implementer (A7). No UI review: no UI file.
- [ ] 5.2 Lands by strict pathspec: the one file and the change's directory.
- [ ] 5.3 The committed-tree check: the file whole in its own order and under the seeds of 3.2; `bash scripts/token-lint.sh`; the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`); the vocabulary.
- [ ] 5.4 The ledger line (A12): the record's Q1 closed by this commit; the brief's three counts as read on the tip (design 8).
- [ ] 5.5 Archive the change: the delta-less exception, in the master's hands.
