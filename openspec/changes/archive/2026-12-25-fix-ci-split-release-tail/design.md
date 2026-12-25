# Design: fix-ci-split-release-tail

## 1. Cancellation

`ci.yaml`'s top-level `concurrency` keeps its group (workflow, event,
ref) and sets `cancel-in-progress: true`. The group carries the event
and the ref, so a push to `main` cancels only an earlier push run of
`main`, and a pull request only its own. Release tags run in
`release.yml`, whose `cancel-in-progress: false` is untouched.

- A ledger-only push (`openspec/FOLLOWUPS.md` alone) starts no run
  (`on.push.paths-ignore`), so it cancels none. EVERY OTHER push does:
  an archive or a brief pushed by itself after a landing cancels that
  landing's battery. The newer run tests a tree that holds the
  landing, but the landing's own commit stays unproven. Push such
  commits with the landing, or after its green.
- The guard is a rule the master and the release flow follow, not a
  check in code: the demo and a cut read the EXACT commit's green run
  (a commit that differs from a green one in `openspec/FOLLOWUPS.md`
  alone starts no run and is read by that run); after three landings
  without a completed green battery on `main`, the next push waits for
  one, except the cure of a red battery, which waiting cannot turn
  green.
- The `ci` job keeps `if: always()`, so on a cancelled run it reads
  `cancelled` legs and fails: a superseded commit shows no green `ci`,
  which is the truth. `!cancelled()` would skip the job instead, and
  GitHub reads a skipped required check as passed.

## 2. The split

`release-e2e` ran `just _ci-release-tail` and then `just
journey-viewer-cookie` on one runner. Where each leg runs now:

| Leg of the old job | Runs in |
|---|---|
| `_web-build` | `just web build` in each of the two new jobs |
| `just e2e` | `e2e-dogfood` |
| `just journey` | `journeys`, four shards |
| `just journey-clean` | nowhere: the runner is discarded |
| `just dogfood-loop`, `dogfood-clean` | `e2e-dogfood` |
| `_web-test` | `web` (`just web test` is `_web-test`) |
| `_docs-build` | `ci-checks` (`_ci-checks` depends on it) |
| `check-skill-links.sh` | `ci-checks` (`_ci-checks` runs it) |
| `just journey-viewer-cookie` | `e2e-dogfood` |

No gate is dropped. `web` runs under `plan`'s `run=true`, which
`scripts/ci-fast-path.sh` answers for every event but a pull request's
`synchronize`, so it runs on every push to `main`; `ci-checks` has no
condition. Both run the recipes the tail ran, with the same Node heap
and vitest worker settings for `web`.

`journeys` has no `needs`, like the job it replaces, and
`fail-fast: false`, so one red shard does not hide the others.

## 3. The journey shards

`journey` takes `*args` and passes them to playwright after its own
file filter, so CI's shard and the local gate are ONE command with one
filter (`scale.e2e.ts` stays out, `journey-battery`'s scale law). A
bare `playwright test --shard` in the workflow would have to repeat
that filter and could drift from it.

The config is `workers: 1`, `fullyParallel: false`: playwright deals
whole files, in path order, balancing by cell COUNT, not by time. The
four shards partition the serial gate's cells exactly (checked from
`--list`). The matrix index and `strategy.job-total` build the
argument, so the list and the denominator cannot drift.

Each shard is its own runner with its own `.journey/` server and seed;
`JOURNEY_PORT` is `889N`, so no two shards name one port. The standing
scenario "Each journey file runs alone" (`journey-battery`) is why a
file may land in any shard; what is new is which files SHARE a server,
and section 6 records the lane's proof of that.

## 4. The gate

`ci`'s `needs` names every other job. Its script reads `web-security`
in the two loops that read `web` (required on a push and a full pull
request; skipped is lawful on the fast path), and reads `journeys` and
`e2e-dogfood` on a push. A matrix job's `result` is `success` only
when every shard succeeded. `web-security` was green on each of the 14
completed `main` runs read before this change, so requiring it reds
nothing today.

