# How-to guides

Task-oriented recipes: pick the job, copy the commands. Every snippet runs
against the current `main` binary. Start with the
[Quickstart](../tutorials/quickstart.md) if you have not run the server yet.

## Ingest

- [Upload results](upload-results.md) — the three upload lanes (zip,
  multipart, per-result JSON), launch resolution, idempotency and `-v2`
  versioning, live mode
- [Inspect uploads and health](seed-and-inspect.md) — batch status, file
  download via `/files/{ref}`, the health endpoint, quarantine semantics

## Operations

- [Configure the server](configure-server.md) — every `TESTORAMA_*` env knob:
  name, default, effect (DB, storage, upload limits, disk cap)

## Landing with upcoming changes

- CI system recipes (Jenkins, GitHub Actions, GitLab) and the agent CLI —
  land with the `add-agent-publishing` change
- Saved filters and result queries — land with the `add-query-live-api` change
- Retention, garbage collection, and the `rebuild` command — land with the
  `add-storage-ops` change
