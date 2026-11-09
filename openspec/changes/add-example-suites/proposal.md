# Rebuild examples/ into a multi-runner example gallery

## Owner requirements (2026-11-09, verbatim)

- 'Clean up examples, it is a mix of config examples and test runs. Maybe
  add a demo and the python test into this.'
- 'We can also add a testorama.toml file and other test runners, e.g. js,
  maybe C ..'
- 'I also need a large test suite with many hierarchies and hundreds of
  tests..'

## What changes

The examples/ tree becomes the example gallery, cleanly layered:

- `examples/README.md` - the gallery index (one table: runner, what it
  shows, how to run, expected counters)
- `examples/config/testorama.toml` - a fully-commented reference config
  (every knob the schema ships, grouped by section, with the settings
  surface names + env vars); the deploy/ wiring examples move here too
  (they are config, not suites)
- `examples/python/` - the existing demo suite stays (it is the demo's
  engine), README links it as runner #1; the metric fixtures note moves
  out of the top README into its owner
- `examples/js/` - a Node/vitest (or plain node:test) suite emitting
  Allure results via allure-js: the same status palette as python (pass,
  deterministic fail, broken, skip, flaky via retry, a parameterized
  matrix with exactly one failing combo, text+JSON attachments)
- `examples/c/` - a minimal C runner (single test .c + Makefile) that
  emits Allure result JSONs directly (no framework dependency - shows
  the format is runner-agnostic; a tiny emit helper header)
- `examples/large/` - a generated-by-script large suite: HUNDREDS of
  tests across MANY hierarchy levels (packages/stories/suites/cases
  via nested describe/bdd-style labels), mixed statuses with seeded
  determinism (the same seed = the same report), parameterized axes,
  retries/flakes, and enough volume to exercise pagination, keyset
  cursors, the tree's lazy loading, and the report under load. The
  generator script lives with the suite (deterministic, committed
  output OR generate-on-run; uv/node single command)
- `just example-*` recipes or a single `just examples` dispatcher

## Why

- The owner needs realistic volume for dogfooding the UI (the large
  suite) and runner diversity to prove format agnosticism (js, c)
- The config examples were scattered; one commented toml is the docs
  complement to the schema
- The demo keeps its python engine; the gallery makes it discoverable

## Scope / non-goals

- No server code changes; the demo recipes keep working
- No CI wiring for the new suites (manual + docs first)
- allure-js and the C runner must not add Go deps; everything is
  example-local
