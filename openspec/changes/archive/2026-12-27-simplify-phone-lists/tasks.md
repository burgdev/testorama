# Tasks: simplify-phone-lists

Rulings (R) and pins (P) live in `design.md`. Each cell is written first and is red,
then the code, then it is green. The zone is the design's table; a need outside it
goes back to the master. Never commit. `dev lint` once, at the end.

## 0. The base

- [x] 0.1 The shared row stands (the master's ruling, 2026-12-26). If the owner has
      ruled for the "View" button since, stop: R2 and its pins are written again.
      Evidence: no ruling for a "View" button since; the dispatch of 2026-12-26 confirms the one shared row.
- [x] 0.2 `phone-lists.e2e.ts`: the cells and the shots, each shot before its
      assertion, with a manifest of commit and sha256.
      Evidence: `web/tests/journey/phone-lists.e2e.ts`; manifests under `_work/shots/simplify-phone-lists/` (untracked).
- [x] 0.3 The before side on a build of the base; the cells red after their shots.
      Evidence: `pl-base-1.log` (the base: 43 red, 14 green); the final before side on `main` 706fa53f, `pl-shots-before*.log`.

## 1. The page head (R1)

- [x] 1.1 P1 to P4 red; `TorPageHeader`'s `oneRow` form, passed by Test runs; green. Its chapter, its
      styleguide section and DESIGN.md's List paragraph say the new form and who wears it.
      Evidence: `pl-base-1.log` red, `pl-shots-after.log` green; `torPageHeader.spec.ts`.

## 2. The shared row (R2, R3)

- [x] 2.1 The Sort control moves to `RunSortMenu.vue` with its test ids, menu and
      names unchanged; the table's heads keep their labels.
      Evidence: `listsScrollTables.spec.ts`, `vitest-zone-4.log`.
- [x] 2.2 P5 to P9 red on Test runs; the row; green.
      Evidence: `pl-base-1.log`, `pl-shots-after.log`.
- [x] 2.3 P5, P6 and P10 red on Test cases; the row; green.
      Evidence: the same two logs; the initial-scroll cell red in `pl-atstart-red.log`.
- [x] 2.4 The Defects cells green with no edit; its shots do not differ.
      Evidence: `journey-full.log`; `defects-list-390-light.png` identical.

## 3. The run row (R4)

- [x] 3.1 P11 and P12 red; the chips beside the title; green. The row's header
      comment states the new rule.
      Evidence: `pl-base-1.log`, `pl-shots-after.log`; the header comment of `RunListRow.vue`.

## 4. Unassigned runs (R5)

- [x] 4.1 P13 to P15 red; the lane on `RunListRow`; green. The milestone picker's
      keyboard journey stays green on its row test id.
      Evidence: `pl-base-1.log`, `pl-shots-after.log`; `j-listsmobile-repin.log` (the milestone picker cells).

## 5. The proof

- [x] 5.1 The re-pins the design names; a search of `web/tests/` for the old forms
      finds none.
      Evidence: the design's re-pins, plus `listsMobile.e2e.ts` (found by `journey-full.log`, green in `j-listsmobile-repin.log`).
- [x] 5.2 Each pin's mutant seen red.
      Evidence: `mutants/summary.txt`, every one red.
- [x] 5.3 The after side at the tip by the same cells; both manifests; the surfaces
      that must not differ compared by sha256.
      Evidence: 95 shots a side; 23 identical; runs and cases at 1440 and defects at 390 identical; the others named differ by anti-aliasing and the storage "as of" clock.
- [x] 5.4 The type check once; the focused specs and journeys; the bundle's size per
      entry point beside the base's; `token-lint.sh`, the three law specs,
      `check-vocabulary.sh`, `dev lint` once.
      Evidence: `types.log`, `vitest-zone-4.log`, `journey-full.log`, `bundle-size.log`, `token-lint.log`, `final-gates.log`, `dev-lint.log`.
