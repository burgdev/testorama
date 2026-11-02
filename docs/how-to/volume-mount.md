# Ingest from mounted volumes

The third ingest path (spec 02): CI writes allure results into a directory the Testorama
server can see, and the **server watches it** — no client software on the CI side, no HTTP
from the job. Batches ingest as files settle; a quiet volume auto-finishes its testrun;
unparsable files quarantine with the volume named as their source.

Use it when your CI and the server share a filesystem (single-node Jenkins agents, docker
compose, a shared NFS export). For distributed CI, use the [`watch` client](cli.md) instead.

## When volume mode fits

| | volume mount | `testorama watch` | batch POST |
|---|---|---|---|
| CI-side install | none | one binary | none (curl) |
| Live progress | yes | yes | no |
| Needs shared filesystem | yes | no | no |
| CI job changes | write results as usual | wrap the command | zip + curl at the end |

## 1. Map the directory

Create `volumes.yaml` in the [config dir](configure-server.md). Each entry maps one host
directory (as seen **inside the server container** — use the container path, not the host
path) to a project and a testrun ref:

```yaml
# config/volumes.yaml
volumes:
  - name: acme-nightly          # optional; defaults to dir. Keys the lease,
                                # metrics labels and quarantine source naming
    dir: /watch/acme-nightly    # required, absolute (the mount point in the server)
    project: acme               # required
    testrun_ref: "nightly#{BUILD}"   # required; static ("ci#42") or a template (below)
    auto_create_project: true   # default true — create the project on first sight
    # options (defaults shown — the watch client's proven timings, server-side)
    poll: 2s                    # polling fallback for network mounts (always on)
    settle: 300ms               # per-file (size, mtime) stability window
    debounce: 500ms             # quiet window before a batch flushes
    batch_wait: 2s              # max age of the oldest pending file
    batch_files: 50             # max files per ingest batch
    env_file: environment.properties  # where template keys come from
```

The file is validated on load (a bad entry is a loud error and the last-good mapping set
stays) and **hot-reloaded**: adding, editing or removing a mapping applies without a
restart — new mappings get a watcher within seconds, removed ones stop theirs, and an
**edited** mapping applies within one poll cycle: the active watcher notices the change,
hands its lease back and restarts on the new settings. A project/ref/dir edit re-syncs the
directory's current files into the new target once — the idempotent filename registry
makes that safe.

## 2. Run the worker role

Volume watchers run wherever the process role includes `worker` (the default `all`
counts). With split roles, only `TESTORAMA_ROLES=worker` (or `all`) replicas watch:

```bash
TESTORAMA_ROLES=worker testorama serve --config-dir /etc/testorama
```

Exactly **one replica watches each mapping** — the watcher claims a jobs-registry lease
(`volume:<name>` in `testorama job list`). If that replica dies, another claims the lease
after it expires and picks up where the volume left off. Nothing is ever lost: pending
files stay on the volume and re-ingest idempotently (same filename-registry semantics as
every other transport — an identical re-read is a no-op).

## 3. Compose example

```yaml
# docker-compose.yml
services:
  testorama:
    image: ghcr.io/burgdev/testorama:latest
    command: serve --config-dir /etc/testorama
    volumes:
      - ./config:/etc/testorama:ro          # carries volumes.yaml
      - ./watch:/watch                      # the mapped dirs live under here
    environment:
      TESTORAMA_DB: sqlite:///data/testorama.db
      TESTORAMA_STORAGE: fs:///data/objects
      TESTORAMA_AUTH: none                  # loopback/intranet posture: your call
    ports: ["8080:8080"]

  # Your CI job (or Jenkins agent) writes allure-results straight into the
  # shared volume — that's the whole integration:
  ci-job:
    image: my-test-image
    volumes:
      - ./watch/acme-nightly:/work/allure-results
    environment:
      ALLURE_RESULTS_DIR: /work/allure-results
```

With `config/volumes.yaml` mapping `dir: /watch/acme-nightly` as above, every result file
the job writes lands in Testorama as it settles — mid-run, not at the end.

## Ref templates

`testrun_ref` may carry `{KEY}` placeholders resolved from a properties file inside the
watched dir (default `environment.properties` — the file allure adapters already write):

```yaml
testrun_ref: "nightly#{BUILD}"
```

```properties
# environment.properties (written by CI before/with the results)
BUILD=1288
```

→ testrun ref `nightly#1288`. Batches are **held** until every key resolves — a key that is
present but **empty** counts as unresolved. Results that arrive before the env file sit
pending and flush the moment it lands; while held they surface as `held` on
`testorama_volume_files_total` and the warning repeats every 60 s. Each CI run should
use a distinct ref (or clear the dir) — a ref that already finished rejects late files
into quarantine by the normal closed-testrun rules.

## Semantics you can rely on

- **Batching** — fsnotify for immediacy plus an always-on 2 s poll (NFS/SMB/Docker Desktop
  mounts silently drop inotify events; the poll *is* the fallback). Tree walks run at the
  `poll` cadence when quiet and immediately on fsnotify events — the fast evaluation tick
  only ages settles and flushes batches, so a large tree idles at 2 s cadence instead of
  being walked every 200 ms. A file batches only after its size/mtime has been stable for
  `settle` (half-written tolerance), then on the 500 ms debounce quiet window, the 2 s max
  age, or the 50-file cap. Files over the 256 MB read cap are skipped with an `oversize`
  metric until they change.
- **Auto-finish** — volume batches ingest in live mode. File activity is the heartbeat:
  every landed batch refreshes the staleness clock, and a volume quiet for
  `HEARTBEAT_TIMEOUT` (default 15 m) auto-finishes its testrun with `reason: timeout` —
  the same rule that reaps crashed watch clients (spec 05).
- **Quarantine** — unparsable files land in the quarantine tree under the testrun prefix
  and the `ingest.quarantine` event carries `"source": "volume:<mapping>"`; the watcher
  keeps running and a rewritten file gets a new version, as always.
- **Multi-replica safety** — the registry lease admits one watcher per mapping per replica
  set; double-ingest is impossible by construction, and a lease handover is covered by
  idempotent upserts.

## Metrics

Per mapping, on the usual capped registry (spec 11):

| Metric | Labels |
|---|---|
| `testorama_volume_files_total` | `mapping`, `outcome` = `stored` \| `noop` \| `quarantined` \| `held` \| `oversize` |
| `testorama_volume_batches_total` | `mapping`, `outcome` = `ok` \| `rejected` |

Rejected batches (unknown project with `auto_create_project: false`, disk full, …) hold
their files pending and retry with backoff — the log names the mapping and the reason.
The job audit row (`testorama job list`) counts **landed** batches only; rejected attempts
live on the `rejected` counter outcome.
