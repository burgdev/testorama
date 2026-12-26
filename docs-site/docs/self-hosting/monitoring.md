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

## Health checks

The three container images carry a built-in `HEALTHCHECK`. It is what
`docker run`, Compose and Swarm run; Kubernetes ignores `HEALTHCHECK`
and uses its own probes against the same endpoints (below; the full
manifests: [Kubernetes](kubernetes.md)).

| Image | The built-in check dials | Interval | Start period |
| --- | --- | --- | --- |
| `testorama` (server) | `testorama healthcheck`: one GET to the listener the server binds (`TESTORAMA_ADDR`) at `/healthz`; exit 0 on 200, 1 otherwise | 30s (every 1s inside the start period) | 10s |
| `testorama-srv` | `testo-server healthcheck`: the same GET, on `TESTORAMA_ADDR` or the platform's `PORT` | 30s (every 1s inside the start period) | 10s |
| `testorama-ui` | `wget http://127.0.0.1:8080/healthz` inside the container: the UI nginx's own liveness, never the API's | 30s (every 1s inside the start period) | 10s |

Each check has a 5s timeout and marks the container `(unhealthy)` after
three consecutive failures past the start period. The servers bind in
under two seconds, so `docker ps` reads `(healthy)` within a second or
two — and a Compose `depends_on: condition: service_healthy` unblocks
its dependents as fast (the compose examples use it).

The server image's check reads the server's own role and address the
way `serve` does — the discovered `testorama.toml`, then the
environment. A role that binds no HTTP listener (`TESTORAMA_ROLES=worker`)
reads `(healthy)` without a dial: the check dials nothing, exits 0 and
prints `no listener to probe in this role`. A wildcard address
(`0.0.0.0`, `[::]`, an empty host) is probed on the loopback of its own
family first and, when that probe gets no HTTP answer, on the other
family's — a `[::]` bind stays `(healthy)` in a container without IPv6,
and the pass line names the loopback that answered. Over TLS the
listener is verified under a name taken from the certificate's DNS
names and IP addresses alone — its first DNS name that is not a
wildcard, else its first IP address, else its first wildcard DNS name —
and a certificate naming none of these (a common name alone) fails the
check before any dial, with the cause named: a common name is no
verification name. Two spellings are invisible to the check, because the
image's `HEALTHCHECK` runs the bare `testorama healthcheck`: a value
given to `serve` as a flag (`serve --addr ADDR`) and a file pinned by
`--config FILE` are the server's alone — repeat the flag on your own
`HEALTHCHECK` (`testorama healthcheck --addr ADDR`, `testorama --config
FILE healthcheck`) — and a `server.roles` edited in the file, discovered
or pinned, is read by the server once at boot and by the check at every
probe, so change the role with a restart.

Over TLS the probe trusts one thing: the server's OWN certificate file
(`server.tls.cert_file`), read afresh at every probe. A pass proves the
listener is up and speaks TLS under a certificate that file trusts —
not that clients will trust the certificate or its hostname (each
client decides by its own roots). Two cases therefore read
`(unhealthy)`: a certificate that has expired, and a self-signed pair
rotated on disk without a restart — the server loads its certificate at
boot, so the listener keeps presenting the old one while the probe
trusts the new file. A leaf re-issued under the same CA chain stays
`(healthy)`, the new file still trusting the old leaf the listener
serves: restart the server with every rotation. Kubernetes' own probe
reads no certificate file: over TLS its `httpGet` needs `scheme: HTTPS`.

The built-in checks are **liveness only**. Readiness is the platform's
probe, never the image's:

- **Liveness** — `GET /healthz`: 200 from the first microsecond the
  listener exists; no dependency is consulted. Restart on this one.
- **Readiness** — `GET /readyz`: 200 only when the database answers,
  storage is reachable and the schema is current; 503 with the failing
  check named otherwise. Route traffic on this one; never restart on it.

One consequence for the serverless image: it does not migrate at boot,
so on a **fresh database `/readyz` answers 503** (`migrations-behind-binary`)
until the first `testo-server jobs` pass has run the migrations —
`/healthz` is 200 all along.

```yaml
# Kubernetes: the two probes the built-in HEALTHCHECK does not replace
# (over TLS both httpGet probes also carry scheme: HTTPS)
livenessProbe:
  httpGet: { path: /healthz, port: 8080 }
  periodSeconds: 10
readinessProbe:
  httpGet: { path: /readyz, port: 8080 }
  periodSeconds: 10
  failureThreshold: 3
```

