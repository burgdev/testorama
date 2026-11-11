# Mounted volumes

The zero-client lane: CI writes Allure results into a directory the
Testorama server can see, and the **server watches it**. No client
software on the CI side, no HTTP from the job. Batches ingest as
files settle; a quiet volume auto-finishes its test run; unparsable
files quarantine with the volume named as their source.

Use it when your CI and the server share a filesystem (single-node
Jenkins agents, docker compose, a shared NFS export). For distributed
CI, use [`testo run`](cli.md) instead.

| | volume mount | `testo run` | batch POST |
| --- | --- | --- | --- |
| CI-side install | none | one binary | none (curl) |
| Live progress | yes | yes | no |
| Needs shared filesystem | yes | no | no |

## Map the directory

One entry per watched directory in `volumes.yaml` (config dir,
hot-reloaded: edits apply without a restart):

```yaml
--8<-- "examples/config/volume-watch/volumes.yaml:mapping"
```

The `dir` is the path inside the server (the container path, not the
host path). Ref templates resolve `{KEY}` placeholders from the
watched directory's `environment.properties` (the file Allure
adapters already write): `nightly#{BUILD}` with `BUILD=1288` becomes
ref `nightly#1288`. Batches hold until every key resolves, so the
env file arriving late is fine. Give each CI run a distinct ref (or
clear the dir between runs).

## The compose stack

```yaml
--8<-- "examples/config/volume-watch/docker-compose.yml:compose"
```

The CI job container writing into `./watch/acme-nightly` is the whole
integration.

## Semantics you can rely on

- **Batching**: file events plus an always-on 2s poll (network
  mounts silently drop inotify events; the poll is the fallback). A
  file batches only after its size and mtime are stable for a settle
  window (half-written tolerance), then on the debounce quiet, the
  max age, or the batch cap.
- **Auto-finish**: volume batches ingest live; file activity is the
  heartbeat. A volume quiet for the heartbeat timeout (default
  15 min) auto-finishes its test run, the same rule that reaps
  crashed watch clients.
- **Idempotency**: the same filename-registry semantics as every
  other transport. An identical re-read is a no-op; a rewritten file
  becomes a new version. Nothing is lost when a watcher restarts.
- **One watcher per mapping**: the watcher claims a jobs-registry
  lease; if that replica dies, another claims the lease and picks up
  where the volume left off. Double-ingest is impossible by
  construction.
- **Quarantine**: unparsable files land in the quarantine tree with
  `source: volume:<mapping>`; the watcher keeps running.

Rejections (unknown project with auto-create off, disk full) hold
their files pending and retry with backoff; the log names the mapping
and the reason, and per-mapping counters
(`testorama_volume_files_total` by outcome) ride the metrics
registry.
