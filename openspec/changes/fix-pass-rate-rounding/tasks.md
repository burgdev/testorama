# fix-pass-rate-rounding tasks

One lane, spec and code (A20, the small class). Never commit. The evidence logs
are under `~/.tmp-ci/rounding-small-logs/`.

## The files (ten outside `openspec/`)

`web/src/lib/format.ts`, `web/src/lib/dashboardCharts.ts`,
`web/src/components/TestRunTable.vue`,
`web/src/components/cases/CaseRequirementsTab.vue`, `web/tests/passRate.spec.ts`,
`web/tests/projectOverviewOwnerRound.spec.ts`, `web/tests/spaceLanding.spec.ts`,
`web/tests/journey/false-facts.e2e.ts`, `docs-site/docs/guides/testruns.md`,
`docs-site/docs/guides/dashboards.md`.

## 1. The rule (R1 to R4)

- [x] 1.1 Cells: the helpers, the test runs table (flat and group row), the
      narrow row, the cases sentence, the dashboards' tile and table, the
      projects page, the space page. Red on the base.
      Evidence: `unit-red-base.log` (16 red), `unit-green.log`.
- [x] 1.2 `lib/format`: `passRatePct` rounds down; `ratioPct`, `ratioPctTenth`.
      `TestRunTable`'s group row and the dashboards' pass rate read them.
      Evidence: `unit-green.log`; `mutants.sh`, `mutant-*.log` (seven, all red).
- [x] 1.3 Journey: a run of 996 passed and 4 failed on the projects page and the
      space page, 1440 and 390.
      Evidence: `pair-before.log` (4 red), `pair-after.log` (4 green),
      `pair/MANIFEST.md`.
- [x] 1.4 One sentence each in the test runs guide and the dashboards guide
      (the docs build is not run: the owner's word).
