# simplify-testcase-page tasks

Rulings (R) and pins (P) live in `design.md`. Each cell is written first and is
red, then the code, then it is green. The zone is the design's table; a file outside
it goes back to the master. Never commit. `dev lint` once, at the end.

The logs named below are the lane's, under `$HOME/.tmp-ci/testcasepage-impl-logs/`.

## 0. The base

- [x] 0.1 The clone stands on the `main` of the day. `git diff` from `4dda5125` over
      the five product files is read; a move in them is reported first.
      Evidence: Read: no difference from `4dda5125` over the five files; nothing to report.
- [x] 0.2 `testcase-page.e2e.ts`: its own project and cases (14 runs with two
      retried, 3 runs, 1 failing run, a case whose run is removed), the shots before
      the assertions, a manifest of commit and sha256.
      Evidence: `web/tests/journey/testcase-page.e2e.ts`.
- [x] 0.3 The before shots at the base; the cells are red after them.
      Evidence: `pair-before.log` (every cell red at the base; 24 shots).

## 1. One history, one count (R1, R2, R3, R6)

- [x] 1.1 P5 and P6 red; the grouping in `lib/lastRuns`, shared with the strip; the
      rows and the toggle; green.
      Evidence: `unit-red-at-base.log`, `unit-green-1.log`, `unit-green-2.log`.
- [x] 1.2 P3 and P4 red; the one count, the header's fact gone, the line; green.
      Evidence: Same three logs.
- [x] 1.3 P1, P2 and P11 red; the section, the dot card and its styles gone, and with
      them the three `.run-dot` entries of `intentTokenMigration.spec.ts`; the
      empty state; green.
      Evidence: Same three logs; `journey-base-try1.log` for P1.
- [x] 1.4 P16 green on the opened attempts.
      Evidence: Same three logs.

## 2. The strip (R4)

- [x] 2.1 P7 and P8 red; the host's condition and the prop; green.
      Evidence: Same three logs.
- [x] 2.2 P9 red in both hosts; the labels; green. The old day and time pins of
      `lastRunsStrip.spec.ts` are re-pinned; `resultViewA11y.spec.ts` stays green
      unchanged.
      Evidence: `journey-base-try1.log` (red), `journeys.log` (green), `focused-specs.log`.

## 3. The defect line (R5)

- [x] 3.1 P10 red; the words; green. `caseDefectLinks.spec.ts` and
      `defectsCustomPatterns.spec.ts` re-pinned.
      Evidence: The three unit logs.

## 4. The name first (R7)

- [x] 4.1 P12 and P13 red; the reads and the title's fallbacks; green.
      `pageTitle.spec.ts` and `caseCollab.spec.ts` stay green unchanged.
      Evidence: `journey-base-try1.log` and `unit-red-at-base.log` (red), `focused-specs.log` (green).

## 5. Hands and names (R8, R9)

- [x] 5.1 P14 red; the row, the hit areas, the text face; green.
      Evidence: `journey-base-red-p12-p14.log` (red), `journeys.log` (green).
- [x] 5.2 P15 red; the file input; green.
      Evidence: `journey-base-try1.log` (red), `journeys.log` (green).

## 6. Words

- [x] 6.1 `docs-site/docs/guides/testcases.md`, "History": one row per run, the
      attempts in place, no chips. The docs site is not built (the owner's word).
      `web/styleguide/TorSection.md`: "case detail: Description, Runs".
      Evidence: Both written.
- [x] 6.2 A search of `web/tests/journey/` for "Runs over time", "Attach another
      defect", "superseded" and the old empty words finds none that is stale.
      Evidence: Searched: no stale cell.

## 7. The proof

- [x] 7.1 Each pin's mutant seen red.
      Evidence: `mutants-unit.txt`, `mutants-journey.txt`, `mutants-journey-p12.txt`; one log per mutant under `mutants/`.
- [x] 7.2 The after shots at the tip by the same cells; both manifests.
      Evidence: `pair-after.log`; `_work/shots/simplify-testcase-page/{before,after}/manifest.json` (untracked).
- [x] 7.3 The focused specs, `intentTokenMigration.spec.ts` and `backContract.spec.ts`
      among them; the journeys `history`, `testcase-page`, `test-view-results-first`,
      `attach-picker-popover-390`, `audit-phone-panels`, `web-performance`; the
      bundle's sizes before and after for the handoff.
      Evidence: `focused-specs.log` (33 files), `journeys.log` (the six files), `base/bundle-sizes.txt` and `bundle-sizes-tip.txt`.
- [x] 7.4 `dev web types`, `token-lint.sh`, the three law specs,
      `check-vocabulary.sh`, `dev lint` once.
      Evidence: `types-2.log`, `land-check.log` (token lint, the law specs, the vocabulary), `dev-lint.log`.
