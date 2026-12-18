<p align="center">
  <img src="assets/brand/logo.svg" width="96" alt="Testorama logo" />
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

**Artifacts and naming** — the monolith and the flavor-binaries: `testorama` is the full
self-host binary AND the image family (`ghcr.io/burgdev/testorama`,
`testorama-srv` serverless, `testorama-ui` split); the thin FLAVOR
binaries share the short prefix as siblings — `testo-client` (CI:
run/watch/upload) and `testo-server` (serverless: serve +
jobs) — orthogonal slices shedding the client and server halves of the
monolith respectively. The `testo` alias rides whatever is installed.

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
# from source (Go 1.27.5+, plus Node 24 + pnpm for the embedded web UI;
# use `just build` instead for the API/CLI binary without the web UI)
just web build

# start a server — loopback, no auth, free port, prints the URL
./bin/testorama serve

# push your Allure results
./bin/testorama upload --api-url http://127.0.0.1:PORT --project my-project \
    --testrun-ref "$(git rev-parse --short HEAD)" \
    --results-dir path/to/allure-results/
```

Or run the published image (linux/amd64 and arm64; the data volume must be
writable by the image's user, hence the one-time `chown`; the entrypoint is
the bare binary, so `serve` is required):

```bash
docker volume create testorama-data
docker run --rm -v testorama-data:/data alpine:3 chown -R 65532:65532 /data
docker run -d --name testorama \
    -p 127.0.0.1:8080:8080 \
    -v testorama-data:/data \
    -e TESTORAMA_DB=sqlite:///data/testorama.db \
    -e TESTORAMA_STORAGE=fs:///data \
    -e TESTORAMA_ADDR=0.0.0.0:8080 \
    -e TESTORAMA_AUTH_INSECURE_BIND=1 \
    ghcr.io/burgdev/testorama:v0.1.0-alpha.2 serve
```

The server listens on the port `TESTORAMA_ADDR` names — `8080` in every
command here and in the docs; `8670` is only the developer demo recipe's
port (`just demo`, `DEMO_PORT`).

**Tag policy:** prereleases (`vX.Y.Z-alpha.N`, `-beta.N`, `-rc.N`) publish
their exact tag only; `:edge` updates from `main` after a
`BUILD:docker`-labeled merge (or a manual `add_edge` workflow run);
`:latest` and `X.Y` are published from the first stable `vX.Y.Z` release.

The [install guide](https://burgdev.github.io/testorama/self-hosting/install/)
covers Postgres, S3, authentication and the reverse proxy.

No results handy? Run the bundled demo suite straight through the
uploader — `testo run` executes the command, watches the results land,
uploads live, and propagates the exit code (needs
[uv](https://docs.astral.sh/uv/); the demo suite fails a few tests on
purpose — that's the palette you want to look at):

```bash
./bin/testorama run -a http://127.0.0.1:PORT -p demo \
    -d examples/demo/tests/python/.allure-results \
    -- uv run --directory examples/demo/tests/python pytest
```

Open the printed URL, click through to your project — done. Authentication,
TLS, Postgres, S3 and quotas are one config file away
([configuration](https://burgdev.github.io/testorama/self-hosting/configuration/)).

## Learn more

- [Documentation](https://burgdev.github.io/testorama/): quick start,
  guides, reference
- [CLI handbook](https://burgdev.github.io/testorama/send-results/cli/) — run,
  watch, upload, query, triage from the terminal
- [CI uploads](https://burgdev.github.io/testorama/send-results/ci/) —
  curl, CLI, or the [GitHub Action](.github/actions/upload/)

---

**Developing** — build, test, and release mechanics live in
[DEVELOPMENT.md](DEVELOPMENT.md).

AGPL-3.0 core (plugin exception). "Allure" is qameta's
trademark; Testorama is Allure-compatible, not affiliated.
