# Storage usage analytics + retention (per org and project)

## Why

The user: "We should also have a Analytics view for hoch much storage
is used, external (blobs) and in the DB, per org and project .. Is this
possible? We also need a retention view and settings (not sure if this
is speced already)." Retention is NOT speced anywhere today (only
incidental doc mentions). S3 storage already exists
(internal/storage/s3.go). This change ships value for self-host
(single org) immediately and slots under add-orgs-tenancy later.

## What Changes

1. **USAGE ROLLUPS**: a scheduled job (the ops registry) snapshots
   per-project usage into a `usage_snapshots` table: blob bytes (sum of
   DISTINCT blob sizes referenced by the project's attachments —
   dedupe-aware), result rows, attachment counts, and DB bytes.
2. **DB BYTES**: SQLite `page_count * page_size` (whole DB, allocated
   fractionally per project by row bytes for the per-project view);
   Postgres `pg_total_relation_size` per table (incl. TOAST) with the
   same per-project allocation. Honest labels: allocated vs row-sum.
3. **THE ANALYTICS VIEW** (web): a Storage card per project
   (blobs + db + trend sparkline from the snapshots), the org/self-host
   total, and a top-N projects table. TUI gets a read-only equivalent.
   API: `GET /api/v1/admin/usage?scope=org|project` (admin plane,
   audited reads).
4. **RETENTION POLICIES**: per-org (self-host: global) default +
   per-project override. Three levers: keep runs N days, keep last N
   runs, keep pinned/verdict-flagged runs forever (pin respects the
   deletion machinery's tombstones — never resurrects). Hidden ≠
   retained: visibility and retention are orthogonal.
5. **THE RETENTION JOB**: scheduled sweep (audited, dry-run mode) that
   deletes expired runs through the EXISTING purge path (deletion
   machinery reuse — never a parallel deleter). Preview endpoint
   returns what WOULD go (count + bytes) before enabling.
6. **RETENTION VIEW + SETTINGS**: settings plane section (org default,
   project override, effective-value display per the inheritance law);
   the Analytics view shows each project's effective retention and
   next-sweep estimate.

## Tasks

- [ ] 1. usage_snapshots table + the rollup job (dedupe-aware blob math)
- [ ] 2. DB-bytes probes (sqlite + pg) + the usage API (admin plane)
- [ ] 3. The Analytics web view + TUI read-only card
- [ ] 4. Retention settings (org default + project override) + effective display
- [ ] 5. The retention sweep job (dry-run preview, purge-path reuse, audited)
- [ ] 6. Docs (how-to) + spec deltas + adversarial tests (pin survives, hidden≠retained)
- [ ] 7. Review (sonnet-5.5), fix round, commit, archive
