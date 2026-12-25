# Proposal: fix-micro-2026-12-25-toast-law-cell

<change type="fix_micro" scope="web/tests, openspec/specs/test-harness">The
cure of a red `main`. One test cell reads the toast store through the
law's helper, and one scenario names it. A13's form: one spec-as-list,
one lane that also implements, one review, one landing. Zero `web/src`,
zero Go, zero migrations, zero justfile, no pixel moves, no UI review
owed (A18: an empty diff under `web/src`).

## Why

`main` is red at `d2d9342c` (the landing of `fix-false-facts`): the `web`
job's unit run fails one cell, the toast store law's ratchet
(`web/tests/toastStoreLaw.spec.ts`, "zero mounted-view specs under
web/tests/ call bare useToastStore()"). The one offender is the cell that
`fix-false-facts`'s fix round added to
`web/tests/dashboardShellRoutes.spec.ts`, "a refused save says so and the
read-only board stays". The rest of that battery is green.

## The cure

The cell reads `toastsOf(w)` (`web/tests/helpers/stableFact.ts`, the
house form) in place of the bare `useToastStore()`, and the file drops the
`useToastStore` import it no longer uses. It asserts what it asserted: the
route stays `dashboards`, the default view still says it is not saved, and
a toast says "Not created".

## The pins and the mutants

- The law spec: red at the base (the one offender named), green with the
  cure.
- The cell and its file: green.
- The mutant: `DashboardsLanding.vue` publishes no toast on a refused save
  (scratch edit, restored); the cell reds reading an empty string.

## The spec

The law is already in the letter, in `test-harness` ("A vitest spec waits
on a fact the component publishes"), not in `design-system`. It needs no
new sentence, so the delta carries that requirement whole and adds one
scenario, "A mounted-view spec reads toasts through the law's helper". The
delta is derived by the lane's rooted assembler.

## The lesson

The lane that landed `fix-false-facts` ran the touched files' specs only,
while CI also runs the law specs, which scan every file. From here the
master's landing check runs every `web/tests/*Law.spec.ts` when `web/`
moved. The `lane-worker` skill's list of law specs for a landing does not
name `toastStoreLaw.spec.ts`; the skill is the owner's to change (not
touched here).

## Not in this change

The cell reads its toast after the file's `settle()` (two flushes around a
fixed sleep), the form this file's other cells use. The requirement asks
for a wait on the published fact (`waitForFact`). The cure keeps the read
as it is; the file's `settle()` form is RETURNED to the master's queue.
