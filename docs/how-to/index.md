# How-to guides

Task-oriented recipes: pick the job, copy the commands. Every snippet runs
against the current `main` binary. Start with the
[Quickstart](../tutorials/quickstart.md) if you have not run the server yet.

## Ingest

- [Upload results](upload-results.md) — the three upload lanes (zip,
  multipart, per-result JSON), test run resolution, idempotency and `-v2`
  versioning, live mode
- [Import from a URL](remote-import.md) — published archives, directory
  listings and Allure 2 reports: `testo upload <URL>` client-side or the
  SSRF-guarded server-side import job, with report snapshots and
  attachment size gates
- [Ingest from mounted volumes](volume-mount.md) — server-side watching of
  shared results directories
- [Publish from CI](ci-upload.md) — `scripts/ci-upload.sh`, `testorama
  publish` / `agent`, and ready-made steps for GitHub Actions, Jenkins,
  and GitLab CI
- [Inspect uploads and health](seed-and-inspect.md) — batch status, file
  download via `/files/{ref}`, the health endpoint, quarantine semantics

## Read and navigate results

- [Query the results tree and report URLs](results-tree.md) — the grouped
  tree API (suite/behaviors/package/file/any-label, lazy expansion), what
  `/testruns/{id}/report/` serves (uploaded snapshot vs embedded viewer),
  and `?dims=` filtered report datasets
- [Report styles](report-styles.md) — the `/report/{style}/` namespace
  (testorama composed view, vendored Awesome, compare page), the
  testorama style's hash semantics, before/after fixture stages, and how
  future styles join

## Agent tooling

- [Connect LLM agents (MCP)](mcp.md) — `testo mcp`: typed tools over the
  query/triage/report/metrics surfaces for MCP clients (Claude Desktop,
  coding agents), scoped by the same API keys as the CLI

## Operations

- [Configure the server](configure-server.md) — every `TESTORAMA_*` env knob:
  name, default, effect (DB, storage, upload limits, disk cap)
- [Configure link templates](link-templates.md) — `{namespace.key}`
  placeholders over run properties, template variables, and prefill
  links for trackers; locked `links.yaml` layer + API rows
- [Connect issue trackers](trackers.md) — GitHub Issues and Jira:
- [Dogfooding Testorama](dogfood.md) — run our own tests through the product, and the real-format drift guard
  defect → issue creation, two-way sync, signature-verified webhooks,
  async queue with visible failures
- [Back up and restore](backup-restore.md) — state snapshots
  (`meta/{project}/state-v{n}.json`), the debounced snapshot job, and the
  full disaster-recovery path: fresh DB → migrate → re-ingest raw →
  import snapshot → reconcile --repair

## Landing with upcoming changes

- Saved filters and result queries — land with the `add-query-live-api` change
- Retention, garbage collection, and the `rebuild` command — land with the
  `add-storage-ops` change
