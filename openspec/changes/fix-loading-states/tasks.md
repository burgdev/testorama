# Tasks: fix-loading-states

Rulings (R), cells (J, U) and mutants are in `design.md`. Each cell is written first and
seen red, then the code. The four lots land apart; the change stays open, its deltas
unapplied, until the last one lands or leaves. The implementer never commits. `dev lint`
once, at the end of each lot.

## 0. Lot 0: the tree opens at the first failure

- [ ] 0.1 It has left for `fix-report-tree-arrival` (A20) with R7, J1, U1, its shots and the
      requirement "Tree initial expansion"; it is on `main` before lot 2 starts.

## 1. Lot 1: the lists (1a: 1.1 to 1.5, 1.8) and the shell (1b: 1.5a to 1.7)

- [ ] 1.1 `refine-control-look` and lot 1 of `fix-touch-floors` are on `main`. The lane
      reads what they moved in `base.css`, `App.vue`, `TorPageHeader.vue` and
      `RegistryLane.vue`, and reports a conflict first.
- [ ] 1.2 `loading-states.e2e.ts`: the held reads, the shots before the assertions, a
      manifest of commit and sha256; J2 and J3 red at the base (J4 to J6 with 1b). U2 to U4 red.
- [ ] 1.3 `TorSkeleton`'s five shapes, the fill on the shared class (R3, R4).
- [ ] 1.4 The two headers' `counting` block and `TorStatusCount` without a number (R2, R4).
- [ ] 1.5 The lists: Test runs, Test cases with its overview, Defects with its lane,
      Milestones, Projects, Manage dashboards (R1, R2).
- [ ] 1.5a Lot 1b, after 1a and lot 2 of `improve-web-performance`: J4 to J6 red at the base;
      Space, Settings (R1).
- [ ] 1.6 The test case page and the four one-attribute files (R3).
- [ ] 1.7 `RunSwitcher` and the comparison's trail (R5); the two pins of `oneShell.spec.ts`.
- [ ] 1.8 The docs of the design's "Zone".

## 2. Lot 2: the report and the defect

- [ ] 2.1 Lot 2 of `improve-web-performance` is on `main`; its held places are read first.
- [ ] 2.2 J7 to J10 red at the base.
- [ ] 2.3 The pills, the overview's cards, the failed tests, a test by its address (R1, R6).
- [ ] 2.4 The defect's shape and its pager (R1, R6); the lines of the lot's files (R8).
- [ ] 2.5 The report's three placeholders wear the shared class (R4).

## 3. Lot 3: compare, the dashboards, the words

- [ ] 3.1 Lot 2 of `fix-touch-floors` and lot 2 of `improve-web-performance` are on `main`.
- [ ] 3.2 J11, J12 and U5 red at the base.
- [ ] 3.3 Both comparisons: the chips, the pairs' shape (R1, R3).
- [ ] 3.4 The board: one placeholder from the landing to the widgets; the landing's failure
      on `TorErrorState`, with its role and its Retry (R3).
- [ ] 3.5 The remaining lines (R8), the live dot gone from each, and the pins the design names.

## 4. Every lot

- [ ] 4.1 Every mutant of the lot run once and seen red, the source restored by its sum.
- [ ] 4.2 The unit specs of the touched files, the law specs (`designSystemLaw`, `glyphLaw`,
      `reportTypeFloor`), `scripts/token-lint.sh`, `dev web types` once, the bundle's sizes
      by view, `openspec validate --strict`, typos, vocabulary.
- [ ] 4.3 A search of `web/tests/journey/` for each word the lot removes.
- [ ] 4.4 The pairs at 390 and 1440 in both themes, one reduced-motion shot per shape, axe on
      every held state; the settled screens named as equal by their sums (lot 0 excepted).
- [ ] 4.5 The code review and the UI review in its full form.
