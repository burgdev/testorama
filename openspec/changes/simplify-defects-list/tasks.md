# simplify-defects-list tasks

Rulings (R) and pins (P) live in `design.md`. Each cell is written first and is
red, then the code, then it is green. The zone is the design's table; a need
outside it goes back to the master. Never commit. `dev lint` once, at the end.

## 0. The base

- [ ] 0.1 The clone stands on a `main` that holds `simplify-filter-field`. If that has
      not landed, stop and tell the master.
- [ ] 0.2 The new cells in `ds-defects-look.e2e.ts`, shots before assertions, with a
      manifest of commit and sha256.
- [ ] 0.3 The before shots at `49e7000e`; the refused ones also at
      `simplify-filter-field`'s landed commit. The cells are red after them.

## 1. The row (R1)

- [ ] 1.1 P1, P2 and P3 red; the kind words in `RegistryRow.vue`; green.
- [ ] 1.2 The row's header comment states the new ruling and why M10 gave way.

## 2. The selection (R2, R3)

- [ ] 2.1 P7 red; `rowSelectable`, select all and its checked state; green.
- [ ] 2.2 P4, P5 and P6 red; the mixed bar; green.

## 3. The refused filter (R4, R5)

- [ ] 3.1 P8, P9, P10 and P11 red.
- [ ] 3.2 The lane's state on `filterError`; the page's reads and the Overview;
      green.

## 4. Custom patterns at zero (R6)

- [ ] 4.1 P12 and P13 red; the section and the menu item; green. The section's
      focus cells stay green, reached through the menu where they start at zero.

## 5. A defect without failures (R7)

- [ ] 5.1 P14 red; the joined section and the timeline's failure; green.

## 6. Words and re-pins

- [ ] 6.1 `DESIGN.md` and the Defects guide.
- [ ] 6.2 The re-pins the design names; a search of `web/tests/journey/` for the old
      words finds none.

## 7. The proof

- [ ] 7.1 Each pin's mutant seen red.
- [ ] 7.2 The after shots at the tip by the same cells; both manifests.
- [ ] 7.3 The focused specs and journeys, `token-lint.sh`, the three law specs,
      `check-vocabulary.sh`, `dev lint` once.
