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
- The lane's narrowed recipe (the shared files plus the `.sqlite.sql`
  twins, 54 on the lane's tree with `00060`; two ASCII query files)
  reproduces `js_detectors.sql.go` byte-identically.

## 2. Rulings

Round 1 of the review of record (tree `7d90ee12`, sqlc v1.30.0: the
local `go install` build and the release tarball, outputs identical)
ruled the four below; its scratch runs are in
`_work/briefs/spec-review-sqlc-generate.round1.md`.

R-S1. THE RECIPE AND THE CONFIG SHAPE (RULED: an explicit ordered
list, never a glob). `just sqlc` runs `sqlc generate` with the
committed `sqlc.yaml`. The config's `schema` is an EXPLICIT ORDERED
LIST naming every shared migration file and every `.sqlite.sql` twin,
never the bare directory and never a glob. Why, from sqlc v1.30.0's
`internal/sql/sqlpath/read.go`: `schema` is a list; an entry holding
any of `*?[]` is expanded with `filepath.Glob` (sorted per entry, not
recursive, no alternation, no negation) and a directory entry lists
its direct children; the union keeps list order (no global sort, no
dedupe), then drops non-`.sql`, dot-files and down-migration names.
No single glob admits the shared files and the `.sqlite.sql` twins
while refusing the `.postgres.sql` twins (many shared names end in
`s.sql`, e.g. `00012_plugins.sql`, so `*[!s].sql` is out); any
two-pattern form loses the interleaved migration order (it happens to
generate identically today, verified; it breaks the day a shared
migration alters a twin's table). The bare directory was the bug: the
twins feed the SQLite engine (`["internal/db/migrations/*.sqlite.sql"]`
alone exits 1 with `relation test_results does not exist`: globs are
honoured; order and coverage are the problem).

THE LIST RULE: the list is `dialectFS`'s SQLite view, in name order.
For every `*.sql` entry of the root `ReadDir` of
`db.MigrationsFS("sqlite")` (the shared files and the `.sqlite.sql`
twins; never a `.postgres.sql` twin), one line
`"internal/db/migrations/" + name`. Paths are relative to `sqlc.yaml`
(the repo root). The exact list on this tree (53 entries: the lane's
54 minus `00060`, zone D, which lands after this change and appends
its line), to be written into `sqlc.yaml` verbatim:

```yaml
version: "2"
sql:
  - engine: "sqlite"
    # The SQLite view of the migrations, IN ORDER: every shared file and
    # every .sqlite.sql twin, never a .postgres.sql twin (db.dialectFS's
    # rule). A new migration appends its line here; the test
    # TestSqlcSchemaListIsTheSQLiteView fails until it does.
    schema:
      - "internal/db/migrations/00001_core.sql"
      - "internal/db/migrations/00002_ops_auth_plugins.sql"
      - "internal/db/migrations/00003_saved_filters.sql"
      - "internal/db/migrations/00004_auth_config_ops.sql"
      - "internal/db/migrations/00005_case_aggregates.sql"
      - "internal/db/migrations/00006_triage_defects.sql"
      - "internal/db/migrations/00007_storage_ops.sql"
      - "internal/db/migrations/00008_storage_quotas.sql"
      - "internal/db/migrations/00009_metric_history.sql"
      - "internal/db/migrations/00010_link_templates.sql"
      - "internal/db/migrations/00011_trackers.sql"
      - "internal/db/migrations/00012_plugins.sql"
      - "internal/db/migrations/00014_requirements.sql"
      - "internal/db/migrations/00015_project_properties.sql"
      - "internal/db/migrations/00016_report_settings.sql"
      - "internal/db/migrations/00017_notifications.sql"
      - "internal/db/migrations/00019_user_management.sql"
      - "internal/db/migrations/00020_dashboards.sql"
      - "internal/db/migrations/00021_virtual_projects.sql"
      - "internal/db/migrations/00022_schedules.sql"
      - "internal/db/migrations/00023_quality_gates.sql"
      - "internal/db/migrations/00024_case_collaboration.sql"
      - "internal/db/migrations/00025_requirement_sources.sql"
      - "internal/db/migrations/00028_spaces.sql"
      - "internal/db/migrations/00030_storage_analytics.sql"
      - "internal/db/migrations/00032_run_purge_tombstones.sql"
      - "internal/db/migrations/00033_run_artifacts.sql"
      - "internal/db/migrations/00034_analytics_daily.sql"
      - "internal/db/migrations/00035_external_links.sql"
      - "internal/db/migrations/00036_root_cause_key.sql"
      - "internal/db/migrations/00037_subject_activity.sql"
      - "internal/db/migrations/00038_orgs_surface.sql"
      - "internal/db/migrations/00039_virtual_project_space.sql"
      - "internal/db/migrations/00040_sessions_delivery.sql"
      - "internal/db/migrations/00041_storage_view_perf.sql"
      - "internal/db/migrations/00042_upload_lease.sql"
      - "internal/db/migrations/00043_storage_v2_labels.sqlite.sql"
      - "internal/db/migrations/00044_message_search.sqlite.sql"
      - "internal/db/migrations/00045_property_num_projection.sqlite.sql"
      - "internal/db/migrations/00046_space_icons.sql"
      - "internal/db/migrations/00047_grouping_presets_property_hidden.sql"
      - "internal/db/migrations/00048_upload_registry_index.sql"
      - "internal/db/migrations/00049_read_paths.sqlite.sql"
      - "internal/db/migrations/00050_text_dict_created_at.sqlite.sql"
      - "internal/db/migrations/00051_result_fingerprints.sql"
      - "internal/db/migrations/00052_case_descriptions.sql"
      - "internal/db/migrations/00053_entity_suffix_index.sql"
      - "internal/db/migrations/00054_detection_policy.sql"
      - "internal/db/migrations/00055_upgrade_typed_fp_columns.sqlite.sql"
      - "internal/db/migrations/00056_custom_patterns.sql"
      - "internal/db/migrations/00057_retire_override_columns.sqlite.sql"
      - "internal/db/migrations/00058_async_detector_substrate.sqlite.sql"
      - "internal/db/migrations/00059_js_detectors.sqlite.sql"
    queries: "internal/db/queries"
    gen:
      go:
        package: "dbqueries"
        out: "internal/db/queries"
        sql_package: "database/sql"
        emit_pointers_for_null_types: true
        query_parameter_limit: 5
```

The Postgres twins stay where they are (the migration runner reads
them). The header above `version:` is rewritten: generated code is
committed AND regenerated only through `just sqlc`, pinned by `just
check`'s `sqlc` leg and the two `internal/db` tests; the header's em
dash (the one between "stays hand-written" and "this is") becomes
ASCII while there. The version pin is a justfile variable,
`sqlc_version := "v1.30.0"` (a pin, not a comment): `just sqlc` is the
version check, then `sqlc generate`; absent, the recipe fails naming
the version and the install line; present at another version, it
fails naming both (otherwise every file diffs on its `// sqlc vX`
header and reads as drift). The list is pinned binary-free by
`TestSqlcSchemaListIsTheSQLiteView` (R-S4).

R-S2. THE COMMENTS. `keys.sql` and `settings.sql`: their comments
ASCII, the 15 em dashes (5 + 10, every one on a `--` line; verified,
0 off-comment) and nothing else: each to a comma, a colon or a period,
the sense kept, no statement touched. ASCII comments are ENOUGH: with
the list config and the em dashes kept, the schema errors vanish and
exactly the two files fail (`SELECid`, `SELid`, `Sid`, `SELECname`,
`ame`, `IMIT`: the byte/rune offset shift); the 15 replaced and
nothing else, exit 0. No other non-ASCII byte in any query file; no
`''` on a comment line in either file. The pin, reproducible by a
lane: for each file, `sed '/^[[:space:]]*--/d' <file> | sha256sum`
equal at HEAD and after (the comment-only oracle; it replaces the
strip-and-hash oracle the API-gate review used, which was that
reviewer's private tool for Go files).

R-S3. THE REGENERATION IS THE GENERATED TRUTH. The lane regenerates
through `just sqlc`. Measured on this tree (list schema + ASCII
comments), THREE generated files move, the rest are byte-identical:

- `models.go` +464/-104: 28 structs added, 0 removed (the lane's 29th
  was `PluginRuleOptin`, `00060`, not on this tree). The ground truth:
  the real `db.Open` + `Migrate` (goose over `dialectFS("sqlite")`)
  into a fresh SQLite file, `pragma_table_info` against the generated
  structs, field for field in order: `Defect` 24 columns, no
  `override_*` (00057's twin drops them; its ADD COLUMNs at :151-154
  are the Down section, stripped by sqlc); `TriageSuggestion` 39
  columns, `resolution` and `proposed_by` present; `CustomPattern` 15
  columns; `DefectOccurrence` with `link_kind` last: all MATCH. Count:
  110 tables (excluding goose's and the 8 FTS5 shadow tables) + the
  `test_labels` view = 111 structs (committed: 83). (sqlc singularises
  `storage_meta` to `StorageMetum`: harmless, no caller; a `rename:`
  is a lane's option, not this change's.)
- `keys.sql.go` +12/-0: comment lines only (the five `tenancy:` notes
  `6fc7110b` added to `keys.sql` were never generated into the Go doc
  comments).
- `settings.sql.go` +29/-8: comment lines, plus `ListAuditOrg` moved
  after `ListAudit`; the multiset of non-comment lines is IDENTICAL
  (verified by sorted diff). `3aa018ad` HAND-EDITED this generated
  file (+43 alongside `settings.sql`): this is the hand-merged file,
  not `models.go`'s 00059 lines alone.
- `db.go`, `js_detectors.sql.go`: byte-identical. `rebind.go`:
  hand-written, untouched.

Task 3's oracle is that diff. `just build`, `just vet` and the db
package green after; no hand edit of a generated file anywhere, ever:
a lane that needs a change in one changes the query or the schema.

R-S4. THE PIN (three pins: two binary-free, one binary-bound; the
absent-binary rule REJECTED). "Fails only when a query file is newer
than its generated twin" is unsound: git does not preserve mtimes, so
a fresh clone's verdict is checkout-order noise; it misses a migration
that changes `models.go` without a query, and a hand edit of a
generated file makes the twin NEWER. Instead, the pin lives where the
binary lives:

- The just side. The justfile variable `sqlc_version := "v1.30.0"`.
  `just sqlc` = the version check, then `sqlc generate`. A `sqlc` leg
  in `_ci` (and in `_ci-release`) = the version check, then the ORPHAN
  check (binary-free, ahead of the skip; `sqlc diff` exits 0 with a
  stale `orphan.sql.go` present: verified): every
  `internal/db/queries/*.sql.go` has its `*.sql`, then `sqlc diff`
  (read-only, 1.6 s; VERIFIED: exit 0 on the clean regenerated tree,
  exit 1 with a unified diff headed
  `--- a/internal/db/queries/keys.sql.go` under a planted line).
- Absent binary. LOCALLY the leg prints `sqlc: SKIPPED (sqlc
  {{sqlc_version}} not installed; install: go install
  github.com/sqlc-dev/sqlc/cmd/sqlc@{{sqlc_version}})` and passes;
  when `$CI` is non-empty (GitHub sets `CI=true`) absent FAILS.
  Present at the wrong version: FAILS naming both versions.
- The exact justfile text (the variable beside the other pins, e.g.
  after `sec_semgrep_version`; the two recipes in the
  `[group('generate')]` block beside `openapi` at :1222):

  ```just
  # sqlc: the pinned generator of internal/db/queries (openspec
  # fix-sqlc-generate). Never edit a generated file: change the query
  # or the schema, then `just sqlc`.
  sqlc_version := "v1.30.0"

  # Regenerate internal/db/queries from sqlc.yaml (the only way; never by hand)
  [group('generate')]
  sqlc: _sqlc-version
      sqlc generate

  # (internal) the pin's version check: absent or another version fails, naming the install line
  _sqlc-version:
      #!/usr/bin/env bash
      set -euo pipefail
      install="go install github.com/sqlc-dev/sqlc/cmd/sqlc@{{ sqlc_version }}"
      command -v sqlc >/dev/null 2>&1 || { echo "sqlc: sqlc {{ sqlc_version }} not installed; install: $install" >&2; exit 1; }
      have=$(sqlc version)
      [ "$have" = "{{ sqlc_version }}" ] || { echo "sqlc: found $have, the pin is {{ sqlc_version }}; install: $install" >&2; exit 1; }

  # (internal) the committed-tree pin: orphans, then the version and sqlc diff.
  # Absent binary: SKIPPED locally, FAILS when CI is set.
  [group('verify')]
  _sqlc-check:
      #!/usr/bin/env bash
      set -uo pipefail
      rc=0
      for f in internal/db/queries/*.sql.go; do
          [ -e "$f" ] || continue
          [ -f "${f%.go}" ] || { echo "sqlc: orphan $f (no ${f%.go}); delete it or restore its query file" >&2; rc=1; }
      done
      if ! command -v sqlc >/dev/null 2>&1; then
          if [ -n "${CI:-}" ]; then
              echo "sqlc: FAIL (sqlc {{ sqlc_version }} not installed; CI must install it)" >&2; exit 1
          fi
          echo "sqlc: SKIPPED (sqlc {{ sqlc_version }} not installed; install: go install github.com/sqlc-dev/sqlc/cmd/sqlc@{{ sqlc_version }})"
          exit $rc
      fi
      just _sqlc-version || exit 1
      sqlc diff || { echo "sqlc: generated code is stale or hand-edited: change the query or the schema, then just sqlc" >&2; rc=1; }
      exit $rc
  ```

  Wiring: `_ci: fmt lint _sqlc-check _test-tier2 _web-vitest build _build-thin _docs-build`
  (justfile:1173, the dependency inserted after `lint`); in
  `_ci-release` (justfile:1202) the line `just _sqlc-check` after
  `just lint`. (`sqlc version` prints exactly `v1.30.0`: read on this
  box, `/home/tobias/go/bin/sqlc`.)
- The Go tests in `internal/db`. `TestSqlcSchemaListIsTheSQLiteView`
  (always runs, no binary) reads `sqlc.yaml` (the repo already imports
  `go.yaml.in/yaml/v3`) and fails unless `sql[0].schema` equals, IN
  ORDER, `"internal/db/migrations/" + name` for every `*.sql` entry of
  `MigrationsFS("sqlite")`'s root `ReadDir` (name order); its failure
  message names the missing, extra or out-of-order file and says
  "append it to sqlc.yaml's schema list". Why: a migration added
  without its line generates no error when no query reads the table,
  and `sqlc diff` is blind to it (both sides lack the struct): the
  exact silent-stale class this change exists to close. The next one
  is `00060_plugin_rules.sql` (zone D, landing after this change):
  its lane appends one line.
  Both tests live in `internal/db` as package `db_test` (like
  `orgs_stamp_test.go`, which already calls
  `db.MigrationsFS(db.DialectSQLite)`); `go test` runs in the package
  directory, so the repo root is `filepath.Join("..", "..")`: the list
  test reads `../../sqlc.yaml`. `TestSqlcGeneratedIsCurrent`, in
  order: (1) the orphan check, binary-free, so it runs locally
  without sqlc: `filepath.Glob(root + "/internal/db/queries/*.sql.go")`,
  each must have `strings.TrimSuffix(f, ".go")`, `t.Errorf` naming
  the orphan; (2) `exec.LookPath("sqlc")` absent: `t.Fatal` when
  `os.Getenv("CI") != ""`, else `t.Skip("sqlc v1.30.0 not installed;
  install: go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0")`;
  (3) the version guard: `sqlc version`'s trimmed output must equal
  the version on the `//   sqlc vX` line of
  `internal/db/queries/models.go` (the pin the generated code
  records), else `t.Skip` locally / `t.Fatal` under `CI`, naming
  both; (4) `exec.Command("sqlc", "diff")` with `cmd.Dir = root`: a
  non-zero exit is `t.Fatalf` with its combined output and "change
  the query or the schema, then just sqlc; never the generated file".
- The CI line. TWO workflows run `just check`: `.github/workflows/ci.yaml`
  (the Tier 2 job `ci`, which also runs `just release` in the same
  job) and `release.yml` (its `ci` job). Both get the install step,
  placed after "Install just". The form: the release tarball,
  sha256-pinned (sqlc publishes NO checksums file for v1.30.0, asset
  list read via `gh api`, so the pin is ours; `go install` compiles
  pg_query_go's C, minutes per run, needs cgo). Measured: the
  tarball's static binary reports v1.30.0 and generates byte-identical
  files to the local `go install` build. The exact step, once per
  workflow:

  ```yaml
      - name: Install sqlc (pinned; the generated-SQL pin)
        run: |
          curl -fsSL -o "$RUNNER_TEMP/sqlc.tgz" https://github.com/sqlc-dev/sqlc/releases/download/v1.30.0/sqlc_1.30.0_linux_amd64.tar.gz
          echo "468aecee071bfe55e97fcbcac52ea0208eeca444f67736f3b8f0f3d6a106132e  $RUNNER_TEMP/sqlc.tgz" | sha256sum -c -
          sudo tar xzf "$RUNNER_TEMP/sqlc.tgz" -C /usr/local/bin sqlc
          sqlc version
  ```

## 3. Out of scope

The dialect twins' layout (the migration runner's), the pilot's scope
(dynamic SQL stays hand-written), sqlc's own bugs (the `''` in a comment
line becoming `”` in the emitted Go: recorded in `plugin_rules.sql`'s
header, avoided by writing), the lane-worker notes (`.agents/skills/`
edits need the owner's nod: the master's ledger, see tasks.md).
