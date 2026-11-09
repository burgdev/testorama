# Testorama examples — the gallery

Runnable example suites and reference configs, self-contained per
subdirectory. The suites double as living documentation and manual-test
fixtures: every one emits **Allure result JSONs** and uploads through
the same lanes a real CI would use.

## The gallery index

| Runner / asset | What it shows | How to run | Expected counters |
|---|---|---|---|
| [`python/`](python/) — pytest + allure-pytest | the demo engine: every status, attachments of every flavor, metric carriers, staged report styles | `just demo all` (live server + upload) · `just demo tests` (local) | `9 passed, 2 failed, 1 broken, 1 skipped, 1 flaky — total 13` |
| [`js/`](js/) — node:test + a zero-dependency allure2 reporter | the same status palette in JS: describe→suite labels, a parameterized matrix with one failing combo, nested steps, a seeded retry chain | `just examples js` · `cd examples/js && npm test` | `9 passed, 2 failed, 1 broken, 1 skipped, 1 flaky — total 13` |
| [`c/`](c/) — a minimal C99 runner + `allure_emit.h` | the format is runner-agnostic: no framework, no dependency — result JSONs written directly, deterministic ids | `just examples c` · `make -C examples/c` | `9 passed, 2 failed, 1 broken, 1 skipped, 1 flaky — total 13` |
| [`large/`](large/) — a deterministic generator | the volume suite: **396 cases across 6 hierarchy levels**, mixed statuses, parameterized axes, retry chains — pagination, keyset cursors, lazy tree, report under load | `just examples large` (generate + upload + report URL) · `node generate.mjs` (local) | `300 passed, 35 failed, 19 broken, 42 skipped, 12 flaky — total 396` (seed 42) |
| [`config/`](config/) — the reference config + wiring | `testorama.toml` with **every schema knob**, commented, grouped, env twins named; the docker-compose wiring examples | read it · `testorama --config examples/config/testorama.toml doctor` | — |
| [`plugins/`](plugins/) — example server plugins | hello-world and an ai-verdict emitter (the plugin protocol) | see [docs/how-to/write-a-plugin](../docs/how-to/write-a-plugin.md) | — |

The three runner suites are **format-parity twins**: same status
palette (stable passes, a deterministic fail, a broken, a skip, a
flaky-with-retry, a parameterized matrix with exactly one failing
combo), so one Testorama project shows comparable reports across
runners.

## Upload any suite into a live server

Every suite writes an `allure-results`-shaped directory; the demo
server recipe (`just demo serve`) starts an auth-free loopback server
on :8670, and the watcher uploads any of them:

```sh
just demo serve
./.demo/testorama watch --once --api-url http://127.0.0.1:8670 \
  --project examples-js --testrun-ref js-demo-1 \
  --results-dir examples/js/.allure-results
```

`just examples large` wraps exactly that: generate + upload + report
URL in one command. The full tour (python suite, live SSE, counters,
viewer) is `just demo all` — [the demo how-to](../docs/how-to/demo.md);
the gallery how-to is [here](../docs/how-to/examples.md).

## Notes

- All suites **fail on purpose** — the deterministic failure palette is
  the feature (that is what a real project's report looks like).
- The suites are deterministic: `DEMO_SEED` (python), `JS_SEED`
  (js), the seed argument (large) reseed the flakes; the C runner and
  the large generator derive ids from case identities, so the same
  seed always regenerates the same report.
- Result directories are gitignored: regenerated, never committed.
