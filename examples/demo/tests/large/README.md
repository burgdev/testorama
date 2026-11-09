# large/ — the large example suite (a deterministic generator)

The volume suite of the [example gallery](../../../README.md): **hundreds of
tests across many hierarchy levels**, generated — same seed, same
report, byte for byte.

```
$ node generate.mjs
large-suite: seed=42 cases=396 files=408
  statuses: passed=300 failed=35 broken=19 skipped=42 flaky=12
  hierarchy levels (12): epic(4) · feature(3) · story(12) · parentSuite(4) · suite(12) · subSuite(9) · package(36) · …
```

## What it exercises

- **hierarchy**: every case carries six grouping levels —
  `epic > feature > story` (the Behaviors tree) and
  `parentSuite > suite > subSuite` (the Suites tree) plus `package` —
  so both trees, their lazy level-by-level expansion and the grouped
  charts get real depth to walk
- **volume**: 396 cases / 408 result files — the results list
  paginates (default page 50 → 9 pages, keyset cursor on every page),
  upload batches cap at 50 files, the tree and report load under load
- **statuses**: seeded mix (~76% passed / 9% failed / 5% broken / 10%
  skipped)
- **parameterized axes**: every story carries a matrix case with a
  browser axis (parameters feed the history id — distinct cases)
- **retries/flakes**: ~12 failing-first attempts that pass on retry —
  retry chains with one `historyId`, `flaky=12` in the counters
- **attachments**: failed/broken cases carry a text log, every 7th
  case a JSON payload — real bytes for the report viewer

## Determinism

Every choice (statuses, names, durations, ids, timestamps) draws from
a seeded mulberry32 stream; timestamps derive from a fixed epoch, not
the clock. Regenerate with the same seed and you get byte-identical
files (verifiable: `find .allure-results -type f | sort | xargs
sha256sum | sha256sum`). Change the seed (`--seed 7`) for a
statistically-equal but different suite.

## Run it

```sh
just examples large   # generate + upload via the watcher + report URL
# or locally:
node generate.mjs [--seed 42] [--out .allure-results]
```

Prereq: Node ≥ 18 (zero dependencies). Upload manually with the
watcher (`testorama watch --once …`) — see
[the gallery README](../../../README.md) and the
[examples how-to](../../../../docs/how-to/examples.md).

## Files

- `generate.mjs` — the generator (the whole suite); the header comment
  documents the shape contract it emits
- `.allure-results/` — output, gitignored, regenerated per run
