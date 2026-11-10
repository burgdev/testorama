# Configure the server

Set every knob of the Testorama server with environment variables — the
single static binary has no config file yet (config-as-code lands with the
`add-auth-config` change). This page lists what exists today, from
`internal/config` and the CLI.

**Prefer a file over env spray?** A `testorama.toml` now covers these
same knobs — see [Configure with testorama.toml](configuration.md)
(env still wins over the file).

**Prerequisites:** a way to set env vars for the server process (`export`,
`docker run -e`, a unit file). Restart the server to apply changes.

## The full knob list

| Name | Default | Effect |
| --- | --- | --- |
| `TESTORAMA_ADDR` | `127.0.0.1:0` | HTTP listen address — loopback on a random free port; the full bound URL is logged at boot (`serve --addr` overrides) |
| `TESTORAMA_AUTH` | `none` | Auth mode: `none` \| `single-admin` \| `keys`. `none` is safe with the loopback default bind; a non-loopback bind with `none` is refused at boot (see below) |
| `TESTORAMA_OIDC_ISSUER_URL` | *(off)* | OIDC single sign-on issuer (`https://sso.example.com`, realm paths fine). Set together with the client id — http is allowed only for loopback test issuers; needs `auth.mode` `keys` or `single-admin` (the login plane). See [Connect LLM agents](mcp.md#single-sign-on-oidc-for-browser-sessions) |
| `TESTORAMA_OIDC_CLIENT_ID` | *(off)* | OIDC client id at the issuer — a PUBLIC client (PKCE); there is deliberately no client-secret knob |
| `TESTORAMA_OIDC_SCOPES` | `openid,profile,email` | Comma-separated scopes requested at the authorize endpoint; must include `openid` |
| `TESTORAMA_OIDC_ALLOW_MISSING_EMAIL_VERIFIED` | `false` | OIDC: accept issuers whose userinfo omits `email_verified` (an explicit `false` refuses always). Only for issuers known never to send the claim |
| `TESTORAMA_AUTH_INSECURE_BIND` | `0` | Explicit opt-in: allow `auth=none` on a non-loopback bind (trusted intranets / reverse-proxy-fronted containers only). `serve --insecure` is the CLI spelling |
| `TESTORAMA_DB` | `sqlite://data/testorama.db` | Database: `sqlite://<path>` or a Postgres DSN `postgres://…` |
| `TESTORAMA_STORAGE` | `fs://data` | Storage backend: `fs://<dir>` or `s3://bucket/prefix` with `?region=…&endpoint=…&pathstyle=1` |
| `TESTORAMA_MAX_BODY` | `100` (MB) | Cap on one upload request body; over → `413 body-too-large` |
| `TESTORAMA_MAX_FILE` | `50` (MB) | Cap on one file inside an upload (zip entry or multipart part) |
| `TESTORAMA_MAX_PARTS` | `20000` | Cap on multipart part count per upload |
| `TESTORAMA_ZIP_FACTOR` | `10` | Zip-bomb guard: total uncompressed content ≤ factor × body cap |
| `TESTORAMA_DISK_CAP` | `0.9` | Disk alarm ratio for the storage volume, in `(0,1]`; at/over → ingest pauses with `507 disk-full` |
| `TESTORAMA_AUTO_CREATE_PROJECTS` | `true` | Create the project row on first ingest; `false` → unknown project is `404 project-not-found` |
| `TESTORAMA_MIGRATE_ON_BOOT` | `true` | Run DB migrations at boot (the zero-ops default). `0`/`false` opts out for controlled-migration deploys — run `testorama migrate` out-of-band (migrate Job / InitContainer) and boot replicas with `serve --no-migrate`; a behind database still boots, queries on missing columns fail at runtime (see [below](#controlled-migrations)) |

Malformed numeric values (e.g. `TESTORAMA_MAX_BODY=big`) fail loudly at boot;
a `TESTORAMA_DISK_CAP` outside `(0,1]` does too. Never a silent fallback.

### Retention and maintenance jobs

The retention ladder (spec 03) purges old data nightly — attachments.large
→ attachments → raw.passed → raw.failed → result rows → testRun rows;
aggregates live forever. Env overrides (days; `0` = that layer keeps
forever):

| Env | Default | Meaning |
| --- | --- | --- |
| `TESTORAMA_RETENTION_ATTACHMENTS_LARGE_DAYS` | `7` | Attachment blobs over the large size (below) |
| `TESTORAMA_RETENTION_ATTACHMENTS_DAYS` | `30` | All attachment blobs |
| `TESTORAMA_RETENTION_RAW_PASSED_DAYS` | `14` | Raw of passed/skipped results |
| `TESTORAMA_RETENTION_RAW_FAILED_DAYS` | `180` | Raw of failed/broken/unknown results |
| `TESTORAMA_RETENTION_RESULT_GRACE_DAYS` | `30` | Result rows outlive their raw TTL by this grace |
| `TESTORAMA_RETENTION_TESTRUN_DAYS` | `365` | Test run metadata rows |
| `TESTORAMA_RETENTION_LARGE_SIZE_MB` | `10` (MB) | The "large attachment" threshold |

The job set (registry: `gc`, `audit-prune`, `quota`; per-run overrides
below, all durations Go-style, `0` disables the in-process schedule —
`testorama admin job run <name> [--dry-run]` stays first-class for
central scheduling):

| Env | Default | Meaning |
| --- | --- | --- |
| `TESTORAMA_GC_INTERVAL` | `24h` | GC cadence (ladder purge + blob sweep) |
| `TESTORAMA_GC_AT` | `02:00` | Wall-clock anchor, `HH:MM` local; `off` = plain interval from boot |
| `TESTORAMA_QUOTA_INTERVAL` | `1h` | Per-project quota check cadence |

`audit-prune` has no env knobs — audit-log retention (180 d default,
1 h cadence) rides the registry defaults. Per-project keep rules (config
dir) protect attachments through the GC walk.

## Run with a different address and database

```console
$ TESTORAMA_ADDR=:9000 \
    TESTORAMA_AUTH=keys \
    TESTORAMA_DB=sqlite:///var/lib/testorama/testorama.db \
    ./bin/testorama serve
testorama: serving on http://127.0.0.1:9000 (db=sqlite storage=fs auth=keys)
```

`testorama serve --addr :9000` does the same as `TESTORAMA_ADDR` and wins if
both are set. SQLite keeps a WAL next to the DB file (`testorama.db-wal`);
back up both together (see [Self-host](../tutorials/self-host.md)).

Note the bind story in that output: `:9000` listens on **every** interface,
and the banner shows the loopback URL you can always open — but a
non-loopback bind needs auth on. The default (`127.0.0.1:0`) is
loopback-only, auth-free, on a kernel-picked port, so a bare `serve` is
safe out of the box.

### Binding off localhost: auth on, or an explicit opt-in

Auth mode `none` plus a non-loopback bind is a boot error naming every
fix. Your options, in order of preference:

1. **Enable auth** — `TESTORAMA_AUTH=keys` (then create an API key) or
   `TESTORAMA_AUTH=single-admin` with `TESTORAMA_ADMIN_TOKEN`.
2. **Keep the bind loopback** — put a reverse proxy on the same box that
   forwards to `127.0.0.1:PORT` and terminates TLS itself.
3. **Opt in explicitly** — trusted intranets or proxy-fronted containers
   where the reverse proxy owns auth: `testorama serve --insecure`, or
   `TESTORAMA_AUTH_INSECURE_BIND=1`, or `auth.insecure_bind = true` in
   `testorama.toml`. The opt-in logs a prominent `WARN` at boot
   (`auth=none on non-loopback — ensure this network is trusted or a proxy
   provides auth`) so the choice is visible in every log review. Anything
   office- or internet-reachable should use option 1 instead.

`/metrics` keeps its scrape token in every mode — the opt-in never opens
the metrics plane.

## Use Postgres instead of SQLite

```console
$ TESTORAMA_DB='postgres://user:pass@db.local:5432/testorama?sslmode=require' \
    TESTORAMA_ADDR=127.0.0.1:8080 \
    ./bin/testorama serve
testorama: serving on http://127.0.0.1:8080 (db=postgres storage=fs auth=none)
```

Same behavior, more concurrent writers (SQLite serializes writers on one box;
Postgres takes a test run-row lock per batch). Migrations run on boot for both.
You can apply them ahead of deploys without serving:

```console
$ TESTORAMA_DB='postgres://…' ./bin/testorama migrate
```

To make that ahead-of-deploy step the *default posture* for a fleet — so
replicas never migrate at all — see [controlled migrations](#controlled-migrations)
below.

### Create the Postgres database with the C collation (recommended)

Testorama's entity ids (`run_…`, `res_…`) are Crockford base32 strings
that sort correctly **byte-wise**. A locale-aware collation is slower on
id comparisons AND breaks that ordering. Create the database with the `C`
collation (and `template0`, so the choice is always honored):

```console
$ psql -c "CREATE DATABASE testorama LC_COLLATE 'C' LC_CTYPE 'C' TEMPLATE template0" \
    -d postgres
```

On boot the server checks `lc_collate` and warns when the database does
not use `C`: ids keep working, only ordering and comparison cost degrade.
UTF-8 encoding is untouched — all languages store and search exactly as
before (the `C` collation only governs sort/compare semantics; `ILIKE`
folding is ASCII-only, which the query plane already matches on SQLite).
SQLite needs nothing: its text comparison is byte-wise (`BINARY`) by
default.

## Controlled migrations

By default every `serve` boot migrates its own database — the zero-ops
single-binary contract. In cloud and rolling deploys that default cuts the
other way: N replicas racing one migration, and a version-skew window while
old and new images roll. Turn it off and own the migration as an explicit
deploy step — `server.migrate_on_boot = false` in `testorama.toml`, or
`TESTORAMA_MIGRATE_ON_BOOT=0`, or `serve --no-migrate` (the flag wins over
env/TOML, like `--addr`):

```toml
[server]
migrate_on_boot = false   # TESTORAMA_MIGRATE_ON_BOOT=0 · `serve --no-migrate`
```

The deploy recipe: run the migration **once, ahead of the replicas** — a
Kubernetes Job (gated before the rollout) or an InitContainer on every pod;
pick one, not both:

```yaml
# 1) The migrate step — once per release, same image version as the rollout.
apiVersion: batch/v1
kind: Job
metadata:
  name: testorama-migrate-1-8-0
spec:
  template:
    spec:
      restartPolicy: Never
      containers:
        - name: migrate
          image: testorama:1.8.0    # your registry/image, same version as the rollout
          args: ["migrate"]        # the standalone admin command
          env:                     # TESTORAMA_DB (the Postgres DSN) — same as serve
            - name: TESTORAMA_DB
              value: postgres://…
---
# 2) The replicas — same image, booting WITHOUT migrating: no N-replica
#    migration race, no version-skew window during the roll.
#    (Deployment → containers → args: ["serve", "--no-migrate"])
```

Every opt-out boot logs the skip loudly, carrying the schema the database
is on and the schema the binary ships — grep any replica log to see the
posture (and any skew) in log review:

```text
WARN migration skipped (server.migrate_on_boot=false) — schema must be migrated
     out-of-band via 'testorama migrate' … schema_version=26 binary_version=27
```

**The failure mode is honest, not guarded.** If the migrate Job never ran
(or ran an older image) and the database is behind, the server *still boots*;
the first queries touching missing columns fail with the migrator's own
`no such column` errors. There is deliberately no version guard at boot: the
migrator already owns versions, [`doctor`](../reference/index.md) and the
readiness probe [GET /readyz](../explanation/specs/11-observability.md)
already report `migrations-behind-binary` drift (a behind replica fails
`/readyz` — exactly the mechanism a k8s rollout uses to keep it out of
rotation), and a second guard in `serve` would duplicate that job — and
could refuse a boot over a schema gap no query actually touches. Alert on
the WARN line or `/readyz` instead.

## Store files in S3 (or MinIO, R2, B2…)

```console
$ TESTORAMA_STORAGE='s3://testorama-bucket/prod?region=eu-central-1' \
    ./bin/testorama serve
```

For self-hosted S3-compatible stores add `endpoint` and usually
`pathstyle=1`:

```console
$ TESTORAMA_STORAGE='s3://testorama/minio?endpoint=http://minio.local:9000&pathstyle=1'
```

Credentials come from env — `AWS_ACCESS_KEY_ID` + `AWS_SECRET_ACCESS_KEY`
(plus `AWS_SESSION_TOKEN` for temporary credentials), the same place the
rest of the product keeps its secrets. Region resolves from the URL's
`region=` parameter, then `AWS_REGION`/`AWS_DEFAULT_REGION`. The SDK's
full ambient chain — shared `~/.aws` files, IMDS instance profiles, web
identity, ECS container credentials — is opt-in with `ambient=1`:

```console
$ TESTORAMA_STORAGE='s3://my-bucket?region=eu-central-1&ambient=1' \
    ./bin/testorama serve
```

The ambient lane exists in the full `testorama` binary; the serverless
`testo-server` flavor ships env-key credentials only (it fails at boot
with a clear error naming the knob otherwise — the ambient chain is
~3MB of credential machinery the flavor deliberately does not carry).

One backend per install (no mixed mode). Note: with the S3 backend there is
no local volume, so the disk-cap alarm is off (no `disk` block in
`/api/v1/health` output).

## Size upload limits to your suites

Big video/trace attachments are the usual reason to raise limits — raise the
body cap, keep the zip guard tight:

```console
$ TESTORAMA_MAX_BODY=500 \
    TESTORAMA_MAX_FILE=200 \
    ./bin/testorama serve
```

What trips which limit (all answer `413`): a request body over the cap →
`body-too-large`; one zip entry or multipart file over the per-file cap →
`file-too-large`; more multipart parts than `TESTORAMA_MAX_PARTS` →
`too-many-parts`; a zip whose uncompressed content exceeds
`MAX_BODY × TESTORAMA_ZIP_FACTOR` → `zip-bomb`.

## Make projects explicit

CI-driven installs that must not conjure projects from typos:

```console
$ TESTORAMA_AUTO_CREATE_PROJECTS=false ./bin/testorama serve
```

Uploads (and test run creates) for unknown projects then fail with `404
project-not-found`. Projects come into existence explicitly instead:

```console
$ curl -X POST -H 'Authorization: Bearer <admin key>' \
    -H 'Content-Type: application/json' \
    -d '{"name": "Payments API", "description": "the money lane"}' \
    http://127.0.0.1:8080/api/v1/projects
```

The create needs the `projects:write` scope (the admin token, a
global-admin user, an unrestricted key, or a key issued that explicit
scope — a viewer key or a project-scoped wildcard is refused). The
name derives the project id (`Payments API` → `payments-api`), a taken
name or id answers `409 project-name-taken`, and the creation lands in
the audit log (`project.create`). The web UI offers the same door:
**New project** on the projects landing (visible only to principals
that may use it) creates and opens the project.

URL imports follow the flag the same way uploads do: with auto-create
on, importing a URL into a not-yet-seen project name provisions the
project on the first imported batch; with the flag off, the enqueue
refuses with `404 project-not-found` until the project is created
explicitly.

## Check the running configuration

The server logs its resolved backends at boot (`db=…`, `storage=…` in the
`listening on` line). Runtime state is visible at
[GET /api/v1/health](seed-and-inspect.md) — the `disk` block reflects the
storage volume usage against `TESTORAMA_DISK_CAP`.

## Relax the pre-auth per-IP cap for local load

CI fleets and the journey suite's Playwright runner share an IP and can
trip the pre-auth limiter (default 120 req/min). Set the env-only knob:

```console
$ TESTORAMA_IP_RATE_PER_MIN=600 ./bin/testorama serve
```

`0`/unset keeps the default; a negative value disables the pre-auth
limiter entirely (a loud WARN fires at boot — never do this in
production). There is no TOML spelling on purpose: this is a local-load
and test knob.
