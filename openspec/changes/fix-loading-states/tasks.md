# Tasks: fix-loading-states

Rulings (R), cells (J, U) and mutants are in `design.md`. Each cell is written first and
seen red, then the code. The four lots land apart; the change stays open, its deltas
unapplied, until the last one lands or leaves. The implementer never commits. `dev lint`
once, at the end of each lot.

## 0. Lot 0: the tree opens at the first failure

- [x] 0.1 `TestRunReportView.vue` is free, or the master names the order. (The master's
      word: lot 0 lands first; lot 2 of `improve-web-performance` merges after it.)
- [x] 0.2 J1 red at the base with the run's read held (level 1 only), the before shot
      taken inside the condition; U1 green as a guard. (Under `~/.tmp-ci/loadingstates-lot0-logs/`: `j1-red-base.log`,
      `u1-base.log`, `pair/before/`.)
- [x] 0.3 The report always asks for the first failure (R7); J1 green; the mutants.
      (`j1-green-tip.log`; J1's mutant is the base's binding, `j1-red-base.log`; U1's is
      `u1-mutant.diff` and `u1-mutant.log`.)
- [x] 0.4 `web-performance.e2e.ts`: 60 fresh arrivals on the 600 result run, none short;
      the "rerun once" rule for `the arrival` is named as no longer needed.
      (`arrivals-60.log`: 60 of 60 at 7,380 px; once this lot is on `main` the rule goes.)
- [x] 0.5 The pair and the gates (4.2). (`pair/`, `web-types.log`, `unit.log`,
      `journey-gate.log`, 61 of 61 on a fresh world.)

## 1. Lot 1: the lists and the shell

- [ ] 1.1 `refine-control-look` and lot 1 of `fix-touch-floors` are on `main`. The lane
      reads what they moved in `base.css`, `App.vue`, `TorPageHeader.vue` and
      `RegistryLane.vue`, and reports a conflict first.
- [ ] 1.2 `loading-states.e2e.ts`: the held reads, the shots before the assertions, a
      manifest of commit and sha256; J2 to J6 red at the base. U2 to U4 red.
- [ ] 1.3 `TorSkeleton`'s five shapes, the fill on the shared class (R3, R4).
- [ ] 1.4 The two headers' `counting` block and `TorStatusCount` without a number (R2, R4).
- [ ] 1.5 The lists: Test runs, Test cases with its overview, Defects with its lane,
      Milestones, Projects, Manage dashboards, Space, Settings (R1, R2).
- [ ] 1.6 The test case page and the four one-attribute files (R3).
- [ ] 1.7 `RunSwitcher` and the comparison's trail (R5).
- [ ] 1.8 The docs of the design's "Zone".

## 2. Lot 2: the report and the defect

- [ ] 2.1 Lot 2 of `improve-web-performance` is on `main`; its held places are read first.
- [ ] 2.2 J7 to J10 red at the base.
- [ ] 2.3 The pills, the overview's cards, the failed tests, a test by its address (R1, R6).
- [ ] 2.4 The defect's shape and its pager (R1, R6); the lines of the lot's files (R8).
- [ ] 2.5 The report's three placeholders wear the shared class (R4).

## 3. Lot 3: compare, the dashboards, the words

- [ ] 3.1 Lot 2 of `fix-touch-floors` is on `main`; Q1's answer is in the ledger.
- [ ] 3.2 J11, J12 and U5 red at the base.
- [ ] 3.3 Both comparisons: the chips, the pairs' shape (R1, R3).
- [ ] 3.4 The board: one placeholder from the landing to the widgets; the landing's failure
      on `TorErrorState`, with its role and its Retry (R3).
- [ ] 3.5 The remaining lines (R8), and the pins the design names.

## 4. Every lot

- [ ] 4.1 Every mutant of the lot run once and seen red, the source restored by its sum.
- [ ] 4.2 The unit specs of the touched files, the law specs (`designSystemLaw`, `glyphLaw`,
      `reportTypeFloor`), `scripts/token-lint.sh`, `dev web types` once, the bundle's sizes
      by view, `openspec validate --strict`, typos, vocabulary.
- [ ] 4.3 A search of `web/tests/journey/` for each word the lot removes.
- [ ] 4.4 The pairs at 390 and 1440 in both themes, one reduced-motion shot per shape, axe on
      every held state; the settled screens named as equal by their sums (lot 0 excepted).
- [ ] 4.5 The code review and the UI review in its full form.
