# Install

Testorama is one static binary (~67 MB with the web UI and report
viewer embedded; distroless container image, no
shell, runs as uid 65532). Pick a shape: the release binary for a quick
look, Docker for a durable single box, or the compose stack with
Postgres and single sign-on for a team.

## Release binary

Download the archive for your platform from the
[releases page](https://github.com/burgdev/testorama/releases) (every
release publishes its archives there — a prerelease as a GitHub
prerelease, marked pre-release and never `latest` — beside its container
images under the same tag), unpack, and start the server:

```console
$ ./testorama serve --addr 127.0.0.1:8080
testorama: serving on http://127.0.0.1:8080 (db=sqlite storage=fs auth=none)
```

SQLite, files on disk, no auth, loopback-only: safe out of the box.
Migrations run automatically at boot. For a first tour see
[Quick start](../quick-start.md).

## Docker (single box)

The server refuses to run as root, and named volumes are created
root-owned. Hand the volume over once, right after creating it:

```console
$ docker volume create testorama-data
$ docker run --rm -v testorama-data:/data alpine:3 chown -R 65532:65532 /data
```

Skip that and the server exits with
`db: migrate up: failed to initialize: unable to open database
file (14)`. That is the volume-permission error, not database
corruption.

Then run the server. The image entrypoint is the bare binary, so the
`serve` argument is always required:

```console
$ docker run -d --name testorama \
    -p 127.0.0.1:8080:8080 \
    -v testorama-data:/data \
    -e TESTORAMA_DB=sqlite:///data/testorama.db \
    -e TESTORAMA_STORAGE=fs:///data \
    -e TESTORAMA_ADDR=0.0.0.0:8080 \
    -e TESTORAMA_AUTH_INSECURE_BIND=1 \
    ghcr.io/burgdev/testorama:v0.1.0-alpha.5 serve
```

**Tag policy:** prereleases (`vX.Y.Z-alpha.N`, `-beta.N`, `-rc.N`) publish
their exact tag only; `:edge` updates from `main` after a
`BUILD:docker`-labeled merge (or a manual `add_edge` workflow run);
`:latest` and `X.Y` are published from the first stable `vX.Y.Z` release.

Two bind details matter inside a container:

- The container must bind `0.0.0.0` for the `-p` port mapping to see
  it. `127.0.0.1` inside the container is the container's own loopback,
  not yours.
- Auth mode `none` on a non-loopback bind is refused at boot by
  default. This single-box example opts in with
  `TESTORAMA_AUTH_INSECURE_BIND=1` AND publishes the port to the host
  loopback only, so the net effect stays localhost-only. For anything
  reachable beyond your machine, put real auth on:
  [Authentication](auth.md).

Verify:

```console
$ curl -s http://localhost:8080/api/v1/health
{"db":"ok","disk":{"over":false,"usedRatio":0.86,…},"status":"ok"}
```

## Compose: the full stack

`examples/compose/zitadel-postgres/` is the complete team stack: the
[Zitadel](https://zitadel.com) identity provider for single sign-on,
one Postgres shared by both, and Testorama wired for both. It is the
fastest path to external login; the walkthrough lives in
[Authentication](auth.md#single-sign-on-oidc).

```sh
git clone https://github.com/burgdev/testorama && cd testorama
cd examples/compose/zitadel-postgres
docker compose up --build
```

The Testorama service (from the stack, embedded):

```yaml
--8<-- "examples/compose/zitadel-postgres/compose.yaml:testorama"
```

The stack also runs a one-shot volume-perms helper before the server
(the same chown dance as above, automated), and it keeps one Postgres
with a login role and database per service (`initdb/01-roles.sql`).

## What lives where

Everything the server owns sits in one directory (`/data` in the
containers above, `data/` for a bare binary), one thing to back up,
move, or inspect:

```text
/data
├── testorama.db                 SQLite database (index; rebuildable)
├── blobs/<sha256[:2]>/<sha256>  content-addressed attachments (deduped)
├── p/<project>/l/<testrunId>/
│   ├── raw/…                    uploaded bytes, unchanged, immutable
│   └── quarantine/…             unparsable or rejected files, kept
└── tmp/                         staging area (atomic writes)
```

Why the split exists: [How it works](how-it-works.md). The short
version: storage is the source of truth; the database is a rebuildable
index.

## Next steps

- Auth, users, and a key for CI, in one walkthrough:
  [Set up for your team](set-up-for-your-team.md)
- Set the knobs that matter: [Configuration](configuration.md)
- Postgres, S3, backups, retention: [Database and storage](database-storage.md)
- Users, roles, single sign-on: [Authentication](auth.md)
- TLS and reverse proxies: [Reverse proxies](reverse-proxy.md)
- The same server as Kubernetes manifests: [Kubernetes](kubernetes.md)
