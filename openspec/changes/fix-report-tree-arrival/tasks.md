## 0. Lot 0: the tree opens at the first failure

Evidence: the implementer's handoff and logs in `~/.tmp-ci/loadingstates-lot0-logs/`
(`HANDOFF.md`), the reviewer's logs in `~/.tmp-ci/loadingstates-lot0-rv-logs/`
(SPEC and CODE verdicts: APPROVED).

- [x] 0.1 `TestRunReportView.vue` is free, or the master names the order.
      (Base `main` `cbf89d0c`; one binding, no import touched.)
- [x] 0.2 J1 red at the base with the run's read held (level 1 only), the before shot
      taken inside the condition; U1 green as a guard.
      (`j1-red-base.log`: red 4 of 4, 4 rows for 204; `u1-base.log`; `pair/before`.)
- [x] 0.3 The report always asks for the first failure (R7); J1 green; the mutants.
      (`j1-green-tip.log`: 8 of 8, 204 rows; J1's mutant is the base's source;
      U1's mutant reds it, `u1-mutant.log`.)
- [x] 0.4 `web-performance.e2e.ts`: 60 fresh arrivals on the 600 result run, none short;
      the "rerun once" rule for `the arrival` is named as no longer needed.
      (`arrivals-60.log`: 60 of 60, the lane's and the reviewer's; the rule is no longer needed.)
- [x] 0.5 The pair and the gates (4.2).
      (`pair/before`, `pair/after`; `web-types.log`; `unit.log`: 1213 passed, 2 skipped;
      `journey-gate.log`: 61 of 61; ESLint, token lint, vocabulary, typos, `dev lint`.)
