## 1. Watcher

- [x] 1.1 volumes.yaml mapping ({dir, project, testrun_ref template, options})
      + validation + hot reload; watcher registered on the jobs registry (lease:
      one active watcher per mapping per replica set)
- [x] 1.2 Ingest loop: fsnotify + poll fallback, 300ms settle / 500ms debounce /
      2s batches into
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

## 3. Review fixes

- [x] 3.1 Mapping EDITS apply live (review blocker): the watch loop fingerprints its
      mapping and exits on change; the registry re-claims the lease and restarts on the
      new settings — hot-reload test extended to edits (project change mid-run)
- [x] 3.2 Held batches visible: `held` outcome on the files counter (once per file per
      hold episode) + the unresolved-ref warning repeats every 60 s; oversize skips get
      an `oversize` outcome
- [x] 3.3 Tree walks poll-gated: the fast evaluation tick ages settles/flushes but only
      walks the tree when the poll budget elapsed (fsnotify pokes walk immediately,
      activity rechecks after one settle window); walk-cadence test via a counter hook
- [x] 3.4 Nits: rejected batches count as outcome=rejected only (job summary counts
      landed batches — documented); 409 re-send-on-restart documented in code; empty env
      values count as missing (code comment + how-to); proposal timings corrected
      (300ms settle / 500ms debounce); `case.*`→`testcase.*` SSE rename noted in spec 05
      where the event types are listed
