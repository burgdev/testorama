# Rebuild examples/ into a multi-runner example gallery

## Owner requirements (2026-11-09, verbatim)

- 'Clean up examples, it is a mix of config examples and test runs. Maybe
  add a demo and the python test into this.'
- 'We can also add a testorama.toml file and other test runners, e.g. js,
  maybe C ..'
- 'I also need a large test suite with many hierarchies and hundreds of
  tests..'
- 'This should all be in the demo app / Examples/demo/tests/python'
  (mid-work ruling, 2026-11-09 post-landing: the suites are the demo
  app's test suites — the demo-first restructure below)

## What changes

The examples/ tree becomes a demo-first gallery, cleanly layered:

- `examples/README.md` - the gallery index (one table: runner, what it
  shows, how to run, expected counters)
- `examples/demo/` - THE demo app home: the test suites live under
  `examples/demo/tests/python` (the pytest suite, the demo's engine —
  moved from `examples/python/`), with the sibling suites alongside by
  the same law: `examples/demo/tests/js`, `examples/demo/tests/c`,
  `examples/demo/tests/large` (the gallery runners are the demo's test
  suites; `examples/python/README.md` folds into the demo tree), plus
  `examples/demo/testorama.toml` - the demo app's config (a
  fully-commented reference: every knob the schema ships, grouped by
  section, with the settings surface names + env vars)
- `examples/config/` - the deploy/ wiring examples stay here (they are
  server wiring, not the demo): `ui-proxy/`, `ui-split/`
- `examples/demo/tests/js/` (moved from `examples/js/`) - a Node/vitest
  (or plain node:test) suite emitting Allure results via allure-js: the
  same status palette as python (pass, deterministic fail, broken, skip,
  flaky via retry, a parameterized matrix with exactly one failing
  combo, text+JSON attachments)
- `examples/demo/tests/c/` (moved from `examples/c/`) - a minimal C
  runner (single test .c + Makefile) that emits Allure result JSONs
  directly (no framework dependency - shows the format is
  runner-agnostic; a tiny emit helper header)
- `examples/demo/tests/large/` (moved from `examples/large/`) - a
  generated-by-script large suite: HUNDREDS of tests across MANY
  hierarchy levels (packages/stories/suites/cases via nested
  describe/bdd-style labels), mixed statuses with seeded determinism
  (the same seed = the same report), parameterized axes, retries/flakes,
  and enough volume to exercise pagination, keyset cursors, the tree's
  lazy loading, and the report under load. The generator script lives
  with the suite (deterministic, committed output OR generate-on-run;
  uv/node single command)
- `just example-*` recipes or a single `just examples` dispatcher

## Why

- The owner needs realistic volume for dogfooding the UI (the large
  suite) and runner diversity to prove format agnosticism (js, c)
- The config examples were scattered; one commented toml is the docs
  complement to the schema
- The owner's ruling: the suites are the demo app's test suites —
  `examples/demo/tests/python` — so the demo app home owns them all
  plus its config; only the server deploy wiring stays behind in
  `examples/config/`

## Scope / non-goals

- No server code changes; the demo recipes keep working
- No CI wiring for the new suites (manual + docs first)
- allure-js and the C runner must not add Go deps; everything is
  example-local
