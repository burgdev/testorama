# testorama

Self-hosted, Allure-native test results platform: aggregate every run, query
anything, watch launches live, keep Allure reports — with a plugin system for
the rest.

**Start here:**

- **[Quickstart](tutorials/quickstart.md)** — 10 minutes: build the server,
  upload an Allure2 bundle, see the launch counters
- **[Self-host](tutorials/self-host.md)** — one container, one volume,
  backups and upgrades
- **[How-to guides](how-to/index.md)** — upload lanes, launch references,
  idempotency, server configuration, inspection and health
- **[Reference](reference/index.md)** — HTTP API, result-format field
  mappings, configuration knobs
- **[Explanation](explanation/architecture.md)** — architecture, the
  [storage and rebuild model](explanation/storage-and-rebuild.md), decisions

!!! note "Status"
    Pre-1.0 — implementation tracked via OpenSpec changes (`openspec/changes/`).
    Shipped so far: bootstrap, ingest data plane (zip/multipart/JSON uploads,
    Allure2 + JUnit), SQLite/fs defaults, health + disk cap. Query API, live
    SSE, reports, auth keys, and the agent CLI land with their upcoming
    changes.
