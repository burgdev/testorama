# The upgrade-path migration: typed-fp + comment columns reach EXISTING databases

## Why (the owner hit it live, 2026-11-21)

"list defects: SQL logic error: no such column: fp_type (1)" on the
demo. Root cause: add-fingerprint-types and add-case-view EDITED
applied migrations in place (00006's CREATE TABLE statements gained
fp_type columns + the registry PK (project_id, fp_type, fingerprint);
case_comments gained parent_id) instead of new ALTER migrations.
Fresh DBs (all ITs) get the new shape; UPGRADED DBs keep the old
tables while goose marks the versions applied — every upgraded
deployment breaks at the first typed-fp query.

## What Changes

1. **00055_upgrade_typed_fp_columns** (portable SQL, both
   dialects): ADD COLUMN defects.fp_type / triage_suggestions.
   fp_type (TEXT NOT NULL DEFAULT 'top'), case_comments.parent_id
   (TEXT NULL); defect_fingerprint_aliases RECREATE with the typed
   PK (SQLite: new-table + copy fp_type='top' + drop + rename +
   ix_fp_alias_defect, each table's whole block inside an explicit
   BEGIN IMMEDIATE; ... COMMIT; — SQLite DDL is transactional, so
   every crash leaves each table all-old or all-new, never the
   unrecoverable dropped-table-with-copy-in-_new window; PG: ADD
   COLUMN + PK rebuild in goose's one transaction). Idempotent
   guards where the dialect allows cheap checks.
2. **The regression IT**: a fixture old-shape DB (the pre-typed
   columns) → migrate up → the four columns exist, data survives,
   the PK is typed, defects list answers. Never again green-only-
   on-fresh.
3. **The law, enforced**: migrations_complete_test gains an
   applied-schema guard — an in-place edit to an APPLIED migration
   number is a failure mode we can at least partially detect; the
   real law is process: NEW columns ship as NEW migrations. The
   proposal records it; AGENTS.md rule 5 already implies it.

## Landing order (the 00054 dependency)

00055's triage_suggestions copy list includes **proposed_by** — a
column that only 00054 (add-detection-policy) adds. A database that
reaches 00055 without 00054 does not have the column and the copy
dies mid-migration. The two migrations therefore land FIRST 00054,
THEN 00055 — or together in one train — and the orchestrator
sequences the lanes; the fresh-schema mirror gate in
upgrade_00055_test.go pins the column against drift either way.

## The sweep (the same bug class elsewhere)

Audited for other changes that EDITED applied migrations instead of
shipping new ones: **00051_result_fingerprints is a proper NEW
migration** — a new facts table with its own number, nothing folded
into any applied file — so there is nothing to fold into 00055 and
no sibling convergence migration is owed.

## The oracle

The IT above green; the demo's exact failure query replayed against
a migrated old-shape DB; fresh-DB schema byte-identical to HEAD's;
plus the crash-resumability IT: the real migration executed
statement-by-statement, killed at the worst gap (the open block's
DROP, copy in _new), re-run through goose — all tables restored,
every seeded row alive.
