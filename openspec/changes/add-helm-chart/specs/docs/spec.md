# docs Specification (delta)

## MODIFIED Requirements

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

THE PAGE SHALL ALSO CARRY A `With Helm` SECTION (the anchor
`#with-helm`, after "The Deployment"), the documentation of the
repository's Helm chart (`deploy/helm/testorama/`; the `ci-release`
letters on the chart): what the chart is and is not — one chart
installed from a checkout of the repository at the release tag, no
chart repository, Postgres, the S3 store and the identity provider
the operator's; the install and the upgrade (the migrate Job's hook
runs at the new image BEFORE the rollout and the pods boot with
`--no-migrate`, the old pods serving the new schema for the seconds
between; a failed migration stops the release before the pods move, the database keeping the migrations already applied (re-run after the fix); `helm rollback`
cannot undo a schema); the values that matter in one block; the
Secrets table (the four default names and their keys, and the two optional Secrets without a default); replicas,
the tus claim and the PodDisruptionBudget; the Ingress stub and the
trusted proxies; the chart version against
`appVersion` — written under the page's own law (no hostname of a
real deployment) with the page's one tag value.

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
- **Single sign-on keeps its state in the database**: a sign-in
  round-trip's state — the PKCE verifier, the redirect URI, the next
  path, the issuer — is a row of `oidc_flow_states`, written when the
  flow starts — its verifier sealed with a key derived from
  `TESTORAMA_KEY_PEPPER`, the pepper every replica shares for sessions
  — and deleted at its callback (`(*OIDCStateStore).Put` and `.Take`,
  `internal/auth/oidc_state.go`), single-use by deletion; any
  replica finishes a sign-in another replica started, and single
  sign-on needs no session affinity.
- **The hosted MCP endpoint keeps its sessions in the database**: an
  MCP session — the SHA-256 digest of its session id, its created and
  last-seen times — is a row of `mcp_sessions`, written when a client
  initializes and deleted when it terminates or idles out (thirty
  minutes; `(*MCPSessionStore).Generate` and `.Validate`,
  `internal/mcp/session_store.go`); any replica serves a session
  another replica started, and the hosted MCP endpoint needs no
  session affinity (each replica still sweeps its own transport
  memory on the same TTL).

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
zero); and with no session affinity — single sign-on's state and the
hosted MCP endpoint's sessions are database rows. On SQLite, one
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
  tus staging, a remote import's live status) and the two session
  states that live in the database (the sign-in state, the MCP
  sessions),
  the secrets every replica shares, and what the code supports today
  per storage backend with its conditions, each clause citing the
  symbol it was read from

#### Scenario: A reader installs the chart from the page
- **WHEN** a reader clones the repository at the tag the page names and
  runs the page's `helm upgrade --install` with a values file shaped by
  the page's block and the page's Secrets created
- **THEN** the migrate Job runs at the tag's image before the Deployment
  rolls out, the pods boot with `--no-migrate`, `/readyz` answers on the
  Service's port named `http`, and the section names every value and
  Secret it used; the section removed, a Secret's name gone, a pasted
  hostname of the reported deployment, a Copy button under 44 px at 390,
  or a page that pans at a phone width fails the pin
