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
    -p 8080:8080 \
    -v testorama-data:/data \
    -e TESTORAMA_DB=sqlite:///data/testorama.db \
    -e TESTORAMA_STORAGE=fs:///data \
    testorama:dev serve
```

Note the `serve` argument — the image entrypoint is the bare binary, so the
subcommand is always required.

Verify:

```console
$ curl -s http://localhost:8080/api/v1/health
{"db":"ok","disk":{"over":false,"usedRatio":0.86,"usedBytes":169461936128,"total":195722883072,"observed":true},"status":"ok"}
$ docker logs testorama
testorama: listening on :8080 (db=sqlite storage=fs)
```

All `TESTORAMA_*` env vars from [Configure the server](../how-to/configure-server.md)
apply here; the two above are the only ones a default single-box install needs
(they just move DB and storage onto the volume).

## 4. Know what lives where

Everything the server owns is inside `/data` on the volume — one directory to
back up, move, or inspect:

```text
/data
├── testorama.db          SQLite database (index; rebuildable from raw)
├── blobs/<sha256>/…      content-addressed attachments (deduped)
├── p/<project>/l/<launchId>/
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

## Where to go next

- Put uploads in CI: [Upload results](../how-to/upload-results.md)
- Tune limits, Postgres, or S3 storage: [Configure the server](../how-to/configure-server.md)
- What the health endpoint reports (and the disk cap alarm):
  [Inspect uploads and health](../how-to/seed-and-inspect.md)
