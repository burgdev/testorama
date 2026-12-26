# Tasks: add-page-titles

Rulings, pins and mutants are in `design.md`. Each cell is written first
and seen red, then the code. Focused cells run through the devtool;
`dev lint` runs once, at the end. The implementer never commits.

## 0. The landing condition

- [x] 0.1 `fix-umami-auto-track` is on `main` before this change lands.
      The master checks it; the implementation may start earlier.
      Evidence: `fix-umami-auto-track` landed in this train before this
      change (the merge of entry 1 precedes this entry's merge).

## 1. The before side

- [x] 1.1 Write `page-titles.e2e.ts` (J1, J2 and the Preferences leg),
      shots before assertions, and run it on the base build: the before
      shots are saved, the assertions red.
      Evidence: journey-before.log (8/8 red, 12 before shots).
- [x] 1.2 Write the unit and Go cells (U1 to U8, G1) and see them red.
      Evidence: red-u1-u6.log, red-u6-staged.log, red-u7-u8.log, red-g1.log.

## 2. The titles

- [x] 2.1 `lib/pageTitle.ts`: the table and the pure helper (R1, R2, R5,
      R6, R8).
      Evidence: green-units.log, units-final.log.
- [x] 2.2 `stores/pageNames.ts` and `usePageTitle`, called once in
      `App.vue` (R3, R4).
      Evidence: units-final.log.
- [x] 2.3 The seven views publish their names (R4, R7).
      Evidence: units-final.log (U6, seven views).
- [x] 2.4 The Preferences leaf in the trail (R9).
      Evidence: units-final.log (U8).

## 3. The unknown address

- [x] 3.1 `TorResourceState`: `alsoLabel` and `alsoTo`, their rows in
      `web/styleguide/TorResourceState.md`, and the exception in the
      component's doc comment and in `DESIGN.md`, after "with ONE teal
      action.": "One exception: the unknown-address page may show two ways
      out, the projects and the last project." (R11).
      Evidence: units-final.log (U7).
- [x] 3.2 `NotFoundView`: the text and the second link (R10, R11).
      Evidence: units-final.log (U7), journey-titles-polluted.log.
- [x] 3.3 `serveUIShell404`: the page; the build notice's title (R10, R12,
      R13).
      Evidence: green-g1.log, go-server-families.log.

## 4. The docs

- [x] 4.1 `web-navigation.md`: what a tab's title says, in one short
      section.
      Evidence: the "Tab titles" section.

## 5. The checks

- [x] 5.1 The new cells green, with `oneShell`, `shellNavOverhaul`,
      `dashboardCrumb` and the law specs; `scripts/token-lint.sh` green.
      Evidence: units-final.log (305 passed, 2 skipped), land-check.log.
- [x] 5.2 The server's UI, security header and organization URL tests
      green.
      Evidence: go-server-families.log; the whole package timed out at 20m, go-server-package.log.
- [x] 5.3 The journey cells green at 1440 and 390, with `nav`.
      Evidence: journey-all.log (605 passed, 1 failed, 7 skipped), then journey-titles-polluted.log (8/8 after the cell fix).
- [x] 5.4 Every mutant in the design's table red, each restored.
      Evidence: mutant-<name>.log.
- [x] 5.5 The after side of the evidence pair, with both logs naming their
      commits and each shot's sha256.
      Evidence: journey-after.log, _work/shots/add-page-titles/manifest.md.
- [x] 5.6 `dev lint`, the vocabulary gate, the typos count.
      Evidence: lint.log (0 issues), land-check.log (vocabulary, typos).
