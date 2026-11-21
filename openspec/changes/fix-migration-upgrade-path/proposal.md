# The upgrade-path migration: typed-fp + comment columns reach EXISTING databases

## Why (the owner hit it live, 2026-11-21)

"list defects: SQL logic error: no such column: fp_type (1)" on the
demo. Root cause: add-fingerprint-types and add-case-view EDITED
applied migrations in place (00006's CREATE TABLEs gained fp_type
columns + the registry PK (project_id, fp_type, fingerprint);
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
   ix_fp_alias_defect; PG: ADD COLUMN + PK rebuild in one tx).
   Idempotent guards where the dialect allows cheap checks.
2. **The regression IT**: a fixture old-shape DB (the pre-typed
   columns) → migrate up → the four columns exist, data survives,
   the PK is typed, defects list answers. Never again green-only-
   on-fresh.
3. **The law, enforced**: migrations_complete_test gains an
   applied-schema guard — an in-place edit to an APPLIED migration
   number is a failure mode we can at least partially detect; the
   real law is process: NEW columns ship as NEW migrations. The
   proposal records it; AGENTS.md rule 5 already implies it.

## The oracle

The IT above green; the demo's exact failure query replayed against
a migrated old-shape DB; fresh-DB schema byte-identical to HEAD's.
