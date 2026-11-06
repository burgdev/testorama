# How-to guides

Task-oriented recipes: pick the job, copy the commands. Every snippet runs
against the current `main` binary. Start with the
[Quickstart](../tutorials/quickstart.md) if you have not run the server yet.

## Get results in

- [Upload results](upload-results.md) — the three upload lanes (zip,
  multipart, per-result JSON), test run resolution, idempotency and `-v2`
  versioning, live mode
- [Import from a URL](remote-import.md) — published archives, directory
  listings and Allure 2 reports: `testo upload <URL>` client-side or the
  SSRF-guarded server-side import job, with report snapshots and
  attachment size gates
- [Schedule recurring imports](scheduled-jobs.md) — poll an artifact URL
  on a cron, per project
- [Ingest from mounted volumes](volume-mount.md) — server-side watching of
  shared results directories
- [Resumable large-artifact uploads](tus-uploads.md) — the tus lane behind
  `--tus-threshold`: byte-level resume across retries and kills
- [Publish from CI](ci-upload.md) — `scripts/testo.sh`, `testo upload` /
  `testo watch` / `testo run`, and ready-made steps for GitHub Actions,
  Jenkins, and GitLab CI
- [Inspect uploads and health](seed-and-inspect.md) — batch status, file
  download via `/files/{ref}`, the health endpoint, quarantine semantics

## Read and navigate results

- [Run the demo suite](demo.md) — one command from clean clone to a
  finished, queryable test run (pytest + allure-pytest against `just demo`)
- [Read reports in the UI](reports-ui.md) — the composed test run view,
  the tabbed detail, history and retries
- [Query the results tree and report URLs](results-tree.md) — the grouped
  tree API (suite/behaviors/package/file/any-label, lazy expansion), what
  `/testruns/{id}/report/` serves (uploaded snapshot vs embedded viewer),
  and `?dims=` filtered report datasets
- [Report styles](report-styles.md) — the `/report/{style}/` namespace
  (testorama composed view, vendored Awesome, compare page), the
  testorama style's hash semantics, before/after fixture stages, and how
  future styles join
- [Collect metric history](metrics.md) — custom metrics from test code,
  series/charts, retention
- [Build custom dashboards](dashboards.md) — widgets over metrics, the
  dashboard API and templates
- [Run the terminal dashboard](tui-dashboard.md) — `testo tui`: live
  verdict-colored testrun rows, run/result detail, step trees

## Quality and defects

- [Gate your runs with quality-gate policies](quality-gates.md) — pass/fail
  gates on counters and coverage
- [Post CI feedback from run verdicts](ci-feedback.md) — comment or set a
  commit status from the finish verdict
- [Automate defect resolution](defect-automation.md) — triage suggestions,
  confirm/dismiss, the mute policy they drive
- [Verify defects on evidence](resolution-policies.md) — the layered
  resolution policy: N consecutive greens, bounds, the human-reopen law
- [Read and edit defect match signatures](triage-signatures.md) — the
  fingerprint grammar defects match on
- [Track requirements and coverage](requirements.md) — labels → links →
  coverage rollups and the traceability matrix
- [Route notifications to people](notifications.md) — channels and rules
  per project

## Organize

- [Collaborate on test cases](case-collaboration.md) — comments, members,
  changelog per case
- [Hide and delete runs, results and cases](hiding.md) — the three
  granularities, counters re-derivation, audit trail
- [Watch storage usage and steer retention](storage-analytics.md) — the
  storage view (per org/project, non-additive blobs, DB estimates), the
  retention ladder + pin rung, the sweep's mass-deletion guard with
  `--confirm`, and the explicit `purged` state on compare/history/gate
  baselines
- [Combine projects into a virtual project](virtual-projects.md) —
  cross-project queries and visibility
- [Manage users, groups and roles](users.md) — auth modes, API keys,
  scopes per project
- [Settings planes: project, user, global](settings-planes.md) — where
  each setting lives and which plane wins
- [Configure link templates](link-templates.md) — `{namespace.key}`
  placeholders over run properties, template variables, and prefill
  links for trackers; locked `links.yaml` layer + API rows
- [Connect issue trackers](trackers.md) — GitHub Issues and Jira: defect →
  issue creation, two-way sync, signature-verified webhooks, async queue
  with visible failures
- [Manage plugins](plugins.md) — install, trust, and the plugin contract
- [Add analytics and error tracking](analytics.md) — Umami/Plausible + Sentry-compatible errors, zero telemetry by default

## Agent tooling

- [Use the CLI](cli.md) — `testo` everywhere: the run/watch/upload lanes,
  reads, settings, admin ops, login, verbosity grammar
- [Connect LLM agents (MCP)](mcp.md) — `testo mcp`: typed tools over the
  query/triage/report/metrics surfaces for MCP clients (Claude Desktop,
  coding agents), scoped by the same API keys as the CLI

## Operate

- [Run Testorama with itself](dogfood.md) — run our own tests through the
  product, and the real-format drift guard
- [Configure the server](configure-server.md) — every `TESTORAMA_*` env knob:
  name, default, effect (DB, storage, upload limits, disk cap), plus the
  rebuild/migration path (auto-migrate at boot, explicit `testo admin migrate`)
- [Configure with testorama.toml](configuration.md) — the boot file,
  `[cli]` client defaults, `testo init`
- [Back up and restore](backup-restore.md) — state snapshots
  (`meta/{project}/state-v{n}.json`), the debounced snapshot job, and the
  full disaster-recovery path: fresh DB → migrate → re-ingest raw →
  import snapshot → reconcile --repair
- [TLS and reverse proxies](tls-reverse-proxy.md) — certificates, trusted
  headers, sizing the proxy for SSE
- [Serve the web UI separately](static-ui.md) — the thin SPA off the API
  origin, CORS and cookie posture
