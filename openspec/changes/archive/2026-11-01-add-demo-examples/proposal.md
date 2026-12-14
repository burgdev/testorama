# Demo examples: uv+pytest suite — five minutes from clone to live dashboard

## Why

Five minutes from `git clone` to a live dashboard with real data. The demo doubles as a
manual-test fixture generator (flaky tests, retries, attachments, parameterization) and is
the docs quickstart made executable. Python + pytest + allure-pytest + uv is the most common
Allure stack.

## What Changes

`examples/python/` — a uv-managed pytest suite exercising the full status palette: stable
passes, deterministic failure (assertion), broken (unexpected exception), skipped,
**flaky with retries** (pytest-rerunfailures), **parameterized** (browser × user matrix),
**attachments** (text log, JSON, CSV, tiny stdlib-generated PNG "screenshot"), labels
(severity/epic/story), and `environment.properties` via session fixture. `just demo-*`
targets orchestrate: serve (background), agent (background, live upload), pytest, finish,
counter check. Docs page `docs/how-to/demo.md`. v1 runs env-based; switches to
`testorama.toml` when add-config-file lands (task 4).

## Capabilities

### New Capabilities
- `demo`: runnable example suite + just orchestration
