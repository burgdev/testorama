## 0. Job registry

- [ ] 0.1 Job registry in serve (name/interval/DB lease + heartbeat, audit row + job-finished
      event per run, `testorama job run <name>` CLI, roles env api|worker|all)

## 1. GC & retention

- [ ] 1.1 Mark-and-sweep GC as a registry job (lock, re-check, grace,
      max-retention-over-referrers, dry-run, maintenance-window config)
- [ ] 1.2 Layered retention ladder (attachments.large / attachments / raw.passed / raw.failed /
      result_rows / launch_rows) with monotonic validation, status-aware purge walk + tombstones
- [ ] 1.2b Per-project attachment pattern rules (name globs + `type:` prefixes, first-match
      keep / purge_after, config validation, tombstones; `testorama storage cat <ref>` helper)
- [ ] 1.3 Transparent zstd compression at the Storage boundary, default-on (uncompressed-hash
      addressing, encoding+size metadata, decompress-on-get, type-aware skip-list incl. config
      extension, on/off + level knobs)

## 2. Snapshots & rebuild

- [ ] 2.1 Nightly + manual state snapshots incl. exclusion list (secrets/audit/window)
- [ ] 2.2 `testorama rebuild` + rebuild.report; restore = rebuild + explicit snapshot

## 3. Tests & commit

- [ ] 3.1 Integration: GC race test (concurrent upload), retention windows, rebuild parity
      golden test, snapshot restore path
- [ ] 3.2 Dual review, fix, commit

## 4. Indexes (carried over from the add-observability review)

- [ ] 4.1 Launch-gauge indexes `ix_launches_lifecycle` + `ix_launches_project_finished`: the per-scrape
      launch_active / launch_success_ratio queries filter/group on lifecycle and
      (project_id, finished_at) — keep them index-backed as launch volume grows
      (see the INDEX NOTE in internal/obs/collector.go)
