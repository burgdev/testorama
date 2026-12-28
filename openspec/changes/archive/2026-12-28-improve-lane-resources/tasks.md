## 1. The seeded world snapshot

- [x] 1.1 `scripts/journey-world-seed.sh` (`make`, `apply`) and its recipe
- [x] 1.2 Pins: the seeded line, a stale key and an old snapshot refused,
  `make`'s refusals (`cmd/devtool/journey_world_seed_test.go`)
- [x] 1.3 Proof: seed against apply, and `loading-states.e2e.ts` once on a
  fresh world and once on an applied one

## 2. Local shards

- [x] 2.1 `JOURNEY_DIR` in the serve and stop recipes; `TOR_JOURNEY_DIR` in
  the two files that read the world's files (`pluginRules`,
  `awesome-trace-opener`)
- [x] 2.2 `scripts/journey-shards.sh` and its recipe
- [x] 2.3 Pins: N summaries added, a shard's failure fails the whole, the
  memory cap, the refusals (`cmd/devtool/journey_shards_test.go`)
- [x] 2.4 Proof: `touch-floors.e2e.ts` on one, two and three shards

## 3. Docs

- [x] 3.1 `DEVELOPMENT.md`: the two recipes
