# js/ — the JS example suite (node:test + a zero-dependency allure2 reporter)

Runner #2 of the [example gallery](../../../README.md): the python suite's
status palette in JavaScript, with **zero dependencies** — no vitest,
no allure-js adapter; Node's built-in `node:test` runner plus a custom
reporter (`lib/allure_reporter.mjs`) that writes allure2 result JSONs
directly.

- 13 test items: 3 stable passes, a deterministic fail, a broken, a
  skip, a seeded flaky with a retry chain, and a parameterized
  browser×user matrix with exactly one failing combo (firefox × bob)
  → `9 passed, 2 failed, 1 broken, 1 skipped (+1 flaky) — total 13`,
  14 result files (the flaky test writes one per attempt)
- attachments: text, JSON and CSV; a nested step tree on the cart test
- describe blocks map to `parentSuite`/`suite` labels; helpers add
  `epic`/`feature`/`story`/`severity`/`owner`/tags — the same label
  surface the python suite ships
- deterministic flakes: `JS_SEED` (default 8: strike-then-pass)

## Run it

```sh
just examples js   # from the repo root
# or directly (Node ≥ 23 for --test-isolation=none):
cd examples/demo/tests/js && npm test
```

The suite exits non-zero **on purpose**. Results land in
`.allure-results/` (gitignored). There is no lockfile because there
are no dependencies — `npm test` just runs node.

## How the adapter works

The load-bearing flag is `--test-isolation=none`: tests and the custom
reporter share one process, so `lib/allure.mjs`'s module state carries
each test's metadata (labels, attachments, steps, retry attempts) to
the reporter. Because node:test buffers reporter events (every body
can finish before the reporter sees the first one), metadata is keyed
per test name and scoped with an `AsyncLocalStorage` — nothing depends
on event timing.

- `lib/allure.mjs` — the test-facing API: wrapped `describe`/`test`,
  `epic/feature/story/severity/owner/tag/label`, `parameter`,
  `attach`, `step`, `withRetries`, a seeded RNG, history-id hashing
- `lib/allure_reporter.mjs` — the reporter: suite labels from describe
  ancestry, failed-vs-broken classification (`AssertionError` vs
  anything else), one result file per retry attempt (same `historyId`
  → Testorama chains them and flags flaky when they disagree),
  `${seq}-${uuid}-result.json` naming so upload order stays
  chronological, and `environment.properties` at the end

Upload into the demo server like any suite (see
[the gallery README](../../../README.md)); `just examples js` prints the
upload command hint, and the [examples how-to](../../../../docs/how-to/examples.md)
walks the whole loop.
