# Design

## R1. The step's bound is 25 minutes

One lot's lines are measured at up to about 11 minutes (the touch-floors
file is the heaviest). 25 minutes lets two heavy lots' lines finish and
still keeps a hung line from holding a runner for an hour.

Cost: a hung line now holds its runner 25 minutes, not 12. A leg near the
bound takes `ci` past the aim of 15 minutes from the push ("A pull
request's checks are focused"); that sentence stays an aim and does not
change. The bound is still finite: three heavy lots on one leg can reach
it.

## R2. A line that runs no cell still fails its leg

A named check that runs nothing is not a check. This is the standing law
(`scripts/journey-shards.sh`: "no files: nothing to run"; pinned by
`TestPRPlanJourneyLeg`). The cure is in `pr-checks.txt`: a line that
matches nothing is a wrong filter, and its author narrows or widens it.
No code changes.

## R3. Nothing else moves

The per-line worlds, the plan's selection and `main`'s battery stay as
they are. Files whose cells outlast the bound (the two touch-floors files)
still owe a title filter.

## Pin

The `ci.yaml` test in `cmd/devtool/pr_plan_test.go` reads the leg step's
`timeout-minutes` and expects 25. The mutant that reds it: the step's
bound back at 12.
