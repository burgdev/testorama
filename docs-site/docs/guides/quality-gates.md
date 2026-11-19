# Quality gates

What this is for: making the pipeline react to a test run's outcome
with rules you define, instead of someone reading a dashboard. A gate
policy turns a run's finish into a verdict you can act on, and the
ci-feedback plugin posts that verdict back to GitHub or GitLab so a
failing run blocks the merge like a failed check would.

## How a gate works

A **gate policy** is an ordered rule list, one per project, stored on
the server. When a test run finishes (every finish path: CLI finish,
heartbeat timeout, batch auto-finish), the rules evaluate once,
atomically, against the run's frozen counters and metrics. The
outcome is stored on the run, reported everywhere the run appears,
and never re-evaluated by later uploads.

```sh
curl -X PUT "$API/api/v1/projects/acme/gates" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" -d '{
    "rules": [
      {"kind": "newFails", "value": 0},
      {"kind": "duration", "value": 3600000},
      {"kind": "metricMax", "metric": "page.load", "value": 5000},
      {"kind": "metricMaxDeltaPercent", "metric": "page.load", "value": 10}
    ],
    "downgrade": false
  }'
```

Rule kinds compare the finish counters (`newFails`, `knownFails`,
`failed`, `broken`), the run's wall `duration` (ms), or the run's
mean for a metric key (a maximum, or a percent delta against the
previous run).

Two edge rules to know:

- A metric the run did not report counts as **violated**: a gate on
  missing evidence is not satisfied.
- A delta rule without an earlier run is **skipped**.

## Where outcomes surface

On the run payload, the `testrun.finished` event, the CSV export, and
a dedicated `gate.outcome` event you can subscribe to (predicate
`outcome != passed`). By default a violated gate is report-only:
visible everywhere, changes nothing.

## Letting a gate fail the run

`"downgrade": true` lets a violated rule rewrite a passing run's
verdict to `failed` at finish. With that on, gates become
authoritative for CI: a run that passes its tests but violates a rule
reports failure to everything reading the verdict, the ci-feedback
plugin included.

## Post the verdict back to the VCS

The first-party **ci-feedback plugin** closes the block-the-merge
loop: when a run finishes, its verdict posts as a GitHub check run
(one annotation per violated gate rule) or a GitLab commit status.
The plugin reads through a read-only key (a failing post can never
mutate a run) and anchors every post on the run's commit, resolved
from run properties (`git_sha`, `git_repo` / `CI_PROJECT_PATH`) or a
pinned per-project repo. Runs it cannot anchor refuse delivery loudly
instead of posting to the wrong place. Setup follows the email
channel pattern: declare it in `plugins.yaml` with its credential
(one CI token), subscribe it through the notification router. Create
the read-only key with the `testruns:read` scope only. `passed` posts
success, `failed` posts failure, and `unstable` posts neutral by
default (set `unstable` to `success` or `failure`, globally or per
project). Full setup:
[plugin README](https://github.com/burgdev/testorama/blob/main/plugins/examples/ci-feedback/README.md).
