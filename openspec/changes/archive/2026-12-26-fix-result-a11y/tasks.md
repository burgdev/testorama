# fix-result-a11y tasks

One lane, spec and code (A20, the small class). Never commit. The evidence logs
are under `~/.tmp-ci/resulta11y-logs/`.

## The files (ten)

`openspec/changes/fix-result-a11y/proposal.md`,
`openspec/changes/fix-result-a11y/tasks.md`,
`openspec/changes/fix-result-a11y/specs/web-ui-reports/spec.md`,
`web/src/components/analytics/LastRunsStrip.vue`,
`web/src/components/report/ComposedResultDetail.vue`,
`web/src/components/report/ResultDefectsTab.vue`,
`web/src/views/TestRunReportView.vue`, `web/tests/resultViewA11y.spec.ts`,
`web/tests/reportDefectsSheet.spec.ts`,
`web/tests/journey/test-view-results-first.e2e.ts`.

## What a cell pins and what reds it

| Cell | Pins | Mutant that reds it |
|---|---|---|
| C1 | a last-runs cell's name starts with its shown words, parted as the name has them | M1: the name is the title again; M1b: the space before "this run" removed |
| C2 | the count toggle's name starts with "×N" | M2: the sentence alone |
| C3 | status marks are images named by status | M3: the role removed |
| C4 | Confirm outside the row's button, focus order, no toggle | M4: a control back inside the row's button (`mutants.sh`); the review moved Confirm itself back inside, red too |
| C5 | the back verb's name holds its word | M5: the name is the title again |
| C6 | the error head has no focusable descendant (a guard: green on the base) | M6: a button inside the caret |
| C7 | the journey: axe zero serious on the real view | any of M1 to M4 on the built app |

## 1. Names, roles and the one move

- [x] 1.1 Cells C1 to C6, red on the base (C6 is a guard, green there).
      Evidence: `cells-red-base.log` (five red).
- [x] 1.2 `LastRunsStrip`, `ComposedResultDetail`, `ResultDefectsTab`,
      `TestRunReportView`: the cures.
      Evidence: `cells-final.log`; `mutants.sh`, `mutants.log` (seven, all red).
- [x] 1.3 Journey C7: the excuse for the last-runs cells is gone, History,
      Retries, Defects and the external page are scanned.
      Evidence: `journey-axe-base.log` (8 red), `journey-tvr.log` (78 passed,
      1 skipped), `axe-before.log`, `axe-after.log` (126 serious nodes to 0).
- [x] 1.4 The pair: the same database and clock, before and after, 1440 and 390,
      both themes. Every rectangle equal. Of 48 shots 41 are byte-equal to the
      first base capture and 5 more to a second base capture; the last 2 differ
      from both by at most 2 of 255 (64 and 4 pixels).
      Evidence: `pairs.mjs`, `pairs-compare.log`, `pairs-noise.log`.
- [x] 1.5 Gates: touched specs and every `*Law.spec.ts`, the type check, ESLint,
      the token lint, `openspec validate --strict`, typos, vocabulary.
      Evidence: `cells-final.log`, `web-types.log`, `eslint.log`,
      `token-lint.log`, `openspec.log`, `typos.log`.
