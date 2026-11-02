# Testorama

Self-hosted, Allure-native test results platform. Aggregate every run from any CI,
query anything across runs, watch test runs live, and read Allure reports inline,
all from one small Go binary with SQLite and a data directory.

Built for teams whose test results currently die inside per-job report artifacts:
Testorama keeps the results, the history, and the workflow around them (triage,
mutes, issue links) on infrastructure you own.

## Start here

<div class="grid cards" markdown>

-   **[Quickstart](tutorials/quickstart.md)**

    Build the server, upload an Allure results bundle, and see your first test run
    with live counters. Ten minutes, one binary.

-   **[Self-host guide](tutorials/self-host.md)**

    One container, one volume. Backups, upgrades, and what lives where on disk.

- **[Run the demo suite](how-to/demo.md)**

    One command — `just demo all` — takes you from clean clone to a
    finished, queryable test run using the bundled pytest example suite.

</div>

## What you can do

* **Ingest anything** — the Allure results format (v2 and v3 share it) plus JUnit,
  from any CI: a curl-and-zip script, a static agent binary, or a shared volume.
* **Ask anything** — filter test runs by branch, environment, device, or any custom
  property with RSQL queries; group, facet, and export to CSV.
* **Watch live** — test runs stream results over SSE while tests run; finish
  detection tolerates dying agents.
* **Read reports inline** — Allure 3's viewer embedded per test run, fed by
  synthesized data including cross-branch history. No report build step anywhere.
* **Triage that sticks** — fingerprint matching stops re-triage of known
  failures; mutes carry a reason and an expiry; defects verify themselves when
  tests go green.
* **Own your data** — raw results immutable in S3 or local storage, the database
  a rebuildable index, configuration in git.

## Go deeper

[How-to guides](how-to/index.md) cover upload lanes, test run references,
idempotency semantics, and server configuration. The
[reference](reference/index.md) section documents the HTTP API and result
formats, and [explanation](explanation/architecture.md) covers the storage
model, the decision log, and the full spec suite.

!!! note "Status"
    Pre-1.0, under active development. Shipped so far: ingest data plane,
    query API, live SSE, API versioning, auth keys, and the case layer.
    Track progress in the [OpenSpec changes](https://github.com/burgdev/testorama/tree/main/openspec/changes).
