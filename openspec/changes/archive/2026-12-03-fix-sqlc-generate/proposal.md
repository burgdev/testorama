# Proposal: fix-sqlc-generate

## Why

`sqlc generate` cannot run on this tree. There is no `just` recipe for
it (the `[generate]` group holds `openapi` and `config-schema` alone),
and the committed `sqlc.yaml` exits 1 writing nothing: its `schema` is
the migrations directory, which since the dialect twins carry nine
`*.postgres.sql` files the SQLite engine reads as schema; and the
`SELECT *` rewrite of `keys.sql` and `settings.sql` is corrupted by the
em dashes in their comments (since `6fc7110b`). The generated
`internal/db/queries/models.go` has therefore been stale since
`3aa018ad`: 28 structs missing on this tree (the lane counted 29; the
29th is `00060`'s, which lands after this change), `CustomPattern`
absent, `Defect` with the retired override columns; the 00059 lane
hand-merged its 31 lines, and `3aa018ad` hand-edited `settings.sql.go`. The
config's header says "generated code is committed (CI does not need
sqlc)": true, and the consequence was that nothing regenerated it.

The add-plugin-supplied-rules lane (zone D) found it: it generated
through a narrowed recipe in its own scratch and proved the recipe
faithful by reproducing `js_detectors.sql.go` byte-identically.

## What changes

- A `just sqlc` recipe: `sqlc generate` through the committed
  `sqlc.yaml`; the version a justfile variable (`sqlc_version :=
  "v1.30.0"`, a pin, not a comment), checked before it runs; the
  schema an EXPLICIT ORDERED LIST of the shared migration files and
  the `.sqlite.sql` twins (`dialectFS`'s SQLite view), never a glob;
  the config's header rewritten to the truth.
- The two query files' comments made ASCII (the 15 em dashes; the
  house rule `js_detectors.sql`'s header records), no statement
  changed.
- The generated code regenerated through the recipe and committed:
  three files move (`models.go` to the generated truth, 28 structs;
  `keys.sql.go` and `settings.sql.go`: comment lines and the
  generator's `ListAuditOrg` order), every other generated file
  byte-identical.
- Three pins: `TestSqlcSchemaListIsTheSQLiteView` (binary-free: the
  schema list equals `MigrationsFS("sqlite")`'s view, in order) and
  the orphan check (binary-free); and `sqlc diff` on the committed
  tree (`just check`'s `sqlc` leg in both tiers and the Go test
  `TestSqlcGeneratedIsCurrent`), which skips with the reason when the
  binary is absent locally and fails when `CI` is set. CI installs
  the pinned sqlc in the TWO workflows that run `just check`: the
  Tier 2 job of `ci.yaml` (which also runs `just release`) and
  `release.yml`.
- The lane-worker rule (a lane that adds a query generates through
  `just sqlc`, never by hand) is NOT this change's: `.agents/skills/`
  edits need the owner's nod, so it is the master's ledger item
  (tasks.md); until it lands, the recipe's `just help` line and the
  `sqlc.yaml` header carry the rule.

## Impact

- Code: `sqlc.yaml`, `justfile`, `internal/db/queries/keys.sql` and
  `settings.sql` (comments), the generated `models.go`,
  `keys.sql.go` and `settings.sql.go`, `internal/db` (the pins), the
  two workflows' one install step each.
- Specs: `ci-release` gains "Generated SQL code is regenerable".
- Lanes: every lane that touches `internal/db/queries/*.sql` or adds
  a migration from the landing on; `add-plugin-supplied-rules`'s zone
  D lands after this change, its `plugin_rules.sql.go` generated
  through the recipe and `00060_plugin_rules.sql` appended to the
  schema list.
