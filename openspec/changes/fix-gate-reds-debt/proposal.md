# Fix: two pre-existing-at-HEAD gate reds (debt lane 2026-11-10)

## Why

Two suites were red on the committed tree before any lane touched them,
eroding the "gates prove things" law:

1. `web/tests/treeOrder.spec.ts` failed AT COLLECTION: the fixture dir
   `examples/python/.allure-results` died when the examples gallery
   relocated python to `examples/demo/tests/python`. Every full-suite
   run carried a file-level red that was nobody's regression.
2. `web/tests/journey/nav.e2e.ts` expected the Settings rail link to be
   exactly `/settings$`, but the virtual-projects work (878ca4a) wires
   the link as `/settings?project=<id>` - the journey red at HEAD.

## What changes

- treeOrder: FIXTURE_DIR repointed to the relocated gallery path (the
  `just examples python` generator output); a graceful-skip guard
  (existsSync + guarded load + describe.skip when absent) so a missing
  gitignored fixture SKIPS with its remedy in the suite title, never
  fails at collection. Fixture-independent suites always run.
- nav.e2e: the regex accepts the query (`/\/settings(?:\?|$)/`); root
  cause documented at the line (App.vue navTarget, project-wired).

## Verification

- fixture present: 9/9; fixture removed: 3 passed | 6 skipped, zero
  collection errors; full journey 25 passed (1.4m).
