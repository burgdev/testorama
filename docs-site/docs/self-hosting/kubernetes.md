# Kubernetes

Testorama on Kubernetes from plain manifests or the Helm chart: the
single-binary image as
one Deployment and one Service, Postgres in the `C` collation, an S3
store with path style, single sign-on as a public client — and what the
code supports when you run more than one replica. The concepts are the
single-box ones ([Install](install.md),
[Configuration](configuration.md)); this page translates them. The
scrape and the alerts live in [Monitoring](monitoring.md), the migrate
Job in [Upgrade](upgrade.md#controlled-migrations-fleets).

## The Deployment

The image is the single binary (the web UI embedded) at a pinned tag;
its entrypoint is the bare binary, so `serve` is the argument. The
container runs as uid 65532 (the distroless `nonroot` user) on a
read-only root filesystem; two `emptyDir`s give it the two places it
writes to; and the binary's default bind is a loopback with a random
port, so the address is set explicitly:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: testorama
  labels: { app.kubernetes.io/name: testorama }
spec:
  replicas: 1
  strategy:
    type: Recreate        # every old pod exits before a new one boots — see Migrations
  selector:
    matchLabels: { app.kubernetes.io/name: testorama }
  template:
    metadata:
      labels: { app.kubernetes.io/name: testorama }
    spec:
      terminationGracePeriodSeconds: 60   # a stop takes up to 49 s
      securityContext:
        runAsUser: 65532
        runAsGroup: 65532
        runAsNonRoot: true
        seccompProfile: { type: RuntimeDefault }
      containers:
        - name: testorama
          image: ghcr.io/burgdev/testorama:v0.1.0-alpha.5
          args: ["serve"]
          ports:
            - { name: http, containerPort: 8080 }
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities: { drop: ["ALL"] }
          env:
            - name: TESTORAMA_ADDR
              value: "0.0.0.0:8080"
            - name: TESTORAMA_BASE_URL
              value: "https://testorama.example.com"
            - name: TESTORAMA_TRUSTED_PROXIES
              value: "10.0.0.0/8"       # the ingress's address range
            - name: TESTORAMA_AUTH
              value: "keys"
            - name: TESTORAMA_DB
              valueFrom: { secretKeyRef: { name: testorama-db, key: url } }
            - name: TESTORAMA_STORAGE
              value: "s3://testorama?region=us-east-1&endpoint=https://s3.example.internal&pathstyle=1"
            - name: TESTORAMA_TUS_STAGING_DIR
              value: "/data/tus-staging"
            - name: TESTORAMA_OIDC_ISSUER_URL
              value: "https://idp.example.com"
            - name: TESTORAMA_OIDC_CLIENT_ID
              valueFrom: { secretKeyRef: { name: testorama-oidc, key: client-id } }
            - name: TESTORAMA_KEY_PEPPER
              valueFrom: { secretKeyRef: { name: testorama, key: key-pepper } }
            - name: AWS_ACCESS_KEY_ID
              valueFrom: { secretKeyRef: { name: testorama-s3, key: access-key-id } }
            - name: AWS_SECRET_ACCESS_KEY
              valueFrom: { secretKeyRef: { name: testorama-s3, key: secret-access-key } }
          volumeMounts:
            - { name: tmp, mountPath: /tmp }
            - { name: data, mountPath: /data }
          livenessProbe: { httpGet: { path: /healthz, port: 8080 }, periodSeconds: 10 }
          readinessProbe: { httpGet: { path: /readyz, port: 8080 }, periodSeconds: 10, failureThreshold: 3 }
      volumes:
        - { name: tmp, emptyDir: {} }
        - { name: data, emptyDir: {} }
---
apiVersion: v1
kind: Service
metadata:
  name: testorama
  labels: { app.kubernetes.io/name: testorama }
spec:
  selector: { app.kubernetes.io/name: testorama }
  ports:
    - { name: http, port: 80, targetPort: 8080 }
```

- **`terminationGracePeriodSeconds: 60`** gives a stop its time: on
  `SIGTERM` the server drains its requests and closes its planes, up to
  49 s in the worst case, and Kubernetes' default of 30 s would kill the
  pod first.
- **`/tmp`** is the OS temp directory. With S3 storage every object put
  is spooled through it first (`(*S3).Put` calls `spoolHash`,
  `internal/storage/s3.go`), and a remote import stages its fetched
  files there too (bounded by its caps): size the pod's ephemeral
  storage for the largest upload in flight.
- **`/data`** holds the tus staging directory
  (`TESTORAMA_TUS_STAGING_DIR`): the bytes of resumable uploads until
  they are promoted into the bucket ([Replicas](#replicas)).

Nothing else is written: the server needs no config file (environment
only), and the secrets arrive through `secretKeyRef` —
`TESTORAMA_KEY_PEPPER` always (without it each process makes up its own,
and keys die with the restart), `TESTORAMA_ADMIN_TOKEN` when you use it,
the S3 credentials and the database URL.

## With Helm

The repository ships one Helm chart at `deploy/helm/testorama/` — one
chart, no subchart, no library dependency — and a production-shaped
values file beside it, `deploy/helm/values.production.yaml`, an example
to copy from. The chart deploys the server image alone (the web UI is
embedded; the `testorama-ui` image's optional Deployment above is not
the chart's), and it renders no Secret, ConfigMap or ServiceAccount:
every secret is a `secretKeyRef` to a Secret you create, and Postgres,
the S3 store and the identity provider stay yours (the sections above).
The chart is not published — no chart repository, no OCI artifact — so
it installs from a checkout at the release tag:

```bash
git clone --depth 1 --branch v0.1.0-alpha.5 https://github.com/burgdev/testorama
cd testorama
helm upgrade --install testorama ./deploy/helm/testorama \
  --namespace testorama --create-namespace \
  -f deploy/helm/testorama/values.yaml
```

Preview the manifests without touching the cluster with `helm template
testorama ./deploy/helm/testorama`; to run an image the chart does not
name, pass `--set image.tag=v0.1.0-alpha.5` — by default the chart pulls
its own `appVersion`, a tag that exists at every release.

**Upgrades run the migration before the rollout.** The chart annotates a
migrate Job `pre-install,pre-upgrade` (the hook): on every install and
upgrade Helm runs it at the new image first — `args: ["migrate"]`, the
database URL from the same Secret and nothing else (`backoffLimit: 0`:
a failure fails the release) — and only then replaces the pods, which
boot with `serve --no-migrate`: one migrator at any replica count
([Controlled migrations](upgrade.md#controlled-migrations-fleets)). The
old pods keep serving for the seconds between the hook's completion and
the recreate. A failed migration stops the release before any pod moves,
and the database keeps the migrations already applied: fix the cause and
re-run the upgrade. `helm rollback` brings the old binary back on that
schema but cannot undo a schema (the Upgrade page's law).

The values that matter — every default is this page's manifest, and the
rest is commented in `values.yaml`:

```yaml
replicaCount: 1                  # more only under the Replicas conditions below
image:
  tag: ""                        # empty = the chart's appVersion (the release tag)
auth:
  mode: keys                     # TESTORAMA_AUTH
  keyPepper:
    existingSecret: testorama    # key key-pepper — TESTORAMA_KEY_PEPPER, always set
database:
  existingSecret: testorama-db   # key url — TESTORAMA_DB
storage:
  url: s3://testorama?region=us-east-1&endpoint=https://s3.example.internal&pathstyle=1
oidc:
  enabled: false                 # single sign-on: both or neither (above)
  issuerUrl: ""
baseUrl: ""                      # the public URL, with a proxy or an Ingress
trustedProxies: []               # the ingress's address range
migrations:
  enabled: true                  # false: no Job, a plain serve that migrates at boot
persistence:
  existingClaim: ""              # a ReadWriteMany claim for the tus staging at 2+ replicas
podDisruptionBudget:
  enabled: false                 # at one replica a budget would block every drain
ingress:
  enabled: false
resources: {}                    # you size the pod; /tmp spools every S3 put
```

The Secrets the chart reads by name — create them before `helm upgrade`:

| Secret | Keys | Feeds |
|---|---|---|
| `testorama-db` | `url` | `TESTORAMA_DB` |
| `testorama` | `key-pepper` | `TESTORAMA_KEY_PEPPER` (always) |
| `testorama-s3` | `access-key-id`, `secret-access-key` | `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` |
| `testorama-oidc` | `client-id` | `TESTORAMA_OIDC_CLIENT_ID` (single sign-on on) |
| your name — no default | `admin-token` | `TESTORAMA_ADMIN_TOKEN` (optional) |
| your name — no default | `token` | `TESTORAMA_METRICS_TOKEN` (optional) |

At more than one replica the [Replicas](#replicas) section's conditions
apply unchanged: set `persistence.existingClaim` to a claim every
replica can mount at once (ReadWriteMany) so any replica continues any
upload, and note the Service carries no session affinity at any count.
Turn the PodDisruptionBudget on (`podDisruptionBudget.enabled` with one
of its two keys) — the production-shaped file turns it on at two
replicas with `maxUnavailable: 1`.

The Ingress stub routes one host to the Service (`ingress.enabled`;
`ingress.host` is required while enabled, the class name and your
annotations verbatim, a TLS list). The live event stream needs the
proxy's buffering off and a long read timeout — at nginx,
`nginx.ingress.kubernetes.io/proxy-buffering: "off"` and
`nginx.ingress.kubernetes.io/proxy-read-timeout: "3600"`, the two
annotations the production-shaped file carries — and `trustedProxies`
names the ingress's range so the rate limiter and the audit log see
client addresses.

**The chart's version is the chart's own** (`Chart.yaml`'s `version`):
it moves only when the chart's templates or values change — a patch for
a fix that keeps every value's name and meaning, a minor for a new
template or value, a major for a removed or renamed value or a changed
default behaviour — and an app release that changes nothing under
`deploy/helm/` leaves it. `appVersion` is the release tag with its `v`,
bumped by hand in the commit ahead of each cut, and it is the image tag
a default install pulls.

## Probes

`/healthz` is liveness: `handleHealthz` answers from the first
microsecond the listener exists and consults nothing. `/readyz` is
readiness: `handleReadyz` runs `obs.Readiness.Check` — a database ping,
a storage HEAD probe, config validity, migration currency — and answers
503 with a reason code (`db-ping`, `storage-unreachable`,
`config-invalid`, `migrations-behind-binary`). Route traffic on
readiness; never restart on it ([Monitoring](monitoring.md#health-checks)).

## Postgres in the C collation

Create the database with `LC_COLLATE 'C' LC_CTYPE 'C' TEMPLATE template0`
([Database and storage](database-storage.md)). Three spellings: that
`CREATE DATABASE` statement, run once (it works on any Postgres); the
official `postgres` image's `POSTGRES_INITDB_ARGS:
"--encoding=UTF8 --lc-collate=C --lc-ctype=C"`; CloudNativePG's
`bootstrap.initdb` with `localeCollate: C` and `localeCType: C` (their
defaults). The server warns on every boot while `lc_collate` is not `C`
(`warnNonCCollation`): ids then sort by locale — slower, and not
byte-wise.

## S3 with path style

`TESTORAMA_STORAGE` takes
`s3://<bucket>/<prefix>?region=<region>&endpoint=<url>&pathstyle=1` for a
self-hosted S3-compatible store (MinIO, Garage, …); the credentials are
`AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` from a Secret. With S3
there is no local volume, and the disk-cap alarm is off.

## Single sign-on as a public PKCE client

`TESTORAMA_OIDC_ISSUER_URL` and `TESTORAMA_OIDC_CLIENT_ID` (both or
neither) with `TESTORAMA_AUTH=keys`. Register the application as a
public client — authorization code with PKCE, no client secret anywhere
in the config — with the redirect URI
`https://<host>/api/v1/auth/oidc/callback`. At Zitadel that is the
application type **User Agent** (the setup helper registers **Web**; both are verified) with the authentication method **None**
([Authentication](auth.md#single-sign-on-oidc)).

## The web UI and the ingress

The single binary serves the UI on 8080 (the Deployment above). To
serve it separately, run the `testorama-ui` image in its `proxy`
variant as a second Deployment in front of the server: uid 101, port
8080, and two writable paths at start — `/tmp` (the pid, the temp
directories, the runtime `env.js`) and `/etc/nginx/conf.d` (the variant
its entrypoint installs, `docker/ui-init.sh`) — so a read-only root
filesystem there needs `emptyDir`s on both
([Reverse proxies](reverse-proxy.md)). `TESTORAMA_BASE_URL` is the public
URL; `TESTORAMA_TRUSTED_PROXIES` names the ingress's range so the rate
limiter and the audit log see client addresses; the live event stream
needs the proxy's buffering off and a long read timeout.

## Migrations

`serve` migrates before it binds (`migrateAtBoot`,
`internal/commands/full/serve.go`), and the migrator takes no
cross-instance lock: `(*db.DB).Migrate` builds goose's provider with no
locker (`internal/db/db.go`), and goose's version table has no
uniqueness on `version_id` — a read-before-apply list, not a guard.
`Recreate` makes every old pod exit before a new one boots (no old
binary serves the new schema) — but the new pods boot together and each
migrates, so at two or more replicas run the migrate Job and start the
pods with `--no-migrate`
([Upgrade](upgrade.md#controlled-migrations-fleets)). Adding a replica of
the image already running applies nothing: goose's `Up` returns when
nothing is pending.

## Replicas

What the code does today, clause by clause — a statement of the code
with its conditions, not a promise:

- **Migrations** take no cross-instance lock (above): pods that boot
  together on a new schema race one migration, and a rolling update
  serves the old image on the new schema while the new pod migrates.
- **Background jobs run on exactly one replica at a time**: every pass
  claims a database lease under a heartbeat (`(*Registry).RunOnce`,
  `internal/ops/jobs.go`), whichever replica wins. A remote import's
  live status is read in full only from the replica that runs it; any
  other replica answers from its database row (`handleRemoteImportStatus`
  and `writeImportJobDurable` in `routes_remoteimport.go`; the progress
  itself rides the outbox to every replica).
- **An abandoned live test run** is finished by a claim-shaped update
  (`(*Manager).finishTimedOut`, `internal/live/finisher.go`): the
  replica that loses the claim changes nothing.
- **Live events reach every replica**: each tails the event outbox, and
  on Postgres `TESTORAMA_SSE_NOTIFY=auto` (the default) adds
  LISTEN/NOTIFY (`internal/live/bridge.go`).
- **Sessions and API keys are database rows** hashed with
  `TESTORAMA_KEY_PEPPER` (`internal/auth/sessions.go`): every replica
  runs the same pepper and, when set, the same admin token. Per-IP rate
  limits count per replica (`IPRateLimiter`).
- **The tus staging directory is one replica's local disk**
  (`(*Server).tusStagingDir`, `internal/server/tus.go`: explicit
  `TESTORAMA_TUS_STAGING_DIR`, else `tus-staging` inside the fs storage
  root, else the OS temp directory, with a boot warning). A creation
  answers a relative URL, so behind a load balancer a resume may reach
  another replica: with per-replica staging that replica answers 404 and
  the client starts the upload again; with `TESTORAMA_TUS_STAGING_DIR` on
  a volume every replica can mount at once (ReadWriteMany — an
  `emptyDir` is one pod's, a ReadWriteOnce PVC one node's), any replica
  continues any upload (tusd's file locker takes advisory file locks
  beside the staged files). Batch uploads never touch it: the `testo`
  clients route files above `--tus-threshold` (10 MB by default) through
  tus.
- **Single sign-on keeps its state in the database**: a sign-in
  round-trip's state — the PKCE verifier, the redirect URI, the next
  path, the issuer — is a row of `oidc_flow_states`, written when the
  flow starts — its verifier sealed with a key derived from
  `TESTORAMA_KEY_PEPPER`, the pepper every replica shares for sessions —
  and deleted at its callback (`(*OIDCStateStore).Put` and `.Take`,
  `internal/auth/oidc_state.go`), single-use by deletion; any replica
  finishes a sign-in another replica started, and single sign-on needs
  no session affinity.
- **The hosted MCP endpoint keeps its sessions in the database**: an
  MCP session — the SHA-256 digest of its session id, its created and
  last-seen times — is a row of `mcp_sessions`, written when a client
  initializes and deleted when it terminates or idles out (thirty
  minutes; `(*MCPSessionStore).Generate` and `.Validate`,
  `internal/mcp/session_store.go`); any replica serves a session
  another replica started, and the hosted MCP endpoint needs no
  session affinity (each replica still sweeps its own transport
  memory on the same TTL).

**The count.** On Postgres and S3, two or more replicas run against one
database and one bucket — with migrations run once at two or more
replicas through the migrate Job and `--no-migrate` (`Recreate` alone
only keeps the old binary off the new schema, because the new pods boot
together and each migrates); with `TESTORAMA_TUS_STAGING_DIR` on a
ReadWriteMany volume when an interrupted resumable upload must survive a
replica change (per-replica staging otherwise, accepting a restart from
byte zero); and with no session affinity — single sign-on's state and
the hosted MCP endpoint's sessions are database rows. On SQLite, one
replica (one
writer on a local file); on `fs://` storage, one replica as a deployment
fact: the blobs are the pod's own (`fs://` on a shared volume is not a
tested setup). Postgres and S3 are the path to more.