## 5. Acceptance

No committed test pins these (a config micro); the lane's proofs are
scripts in its log directory, and the reviewer reads the workflow.

- The `ci` job's own script, cut from the file, answers red for every
  required leg at `failure`, `cancelled` or an unlawful `skipped`, in
  the three worlds (push, full pull request, fast path). Mutants that
  red that proof: `web-security` out of `needs`; out of either loop;
  `journeys` out of the push loop. The base file reds it on
  `web-security`.
- The four shards' cell lists are disjoint and their union is the
  serial gate's list.
- `actionlint` answers 0 on each touched workflow.
- The live proof is the first push to `main`: actionlint and a local
  run do not execute GitHub's matrix or its cancellation.

## 6. The lane's shard runs

Each shard ran by the command CI runs (`just journey --shard=N/4`) on
a fresh server and seed, one at a time, on a 20-core box shared with
other lanes (1-minute load 13 to 36). The green run of each:

| Shard | Files | Cells | Passed | Skipped | Run | Load at its end |
|---|---|---|---|---|---|---|
| 1/4 | 25 | 146 | 146 | 0 | 722 s | 26 |
| 2/4 | 12 | 172 | 168 | 4 | 594 s | 16 |
| 3/4 | 14 | 118 | 118 | 0 | 1412 s | 34 |
| 4/4 | 23 | 143 | 140 | 3 | 898 s | 36 |

The skips are the serial gate's own: four screenshot-pair cells that
run only with `GPL_PAIRS_DIR` set, and the three viewer-cookie cells.

NOT every first run was green. Shard 3 passed at once; shards 1, 2 and
4 each had reds, and passed on one rerun with no file changed:

| Shard | First run's red | What it read |
|---|---|---|
| 1 | `awesome-trace-opener`, the house laws | an exit timed at 130 ms, bound 115 |
| 2 | `entityIdPrefixOnFill` (e), dark 1440 | no dominant colour in the pixel crop |
| 2 | `error-copy-by-kind`, defects, 1440 | 21 assets `net::ERR_NETWORK_CHANGED` |
| 2 | `error-copy-by-kind`, defects, 390 | a 500 from `triage/queue?limit=1&state=dismissed` |
| 4 | `popover-engine` J2 at 1440 | `clock.pauseAt`: cannot fast-forward to the past |
| 4 | `report-attachments-sheet` pin 6 | one asset `net::ERR_NETWORK_CHANGED` |
| 4 | `run-switcher-popover-390`, light long | the exit fade was not sampled |

The rerun put each shard in a private network namespace (loopback
only), because the box's container churn changes its interfaces; CI's
command is otherwise the same. The reds read as the box's: timing
samples, a clock overtaken and dropped loads. The 500 is the cell's
own staged answer, not a server fault: the `defects` leg stages it on
every `/triage/queue` request, and the page's last request, answered
after that leg's `retire`, is counted by the next leg (the review
reproduced the message by holding that one request). A test race,
queued.

No file had to be kept out of the shards: none showed a dependence on
another file's state. Shard 3 is the long one:
`house-picker-models-2.e2e.ts` (its cells summed to 789 s here, about
7 minutes in the measured CI run) and
`milestone-picker-keyboard-model.e2e.ts` (276 s) sit in it. The times
above are not CI's: the load differed from run to run.

## 7. Risks

- One green local run per shard does not prove a shard free of
  order-dependent or timing flakes. A red that appears only in CI's
  dealing is reproduced by `just journey --shard=N/4`.
- A new journey file moves the deal: files change shards, and so their
  neighbours on a server.
- Runner minutes: five set-ups where the tail had one.
- The dealing is by count, so the shards' times differ; the longest
  one, or the longest race leg, sets the battery's length.
