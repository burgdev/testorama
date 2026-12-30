# Tasks

Clone `~/.tmp-ci/testinfra2-impl` at `05ae312c`; logs
`~/.tmp-ci/testinfra2-impl-logs/` (the predecessor's) and `-logs/cont/`
(the continuation's); the lane never commits.

- [x] 1. The split: `touch-floors.e2e.ts` (213 cells), the new
      `touch-floors-settings.e2e.ts` (325) and the new `touchFloors.ts`; the
      listing equal, 538 = 538, title for title (cont/list-base.txt,
      cont/list-after.txt); the two files green on two shards
      (journey-shards/20261230T125703Z-2654763/summary.log); the deal at six
      and seven (cont/shard-after-*.txt, cont/shard6-after-*.txt).
- [x] 2. `readControls` sees a filterable picker; the three pins
      (cont/cells-b-tip.log green; cont/cells-b-m1.log, cont/cells-b-m2.log
      red, restored by sum, cont/cells-b-restored.log green).
- [x] 3. `maskStamp` in the E1 offers recipe (cont/cells-e1-offers.log;
      cont/e1-pairs/manifest.json, four shots; cont/crop-rail-foot-*.png).
- [x] 4. `filterAtRest` in `helpers.ts`, used by `list-keys.e2e.ts` and the
      P9 cell (cont/cells-d.log); the `journey-battery` delta.
- [x] 5. `ci.yaml`'s matrix comment; `actionlint` (cont/actionlint.log).
- [x] 6. The gates: `openspec validate --strict`, vocabulary, typos, the type
      check, `dev lint` (cont/openspec.log, cont/vocabulary.log,
      cont/typos.log, types.log, cont/dev-lint.log).
