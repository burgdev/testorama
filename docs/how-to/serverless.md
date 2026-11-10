# Run on serverless containers

Testorama ships a **serverless flavor**: a headless, Postgres-only,
fast-start API container for scale-to-zero platforms — Scaleway
Serverless Containers (the canonical example below), Google Cloud Run,
Azure Container Apps, or anything that speaks `PORT` + HTTP probes.

The flavor is the `testorama-srv` image (the binary inside is
`testo-server` — the thin-family naming: `testo-client` and
`testo-server` are siblings, the images carry the product names). Same
tag policy as the main image: `vX.Y.Z`, `X.Y`, `latest`, `edge`.

```sh
docker build -f Dockerfile.srv -t testorama-srv .
# or: ghcr.io/burgdev/testorama-srv
```

## What the flavor drops — and keeps

**Dropped** (by build tags and by construction; a closure guard fails
the build if any of it creeps back in):

- the **embedded web UI** — the SPA shell paths answer a JSON notice,
  plus a redirect to `TESTORAMA_UI_EXTERNAL_URL` when you host the UI
  elsewhere (below)
- **SQLite** — Postgres only; a `sqlite://` DSN is refused at boot with
  a clear error (an ephemeral serverless filesystem makes a file
  database wrong anyway), and the driver is not even linked
- the **TUI** and the **entire client command surface** (`run`, `watch`,
  `upload`, `login`, the query families, admin, `config init/set`) —
  exactly two modes exist: `serve` (the no-arg default — the container
  ENTRYPOINT) and `jobs` (below)

**Kept** — everything server-side: the API, report synthesis and data
routes, the live SSE stream, tus resumable uploads, the MCP endpoint,
notifications, and the maintenance jobs (as the one-shot pass).

## The deploy recipe (Scaleway, canonical)

You need three managed pieces:

1. **Postgres** — create the database with `LC_COLLATE='C'
   LC_CTYPE='C' TEMPLATE template0` (byte-wise id ordering; the server
   warns loudly on every boot if the collation is locale-aware — see
   [Back up and restore](backup-restore.md) for why).
