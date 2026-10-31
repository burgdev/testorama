## 1. GC & retention

- [ ] 1.1 Mark-and-sweep GC (lock, re-check, grace, max-retention-over-referrers, dry-run)
- [ ] 1.2 Retention config (raw TTL, attachment floor, report TTL) + referrer windows

## 2. Snapshots & rebuild

- [ ] 2.1 Nightly + manual state snapshots incl. exclusion list (secrets/audit/window)
- [ ] 2.2 `testorama rebuild` + rebuild.report; restore = rebuild + explicit snapshot

## 3. Tests & commit

- [ ] 3.1 Integration: GC race test (concurrent upload), retention windows, rebuild parity
      golden test, snapshot restore path
- [ ] 3.2 Dual review, fix, commit
