# Remote import — ingest from published URLs

## Why

Testorama has three ingest paths today: batch POST, client watcher
(`testo watch/run`), and the server-side volume watcher. All three require
either a client install or a shared filesystem. CI systems that *publish*
Allure artifacts over HTTP — GH Pages, artifact servers, internally hosted
reports — have to re-download and re-push, or mount volumes they cannot
mount. The results already sit at a URL; Testorama should be able to take
them from there.

The second gap: published **reports** (not raw results) are a legitimate
source. An Allure 2 report carries the full per-test tree
(`data/test-cases/*.json`), the **actual attachment content**
(`data/attachments/*`), and run-level metadata (`widgets/*`). Ingesting from
a published report lets teams adopt Testorama retroactively — no results
retention in CI needed — and the original report itself becomes a snapshot
artifact worth keeping.

## What Changes

- **`testo upload URL`** — a fourth source: an HTTP(S) URL. The client
  fetches the location, classifies it (raw results dir / Allure 2 report /
  …), transforms to internal results, and streams them through the
  existing batch/tus lanes. `--include-report` additionally snapshots the
  entire location as a zip artifact on the testrun.
- **`POST /api/v1/projects/{p}/testruns/{ref}/remote-import`** — the same
  pull, server-side, as a jobs-registry job with SSE progress. SSRF-hardened
  by construction (private-CIDR deny, strict redirects, quota caps).
- **Pluggable import formats** — classification + transformation is a
  registry of `ImportFormat` implementations (like the ingest parsers):
  `allure-results`, `allure2-report` in the box; custom formats (internal
  report styles) register via the plugin system's extension point.
- **`--max-attachment 512kb`** — human-size parsing (b/kb/mb/gb, default
  unit mb, iec 1024) gating attachments during import; oversized
  attachments are skipped and recorded, never fatal.

## Capabilities

| Capability | Effect |
|---|---|
| Remote source ingest | URL → results without client-side results retention |
| Report-as-source | Published Allure 2 reports become ingestible sources |
| Report snapshot | Original report zipped as a testrun artifact (browsable) |
| Server-side pull | One-shot import job via API, SSE progress |
| Custom formats | Third-party/internal report styles via plugin registry |
| Size gating | Human-readable attachment size cap on import |
