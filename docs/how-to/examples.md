# Explore the example suites

The `examples/` tree is a gallery of runnable suites and reference
configs — each self-contained, each emitting **Allure result JSONs**
that upload through the same lanes a real CI uses. The suites live in
the demo app tree (`examples/demo/tests/` — they are the demo's test
suites), with the demo app's reference config at
`examples/demo/testorama.toml` and the deploy wiring under
`examples/config/`. Where [the demo
tour](demo.md) walks one suite end-to-end, this page is the map of the
whole gallery and the recipe for trying each runner.

## The gallery

| Asset | Runner / content | One command | Expected counters |
|---|---|---|---|
| `examples/demo/tests/python/` | pytest + allure-pytest — the demo engine | `just demo all` (live) · `just demo tests` | `9p 2f 1b 1s (+1 flaky) / 13` |
| `examples/demo/tests/js/` | node:test + a zero-dependency allure2 reporter | `just examples js` | `9p 2f 1b 1s (+1 flaky) / 13` |
| `examples/demo/tests/c/` | a minimal C99 runner writing result JSONs directly | `just examples c` | `9p 2f 1b 1s (+1 flaky) / 13` |
| `examples/demo/tests/large/` | a deterministic generator: 396 cases, 6 hierarchy levels | `just examples large` | `300p 35f 19b 42s (+12 flaky) / 396` |
| `examples/demo/testorama.toml` | the demo app's fully-commented reference config | `testorama --config examples/demo/testorama.toml doctor` | — |
| `examples/config/` | the deploy wiring examples (separate-UI deployments) | read them | — |

The gallery index with links lives in the repo at `examples/README.md`
(read it on GitHub: burgdev/testorama → examples → README.md).
All suites **fail on purpose** — the deterministic failure palette is
what a real project's report looks like.

## The parity idea

The three runner suites (`python`, `js`, `c`) are format-parity twins:
the same status palette — stable passes, a deterministic fail, a
broken, a skip, a flaky-with-retry, a parameterized matrix with exactly
one failing combo — plus attachments. Upload all three into one
project and the reports are directly comparable; that is the fastest
way to see how Testorama treats every runner equally (the allure2 JSON
is the contract, `internal/ingest/allure2.go` the parser).

```console
$ just demo serve                    # the shared loopback server (:8670)
$ just examples js && just examples c
$ ./.demo/testorama watch --once --api-url http://127.0.0.1:8670 \
    --project examples-js --testrun-ref js-1 \
    --results-dir examples/demo/tests/js/.allure-results
```

`watch --once` uploads one batch of everything present, finishes the
run and exits — the no-server-process lane for any generated results
dir. The js and c recipes print their own upload hints.

## The large suite

`just examples large` is the volume lane: generate 396 cases
(deterministic — same seed, same report, byte for byte), upload via
the watcher, print the report URL. Re-run with a different seed for a
statistically-equal but different suite:

```console
$ just examples large        # seed 42 (default)
$ just examples large 7      # a different suite, same volume
```

What the generated suite exercises, by design:

- **hierarchy** — every case carries `epic > feature > story` AND
  `parentSuite > suite > subSuite` labels plus `package`: both trees
  (Behaviors, Suites) expand level by level in the report, and the
  tree API walks them lazily:
  `curl .../results/tree?group_by=behaviors` → 4 epics × 99 cases →
  expand → 3 features × 33 → expand → stories → leaves.
- **volume** — 396 cases / 408 result files: the results list
  paginates (default page 50), every page carries a keyset cursor
  (`links.next`), uploads batch at 50 files per POST, and the report
  viewer loads the tree under load.
- **statuses, parameters, retries** — a seeded mix (76% passed, 9%
  failed, 5% broken, 10% skipped), a browser axis on every story's
  matrix case, and 12 failing-first attempts that pass on retry
  (`flaky=12` in the counters — retry chains under one `historyId`).
- **determinism** — every id, name, duration and timestamp draws from
  a seeded RNG over a fixed epoch. Verify it yourself:
  `cd examples/demo/tests/large && node generate.mjs && node generate.mjs &&
  find .allure-results -type f | sort | xargs sha256sum | sha256sum`
  — the digest is identical across regenerations.

## The reference config

`examples/demo/testorama.toml` — the demo app's config — carries **every
knob the config schema ships**, commented out and grouped by section,
with the default and the env-var twin named on every line. It is valid
as shipped (all defaults) — copy it, uncomment what you need, and
validate:

```console
$ testorama --config examples/demo/testorama.toml doctor
OK   config file examples/demo/testorama.toml (explicit; env overrides — …)
```

The wiring examples (`examples/config/ui-proxy/`,
`examples/config/ui-split/`) stay in `config/` — they are server
deploy wiring, not the demo. Their docs:
[Serve the web UI separately](static-ui.md).

## Troubleshooting

- **"the suite failed"** — it is supposed to. The failure palette
  (a deterministic fail, a broken, a flaky) is the feature; check the
  counters against the table above.
- **Nothing uploaded** — the upload lanes need the server:
  `just demo serve` first (`--once` exits non-zero when the server is
  unreachable).
- **Counters look doubled after a re-upload** — re-uploading the same
  results dir into the SAME testrun ref accumulates attempts (Allure's
  uncleaned-directory parity, pinned by design); the `examples large`
  recipe mints a fresh ref per invocation.
- **Different flaky outcomes** — seeds: `DEMO_SEED` (python), `JS_SEED`
  (js), the seed argument (large). The C runner has no seed: its ids
  derive from case identities, so it regenerates the same report
  every run.