2. **S3-compatible object storage** — attachments and raw results live
   there (`s3://bucket/prefix?region=…&endpoint=…&pathstyle=1`).
   Credentials are env keys — `AWS_ACCESS_KEY_ID` + `AWS_SECRET_ACCESS_KEY`
   (the flavor ships no ambient credential chain; see
   [Configure the server](configure-server.md#store-files-in-s3-or-minio-r2-b2)).
3. **The container** — the srv image with:

| Variable | Value | Notes |
|---|---|---|
| `PORT` | *(injected, e.g. 8080)* | the binary binds `0.0.0.0:$PORT` when no address is configured |
| `TESTORAMA_DB` | `postgres://…` | **required**; `sqlite://` refuses |
| `TESTORAMA_STORAGE` | `s3://…` | fs works for trials; S3 is the serverless story |
| `TESTORAMA_AUTH` | `keys` (or `single-admin`) | a public endpoint must not run `auth=none` outside loopback — the boot guard enforces it |
| `TESTORAMA_ADMIN_TOKEN` / key setup | as usual | [Configure the server](configure-server.md) |
| `TESTORAMA_UI_EXTERNAL_URL` | `https://ui.example.com` | optional: shell paths redirect there |
| `TESTORAMA_BASE_URL` | your public URL | links, webhooks and tracker posts resolve correctly |

HTTP probes: **`/healthz`** is liveness (answers from the first
microsecond — the listener binds before the database pool exists);
**`/readyz`** is readiness (db ping, storage probe, migration currency;
flips 200 when the server is fully constructed). Cold start to readyz is
budgeted under 500 ms and pinned by a test — image pull and sandbox
setup dominate real cold starts, not the process.

Concurrency: keep the platform default (~80 concurrent requests per
instance). `TESTORAMA_SSE_HEARTBEAT` (default `15s`) keeps live event
streams alive through platform idle timeouts.

**Minimum instances**: `min=0` is fine for dev and internal tools
(scale-to-zero, cold starts on first hit). For latency-sensitive
production deploys set `min=1` — SSE reconnects and upload latency stop
paying the cold-start tax. There is no leader instance to keep warm:
`serve` never runs background jobs in this flavor (next section).

### Cloud Run parity

The same image and variables deploy on Cloud Run / Container Apps
unchanged: the platform injects `PORT`, the probes are standard HTTP
readiness/liveness, and the jobs schedule maps to Cloud Scheduler →
Cloud Run Jobs (or a CronJob on Kubernetes).

## Maintenance: `testo-server jobs` on a schedule

Scale-to-zero means no resident worker — so the maintenance the
self-host binary runs in-process (the job registry behind DB leases)
becomes **one pass a platform scheduler triggers**:

```sh
testo-server jobs   # → advisory lock → migrate → gc + quota +
                    #   audit-prune (+ tus staging sweep) → exit 0
```

- **Scaleway**: a Serverless Jobs schedule running the same image with
  args `jobs` (hourly is a good default; gc enforces its own
  maintenance-window anchor).
- **Cloud Run Jobs** with a Cloud Scheduler trigger; **k8s CronJob**;
  plain `cron` — anything that can run a container.
- **Overlap safety is two layers**: a Postgres advisory lock serializes
  whole passes (a cron firing mid-pass skips cleanly and exits 0), and
  the per-job DB leases underneath keep a mixed fleet (self-host worker
  + scheduled passes against the same database) from ever double-running
  a job.
- **Migrations run inside the pass**, under the lock: `serve` boots with
  migrations OFF by default in this flavor (boot never waits on DDL —
  that is half the cold-start budget). A fresh deployment's first
  `jobs` run is its deploy step. `serve --migrate` opts back in for
  the rare deploy that wants it.

What the pass covers: `gc`, `quota`, `audit-prune`, `analytics-rollup`
(the registry's recurring set) plus the tus staging sweep when
`TESTORAMA_TUS_STAGING_DIR` is set. The notification digest flush, the
state-snapshot writer and the schedule tick remain worker-role lanes of
the full binary — on a pure serverless fleet they stay dormant (the
API, live events and webhooks are unaffected).

**Stuck-run reaping needs a live instance.** The heartbeat-timeout
finisher — auto-finishing abandoned live testRuns with reason
`timeout` — runs inside `serve` instances as part of the live/SSE
manager's sweep, NOT in the `jobs` pass. At `min=0` with no traffic,
nobody reaps: an abandoned run stays `live` until the next instance
boots and its sweep runs (the "serve runs no background jobs" ruling
covers the ops job registry; the SSE/finisher loops are part of serving
the stream). Latency-sensitive fleets that care about prompt reaping
should run `min=1`.

## The web UI: host it, point back

The SPA is not in this image. Deploy it the static way — the
[`testorama-ui` image](static-ui.md) (nginx, `static` variant) or any
static host — and point it at the container's public URL
(`TESTORAMA_API_URL`). The browser then authenticates cross-site with
bearer tokens (the cross-site mode security-gates shipped: the token
lives in the browser, `Authorization: Bearer …` on every API call, no
cookies cross origins).

Set `TESTORAMA_UI_EXTERNAL_URL` on the API container too: its `/`,
`/projects/…`, `/settings` paths then answer the JSON notice **plus a
302 redirect** (path-preserving — deep links land in the hosted SPA at
the same route) instead of a bare notice.

## Multi-instance correctness

Platforms scale the container to N instances against the same
database — the flavor is built for it:

- **SSE fan-out**: set `TESTORAMA_SSE_NOTIFY=auto` (the default) — every
  instance LISTENs on a Postgres notification bridged from the event
  outbox, so an ingest committed on instance A reaches browsers
  connected to instance B near-instantly instead of on the next poll
  tick. SQLite would degrade to polling; `on` against sqlite refuses at
  boot (an operator error, not a degrade). `off` is the kill switch.
- **Pooled Postgres caveat (transaction-mode poolers)**: `LISTEN` is a
  session-level feature. A transaction-mode pooler between the
  instances and Postgres — PgBouncer before 1.21, most managed
  "pooler" endpoints — either rejects `LISTEN` (the bridge logs a
  reconnect warning every 2s and polling carries the feed) or accepts
  it but never routes notifications back (then it degrades silently:
  nothing errors, fan-out latency quietly becomes the poll interval).
  Nothing breaks — polling is the correctness path — but to keep the
  near-instant path, point `TESTORAMA_DB` at Postgres directly (or
  through a session-mode route).
- **Live runs**: lifecycle, counters and heartbeats are database state —
  any instance can finish, heartbeat or read any run; nothing about a
  live run lives in process memory.
- **tus resumable uploads**: staging is the one piece of filesystem
  state. Point `TESTORAMA_TUS_STAGING_DIR` at a **shared volume** (or
  accept per-instance staging: resumes only reach the instance that
  started them behind a non-sticky LB). With shared staging, an
  instance dying mid-upload is recovered by whichever instance boots
  next — the boot recovery pass is idempotent and cross-instance by
  construction.

## Sizing notes

The binary measures ~43 MB stripped (the closure keeps aws-sdk-go-v2
for S3, pgx, otel, tusd and the MCP endpoint; the sqlite driver, the
TUI/charm stack and the SPA embed are gone, and gates in
`cmd/testorama-srv` keep them out). Process start is single-digit
milliseconds — platform cold starts are image pull + sandbox, so prefer
a small image over a smaller binary: distroless static, single COPY, no
shell.
