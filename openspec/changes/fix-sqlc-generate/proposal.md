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
`3aa018ad`: 29 tables missing, `CustomPattern` absent, `Defect` with the
retired override columns; the 00059 lane hand-merged its 31 lines. The
config's header says "generated code is committed (CI does not need
sqlc)": true, and the consequence was that nothing regenerated it.

The add-plugin-supplied-rules lane (zone D) found it: it generated
through a narrowed recipe in its own scratch and proved the recipe
faithful by reproducing `js_detectors.sql.go` byte-identically.

## What changes

- A `just sqlc` recipe: `sqlc generate` through the committed
  `sqlc.yaml`, installed sqlc pinned in the recipe's comment
  (v1.30.0), the dialect twins excluded from the schema list, the
  config's header rewritten to the truth.
- The two query files' comments made ASCII (the house rule
  `js_detectors.sql`'s header records), no statement changed.
- The generated code regenerated through the recipe and committed:
  `models.go` to the generated truth, every other generated file
  byte-identical or its diff explained.
- A committed-tree pin: `sqlc generate` on the committed tree leaves
  no diff (`just check`'s `sqlc` leg; a Go test that skips when the
  binary is absent and fails on a diff when it is present).
- The rule in the lane-worker notes: a lane that adds a query generates
  through `just sqlc`, never by hand.

## Impact

- Code: `sqlc.yaml`, `justfile`, `internal/db/queries/keys.sql` and
  `settings.sql` (comments), the generated `models.go` and kin,
  `internal/db` (the pin).
- Specs: `ci-release` gains "Generated SQL code is regenerable".
- Lanes: every lane that touches `internal/db/queries/*.sql` from the
  landing on; `add-plugin-supplied-rules`'s zone D lands after this
  change, its `plugin_rules.sql.go` generated through the recipe.
