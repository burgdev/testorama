# Fix the report's stage headers: one click closes, one click opens

## Why

THE OWNER'S REPORT (2026-12-06, verbatim): "Set up and teardown step in
a test run is not collabsable and open again .."

Read as: the stage sections of a test's report open, and no click ever
closes them again. A reported bug; in the ledger ("THE OWNER: two
reports") a reported bug outranks a consistency design. The ledger's
first name for this change was `fix-report-tree-before-after-collapse`;
the master named it `fix-report-stage-toggle` at the draft.

The diagnosis (read it whole): `_work/briefs/diagnosis-report-setup-teardown-collapse.md`
on the worktree. Its findings, as this change carries them:

- **The surface is ours.** The composed test detail,
  `web/src/components/report/ComposedResultDetail.vue`: the three stage
  section headers (Set up, Test body, Tear down = Allure's before, body,
  after) over `StepRows.vue`. The state is `stepExpansion.ts`'s
  per-result module store plus the component's `setupTouched`,
  `testTouched` and `teardownTouched`. Not the vendored viewer (it
  toggles correctly), not the left results tree (it has no stages).
- **The mechanism is one function.** `stageToggle` derives the
  section's open state from the subtree's TRI-STATE (`return next !==
  'none'`), and `nextStageState` answers `'first'` for a stage with no
  expandable node. A leaf-only stage (`collectExpandable` returns an
  empty list) therefore opens once and never closes; a nested stage
  closes on the fourth click only.
- **Reproduced on the demo** (`examples-huge`, the testrun
  `run_01M8YRG0X4TY4E9GTN1077W9A8`, the result
  `res_01M8YRG6GWTH2QDCQ2P5TTJMNR`): Set up opens on the first click and
  stays open on every later click, Tear down likewise, the Test body is
  the same; at 1440 and at 390.
- **The parity gap.** The vendored awesome report's header is a plain
  boolean (`setIsOpen(!isOpened)`): one click collapses, one reopens.
  Its tri-state is a SEPARATE ghost `IconButton`
  (`test-result-steps-subtree-toggle`, the double chevrons). Ours fused
  the two into one header click; the fusion is the drift.

## What Changes

- **Ruling 1: the header is a boolean toggle.** One click closes the
  section, one click opens it, for every stage (Set up, Tear down, Test
  body) and every stage shape (leaf-only, expandable roots only,
  nested). The four-click case is gone.
- **Ruling 2, THE PARITY FOLD IS IN: the tri-state (first, all, none)
  becomes its own control.** A sibling ghost `IconButton` beside the
  header, rendered for every stage with an expandable node (the guard
  `collectExpandable(steps).length > 0`), as the vendored report wears
  it on the body; it never closes the section. One ruling, recorded with its
  why in the design (the fused control was the drift). Its memory is
  the store's own: per result, in memory, surviving a switch to another
  result and back; no localStorage (ours by ruling, as before).
- **Opening writes nothing.** The header's open no longer resets the
  subtree: an untouched stage opens on the store's default (roots open
  and a failed path open), the same state a stage opened by the
  first-failure rule already shows.
- **Unchanged, by ruling:** Set up and Tear down collapsed by default,
  the Test body open; the first failure opens its stage; the stage
  durations; the shared-fixture toggle and its fade; a selection change
  still resets the three section flags.
- **One unit pin is superseded:** "the stage header cycles the awesome
  tri-state" pinned the fused cycle through the header; the cycle is
  pinned through the ghost instead.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `web-ui-reports`: ONE requirement is ADDED to the capability, the
  stage headers' law (the boolean toggle for every stage shape, the
  sibling tri-state control, the store's persistence). Note for the
  archive: `2026-11-22-fix-report-steps` added "Result stages collapse
  with durations and shared-fixture marking" to this capability and
  that delta never reached `openspec/specs/web-ui-reports/spec.md`; it
  stays the record for the defaults, the durations and the fade, and
  this change's requirement sits beside it, self-contained.

## Impact

- `web/src/components/report/ComposedResultDetail.vue`: the header's
  handler, the sibling ghost and its skin, the Test body's header row
  wrapper. Sole owner: this lane.
- `web/src/components/report/stepExpansion.ts`: its functions keep
  their callers (the ghost calls `nextStageState` and `applyStage`);
  its head comment is corrected. No behaviour change.
- `web/tests/composedResultDetail.spec.ts`: the pins; the superseded
  pin re-homed.
- `openspec/changes/fix-report-stage-toggle/` and its
  `specs/web-ui-reports/spec.md`; the ledger line at the landing.
- Not touched: `ui/**` (the registry already carries
  `chevron-up-double` and `chevron-down-double`), `StepRows.vue`, the
  vendored viewer, the results tree, the API, the schema, the server.
- Order: lands AFTER `fix-web-followups`, which edits two unrelated
  style rules in the same two files (`.tag-chip.more-chip`,
  `.shared-note`); A14's cap and the ledger's order say so.
- Review tiers: spec opus (two rounds at most, A5); code sonnet, by
  mutation (A9); UI opus on the pairs, both themes, 1440 and 390 (A10,
  in parallel with the code review).
