# Serverless

Testorama ships a **serverless flavor**: a headless, Postgres-only,
fast-start API container for scale-to-zero platforms, Scaleway
Serverless Containers (the canonical example), Google Cloud Run, Azure
Container Apps, or anything that speaks `PORT` + HTTP probes.

The flavor is the `testorama-srv` image (the binary inside is
`testo-server`), following the same tag policy as the main and
`testorama-ui` images: prereleases (`vX.Y.Z-alpha.N`, `-beta.N`, `-rc.N`)
publish their exact tag only; `:edge` updates from `main` after a
`BUILD:docker`-labeled merge (or a manual `add_edge` workflow run);
`:latest` and `X.Y` are published from the first stable `vX.Y.Z` release.

```sh
docker build -f Dockerfile.srv -t testorama-srv .
# or: ghcr.io/burgdev/testorama-srv:v0.1.0-alpha.5
```

## What the flavor drops, and keeps

**Dropped** (a build guard fails if any of it creeps back): the
embedded web UI, SQLite (a `sqlite://` DSN refuses at boot and the
driver is not even linked), the TUI, and the entire client command
surface; exactly two modes exist: `serve` (the no-arg container
entrypoint) and `jobs` (below).

**Kept**: everything server-side: the API, report synthesis, the
live SSE stream, tus resumable uploads, the MCP endpoint,
notifications, and the maintenance jobs as a one-shot pass.

## The deploy recipe

Three managed pieces: **Postgres** (create it with the `C` collation,
see [Database and storage](database-storage.md)), **S3-compatible
storage** (credentials via `AWS_ACCESS_KEY_ID` +
`AWS_SECRET_ACCESS_KEY`; the flavor ships no ambient credential
chain), and **the container**:

| Variable | Value | Notes |
| --- | --- | --- |
| `PORT` | *(injected)* | the binary binds `0.0.0.0:$PORT` when no address is configured |
| `TESTORAMA_DB` | `postgres://…` | required; `sqlite://` refuses |
| `TESTORAMA_STORAGE` | `s3://…` | fs works for trials; S3 is the serverless story |
| `TESTORAMA_AUTH` | `keys` / `single-admin` | a public endpoint never runs `auth=none` |
| `TESTORAMA_UI_EXTERNAL_URL` | `https://ui.example.com` | optional: shell paths redirect there, path-preserving |
| `TESTORAMA_BASE_URL` | your public URL | links, webhooks, tracker posts |

Probes: `/healthz` is liveness (answers from the first microsecond;
the listener binds before the database pool exists); `/readyz` is
readiness (db ping, storage probe, migration currency). Cold start to
readyz is budgeted under 500 ms; image pull and sandbox setup dominate
real cold starts. The image's own `HEALTHCHECK` (`testo-server
healthcheck`) dials `/healthz` on `$PORT` for `docker run` and Compose;
this flavor does not migrate at boot, so on a fresh database `/readyz`
stays 503 until the first `jobs` pass — see
[Health checks](monitoring.md#health-checks).

**Minimum instances:** `min=0` is fine for dev and internal tools.
For latency-sensitive production set `min=1`; SSE reconnects and
upload latency stop paying the cold-start tax, and prompt reaping of
abandoned live test runs needs a live instance (next section).

## Maintenance: `jobs` on a schedule

Scale-to-zero means no resident worker, so the maintenance the
self-host binary runs in-process becomes one pass a platform scheduler
triggers:

```sh
testo-server jobs   # advisory lock → migrate → gc + quota +
                    # audit-prune (+ tus staging sweep) → exit 0
```

- Scaleway Serverless Jobs schedule, Cloud Run Jobs with a Cloud
  Scheduler trigger, a k8s CronJob, plain cron; anything that runs a
  container.
- **Overlap safety is two layers**: a Postgres advisory lock
  serializes whole passes (a cron firing mid-pass skips cleanly), and
  per-job DB leases keep a mixed fleet from double-running a job.
- **Migrations run inside the pass**, under the lock: `serve` boots
  with migrations off by default in this flavor. A fresh deployment's
  first `jobs` run is its deploy step.
- The notification digest, state-snapshot writer, and schedule tick
  remain worker-role modes of the full binary; on a pure serverless
  fleet they stay dormant (the API, live events, and webhooks are
  unaffected). The stuck-run finisher runs inside `serve` instances;
  at `min=0` with no traffic, an abandoned run stays live until the
  next instance boots.

## The web UI

The SPA is not in this image. Deploy it the static way (the
`testorama-ui` image, `static` variant; see
[Reverse proxies](reverse-proxy.md)) and point
`TESTORAMA_API_URL` at the container's public URL. Set
`TESTORAMA_UI_EXTERNAL_URL` on the API container too: its `/`,
`/projects/…`, `/settings` paths then answer a JSON notice plus a
302 redirect (path-preserving; deep links land in the hosted SPA at
the same route).

## Multi-instance correctness

Platforms scale the container to N instances against one database;
the flavor is built for it:

- **SSE fan-out**: `TESTORAMA_SSE_NOTIFY=auto` (the default); every
  instance LISTENs on a Postgres notification bridged from the event
  outbox, so an ingest on instance A reaches browsers on instance B
  near-instantly. Caveat: transaction-mode poolers (PgBouncer before
  1.21, most managed pooler endpoints) break `LISTEN` routing;
  nothing fails and fan-out quietly degrades to the poll interval. Point
  `TESTORAMA_DB` at Postgres directly to keep the fast path.
- **Live test runs**: lifecycle, counters, heartbeats are database
  state; any instance can finish, heartbeat, or read any run.
- **Single sign-on** keeps its state in the database (`oidc_flow_states`,
  written by `(*OIDCStateStore).Put` and claimed by `.Take` in
  `internal/auth/oidc_state.go`, the verifier sealed with a key derived
  from `TESTORAMA_KEY_PEPPER`): any instance finishes a sign-in another
  instance started — set the pepper and share it, as for sessions.
- **The hosted MCP endpoint** keeps its sessions in the database
  (`mcp_sessions`, written by `(*MCPSessionStore).Generate` and read by
  `.Validate` in `internal/mcp/session_store.go`): any instance serves a
  session another instance started — no session affinity, for it or for
  single sign-on.
- **tus resumable uploads**: staging is the one filesystem piece.
  Point `TESTORAMA_TUS_STAGING_DIR` at a shared volume, or accept
  per-instance staging (resumes only reach the instance that started
  them behind a non-sticky load balancer).
