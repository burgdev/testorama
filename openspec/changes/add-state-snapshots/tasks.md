## 1. Snapshot machinery

- [ ] 1.1 Serializer + section readers (settings/patterns/windows, defects+links,
      mutes, filters, plugin_state); secret exclusion tests
- [ ] 1.2 Debounced snapshot job on jobs registry (settings/triage/mute/defect
      mutation events → meta/{project}/state-v{n}.json + latest pointer)
- [ ] 1.3 `testorama project export [--file]` / `project import <file>`:
      idempotent upsert, schema_version check, transformer chain v1→vN
- [ ] 1.4 Restore docs (docs/how-to/backup-restore.md): the full path incl.
      reconcile --repair

## 2. Tests & commit

- [ ] 2.1 Integration: round-trip (populate → export → wipe DB → migrate+import →
      state equal), cross-version import (craft v1 fixture → v2 transformer),
      debounce coalescing, secret exclusion, size-cap errors
- [ ] 2.2 Review, fix, test-verify, commit
