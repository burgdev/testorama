# Design

## R1. The step's bound is 25 minutes

One heavy lot's lines need about 12 to 14 minutes (the touch-floors file
is the heaviest): PR #84's leg took 9 minutes without its D1 line, and D1
takes 3 to 5. D1 never finished on that leg, so the sum is an estimate.
25 minutes lets one heavy lot finish with room to spare and still keeps a
hung line from holding a runner for an hour.

Cost: a hung line now holds its runner 25 minutes, not 12. A leg near the
bound takes `ci` past the aim of 15 minutes from the push ("A pull
request's checks are focused"); that sentence stays an aim and does not
change. The bound is still finite: two heavy lots on one leg can reach it.

## R2. A line that runs no cell still fails its leg

A named check that runs nothing is not a check. This is the standing law
(`scripts/journey-shards.sh`: a run with "no cell ran" is RED; pinned by
`TestPRPlanJourneyLeg`). The cure is in `pr-checks.txt`: a line that
matches nothing is a wrong filter, and its author corrects it.
No code changes.

## R3. Nothing else moves

The per-line worlds, the plan's selection and `main`'s battery stay as
they are. The two touch-floors files still owe a title filter:
`touch-floors.e2e.ts` (131 minutes of cells) outlasts the bound, and
`touch-floors-settings.e2e.ts` (13 minutes) fits it but takes `ci` past
its aim.

## Pin

The `ci.yaml` test in `cmd/devtool/pr_plan_test.go` reads the leg step's
`timeout-minutes` and expects 25. The mutant that reds it: the step's
bound back at 12.
