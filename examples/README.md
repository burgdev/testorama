# Testorama examples — the gallery

Runnable example suites and reference configs, self-contained per
subdirectory. The suites double as living documentation and manual-test
fixtures: every one emits **Allure result JSONs** and uploads through
the same lanes a real CI would use.

## The demo app tree

`demo/` is THE demo app: its test suites live under `demo/tests/` (one
per runner — they are format-parity twins), and `demo/testorama.toml`
is its fully-commented reference config. The `just demo *` tour drives
the python suite end-to-end; `just examples <runner>` runs any of them.

## The gallery index

| Runner / asset | What it shows | How to run | Expected counters |
|---|---|---|---|
| [`demo/tests/python/`](demo/tests/python/) — pytest + allure-pytest | the demo engine: every status, attachments of every flavor, metric carriers, staged report styles | `just demo all` (live server + upload) · `just demo tests` (local) | `9 passed, 2 failed, 1 broken, 1 skipped, 1 flaky — total 13` |
| [`demo/tests/js/`](demo/tests/js/) — node:test + a zero-dependency allure2 reporter | the same status palette in JS: describe→suite labels, a parameterized matrix with one failing combo, nested steps, a seeded retry chain | `just examples js` · `cd examples/demo/tests/js && npm test` | `9 passed, 2 failed, 1 broken, 1 skipped, 1 flaky — total 13` |
| [`demo/tests/c/`](demo/tests/c/) — a minimal C99 runner + `allure_emit.h` | the format is runner-agnostic: no framework, no dependency — result JSONs written directly, deterministic ids | `just examples c` · `make -C examples/demo/tests/c` | `9 passed, 2 failed, 1 broken, 1 skipped, 1 flaky — total 13` |
| [`demo/tests/large/`](demo/tests/large/) — a deterministic generator | the volume suite: **396 cases across 6 hierarchy levels**, mixed statuses, parameterized axes, retry chains — pagination, keyset cursors, lazy tree, report under load | `just examples large` (generate + upload + report URL) · `node generate.mjs` (local) | `300 passed, 35 failed, 19 broken, 42 skipped, 12 flaky — total 396` (seed 42) |
| [`demo/testorama.toml`](demo/testorama.toml) — the demo app's config | `testorama.toml` with **every schema knob**, commented, grouped, env twins named | read it · `testorama --config examples/demo/testorama.toml doctor` | — |
| [`config/`](config/) — the deploy wiring | the docker-compose wiring examples (separate-UI deployments, the volume watcher — server wiring, not the demo) | read them · [Serve the web UI separately](../docs/self-hosting/reverse-proxy.md) · [Ingest from a mounted volume](../docs/send-results/volume.md) | — |
| [`compose/zitadel-postgres/`](compose/zitadel-postgres/) — the complete self-hosting stack | Zitadel (external OIDC login) + one shared Postgres + Testorama — `docker compose up --build` on localhost | [the stack README](compose/zitadel-postgres/README.md) | — |
| [`ci/`](ci/) — CI publish recipes | GitHub Actions, GitLab CI and Jenkins recipes that publish results into a server | read them · [Send results from CI](../docs/send-results/ci.md) | — |
| [`plugins/`](plugins/) — example server plugins | six studies of the plugin protocol: hello-world, an ai-verdict emitter, the ci-feedback, defect-automation and email providers (Go), and txt-report (pure Python) — each with its README | [Write a plugin](../docs/developers/write-a-plugin.md) · each README's `cd examples/plugins/<name>` build line | — |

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
  --results-dir examples/demo/tests/js/.allure-results
```

`just examples large` wraps exactly that: generate + upload + report
URL in one command. The full tour (python suite, live SSE, counters,
viewer) is `just demo all` (the runbook lives in
[DEVELOPMENT.md](../DEVELOPMENT.md)); the docs walk-through is
[Quick start](../docs/quick-start.md).

## Notes

- All suites **fail on purpose** — the deterministic failure palette is
  the feature (that is what a real project's report looks like).
- The suites are deterministic: `DEMO_SEED` (python), `JS_SEED`
  (js), the seed argument (large) reseed the flakes; the C runner and
  the large generator derive ids from case identities, so the same
  seed always regenerates the same report.
- Result directories are gitignored: regenerated, never committed.
