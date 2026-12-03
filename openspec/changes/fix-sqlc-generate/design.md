# Design: fix-sqlc-generate

## 1. The readings (2026-12-03, tree `8f24edf8`)

- `sqlc.yaml` (v2): `engine: sqlite`, `schema: internal/db/migrations`
  (a directory: every `*.sql` under it, the nine `*.postgres.sql` twins
  included), `queries: internal/db/queries`, `out: internal/db/queries`,
  `sql_package: database/sql`, `emit_pointers_for_null_types: true`,
  `query_parameter_limit: 5`.
- `sqlc generate` on the untouched tree: exit 1, nothing written (the
  twins feed the SQLite engine; the em dashes corrupt two rewrites).
- `internal/db/queries/keys.sql`: 5 em dashes; `settings.sql`: 10.
- `sqlc version`: v1.30.0 on this box.
- The lane's narrowed recipe (54 shared files plus the `.sqlite.sql`
  twins; two ASCII query files) reproduces `js_detectors.sql.go`
  byte-identically.

## 2. Rulings

R-S1. THE RECIPE. `just sqlc` runs `sqlc generate` with the committed
`sqlc.yaml`. The config's `schema` becomes a LIST that names the shared
files and the `.sqlite.sql` twins (sqlc v2 accepts a list of paths; the
lane's `dialectFS` reading is the oracle for what the SQLite engine
should see) or a glob the engine honours, never the bare directory; the
Postgres twins stay where they are (the migration runner reads them).
The recipe fails when the binary is absent, naming the version and the
install line. The config's header is rewritten: generated code is
committed AND regenerated through `just sqlc`, which `just check` pins.

R-S2. THE COMMENTS. `keys.sql` and `settings.sql`: their comments ASCII
(the em dash to a comma, a colon or a period: the sense kept, no
statement touched). The pin: the two files' diffs are comment-only by
the strip-and-hash oracle the API-gate review used.

R-S3. THE REGENERATION. The lane regenerates through `just sqlc`: every
generated file byte-identical except `models.go`, whose diff is the
generated truth (the 29 tables, `CustomPattern`, the current `Defect`
and `TriageSuggestion` columns: listed in the report) and any file the
00059 lane hand-merged (its 31 lines: now the generator's). `just
build`, `just vet` and the db package green after; no hand edit of a
generated file anywhere, ever: a lane that needs a change in one
changes the query or the schema.

R-S4. THE PIN. A Go test in `internal/db` (`TestSqlcGeneratedIsCurrent`):
when the `sqlc` binary is present, it runs `sqlc generate` into a
temporary output (or against a copy of the package) and fails on any
difference from the committed files, naming the files; when absent it
skips with the reason. `just check` gains a `sqlc` leg that runs the
recipe's diff (the binary absent: the leg says so and fails only when
the tree holds a query file newer than its generated twin, which the
review rules on). CI installs the pinned sqlc (the workflow's one line).

## 3. Out of scope

The dialect twins' layout (the migration runner's), the pilot's scope
(dynamic SQL stays hand-written), sqlc's own bugs (the `''` in a comment
line becoming `”` in the emitted Go: recorded in `plugin_rules.sql`'s
header, avoided by writing).
