# Self-host Testorama (single box)

From zero to a durable single-box deployment (deployment tier T0): one
container, one volume, SQLite. This is the right shape until you outgrow it —
the same image scales to Postgres + S3 later by switching two env vars.

**Prerequisites:** Docker, `curl`.

## 1. Build the image

From the repository root (or `just docker`, which does the same):

```console
$ docker build -t testorama:dev .
```

The image is a distroless, static binary (~15 MB base) that runs as the
non-root user `nonroot` (uid 65532). It has no shell — everything is
configured by environment.

## 2. Prepare a writable data volume

Named volumes are created root-owned, and the server refuses to run as root.
Chown the volume to the container uid once, right after creating it:

```console
$ docker volume create testorama-data
$ docker run --rm -v testorama-data:/data alpine:3 chown -R 65532:65532 /data
```

Skip this and the server exits with `db: migrate up: failed to initialize:
unable to open database file (14)` — that is the volume-permission error, not
a database corruption.

## 3. Run the server

```console
$ docker run -d --name testorama \
    -p 127.0.0.1:8080:8080 \
    -v testorama-data:/data \
    -e TESTORAMA_DB=sqlite:///data/testorama.db \
    -e TESTORAMA_STORAGE=fs:///data \
    -e TESTORAMA_ADDR=0.0.0.0:8080 \
    -e TESTORAMA_AUTH_INSECURE_BIND=1 \
    testorama:dev serve
```

Note the `serve` argument — the image entrypoint is the bare binary, so the
subcommand is always required. Two bind details matter inside a container:

- The container must bind `0.0.0.0` for the `-p` port mapping to see it —
  `127.0.0.1` inside the container is the container's own loopback, not
  yours.
- Auth mode `none` on a non-loopback bind is refused at boot by default
  (the loopback guard). This single-box example opts in explicitly with
  `TESTORAMA_AUTH_INSECURE_BIND=1` AND publishes the port to the host's
  loopback only (`-p 127.0.0.1:8080:8080`), so the net effect stays
  localhost-only.

Verify:

```console
$ curl -s http://localhost:8080/api/v1/health
{"db":"ok","disk":{"over":false,"usedRatio":0.86,"usedBytes":169461936128,"total":195722883072,"observed":true},"status":"ok"}
$ docker logs testorama
testorama: serving on http://127.0.0.1:8080 (db=sqlite storage=fs auth=none)
{"time":"…","level":"WARN","msg":"auth=none on non-loopback — ensure this network is trusted or a proxy provides auth","addr":"0.0.0.0:8080"}
```

All `TESTORAMA_*` env vars from [Configure the server](../how-to/configure-server.md)
apply here; the data ones above just move DB and storage onto the volume.

### Behind a reverse proxy (TLS termination)

The recommended network story: a proxy (Caddy, nginx, Traefik) terminates
TLS and enforces access, forwarding to Testorama on the same box. Two
spellings:

- **Proxy to the container's loopback** — drop `TESTORAMA_ADDR` and the
  insecure-bind opt-in entirely, publish `-p 127.0.0.1:8080` … and let the
  proxy talk to `127.0.0.1:8080` while the container itself binds
  `0.0.0.0` + opt-in (as above), or run the binary on the host with its
  `127.0.0.1` default bind. Auth stays `none` because the proxy owns it.
- **Proxy-fronted with auth at the edge** — the pattern above
  (`0.0.0.0` + `auth=none` + `TESTORAMA_AUTH_INSECURE_BIND=1`) is exactly
  for this: the WARN at boot is the reminder that the proxy is the only
  thing between the container and whoever can reach it. Legitimate for
  trusted intranets and lab networks; not for anything office- or
  internet-reachable — there use `TESTORAMA_AUTH=keys` (and create an API
  key per CI job) or `single-admin` with `TESTORAMA_ADMIN_TOKEN`.

`/metrics` keeps its scrape token in every mode — the insecure-bind opt-in
never opens the metrics plane.

## 4. Know what lives where

Everything the server owns is inside `/data` on the volume — one directory to
back up, move, or inspect:

```text
/data
├── testorama.db          SQLite database (index; rebuildable from raw)
├── blobs/<sha256[:2]>/<sha256>  content-addressed attachments (deduped)
├── p/<project>/l/<testrunId>/
│   ├── raw/…             uploaded bytes, unchanged, immutable (…-v2, -v3 …)
│   └── quarantine/…      unparsable or rejected files, kept for retry
└── tmp/                  staging area (atomic writes)
```

Why this split exists — raw immutability and the rebuild promise — is the
story of [Storage and rebuild](../explanation/storage-and-rebuild.md).
The short version: the DB is an index; the raw files are the source of truth.

## 5. Back up the data

The safe backup of a running single-box install is *stop, copy, start* —
SQLite with WAL needs a quiet moment for a consistent file copy:

```console
$ docker stop testorama
$ docker run --rm -v testorama-data:/data -v "$PWD":/backup \
    alpine:3 tar czf /backup/testorama-data.tgz -C /data .
$ docker start testorama
$ curl -s http://localhost:8080/api/v1/health
{"db":"ok",…,"status":"ok"}
```

Restore is the mirror image: empty volume (chowned), untar the archive into
`/data`, start the container.

Backups are also the disaster path: because storage is the source of truth,
a backup of `/data` plus the image is a complete recovery (the DB can be
rebuilt from raw; see [Storage and rebuild](../explanation/storage-and-rebuild.md)).

## 6. Upgrade the server

Replace the image; there is no in-place migration step:

```console
$ docker build -t testorama:dev .
$ docker stop testorama && docker rm testorama
$ docker run -d --name testorama … testorama:dev serve   # same flags as step 3
```

Database migrations run automatically on boot (forward-only, guarded). Two
things to know:

- If a migration fails, the server aborts boot and keeps the old schema —
  restart with the previous image.
- After a *successful* boot on a new schema, rolling back to an older image is
  not supported (the schema is ahead of it). Keep the step-5 backup until the
  new version has served real traffic.

Cloud and rolling deployments can flip the auto-migration off and run the
migration as an explicit deploy step instead (`serve --no-migrate` /
`TESTORAMA_MIGRATE_ON_BOOT=0` — a migrate Job or InitContainer, then replicas
that boot without migrating): see
[Configure the server: controlled migrations](../how-to/configure-server.md).

## Where to go next

- Put uploads in CI: [Upload results](../how-to/upload-results.md)
- Tune limits, Postgres, or S3 storage: [Configure the server](../how-to/configure-server.md)
- What the health endpoint reports (and the disk cap alarm):
  [Inspect uploads and health](../how-to/seed-and-inspect.md)
