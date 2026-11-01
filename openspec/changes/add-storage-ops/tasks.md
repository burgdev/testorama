## 0. Job registry

- [x] 0.1 Job registry in serve (name/interval/DB lease + heartbeat, audit row + job-finished
      event per run, `testorama job run <name>` CLI, roles env api|worker|all)

## 1. GC & retention

- [x] 1.1 Mark-and-sweep GC as a registry job (lock, re-check, grace,
      max-retention-over-referrers, dry-run, maintenance-window config)
- [x] 1.2 Layered retention ladder (attachments.large / attachments / raw.passed / raw.failed /
      result_rows / launch_rows) with monotonic validation, status-aware purge walk + tombstones
- [x] 1.2b Per-project attachment pattern rules (name globs + `type:` prefixes, first-match
      keep / purge_after, config validation, tombstones; `testorama storage cat <ref>` helper)
      — rules + validation + tombstones landed (`case:` full-name patterns included);
      `testorama storage cat` NOT landed (outside this change's cmd zone — follow-up)
- [x] 1.3 Transparent zstd compression at the Storage boundary, default-on (uncompressed-hash
      addressing, encoding+size metadata, decompress-on-get, type-aware skip-list incl. config
      extension, on/off + level knobs)

## 2. Snapshots & rebuild

- [~] 2.1 MOVED to add-state-snapshots (versioned snapshots + transformer chain —
      richer design than originally scoped here)
- [~] 2.2 MOVED to add-state-snapshots (restore path); raw re-ingest parity already
      covered by reconcile in the case layer

## 3. Tests & commit

- [x] 3.1 Integration: GC race test (concurrent upload), retention windows, rebuild parity
      golden test, snapshot restore path — GC race + retention ladder + pattern rules + zstd +
      lease steal + roles split + CLI landed; job-finished counter+histogram pair pinned by
      TestJobFinishedMetrics; rebuild-parity golden + snapshot-restore tests
      follow in add-state-snapshots (2.1/2.2 moved there)
- [~] 3.2 Dual review, fix, commit — fix round done (8 findings: TZST1
      header-collision guard, raw-row survives transient delete failure,
      live-launch guard in purgeResultRows, maintenance-window anchoring
      (daily 02:00, TESTORAMA_GC_AT), steal margin vs clock drift,
      purge_after ≤ attachments_days validation, ix_attachments_purge
      gains project_id, mime glob case-folding); commit pending

## 4. Indexes (carried over from the add-observability review)

- [x] 4.1 Launch-gauge indexes `ix_launches_lifecycle` + `ix_launches_project_finished`: the per-scrape
      launch_active / launch_success_ratio queries filter/group on lifecycle and
      (project_id, finished_at) — keep them index-backed as launch volume grows
      (see the INDEX NOTE in internal/obs/collector.go) — landed in migration 00007
      (plus ix_attachments_purge / ix_results_raw_live for the GC walk)