```yaml
# Compose: the image already carries this check; spell it out only to
# change the cadence (the server image's own form; the UI image's runs
# wget against /healthz)
services:
  testorama:
    healthcheck:
      test: ["CMD", "/usr/local/bin/testorama", "healthcheck"]
      interval: 30s
      timeout: 5s
      start_period: 10s
      retries: 3
```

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
{"prefix":"p/demo/l/lda32ac7…","deleted":2,"retained":1}
```

Attachments (content-addressed, shared across runs) are never deleted
by this endpoint, and neither is a **pack** that still holds one: a
batch pack whose members include a live attachment stays, counted under
`retained`, and goes with a later call once the attachments ladder has
tombstoned them (the packed bytes then leave with the pack). The
retention ladder is the age-based cleanup, see
[Database and storage](database-storage.md).

## Metrics and tracing

- **`/metrics`** serves Prometheus exposition and keeps its scrape
  token in every auth mode (`TESTORAMA_METRICS_TOKEN`, or the admin
  token). Ingest counters, upload outcomes, per-project run gauges.
- **`[observability] otel_endpoint`** (`TESTORAMA_OTEL`, default
  `off`) turns on OpenTelemetry for the server itself: OTLP traces and
  metrics for the server itself, spans for the ingest pipeline and
  plugin hook calls.
- **The storage planes** (every series behind the series cap). The
  interface plane, every backend:
  `testorama_storage_op_duration_seconds{backend, op}`,
  `testorama_storage_op_bytes_total{backend, op}` and
  `testorama_storage_op_errors_total{backend, op, class}` beside the
  long-standing `testorama_storage_ops_total`. The S3 wire plane:
  `testorama_storage_s3_requests_total{method, outcome}`,
  `testorama_storage_s3_request_duration_seconds{method}`,
  `testorama_storage_s3_retries_total{method}` and
  `testorama_storage_s3_inflight{class}`. The refusals:
  `testorama_storage_backpressure_total{stage}` (`admission`, `gate`,
  `budget`). The writes each ingest batch attempt put on the storage,
  by outcome: `testorama_ingest_batch_objects_written{project, outcome}`
  and `testorama_ingest_batch_bytes_written{project, outcome}`. See
  [Slow storage](database-storage.md#slow-storage).

### Scrape `/metrics` with Prometheus

The scrape carries a bearer token. Set `TESTORAMA_METRICS_TOKEN` on the
server to a long random string and keep it in a Secret; that is the
global scrape token. The admin token also answers the scrape, but it
never belongs in a scrape configuration: it carries full rights and
rotates, and the scrape would break with it. A project-scoped key never
answers (one scrape returns every project's series). Plain Prometheus
reads the token from a file mounted from the Secret:

```yaml
scrape_configs:
  - job_name: testorama
    scheme: https
    authorization:
      type: Bearer
      credentials_file: /etc/prometheus/secrets/testorama-metrics/token
    static_configs:
      - targets: ["testorama.example.com"]
```

With the prometheus-operator, a ServiceMonitor names the Secret
instead; the Service it selects exposes the server's port 8080 as
`http`:

```yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: testorama
spec:
  selector:
    matchLabels:
      app.kubernetes.io/name: testorama
  endpoints:
    - port: http
      path: /metrics
      interval: 30s
      authorization:
        type: Bearer
        credentials:
          name: testorama-metrics
          key: token
```

### Alerts worth having

Each of these names a metric the server registers; tune the thresholds
to your traffic. `testorama_storage_ops_total` counts every backend
operation by `backend`, `op` and `outcome`: `put` (a pack write is one
`put`, whatever it holds), `get`, `get_range` (one per packed member
read: a ranged request), `exists`, `delete` and `list`. The S3 wire
plane's `testorama_storage_s3_request_duration_seconds{method}` is the
one a slow object store shows in first.

```yaml
groups:
  - name: testorama
    rules:
      - alert: TestoramaDown
        expr: absent(testorama_up)
        for: 5m
        annotations:
          summary: Testorama is not answering the scrape
      - alert: TestoramaStorageErrors
        expr: sum by (backend, op) (rate(testorama_storage_ops_total{outcome="error"}[5m])) > 0
        for: 10m
        annotations:
          summary: "Storage operations fail ({{ $labels.backend }} {{ $labels.op }})"
      - alert: TestoramaUploadsRejected
        expr: sum(rate(testorama_ingest_uploads_total{outcome="rejected"}[15m])) > 0
        annotations:
          summary: Uploads are being rejected (keys, closed test runs, quota — or a slow storage's 429: check testorama_storage_backpressure_total)
      - alert: TestoramaStorageSlow
        expr: histogram_quantile(0.95, sum by (le, method) (rate(testorama_storage_s3_request_duration_seconds_bucket[5m]))) > 1
        for: 10m
        annotations:
          summary: "S3 {{ $labels.method }} requests are slow (p95 over 1s); check testorama_storage_backpressure_total"
      - alert: TestoramaJobFailing
        expr: sum by (job) (increase(testorama_job_finished_total{outcome="error"}[1h])) > 0
        annotations:
          summary: "A maintenance job fails ({{ $labels.job }})"
      - alert: TestoramaQuotaUnreachable
        expr: max by (scope, project) (testorama_quota_unreachable) == 1
        annotations:
          summary: "A quota scope cannot shrink: keep rules protect everything deletable"
```

`testorama_up` reads 1 from the first scrape and never changes, so a
missing instance reads as `absent(testorama_up)` — never as a
comparison against zero.

## Optional analytics and error tracking

Everything here is global deployment config, boot-time only, and off
by default. When unset, the SPA shell serves byte-identical to the
built bundle: no script tag, no meta tag, no beacon.

```toml
--8<-- "examples/demo/testorama.toml:analytics"
```

- **Analytics** (Umami or Plausible natively; every other tool is a
  plugin build): the server injects the provider's script tag and
  extends the CSP by exactly two directives (script origin, beacon
  origin). The SPA tracks **route names** (`testrun-report`,
  `settings:labels`), never resolved paths, never project or run
  names. The TUI never integrates an SDK; it forwards its events
  through the server it is already connected to, so a self-hosted
  TUI sends nothing outside your network. Umami needs tracker v2.1.0
  or newer for web page views; the injected tag turns the tracker's own
  tracking off. Earlier builds let an Umami tracker older than v3.2.0
  record resolved paths, so clear that data in Umami if it matters.
  Plausible records no page views from the web UI yet; only the events
  forwarded from the TUI reach it.
- **Error tracking**: a Sentry-compatible DSN (`[errors]`,
  `TESTORAMA_ERRORS_DSN`), Sentry SaaS or self-hosted GlitchTip.
  The Go backend captures boot and handler failures; the SPA
  initializes from a meta tag, error events only. The DSN is an
  ingest endpoint by design, not a secret.
