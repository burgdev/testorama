## 1. Snapshot machinery

- [x] 1.1 Serializer + section readers (settings/patterns/windows, defects+links,
      mutes, filters, plugin_state); secret exclusion tests
- [x] 1.2 Debounced snapshot job on jobs registry (settings/triage/mute/defect
      mutation events → meta/{project}/state-v{n}.json + latest pointer)
- [x] 1.3 `testorama project export [--file]` / `project import <file>`:
      idempotent upsert, schema_version check, transformer chain v1→vN
      (server slice: internal/snapshot import/export + HTTP API; the CLI
      subcommands ride the tus-client/cmd lane, the UI rides ui-nav)
- [x] 1.4 Restore docs (docs/how-to/backup-restore.md): the full path incl.
      reconcile --repair

## 2. Tests & commit

- [ ] 2.1 Integration: round-trip (populate → export → wipe DB → migrate+import →  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      state equal), cross-version import (craft v1 fixture → v2 transformer),
      debounce coalescing, secret exclusion, size-cap errors
- [x] 2.2 Review, fix, test-verify, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->

## Follow-ups (catch-up review, recorded)

- [ ] Cross-replica `?store=1` write race — two replicas storing the same  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      version concurrently (benign last-writer-wins today; a lock or
      version-guard makes it explicit)
- [ ] Steady-state churn — a long-lived instance with unchanging state  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      still re-stores on job cadence; skip-store when the fingerprint is
      unchanged is the cheap fix
- [ ] Refcount: supersede-path hard-deletes test_results without  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      blobs.refcount-- (retention path does decrement) — bounded ≤1h
      over-count until ReconcileLedger; same ledger entry as tus 3.1
