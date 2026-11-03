# Volume watcher: server-side ingest of mounted results directories

## Why

The one unbuilt upload path from the original plan (agent-publishing task 2.1,
deferred): CI mounts a results directory into the container; the SERVER watches
and ingests it — zero CI-side tooling. The last missing piece of "test file
upload is done".

## What Changes

- Volume mappings in the config dir (volumes.yaml): entries map a host dir to
  {project, testrun_ref template}; settle/debounce reuse the client watcher's
  proven timing (300 ms settle, 500 ms debounce, 2 s batch windows) but server-side
  against the ingest pipeline directly (no HTTP hop).
- Finish detection reuses the live manager's heartbeat/finisher (spec 05): a
  quiet volume maps to the same staleness rules as a silent watcher
  (heartbeat = recent file activity; stale → auto-finish like a dead client).
- Quarantine integration: unparsable files land in the quarantine tree with the
  volume mapping named as the source.
- Runs on the worker role (TESTORAMA_ROLES) via the jobs registry lease (one
  watcher per mapping across replicas); fsnotify where available, polling
  fallback in containers.
- Docs: how-to (compose example with a mounted volume), spec 02 §ingest paths
  updated to list the third path (batch POST / watcher client / volume mount).

## Capabilities

### New Capabilities
- `volume-watcher`: server-side ingest of mounted results directories
