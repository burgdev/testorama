# Tasks: fix-sqlc-generate

The zones: `sqlc.yaml`, the `justfile`'s `[generate]` group and
`check`'s legs, `internal/db/queries/keys.sql` and `settings.sql`
(comments alone), the generated files under `internal/db/queries/`,
`internal/db` (the pin), `docs-site` (the developer page that names the
recipe, if one exists). Nothing else.

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD (fresh context; it rules on
      R-S1's config shape (a list or a glob: which sqlc v1.30.0 honours
      for the SQLite engine, read from sqlc's documentation or a
      scratch run), R-S3's regeneration truth, R-S4's two legs and the
      CI line). ORACLE: the record in `_work/briefs/`.
- [ ] 1. THE RECIPE AND THE CONFIG (zone: `justfile`, `sqlc.yaml`):
      `just sqlc`; the schema list without the Postgres twins; the
      header rewritten. Red-first: `sqlc generate` through the
      committed config exits 1 before (recorded), the recipe succeeds
      after. ORACLE: the two lines.
- [ ] 2. THE COMMENTS (zone: the two query files): ASCII; the
      strip-and-hash oracle comment-only. ORACLE: the hashes equal.
- [ ] 3. THE REGENERATION (zone: the generated files): through the
      recipe; every file byte-identical except `models.go` (and any
      file the 00059 lane hand-merged), the diff listed; `just build`,
      `just vet`, `just testf '.' ./internal/db/...` green.
- [ ] 4. THE PIN (zone: `internal/db`, the `justfile`'s check legs,
      the CI workflow's one line): `TestSqlcGeneratedIsCurrent` red
      under a planted edit of a generated file, green on the committed
      tree; the `sqlc` leg; the install line. ORACLE: the mutant red.
- [ ] 5. THE CODE REVIEW (sonnet, fresh context, against the diff of
      tasks 1 to 4 and this spec). ORACLE: the record.
- [ ] 6. THE MASTER LANDS (strict pathspec); the committed tree
      re-checked (`just check` with its new leg green); the change
      archived, its ADDED requirement folded into `ci-release`.
      ORACLE: the DONE note.
