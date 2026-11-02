## 1. Watcher

- [x] 1.1 volumes.yaml mapping ({dir, project, testrun_ref template, options})
      + validation + hot reload; watcher registered on the jobs registry (lease:
      one active watcher per mapping per replica set)
- [x] 1.2 Ingest loop: fsnotify + poll fallback, 500ms settle / 2s batches into
      the ingest pipeline (direct call, no HTTP); idempotent by the same
      filename-registry semantics; quiet-volume auto-finish via the live
      manager's staleness rules
- [x] 1.3 Quarantine with volume source naming; metrics (files/batches per
      mapping) on the capped registry
- [x] 1.4 e2e: compose-style test (tmp dir mount): write files in sequence →
      batches land → quiet → auto-finish; double-replica lease test; malformed
      file quarantined

## 2. Docs + ship

- [x] 2.1 docs/how-to/volume-mount.md + compose example; spec 02 third-path
      note; review, fix, commit
