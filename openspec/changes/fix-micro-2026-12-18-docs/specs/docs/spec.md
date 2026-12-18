# docs Specification (delta)

## MODIFIED Requirements

### Requirement: Container image tags and user-facing quickstart examples match the release workflows and binary

User-facing container commands and compose examples SHALL reference an
image tag published by `.github/workflows/release.yml` or
`.github/workflows/docker.yml` across `README.md`, `docs-site/docs/`,
and embedded `examples/` files (never `:latest` or untagged Testorama
images while only prereleases exist, and never bare `X.Y.Z` without the
`v` prefix), SHALL state the tag policy beside the first pull command
(prereleases publish their exact tag only; `:edge` updates from `main`
after a `BUILD:docker`-labeled merge or manual `add_edge` workflow run;
`:latest` and `X.Y` publish from the first stable `vX.Y.Z` release), and
SHALL include the `serve` subcommand on every `testorama` container
invocation whose entrypoint is the bare binary (`Dockerfile`).
User-facing CLI flags, compose build contexts, config defaults, and
relative or site links in `README.md` and `docs-site/docs/` SHALL match
the live binary, config loader, and repository layout.
Every quick start (`README.md` and `docs-site/docs/quick-start.md`)
SHALL publish the server on container port 8080, the port the handbook
uses throughout (`TESTORAMA_ADDR=0.0.0.0:8080`); `8670` SHALL appear in
`README.md` and `docs-site/docs/` only as the developer demo recipe's
port (`just demo`, `DEMO_PORT` — the justfile's `demo_port`), with the
sentence that says so. A recipe that fetches the uploader from the
repository — `scripts/testo.sh`, or the composite action that runs it —
SHALL fetch it by a pinned tag (raw by tag,
`raw.githubusercontent.com/burgdev/testorama/<tag>/scripts/testo.sh`, or
the action at `@<tag>`), never through `releases/latest`: a prerelease
is never `releases/latest` (that redirect resolves to the latest full
release only), so the recipe pins a tag.
The upgrade page SHALL show as commands only tags that exist, and SHALL
state the version law (`DEVELOPMENT.md`, Bump rules: on the `0.x` line a
breaking release bumps the minor, everything else is a patch or a minor
for features) rather than a `v1.x` tag.

#### Scenario: Reader copies the README or quick-start Docker command on alpha day

- **WHEN** a reader runs the `docker volume create`, `chown`, and
  `docker run` commands from `README.md`, `docs-site/docs/quick-start.md`,
  or `docs-site/docs/self-hosting/install.md` against the prerelease image
- **THEN** the command references an explicit prerelease tag
  (`ghcr.io/burgdev/testorama:v0.1.0-alpha.2`) with `serve` appended,
  starts the server with `/healthz`, `/readyz`, `/api/v1/health`, and the
  embedded web UI answering HTTP 200, and states the tag policy beside the
  first pull command

#### Scenario: No user-facing pull command or embedded compose example names `:latest`

- **WHEN** `docs-site/`, `README.md`, and embedded `examples/` files are
  scanned for Testorama image references
- **THEN** zero pull commands or compose `image:` fields reference
  `:latest` or an untagged `ghcr.io/burgdev/testorama*` image, and
  illustrative release upgrade tags carry the `v` prefix matching
  `.github/workflows/release.yml`

#### Scenario: The README and the handbook agree on the port and the fetch

- **WHEN** a reader compares `README.md`'s Docker quick start with
  `docs-site/docs/quick-start.md`, and reads the recipes
  `docs-site/docs/send-results/ci.md` embeds from `examples/ci/`
- **THEN** both quick starts publish `127.0.0.1:8080:8080` with
  `TESTORAMA_ADDR=0.0.0.0:8080` and pin the same prerelease tag, the
  only `8670` in `README.md` is the sentence naming the developer demo
  recipe's port, and every embedded recipe that fetches from the
  repository names a pinned tag and no `releases/latest` URL

## ADDED Requirements

### Requirement: The Kubernetes page matches the images and states the replica truth
The handbook SHALL carry a Kubernetes page
(`docs-site/docs/self-hosting/kubernetes.md`) in the handbook's
Self-hosting sidebar and in the documentation index, written from the
shipped artifacts and never from one deployment: no hostname, project
name or secret layout of a real deployment appears on it. Its
Deployment SHALL match the images and the binary: the server image as
uid 65532 with a read-only root filesystem and writable mounts for the
OS temp directory (with S3 storage every object put is spooled through
it first — `(*S3).Put` calls `spoolHash`, `internal/storage/s3.go`) and
for the tus staging directory (`TESTORAMA_TUS_STAGING_DIR`);
`TESTORAMA_ADDR=0.0.0.0:8080`, since the binary's default is a
loopback address with a kernel-picked port (`Config.Addr`,
`internal/config`); the `Recreate` strategy while `serve` migrates at
boot; `httpGet` probes on `/healthz` (liveness) and `/readyz`
(readiness) on port 8080; a Postgres database created in the `C`
collation (the `CREATE DATABASE … TEMPLATE template0` statement of the
database page, the `postgres` image's `POSTGRES_INITDB_ARGS`, or
CloudNativePG's `bootstrap.initdb` `localeCollate` and `localeCType`);
an S3 store addressed with `pathstyle=1`; single sign-on as a public
PKCE client with the redirect URI `/api/v1/auth/oidc/callback` and no
client secret (at Zitadel: the application type User Agent, the
authentication method None); and the web UI as the single binary's own
on 8080 or as the `testorama-ui` image (uid 101, port 8080, `/tmp` and
`/etc/nginx/conf.d` writable at start) behind the server.

The page SHALL state the replica truth as the code stands, each clause
cited by symbol:

- **Migrations take no cross-instance lock.** `serve` migrates before
  it binds (`migrateAtBoot`, `internal/commands/full`) and
  `(*db.DB).Migrate` builds goose's provider with no locker
  (`internal/db`): pods that boot together on a new schema race one
  migration, and a rolling update serves the old image on the new
  schema while the new pod migrates.
- **Background jobs run on exactly one replica at a time**: each pass
  claims a database lease under a heartbeat (`(*Registry).RunOnce`,
  `internal/ops`), whichever replica wins it. A remote import's live
  status is read in full only from the replica that runs it; any other
  replica answers from its database row (`handleRemoteImportStatus`
  falling back to `writeImportJobDurable`, `internal/server`).
- **An abandoned live test run is finished by a claim-shaped update**
  (`(*Manager).finishTimedOut`, `internal/live`): the replica that
  loses the claim changes nothing.
- **Live events reach every replica**: each tails the event outbox,
  and on Postgres `TESTORAMA_SSE_NOTIFY=auto` (the default) adds
  LISTEN/NOTIFY (`internal/live/bridge.go`).
- **Sessions and API keys are database rows** hashed with
  `TESTORAMA_KEY_PEPPER` (`internal/auth/sessions.go`): every replica
  runs the same pepper and, when set, the same admin token; per-IP
  rate limits count per replica (`IPRateLimiter`, `internal/auth`).
- **The tus staging directory is one replica's local disk**
  (`(*Server).tusStagingDir`, `internal/server/tus.go`; with S3
  storage the default is the OS temp directory, with a boot warning).
  A creation answers a relative URL, so behind a load balancer a
  resume may reach another replica: with per-replica staging that
  replica answers 404 and the client starts the upload again; with
  `TESTORAMA_TUS_STAGING_DIR` on a volume every replica mounts, any
  replica continues any upload (tusd's file locker takes advisory file
  locks beside the staged files). Batch uploads never touch it.
- **Single sign-on and the hosted MCP endpoint keep their state in
  memory**: a sign-in round-trip's PKCE verifier exists only on the
  replica that started it (`internal/auth/oidc.go`), and the hosted
  MCP transport's sessions likewise (`internal/mcp/hosted.go`); with
  more than one replica the ingress keeps a client's requests on one
  replica, or a sign-in fails at its callback.

The page SHALL then state the count as what the code does today, with
its conditions and never as a promise: on Postgres and S3, two or more
replicas run against one database and one bucket — with migrations run
once — at two or more replicas through the migrate Job and
`--no-migrate` ([Upgrade](upgrade.md#controlled-migrations-fleets));
`Recreate` alone only keeps the old binary off the new schema, because
the new pods boot together and each migrates — with
`TESTORAMA_TUS_STAGING_DIR` on a volume every replica can mount at once
(ReadWriteMany — an `emptyDir` is one pod's, a ReadWriteOnce PVC one
node's) when an interrupted resumable upload must survive a replica
change (per-replica staging otherwise, accepting a restart from byte
zero); and with session affinity for single sign-on and the hosted MCP
endpoint, a deployment requirement of two or more replicas today (the
sign-in state is in memory by a recorded decision). On SQLite, one
replica (a code fact: one writer on a local file); on `fs://` storage,
one replica as a deployment fact — the database file and the blobs are
the pod's own (`fs://` on a shared volume is not a tested setup).
Postgres and S3 are the path to more.

#### Scenario: A reader applies the page's Deployment
- **WHEN** a reader applies the page's Deployment, environment and
  probes with the image tag it names
- **THEN** the pod runs as uid 65532 with a read-only root filesystem
  and writable temp and staging mounts, `/readyz` answers 200 on port
  8080, and every variable, port and path the page shows is one the
  binary reads

#### Scenario: A reader asks whether a second replica is supported
- **WHEN** a reader reads the page's replica section against the code
- **THEN** it names the per-replica facts (unlocked migrations, local
  tus staging, in-memory sign-in state, a remote import's live status),
  the secrets every replica shares, and what the code supports today
  per storage backend with its conditions, each clause citing the
  symbol it was read from

### Requirement: The monitoring page documents the scrape and the alerts the metrics support
The monitoring page SHALL document the Prometheus scrape of `/metrics`
with the global scrape token: `TESTORAMA_METRICS_TOKEN` set on the
server and read by the scraper from a Secret — one Prometheus scrape
configuration and one ServiceMonitor whose endpoint carries an
`authorization` of type `Bearer` naming the Secret — and SHALL say
that the admin token also answers the scrape but never belongs in a
scrape configuration, and that a project-scoped key never does
(`(*Server).scrapeAuth`, `internal/server/routes_obs.go`). It SHALL
keep `/healthz` as liveness and `/readyz` as readiness. Its alerts — a
short list — SHALL each be written on a metric name the binary
registers (`NewMetrics`, `internal/obs/metrics.go`, and the scrape-time
collectors of `internal/obs/collector.go`) with the label values the
binary writes, and SHALL read a missing instance as
`absent(testorama_up)`, never `testorama_up == 0` (the gauge is set to
1 once and never to 0).

#### Scenario: An operator writes the scrape from the page
- **WHEN** an operator applies the page's scrape configuration or
  ServiceMonitor with the token of a Secret holding the server's
  `TESTORAMA_METRICS_TOKEN`
- **THEN** Prometheus scrapes `/metrics` with a 200, and the page has
  named the admin token as the credential that never goes into the
  configuration

#### Scenario: An alert names a registered metric
- **WHEN** the metric names of the page's alerts are compared with the
  names `NewMetrics` registers and the collectors add
- **THEN** every name is registered (a name planted in an alert that
  the binary does not register fails the comparison), and the
  liveness alert reads `absent(testorama_up)`

### Requirement: The handbook states which code it tracks and which address the banner prints
The documentation index SHALL state, in one line, that the handbook
tracks `main`, not a shipped image: the pages are built from the
development branch on every push, a tagged release may lack what a
page describes, and the `:edge` image is the one that follows `main`.
The team-setup page's bind example SHALL keep its line
(`http://0.0.0.0:8080`) and gain one note: the banner prints the
address the listener reports, so a dual-stack host prints
`http://[::]:8080` for the same bind (`listenerURL`,
`internal/commands/full/serve.go`;
`TestServingBannerStatesTheRealBindAddress`).

#### Scenario: A reader on a release meets a page ahead of it
- **WHEN** a reader on a tagged release opens the documentation index
- **THEN** the index says the pages track `main`, so the reader knows
  to run `:edge` for what a page describes or to read the pages at
  the release's tag in the repository

#### Scenario: A reader's banner differs from the page's line
- **WHEN** a reader starts `./testorama serve --addr 0.0.0.0:8080` on
  a dual-stack host and compares the banner with the team-setup
  example
- **THEN** the page's note explains `http://[::]:8080` as the same
  bind, and the example line itself is unchanged
