# Monitoring

Is the box healthy, did uploads land, and what can you optionally
wire for analytics and error tracking. The headline: a default
deployment makes **exactly zero outbound requests** (a test pins it).

## Health endpoints

```console
$ curl -s http://localhost:8080/api/v1/health
{"db":"ok","disk":{"over":false,"usedRatio":0.86,…},"status":"ok"}
```

| Endpoint | Meaning |
| --- | --- |
| `GET /api/v1/health` | full state: db reachability, disk-cap alarm |
| `GET /healthz` | liveness; answers from the first microsecond (container probes) |
| `GET /readyz` | readiness, db ping, storage probe, migration currency |

`status` turns `degraded` (HTTP 503) when the database is unreachable
or the disk is over the cap. When `disk.over` is true, ingest pauses:
uploads answer `507 disk-full` until space is freed or
`TESTORAMA_DISK_CAP` is raised; the guard against a CI box silently
filling its disk. Use `/healthz` + `/readyz` for container health
checks; `readyz` also reports `migrations-behind-binary` drift (see
[Upgrade](upgrade.md)).

## Inspect uploads

Every upload (zip, multipart, JSON) gets a batch id; the receipt
endpoint answers per-file outcomes, including for rejected uploads:

```console
$ curl -s http://localhost:8080/api/v1/uploads/e221d87a…
{"id":"e221d87a…","projectId":"demo","testrunId":"lda32ac7…",
 "files":[{"filename":"00-login-result.json","status":"stored",
           "version":1,"hash":"1a3f2f1c…"},…]}
```

| Status | Meaning |
| --- | --- |
| `stored` | new content, indexed (or re-indexed as a new version) |
| `noop` | byte-identical re-upload; counters unchanged |
| `quarantined` | unparsable or rejected; parked, not indexed (`detail` says why) |

Quarantine is the *never silently drop, never half-index* answer: a
parse failure quarantines that file while the rest of the batch
indexes normally; an upload to a closed test run rejects the whole
batch with `409 testrun-closed` AND quarantines every file under the
run's prefix (the error body carries the `batchId` to query).
Quarantined files stay until the run's storage is deleted or the
retention TTL ages them out (they follow raw-failed). Stored bytes
are readable back via `GET /files/{ref}`.

**Disk hygiene**: when a run's raw files are big and no longer
needed, drop them while the index keeps the history:

```console
$ curl -s -X DELETE \
  http://localhost:8080/api/v1/projects/demo/testruns/lda32ac7…/storage
{"prefix":"p/demo/l/lda32ac7…","deleted":2}
```

Attachments (content-addressed, shared across runs) are never deleted
by this endpoint; the retention ladder is the age-based cleanup,
see [Database and storage](database-storage.md).

## Metrics and tracing

- **`/metrics`** serves Prometheus exposition and keeps its scrape
  token in every auth mode (`TESTORAMA_METRICS_TOKEN`, or the admin
  token). Ingest counters, upload outcomes, per-project run gauges.
- **`[observability] otel_endpoint`** (`TESTORAMA_OTEL`, default
  `off`) turns on the OpenTelemetry self plane: OTLP traces and
  metrics for the server itself, spans for the ingest pipeline and
  plugin hook calls.

## Optional analytics and error tracking

Everything here is global deployment config, boot-time only, and off
by default. When unset, the SPA shell serves byte-identical to the
built bundle: no script tag, no meta tag, no beacon.

```toml
<!-- FROZEN-SNAPSHOT: inlined from examples/demo/testorama.toml" section analytics as of 2026-11-09; live includes are forbidden in versioned pages -->
```text
[analytics]
#provider = "none"                   # none | umami | plausible; env TESTORAMA_ANALYTICS_PROVIDER
# The provider's script URL (https; for plausible use the manual
# variant, e.g. script.manual.js — the auto-tracking script is refused
# at boot). Required when a provider is set.
#script_url = "https://umami.example.com/script.js"   # env TESTORAMA_ANALYTICS_SCRIPT_URL
# The tool's site/website id (umami website id; plausible domain).
# Required when a provider is set.
#site_id = "eaf3b1a2-…"              # env TESTORAMA_ANALYTICS_SITE_ID

# ── [errors] — Sentry-compatible error tracking ─────────────────────────────

[errors]
# A Sentry-compatible DSN like
# "https://<key>@glitchtip.example.com/1" (Sentry SaaS or self-hosted
# GlitchTip). The DSN is an ingest endpoint, not a secret credential.
# Empty (default) = fully off: both SDKs stay compiled-in no-ops and
# make zero outbound requests.
#dsn = ""                            # default off; env TESTORAMA_ERRORS_DSN
# --8<-- 
```
```

- **Analytics** (Umami or Plausible natively; every other tool is a
  plugin build): the server injects the provider's script tag and
  extends the CSP by exactly two directives (script origin, beacon
  origin). The SPA tracks **route names** (`testrun-report`,
  `settings:labels`), never resolved paths, never project or run
  names. The TUI never integrates an SDK; it forwards its events
  through the server it is already connected to, so a self-hosted
  TUI sends nothing outside your network.
- **Error tracking**: a Sentry-compatible DSN (`[errors]`,
  `TESTORAMA_ERRORS_DSN`), Sentry SaaS or self-hosted GlitchTip.
  The Go backend captures boot and handler failures; the SPA
  initializes from a meta tag, error events only. The DSN is an
  ingest endpoint by design, not a secret.
