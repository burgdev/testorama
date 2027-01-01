# Design: fix-ci-journey-speed

Measure: the two green runs' cell times mapped on `--list --shard=i/N`; at
eight the model returns their wall time within 0.1 min (51.1 and 49.7).

## D1: sixteen shards, 60 minutes (R1)

3490 cells in 101 files. Slowest shard, cell time: 45.0 min at eight, 31.5
at sixteen (a touch-floors chunk; step about 33, under 40): the step is
bounded at 60. The touch floors lie on shards 10 to 16 in 79-cell chunks.
`889<shard>` is no port from shard 10 on: the step sets
`JOURNEY_PORT=$((8890 + SHARD))`.

## D2: what "the push changes" is measured from (R2)

`scripts/journey-plan.sh` diffs the run's commit (`--no-renames`) against
the newest ancestor whose `ci.yaml` push run on `main` ended `success`, not
against the push's `before`: a newer push cancels the run it supersedes
(`07c33d9c`, `b546fb87`), so a web change could otherwise reach a green
`main` with its touch floors never run. Behind a green push the two are the
same commit. It answers `true` on any doubt: no such run in the newest 20,
no token, an API or diff error, an empty diff, a pull request.

## D3: the manual run

`workflow_dispatch` is new to `ci.yaml`. A manual run is a push-like run:
every `github.event_name == 'push'` gate becomes `!= 'pull_request'` (the
full server battery, `journeys`, `e2e-dogfood`, the aggregator's demand),
else it would skip the journeys it was started for. `all_journeys` unset
classifies as a push does; set, it forces every file.

## D4: the cost (R4), minutes

| run | wall | journey jobs | whole run |
|---|---|---|---|
| before, `5b66828c` | 51.1 | 245 | 420 |
| before, `05fc5e7c` | 49.6 | 240 | 432 |
| after, web push (model) | 36 to 46 | 278 | 454 to 470 |
| after, server-only push (model) | 28 to 31 | 147 | 323 to 339 |

- Both runs peaked at exactly 20 concurrent jobs. The run now has 39, so
  jobs queue: a web push costs 36 minutes when the journeys get the slots
  first and 46 when the Go jobs do (`journeys` now waits on `plan`, and the
  order among jobs queued together is GitHub's). With no ceiling: 36 and
  22. Other workflows of the same push share the slots and are not modelled.
- A web push costs 33 to 38 more runner-minutes (eight more setups).
  Server-only: shards 7 and 15 hold no cell and still pay their setup.
- A server-only push can change the data a screen draws; the touch floors
  see that at the next run that includes them.

## Pins (`cmd/devtool/journey_plan_test.go`), each with its mutant

- The plan script over temp repos and a stub API. Mutants: `web/` dropped;
  the ancestor check dropped; `false` with no green run; `--no-renames`
  dropped; the base taken from the push's `before`.
- The recipe, run with a stub `pnpm`: the filter and the said line. Mutant:
  the env ignored.
- `ci.yaml` by source: sixteen, 60, the output, the env, the dispatch
  gates. Mutants: eight shards again; `journeys` gated on `push` again.
