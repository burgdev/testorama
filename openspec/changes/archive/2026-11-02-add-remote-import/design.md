## Context

Three ingest paths exist: batch POST (`/results/batch` + journal retry),
the client watcher (`testo watch`/`run`), and the server-side volume
watcher (`volumes.yaml`). All assume the caller can reach the data as
files — either push over HTTP or a shared filesystem. Teams whose CI
*publishes* artifacts to a URL (GH Pages, artifact servers, internal
report hosts) currently must download and re-push.

The ingest layer already has the right shape to extend: a format registry
(allure2, JUnit parsers in `internal/ingest`), idempotent upserts, a
transform hook (metrics extraction), the jobs registry (volume watcher,
snapshot debouncer), tus staging for large artifacts, and the blob ledger
+ byte quotas. Remote import composes these rather than adding a parallel
pipeline.

Sources at a URL come in three shapes, all of which must work:

1. **Archive** — a single `.zip`/`.tar.gz` containing `allure-results/`
   (or a report tree). The most common CI shape (artifact servers).
2. **Directory listing** — an HTTP-indexed tree (Apache/nginx/GH-Pages
   HTML listings) exposing raw results or a report in place.
3. **Published Allure 2 report** — the browsable site:
   `data/test-cases/*.json` (processed per-test records with steps,
   parameters, labels, statusDetails), `data/attachments/*` (the actual
   attachment bytes), `widgets/*.json` (summary, trends, categories,
   executor, environment).

## Goals / Non-Goals

**Goals:**

- `testo upload <URL> [--include-report] [--max-attachment N] [--format …]`
  ingests from any of the three source shapes with no client-side
  download orchestration by the user.
- The same import reachable as a server-side API job with SSE progress.
- A pluggable `ImportFormat` registry so internal/custom report styles
  (plugin system) can be added without touching core.
- Human-readable size gating for attachments (`512kb`, bare numbers =
  MB), never fatal — oversized attachments skip + record.
- The original published report preservable as a testrun artifact.

**Non-Goals:**

- Continuous/scheduled URL watching (one-shot imports; the volume watcher
  covers continuous sources; a cron hitting the API covers repeats).
- Report *generation* — unchanged: the embedded viewer synthesizes data
  files and never builds reports.
- Private-source auth beyond named credentials (basic bearer/header from
  server-held config; no OAuth flows).
- Reconstructing deep history from report widgets (trend aggregates stay
  aggregates; per-case history resumes from the next real ingest).

## Decisions

**D1 — `ImportFormat` registry mirrors the ingest parsers.**
`internal/importfmt`: `Format { ID, Sniff(loc *Location) (bool, error),
Import(ctx, loc, Opts) (<-chan model.Result, *ImportReport, error) }`.
In the box: `allure-results` (raw dir or archive → existing
`ParseAllure2Result`), `allure2-report` (test-cases + attachments +
widgets → `model.Result`; historyId from uid mapping, executor and
environment from widgets, testrun timing from summary). Sniffing probes
well-known paths and listing shape; `--format` overrides. Custom formats
register through the plugin system's registry hook (same pattern as the
transform hook) — an internal report style is a plugin, not a fork.

**D2 — `Location` abstracts the fetch.**
A `Location` wraps the URL with a `Fetcher` offering `List(dir)`,
`Open(path) (io.ReadCloser, size)` over two transports: single-archive
(stream-unzipped, path-rewritten) and HTTP listing (best-effort HTML
listing parse for the common servers; a `manifest.json` escape hatch when
listings are off). All fetches honor per-request timeouts, byte caps, and
— server-side — the SSRF guard.

**D3 — SSRF guard on the server lane, opt-in for private hosts.**
`imports.allow_private_hosts = false` default: loopback/link-local/
RFC1918/ULA denied, DNS-resolved IP re-checked (rebinding), redirects
same-host only. Server-held credentials only: `imports.credentials.<name>`
(headers/bearer) referenced by name in the request — clients never pass
raw secret values through the API. Scope: `imports:write` (a new
resource), job rows audited like volume mappings.

**D4 — Attachment size gate in human units.**
`internal/units.ParseBytes("512kb")` (b/kb/mb/gb/tb, IEC 1024, bare
number = MB). CLI `--max-attachment`; API `max_attachment_bytes`. Applied
at transform time per attachment: skip + record in `ImportReport`
(`skipped_attachments[{name, size, limit}]`), surfaces in the batch
response and job progress. Never fatal, never silently truncated.

**D5 — Report snapshot rides existing artifact machinery.**
`--include-report` streams the location (as fetched) into a zip in blob
storage as a testrun-level artifact; CLI uses the tus lane over the
threshold, server job writes through staging; retention ladder treats it
as an artifact class (GC-able, quota-counted). Run detail links it as
`report_snapshot`.

**D6 — Idempotency via the existing upserts.**
Re-importing the same URL re-produces the same result identities →
existing idempotent upserts dedupe; the import report states
`imported/skipped/deduped` counts. No new identity scheme.

## Risks / Trade-offs

- **Listing fragility** (D2): HTML listing parsers chase server formats;
  the archive path and `--format`/manifest escape hatches bound the
  blast radius. Negative tests pin the failure envelopes.
- **Report-as-source fidelity**: processed records lose raw history depth
  and original attachment names; documented limits, no silent invention
  of data (missing fields stay missing).
- **Snapshot weight**: full reports can be large; caps + retention +
  quota keep it bounded, and the option is opt-in.
- **SSRF surface** (D3): default-deny posture, but the guard itself is
  security-critical — it gets its own adversarial test suite
  (rebinding, redirect, IPv6-mapped, DNS-recheck).
