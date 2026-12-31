# Proposal: fix-ci-journey-shards-and-cases-budget

The SMALL class (A20): one lane, one record, one review. No route, field,
permission, migration, screen or control.

## Why

`main` is red on `c6014314` (ci run 53016353535), the touch-floors train's
landing. Three causes:

1. `journeys (5/7)`: `The action 'Run journey shard on its own seeded
   server' has timed out after 60 minutes.` The shard held
   `touch-floors.e2e.ts` alone (`Running 1251 tests using 1 worker, shard 5
   of 7`) and reached cell 574. `journeys (6/7)` ran no cell.
2. `journeys (7/7)`: `Test cases: 450.1 KB of script in 51 files, budget
   450 KB`.
3. `journeys (3/7)`: `phone-lists.e2e.ts` P7 `a filter turned off from
   elsewhere is not followed (P7) (30.1s)`, `Test timeout of 30000ms
   exceeded`. The train hides a named token's cross under a finger; the
   cell still taps it.

## What Changes

1. `touch-floors.e2e.ts` runs in parallel mode, so `--shard` deals its
   cells in chunks; the journey matrix is eight; a shard's journey step is
   bounded at 90 minutes.
2. The filter syntax help loads when it is first opened. The budget stays
   450 KB.
3. P7 removes the named filter by its card's Remove, the finger's road.

## Impact

`ci-release` (the journey matrix), `journey-battery` (a file dealt by
cells), `web-ui-shell` (the help loads late). Runner minutes per push to
`main` rise with the cells the train added, not with this change's matrix
(design).
