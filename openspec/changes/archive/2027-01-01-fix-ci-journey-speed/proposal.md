# Proposal: fix-ci-journey-speed

The SMALL class (A20): one lane, the spec first, one review. No route,
field, permission, migration, screen or control.

## Why

The owner, Jan 1 09:45: "Yes, do the runner optimization". A push to
`main` takes about 50 minutes (51.1 at `5b66828c`, 49.6 at `05fc5e7c`),
bounded by the slowest of eight journey shards; `touch-floors.e2e.ts` is
more than half of the journey cell time, and a server-only push runs it
although it changes nothing the file measures in the web tree.

## What Changes (the master's rulings)

- R1. Sixteen journey shards, the step's bound read again from the
  slowest shard (60 minutes if it is under 40).
- R2. The touch-floors file runs only when the push changes `web/`,
  `scripts/journey*`, the justfile or the workflow itself: the plan job
  publishes `touch_floors`, the journey recipe takes it as an env and
  widens its negative lookahead when false; a `workflow_dispatch` input
  `all_journeys` forces every file. A skipped file is said in the job's
  log (`journeys: touch-floors skipped by the plan (no web change)`).
- R3. Nothing else slows or skips: the law specs, the source readers, the
  Go sweeps and the rest of the battery stay as they are.
- R4. The cost is named in the design.

## Impact

`ci-release` (the journey matrix, the manual run), `journey-battery` (the
run's file set). `ci.yaml`, `justfile`, `DEVELOPMENT.md`,
`scripts/journey-plan.sh` (new), one devtool pin file.
