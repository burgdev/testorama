# Storage usage analytics + retention (per org and project)

## Why

The user: "We should also have a Analytics view for hoch much storage
is used, external (blobs) and in the DB, per org and project .. Is this
possible? We also need a retention view and settings (not sure if this
is speced already)."

CORRECTION (spec review A1/A2): retention IS speced and implemented —
`internal/ops/retention.go` (the spec-03 ladder: keep / purge_after,
`Ladder.Validate()` monotonic days), and dedupe-aware usage already
exists (the `blobs` ledger, migration 00008 + the quota job + usage
gauges). This change MODIFIES those requirements; it does not build a
second retention engine or a second usage computation.

## What Changes

1. **RETENTION = MODIFIED requirements on the existing ladder** (spec
   review A1): "keep N days" → `purge_after`, "keep last N runs" →
   `keep`, "pin forever" → a NEW pin rung. Org(self-host: global)
   default + per-project override; every override passes the SAME
   `Ladder.Validate()`. Overrides may only SHORTEN (never extend past
   the org default) — decision per A6.
2. **USAGE SNAPSHOTS = snapshots of the EXISTING blobs ledger** (A2):
   a scheduled job writes `usage_snapshots` (per project + per org)
   from the ledger + quota gauges — zero storage-backend calls, zero
   second computation. `org_id` column from day one (B5 interplay).
3. **THE MATH** (A3): per-project bytes = SUM over DISTINCT blob
   hashes referenced by the project (dedupe-aware within the project);
   **org total = UNION of distinct hashes across its projects** —
   per-project figures are NOT additive and the UI labels them so.
   Pinned scenario test: two projects sharing one blob.
4. **DELETION INTERPLAY** (A4, all testable scenarios): hidden ≠
   retained (hidden runs still sweep); pin never un-hides or
   resurrects; retention-deleted runs are TOMBSTONED (a re-import
   cannot resurrect them — the existing deletion machinery law);
   aggregates + metric history unaffected; compare / history baselines
   / gate baselines answer an explicit "run purged" state (never 500,
   never silently empty).
5. **QUOTA INTERPLAY** (A5): the sweep runs BEFORE quota evaluation;
   pinned data COUNTS toward quota (decision) and can block ingest;
   "quota unreachable" = over quota with only pinned data remaining —
   a defined state with a clear error, not a hang.
6. **DRY-RUN SAFETY** (A6): preview runs the SAME code path in
   non-mutating mode; a mass-deletion guard refuses org-level
   "keep last 1 run" (minimum viable floor) and any sweep projected to
   delete > 50% of an org's runs without an explicit confirm.
7. **DB BYTES** (A7): SQLite `page_count * page_size` (whole DB,
   row-sum allocation per project, labeled allocated-vs-rowsum);
   Postgres `pg_total_relation_size` per table — per-project DB bytes
   are an ESTIMATE and labeled as such.
8. **USAGE API + AUTH BOUNDARY** (A8): `GET /api/v1/admin/usage`
   (scope param org|project): org-admin sees own org only, saas-root
   sees all (until add-orgs-tenancy lands: admin-plane, audited reads).
   Cross-org adversarial test included.
9. **THE ANALYTICS VIEW**: web Storage view (per-project cards: blobs
   + db + trend sparkline from snapshots; org total; effective
   retention + next-sweep estimate) + TUI read-only card.

## Tasks

- [ ] 1. usage_snapshots (org_id from day one) + the ledger-snapshot job
- [ ] 2. Retention MODIFIED: pin rung + project overrides (shorten-only) + Ladder.Validate on overrides
- [ ] 3. Sweep: dry-run same-path, mass-deletion guards, sweep-before-quota, tombstones
- [ ] 4. "Run purged" states: compare/history/gate baselines
- [ ] 5. Usage API (auth boundary + audit + cross-org test) + DB-bytes probes
- [ ] 6. The Analytics web view + TUI card
- [ ] 7. Docs how-to + zensical nav + specs deltas + design.md
- [ ] 8. Review (sonnet-5.5), fix round, commit, archive
