# Tasks: fix-sqlc-generate

The zones: `sqlc.yaml`, the `justfile`'s `[generate]` group and
`check`'s legs (`_ci` and `_ci-release`), `internal/db/queries/keys.sql`
and `settings.sql` (comments alone), the generated files under
`internal/db/queries/`, `internal/db` (the pins), the two workflows
that run `just check` (`.github/workflows/ci.yaml` and `release.yml`,
one install step each). No docs-site page: none names sqlc or the
queries (`docs-site/docs/developers/`, `DEVELOPMENT.md`: grep 0), so
the recipe's `just help` line and the `sqlc.yaml` header are the docs.
Nothing else.

- [x] 0. THE OPUS SPEC REVIEW OF RECORD (fresh context; round 1 ruled,
      and this is its fix round: R-S1's config shape is an explicit
      ordered list, never a glob, read from sqlc v1.30.0's source and
      a scratch run; R-S3's regeneration truth (three files move);
      R-S4's three pins, the absent-binary rule rejected; the CI line
      DONE (2026-12-03): two opus rounds (`_work/briefs/spec-review-sqlc-generate.round1.md`
      FIX-FIRST six, `.round2.md` FIX-FIRST three then 'approved without
      another round' once applied; the folds 22c757cd and 518dd0f4).
      (two workflows)). ORACLE: the record in `_work/briefs/`.
- [x] 1. THE COMMENTS (R-S2; zone: the two query files): ASCII, the
      15 em dashes (5 + 10) and nothing else. ORACLE: for each file,
      `sed '/^[[:space:]]*--/d' <file> | sha256sum` equal at HEAD and
      after. (DONE 2026-12-03: the 15 lines, 14 commas and 1 colon
      (`settings.sql:39`, the justification clause); 0 em dashes and 0
      non-ASCII bytes in any query file after; the oracle EQUAL for
      both files, `keys.sql` 489b3c6b..., `settings.sql` 73127853...;
      diffstat 15/15, no statement touched.)
- [x] 2. THE RECIPE AND THE CONFIG (R-S1; zone: `justfile`,
      `sqlc.yaml`): `just sqlc`, `_sqlc-version` and the `sqlc_version`
      pin of R-S4's justfile text verbatim; the schema list of R-S1
      verbatim (53 entries in name order, never a glob);
      the header rewritten. Red-first: `sqlc generate` through the
      committed config exits 1 before (recorded), the recipe succeeds
      after (it does, because task 1 ran: with the em dashes kept, the
      list config still exits 1 on the two files' rewrite errors).
      ORACLE: the two lines. (DONE 2026-12-03: RED-FIRST recorded,
      `sqlc generate` through the OLD config on the untouched tree
      exit 1, 57 error lines (the Postgres twins' parse errors and
      the `already exists` collisions), nothing written; the list
      config with the em dashes kept, exit 1 on exactly the two files
      (`SELECid`, `SELid`, `Sid`, `SELECname`, `ame`, `IMIT`), 0 schema
      errors; `just sqlc` after, exit 0. The 53-entry list is the
      design's block byte for byte and equals the tree's SQLite view
      in order; the pin beside the `sec_*` pins; the two version-check
      reds recorded: absent (exit 1, naming the version and the
      install line) and v1.29.0 (exit 1, naming both).)
- [x] 3. THE REGENERATION (R-S3; zone: the generated files): through
      the recipe; byte-identical except `models.go` (+464/-104, 28
      structs), `keys.sql.go` (+12/-0, comment lines only) and
      `settings.sql.go` (+29/-8, comment lines plus the `ListAuditOrg`
      reorder, non-comment multiset identical); `just build`, `just
      vet`, `just testf '.' ./internal/db/...` green. (DONE 2026-12-03:
      numstat exactly the design's: `models.go` +464/-104 (83 to 111
      structs, 28 added, 0 removed), `keys.sql.go` +12/-0 (the five
      `tenancy:` doc comments, 0 non-comment lines),
      `settings.sql.go` +29/-8 (21 comment lines; the six-line
      `ListAuditOrg` block after `ListAudit`; the non-comment
      multiset IDENTICAL by sorted diff); `db.go`,
      `js_detectors.sql.go`, `rebind.go` byte-identical; nothing new.
      `just build`, `just vet`, `just testf '.' ./internal/db/...`
      all exit 0.)
- [x] 4. THE PINS AND THE CI LINE (R-S4; zone: `internal/db`, the
      `justfile`'s legs `_ci` and `_ci-release`, the two workflows
      `.github/workflows/ci.yaml` and `release.yml`, one step each):
      `TestSqlcSchemaListIsTheSQLiteView` red under a removed schema
      line, green on the committed tree; `TestSqlcGeneratedIsCurrent`
      red under a planted edit of a generated file, green on the
      committed tree, skipped when the binary is absent (fatal when
      `CI` is set); the `_sqlc-check` leg of R-S4's justfile text
      verbatim, wired into `_ci` and `_ci-release` (the orphan check,
      the version check, `sqlc diff`, the local SKIPPED line); the
      install step of R-S4 in BOTH workflows. ORACLE: the two mutants
      red. (DONE 2026-12-03: `internal/db/sqlc_pins_test.go`, package
      `db_test`, the four steps verbatim. The mutants, each through
      the test AND the leg, each restored byte-identical: a planted
      line in `keys.sql.go` reds the test (`sqlc diff: ... stale or
      hand-edited`) and the leg (exit 1, the diff headed
      `--- a/internal/db/queries/keys.sql.go`); an orphan
      `orphan.sql.go` that compiles reds the test's step 1 and the
      leg, with the binary present AND absent (the orphan check ahead
      of the skip; `sqlc diff` alone exits 0 with it present); the
      `00030` line removed reds the list test (`lacks
      internal/db/migrations/00030_storage_analytics.sql ... append
      it to sqlc.yaml's schema list`), and so do a swapped pair
      (`out of order at [24]`), an added Postgres twin (`delete the
      line`) and a migration added without its line. Absent binary:
      the test `--- SKIP` with the install line locally, `--- FAIL`
      under `CI=true`; the leg `SKIPPED` exit 0 locally, `FAIL` exit 1
      under `CI=true`; wrong version: the test skips locally and
      fails under CI naming both, the leg fails naming both. The leg
      is R-S4's text verbatim, `_ci: fmt lint _sqlc-check ...`, the
      `just _sqlc-check` line after `just lint` in `_ci-release`; the
      install step in both workflows after Install just, its sha
      verified against the live asset, the tarball's binary `v1.30.0`
      and `sqlc diff` exit 0 on the committed tree.)
- [x] 5. THE CODE REVIEW (sonnet, fresh context, against the diff of
      DONE (2026-12-03; the record
      `_work/briefs/code-review-sqlc-generate.round1.md`): APPROVED, no
      fix-first item; every oracle recomputed by the reviewer (the two
      comment hashes equal, the three generated diffs as designed, the
      list test sound and not tautological, the sha verified against the
      live asset), every mutant re-planted (a removed entry, a Postgres
      twin added, a planted edit, an orphan, a wrong version, an absent
      binary locally and under CI); three non-blocking notes (the version
      named in three places on a bump; `just check fast` does not call the
      leg; `StorageMetum`).
      tasks 1 to 4 and this spec). ORACLE: the record.
- [x] 6. THE MASTER LANDS (strict pathspec); the committed tree
      re-checked (`just check` with its new leg green); the change
      archived, its ADDED requirement folded into `ci-release`.
      DONE (2026-12-03, the master: landed by strict pathspec, the committed
      tree re-checked, the change archived in the consecutive commit).
      ORACLE: the DONE note.

## The master's ledger (not a task of this change; outside its zones)

- The lane-worker rule, "a lane that adds a query generates through
  `just sqlc`, never by hand", into
  `.agents/skills/lane-worker/SKILL.md`: BLOCKED on the owner's nod
  (AGENTS.md: skills change only with the owner's approval). Until it
  lands, the `sqlc.yaml` header and the recipe's `just help` line
  carry the rule.
- Zone note: the justfile is a shared file; confirm no open lane (R9b
  zone T) holds it before landing.
