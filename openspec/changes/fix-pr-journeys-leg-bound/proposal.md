# fix-pr-journeys-leg-bound

## Why

A pull request's journey leg (`ci.yaml`, job `pr-journeys`, the step "Run
the leg's journeys on their own seeded server") is bounded at 12 minutes.
`scripts/pr-plan.sh --journeys-run` runs the leg's lines one after another,
each filtered line on its own freshly seeded world (60 to 85 seconds of
seeding for the leg's first line, 9 to 14 for each one after it).

On PR #84 (`fix-touch-rest` lot 3) the leg's first three lines took 6.5
minutes (the J1 J2 line over seven views), 20 seconds and 7 seconds, and
the D1 line was still running when the 12 minutes ended: the leg timed out
with every finished line green. Two runs ended so. A later run, with a D1
line that matched no cell, failed closed.

The design of `add-pr-workflow` aimed at 15 minutes for a pull request's
checks. The lines of one touch-floors lot exceed a 12-minute step.

## What changes

- The step's bound is 25 minutes.
- The standing rule that a named line which runs no cell fails its leg is
  written with its cure: the filter in `pr-checks.txt` is wrong, and the
  author corrects it.

## Impact

- `.github/workflows/ci.yaml` (the step's `timeout-minutes`).
- `cmd/devtool/pr_plan_test.go` (the pin that reads the bound).
- Spec: `pull-request-flow`, "A pull request runs its own journeys". The
  bound is stated there; `ci-release` does not state it and takes no delta.
- Unchanged: the per-line worlds, the plan's selection, `main`'s battery.
