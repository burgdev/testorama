# Tasks: fix-rl-quick-snap-spec

Lane law (AGENTS.md): every command through the devtool (`just dev ...`, or `./devtool` after `just dev-build`); the spec file runs by hand in the lane-worker law's form (`cd web && pnpm run test tests/mobileReportCompact.spec.ts --maxWorkers=2`), never two compile-heavy gates at once; `dev lint` ONCE, at the end. The lane works in its own clone (`web/node_modules` a symlink to the worktree's: never an install through it). The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; the test mechanics are the implementer's (A4). TWO zones (design 6): one spec file, one docs page. The unit tier alone for the lane: no server, no journey (P4 is the master's). The delta rides (`specs/test-strategy/spec.md`, one MODIFIED requirement): `openspec validate --strict` passes.

## 1. The before, on the tip (the lane's clone; read, never edited)

- [x] 1.1 The cell as the tip has it, the file whole by hand: ORACLE: 1 failed, 33 passed (34); the red at line 403, "expected '.rl-quick {\n  display: flex;…' to contain 'scroll-snap-type: x proximity'" (design 1).
- [x] 1.2 The siblings green beside it, by hand: `defectsLook.spec.ts` and `mobileDefectsLayout.spec.ts`: ORACLE: 45 passed (the law's other two pins: the lane changes neither).

## 2. RLQ-Z1: the one file (`web/tests/mobileReportCompact.spec.ts`)

- [x] 2.1 The reader (design 3, D1): `cssRules(css)` beside `styleOf`: comments stripped; a balanced-brace walk reading each rule as its selector with the prelude it stands under (the walk of `defectsLook.spec.ts`'s `rules`); its doc comment names the law and this change. ORACLE: the diff adds one function; nothing outside the ask-9 cell changes.
- [x] 2.2 The ask-9 cell's loop (D2): per strip, one base rule with `overflow-x: auto` and no snap; exactly one snap rule whose selector reads `@media (pointer: coarse) <row>`, its body `scroll-snap-type: x proximity`; its items' `scroll-snap-align` under `@media (pointer: coarse) <row> > *` alone. The title, the two `:data-scroll` lines and the `.lane-scrolled .rl-head` line are unchanged. The comment cites `web-ui-defects` "The registry's filter bar is three one-line rows" and fix-grouping-control-and-defect-head's D2 (`4b03b24d`), and names the report's strip as the one that carries no snap (ask 3). ORACLE: `git diff --numstat` reads one file; no window (`slice(0, N)`) remains in the cell.
- [x] 2.3 The file whole, by hand (`--maxWorkers=2`): ORACLE: 34 passed; the record names the vitest version (4.1.12 at the spec's). (vitest 4.1.12; rlq-impl)

## 3. The pins and the mutants (design 4; each applied by exact single replacement to `RegistryLane.vue` in the lane's clone, run, restored; the checksum `fbc3dfac…` read before and after, equal)

- [x] 3.1 M2, the snap rule's media back to `(pointer: coarse), (max-width: 640px)`: ORACLE: the cell reds at "the snap's rule and media", naming both medias; `defectsLook.spec.ts` P6 reds.
- [x] 3.2 M4, the snap declaration moved into the base rule: ORACLE: the cell reds at "the base rule carries no snap"; P6 reds ("scroll-snap-type outside touch").
- [x] 3.3 M1b, one comment line added to D2's comment, the law unmoved: ORACLE: the cell stays GREEN (34 passed); the record notes the old pin's red at 1381 (design 1).
- [x] 3.4 M3, M5 and M6 (the declaration, `overflow-x: auto`, the items' align deleted): ORACLE: each reds the cell at its own message.
- [x] 3.5 The tree after each: `git status --short` reads the spec file alone.

## 4. RLQ-Z2: the docs page (`docs-site/docs/developers/test-strategy.md`)

- [x] 4.1 The tiers table's Web unit row: its Shape cell gains the sentence's core (a style-block pin binds selector, media and declaration by a parse of the rules; never a window of characters); one paragraph after the table's own states the law with this change as its precedent (design 7). ORACLE: one cell, one paragraph; no "eight" count moves; the L8 block untouched.
- [x] 4.2 The cheap docs gates by hand: `bash scripts/check-layout.sh` and `bash scripts/check-skill-links.sh` green over the tree (the strict docs build is the master's committed-tree leg: it runs an install).

## 5. The lane's gates

- [x] 5.1 `dev check` (the lane gate: its vue-tsc reads the spec through `tsconfig.vitest.json`) green. (rlq-impl, by hand: vue-tsc on its three projects, the web lint whole (0 errors), the unit slice by file, the token lint, the quarantine, layout and skill-links gates; the web vitest whole, the race battery, the builds and the docs build: the committed-tree check, the quiet window)
- [x] 5.2 `openspec validate fix-rl-quick-snap-spec --strict`: GREEN; any other line is this change's defect.
- [x] 5.3 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [x] 5.4 `./devtool typos` green (the count at or under the maximum). (2, the recorded count)
- [x] 5.5 `dev lint`, once, at the end. (rlq-impl)

## 6. Reviews and landing (the master)

- [x] 6.1 The spec's review (opus, round 1; re-checks on sonnet, A6) before any implementation; then the code review (GLM, a fresh context) on the lane's commit, by mutation (A9: M2, M4 and M1b by hand); one fix round to the same implementer (A7). No UI review: no UI file.
- [x] 6.2 Lands by strict pathspec: the spec file, the docs page and the change's directory.
- [x] 6.3 The committed-tree check: the file whole; `defectsLook.spec.ts`; `ds-defects-look.e2e.ts` with `-g "P6|F2"` on a clean seed (P4); `bash scripts/token-lint.sh`; the vocabulary; the docs leg.
- [x] 6.4 The ledger line (A12): the ledger's one line parted into its two findings (this cell; F-1, the queued `fix-tor-meta-line-intent-token`); F-2, F-3 and F-4 recorded with their numbers (design 9).
- [x] 6.5 Archive the change: the delta replaces the requirement in `openspec/specs/test-strategy/spec.md`.
