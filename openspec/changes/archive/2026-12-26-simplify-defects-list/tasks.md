# simplify-defects-list tasks

Rulings (R) and pins (P) live in `design.md`. Each cell is written first and is
red, then the code, then it is green. The zone is the design's table; a need
outside it goes back to the master. Never commit. `dev lint` once, at the end.

## 0. The base

- [x] 0.1 The clone stands on a `main` that holds `simplify-filter-field`. If that has
      not landed, stop and tell the master.
      Evidence: HEAD `f90b0414c` (a merge of `main` `2161427c`, which holds it).
- [x] 0.2 The new cells in `ds-defects-look.e2e.ts`, shots before assertions, with a
      manifest of commit and sha256.
      Evidence: `_work/shots/simplify-defects-list/{before,after}/manifest.jsonl`, 25 shots a side.
- [x] 0.3 The before shots at `49e7000e`; the refused ones also at
      `simplify-filter-field`'s landed commit. The cells are red after them.
      Evidence: at `main` `2161427c`, as the implementer's brief rules (it holds the filter field, so one take covers the refused shots): `journey-before-final.log`, `journey-before-final-p14-390.log`.

## 1. The row (R1)

- [x] 1.1 P1, P2 and P3 red; the kind words in `RegistryRow.vue`; green.
      Evidence: `unit-new-base-red.log`, `journey-before-final.log` red; `unit-new-final.log`, `journey-after-final.log` green.
- [x] 1.2 The row's header comment states the new ruling and why M10 gave way.
      Evidence: `RegistryRow.vue` header.

## 2. The selection (R2, R3)

- [x] 2.1 P7 red; `rowSelectable`, select all and its checked state; green.
      Evidence: `unit-new-base-red.log` red; `unit-new-final.log` green.
- [x] 2.2 P4, P5 and P6 red; the mixed bar; green.
      Evidence: `unit-new-base-red.log`, `journey-before-final.log` red; `unit-new-final.log`, `journey-after-final.log` green.

## 3. The refused filter (R4, R5)

- [x] 3.1 P8, P9, P10 and P11 red.
      Evidence: `unit-new-base-red.log`, `journey-before-final.log`.
- [x] 3.2 The lane's state on `filterError`; the page's reads and the Overview;
      green.
      Evidence: `unit-new-final.log`, `journey-after-final.log`.

## 4. Custom patterns at zero (R6)

- [x] 4.1 P12 and P13 red; the section and the menu item; green. The section's
      focus cells stay green, reached through the menu where they start at zero.
      Evidence: same four logs; re-pins in `defectsCustomPatterns`, `pluginRuleOptIn`, `ds-defects-floors`.

## 5. A defect without failures (R7)

- [x] 5.1 P14 red; the joined section and the timeline's failure; green.
      Evidence: same four logs; `defectsFactsFx` re-pinned.

## 6. Words and re-pins

- [x] 6.1 `DESIGN.md` and the Defects guide.
      Evidence: `DESIGN.md`, `docs-site/docs/guides/defects.md` (docs site not built).
- [x] 6.2 The re-pins the design names; a search of `web/tests/journey/` for the old
      words finds none.
      Evidence: `vitest-final.log`, `vitest-final-rest.log`, `journey-after-3.log`, `journey-after-4-floors.log`.

## 7. The proof

- [x] 7.1 Each pin's mutant seen red.
      Evidence: `mutants-final.log` (33 red), `mutant-journey-A.log`, `mutant-journey-B.log`.
- [x] 7.2 The after shots at the tip by the same cells; both manifests.
      Evidence: `journey-before-final.log`, `journey-after-final.log`.
- [x] 7.3 The focused specs and journeys, `token-lint.sh`, the three law specs,
      `check-vocabulary.sh`, `dev lint` once.
      Evidence: `vitest-final.log`, `vitest-final-rest.log`, `law.log`, `journey-after-3.log`, `journey-after-final.log`, `token-lint.log`, `vocabulary.log`, `land-check.log`, `dev-lint.log`.
