# Tasks: add-page-titles

Rulings, pins and mutants are in `design.md`. Each cell is written first
and seen red, then the code. Focused cells run through the devtool;
`dev lint` runs once, at the end. The implementer never commits.

## 0. The landing condition

- [ ] 0.1 `fix-umami-auto-track` is on `main` before this change lands.
      The master checks it; the implementation may start earlier.

## 1. The before side

- [ ] 1.1 Write `page-titles.e2e.ts` (J1, J2 and the Preferences leg),
      shots before assertions, and run it on the base build: the before
      shots are saved, the assertions red.
- [ ] 1.2 Write the unit and Go cells (U1 to U8, G1) and see them red.

## 2. The titles

- [ ] 2.1 `lib/pageTitle.ts`: the table and the pure helper (R1, R2, R5,
      R6, R8).
- [ ] 2.2 `stores/pageNames.ts` and `usePageTitle`, called once in
      `App.vue` (R3, R4).
- [ ] 2.3 The seven views publish their names (R4, R7).
- [ ] 2.4 The Preferences leaf in the trail (R9).

## 3. The unknown address

- [ ] 3.1 `TorResourceState`: `alsoLabel` and `alsoTo`, their rows in
      `web/styleguide/TorResourceState.md`, and the exception in the
      component's doc comment and in `DESIGN.md`, after "with ONE teal
      action.": "One exception: the unknown-address page may show two ways
      out, the projects and the last project." (R11).
- [ ] 3.2 `NotFoundView`: the text and the second link (R10, R11).
- [ ] 3.3 `serveUIShell404`: the page; the build notice's title (R10, R12,
      R13).

## 4. The docs

- [ ] 4.1 `web-navigation.md`: what a tab's title says, in one short
      section.

## 5. The checks

- [ ] 5.1 The new cells green, with `oneShell`, `shellNavOverhaul`,
      `dashboardCrumb` and the law specs; `scripts/token-lint.sh` green.
- [ ] 5.2 The server's UI, security header and organization URL tests
      green.
- [ ] 5.3 The journey cells green at 1440 and 390, with `nav`.
- [ ] 5.4 Every mutant in the design's table red, each restored.
- [ ] 5.5 The after side of the evidence pair, with both logs naming their
      commits and each shot's sha256.
- [ ] 5.6 `dev lint`, the vocabulary gate, the typos count.
