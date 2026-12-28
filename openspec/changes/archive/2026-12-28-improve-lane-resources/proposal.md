# A seeded journey world to copy, and journey files on local shards

A change to the journey harness. Zero product Go, zero `web/src`, zero
migrations. No pixel and no interaction moves, so no UI review is owed
(A18). No design is owed.

## Why

THE OWNER's words of 2026-12-28, verbatim:

> One more improvements, do smaller fixes and maybe even features in a
> combined lane. I would expect a bugfixe to take max 1h, new feature 1 to
> 4h max ..

> Yes, do your improvements. Depending what changed we dont need to run
> every test .. e.g. no web change ..

Every lane that runs journey cells seeds its own world, and a long journey
file runs on one worker.

## What Changes

- `scripts/journey-world-seed.sh` (`just journey-world-seed make|apply`):
  one seeded world, kept and copied into clones, keyed by the inputs it was
  made from.
- `scripts/journey-shards.sh` (`just journey-shards <N> <files...>`): the
  files on N servers and N worlds, one summary.
- `justfile`: `_journey-serve` and `_journey-stop` read `JOURNEY_DIR`
  (default `.journey`), so each shard serves its own world.
  `journey-clean` stops the servers a killed shard run left, and refuses
  while a shard run is going.
- `web/tests/journey/pluginRules.e2e.ts` and `awesome-trace-opener.e2e.ts`,
  the two files that read the world's files: they read `TOR_JOURNEY_DIR`,
  for the same reason.
- Pins in `cmd/devtool`; the two recipes documented in `DEVELOPMENT.md`.
- The `lane-worker` skill: when a lane may shard (the master's ruling).

## The two numbers, before and after

Read on the shared box on 2026-12-28 (20 cores, 31 GB, other lanes
running).

The world, per clone:

| | seconds |
| --- | --- |
| fresh serve and seed, the clone's first build | 51 |
| fresh serve and seed, Go cache warm | 12.8 |
| `make` (once) | 12.7 |
| `apply` | 0.16 |
| serve of an applied world (the seeds find every run present) | 9.0 |

The default seed is not the 10 to 20 minutes this change was opened on:
the long seed on record is the scale family's (`just scale`, about 45
minutes), which the snapshot does not hold. A snapshot saves about 4
seconds a clone with a warm cache. What it gives the shards is N equal
worlds with no N seeds side by side.

`loading-states.e2e.ts`: 156 passed on a fresh world (3.9 min), 156 passed
on an applied one (4.1 min). An earlier fresh run had one red (155 passed):
a `boundingBox()` of null in `placeOf`, a race in the cell.

`touch-floors.e2e.ts`, 134 cells:

| shards | cells | with serving | against one shard | counts |
| --- | --- | --- | --- | --- |
| 1 | 814 s | 826 s | 100% | 134 passed |
| 2 | 531 s | 550 s | 67% | 134 passed |
| 3 | 395 s | 423 s | 51% | 134 passed |
| 4 | 340 s | 379 s | 46% | 134 passed |

The target was under half. Three shards meet it in the cells (49%) and miss
it with serving; four meet it. Playwright cuts contiguous slices by cell
count, and one cell (`D1`, the mouse at 1440) takes 144 s, so the last
shard is the long one.

## Impact

- A snapshot is only as current as its key: a change to what ingest or
  triage stores is not seen by it, and such a lane seeds itself.
- A file split by cells is not proven independent for every file: a cell
  that relies on an earlier cell of its file can red at a cut.
- The shards build the server once per shard from the Go cache, and leave
  their worlds under `.journey/shards/` until `just journey-clean`.
