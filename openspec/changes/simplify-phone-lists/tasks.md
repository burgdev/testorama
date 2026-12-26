# Tasks: simplify-phone-lists

Rulings (R) and pins (P) live in `design.md`. Each cell is written first and is red,
then the code, then it is green. The zone is the design's table; a need outside it
goes back to the master. Never commit. `dev lint` once, at the end.

## 0. The base

- [ ] 0.1 The shared row stands (the master's ruling, 2026-12-26). If the owner has
      ruled for the "View" button since, stop: R2 and its pins are written again.
- [ ] 0.2 `phone-lists.e2e.ts`: the cells and the shots, each shot before its
      assertion, with a manifest of commit and sha256.
- [ ] 0.3 The before side on a build of the base; the cells red after their shots.

## 1. The page head (R1)

- [ ] 1.1 P1 to P4 red; `TorPageHeader`'s `oneRow` form, passed by Test runs; green. Its chapter, its
      styleguide section and DESIGN.md's List paragraph say the new form and who wears it.

## 2. The shared row (R2, R3)

- [ ] 2.1 The Sort control moves to `RunSortMenu.vue` with its test ids, menu and
      names unchanged; the table's heads keep their labels.
- [ ] 2.2 P5 to P9 red on Test runs; the row; green.
- [ ] 2.3 P5, P6 and P10 red on Test cases; the row; green.
- [ ] 2.4 The Defects cells green with no edit; its shots do not differ.

## 3. The run row (R4)

- [ ] 3.1 P11 and P12 red; the chips beside the title; green. The row's header
      comment states the new rule.

## 4. Unassigned runs (R5)

- [ ] 4.1 P13 to P15 red; the lane on `RunListRow`; green. The milestone picker's
      keyboard journey stays green on its row test id.

## 5. The proof

- [ ] 5.1 The re-pins the design names; a search of `web/tests/` for the old forms
      finds none.
- [ ] 5.2 Each pin's mutant seen red.
- [ ] 5.3 The after side at the tip by the same cells; both manifests; the surfaces
      that must not differ compared by sha256.
- [ ] 5.4 The type check once; the focused specs and journeys; the bundle's size per
      entry point beside the base's; `token-lint.sh`, the three law specs,
      `check-vocabulary.sh`, `dev lint` once.
