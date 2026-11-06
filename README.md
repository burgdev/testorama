<p align="center">
  <img src="docs/assets/logo.svg" width="96" alt="Testorama logo" />
  <br />
  <strong>Testorama</strong>
</p>

<p align="center">Self-hosted test results — every run, every case, one place.</p>

---

> ⚠️ **Alpha.** Testorama is pre-release software: APIs and configuration
> will still change, and instances should expect to rebuild their data
> between versions. Try it, break it, tell us how.

Testorama collects your test results, makes them searchable and live, and
shows them the way your team already reads them — **Allure**. One small Go
binary: SQLite by default, Postgres and S3 when you grow.

## What you get

**Artifacts and naming** — two families by audience: `testo*` is what
humans type and install (the `testo` alias/symlink, and `testo-client`,
the thin CI artifact with run/watch/upload + login only); `testorama*`
is what you deploy (the full self-host binary and image
`ghcr.io/burgdev/testorama`, the serverless flavor `testorama-srv` +
its image, and the `testorama-ui` split image). The full binary is the
union; `testo-client` and `testorama-srv` are orthogonal thin slices
shedding the server and client halves respectively.

- **Allure, served** — your results render in an embedded Allure viewer,
  per run and per test. No report generation step, nothing to re-run.
- **Live test runs** — watch runs stream in over SSE: results land,
  counters move, broken runs turn red while CI is still running.
- **Query anything** — a filter builder over every field (labels,
  environment, params, timing, verdicts) with RSQL under the hood.
- **Triage that sticks** — flaky detection, retry chains, mute noise,
  group failures into defects and track them to fixed.
- **Trend metrics** — duration, pass rate, any attachment-carried metric
  per case, plotted over time.
- **Links & templates** — `{branch}`, `{env.*}`, any property rendered
  into commit links, tracker issues, dashboards.
- **Built for CI** — `testo run/watch/upload` for every pipeline,
  resumable large-artifact uploads, a zero-dependency curl uploader, and
  ingest straight from a mounted volume.
- **For LLM agents too** — a built-in MCP server (`testo mcp`) that lets
  coding agents read runs, drill into failures, and triage.

## Quick start

```bash
# from source (Go 1.24+)
just build

# start a server — loopback, no auth, free port, prints the URL
./bin/testorama serve

# push your Allure results
./bin/testorama upload --url http://127.0.0.1:PORT --project my-project \
    --testrun-ref "$(git rev-parse --short HEAD)" path/to/allure-results/
```

No results handy? Run the bundled demo suite straight through the
uploader — `testo run` executes the command, watches the results land,
uploads live, and propagates the exit code (needs
[uv](https://docs.astral.sh/uv/); the demo suite fails a few tests on
purpose — that's the palette you want to look at):

```bash
cd examples/python
../../bin/testorama run -a http://127.0.0.1:PORT -p demo \
    -d .allure-results -- uv run pytest
```

Open the printed URL, click through to your project — done. Authentication,
TLS, Postgres, S3 and quotas are one config file away
([configuration](https://burgdev.github.io/testorama/how-to/configuration/)).

## Learn more

- [Documentation](https://burgdev.github.io/testorama/) — quickstart,
  how-tos, reference
- [CLI handbook](https://burgdev.github.io/testorama/how-to/cli/) — run,
  watch, upload, query, triage from the terminal
- [CI uploads](https://burgdev.github.io/testorama/how-to/ci-upload/) —
  curl, CLI, or the [GitHub Action](.github/actions/upload/)

---

**Developing** — build, test, and release mechanics live in
[DEVELOPMENT.md](DEVELOPMENT.md).

AGPL-3.0 core (plugin exception, Apache-2.0 SDK). "Allure" is qameta's
trademark; Testorama is Allure-compatible, not affiliated.
