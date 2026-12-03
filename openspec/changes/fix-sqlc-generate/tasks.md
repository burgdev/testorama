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

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD (fresh context; round 1 ruled,
      and this is its fix round: R-S1's config shape is an explicit
      ordered list, never a glob, read from sqlc v1.30.0's source and
      a scratch run; R-S3's regeneration truth (three files move);
      R-S4's three pins, the absent-binary rule rejected; the CI line
      (two workflows)). ORACLE: the record in `_work/briefs/`.
- [ ] 1. THE COMMENTS (R-S2; zone: the two query files): ASCII, the
      15 em dashes (5 + 10) and nothing else. ORACLE: for each file,
      `sed '/^[[:space:]]*--/d' <file> | sha256sum` equal at HEAD and
      after.
- [ ] 2. THE RECIPE AND THE CONFIG (R-S1; zone: `justfile`,
      `sqlc.yaml`): `just sqlc`, `_sqlc-version` and the `sqlc_version`
      pin of R-S4's justfile text verbatim; the schema list of R-S1
      verbatim (53 entries in name order, never a glob);
      the header rewritten. Red-first: `sqlc generate` through the
      committed config exits 1 before (recorded), the recipe succeeds
      after (it does, because task 1 ran: with the em dashes kept, the
      list config still exits 1 on the two files' rewrite errors).
      ORACLE: the two lines.
- [ ] 3. THE REGENERATION (R-S3; zone: the generated files): through
      the recipe; byte-identical except `models.go` (+464/-104, 28
      structs), `keys.sql.go` (+12/-0, comment lines only) and
      `settings.sql.go` (+29/-8, comment lines plus the `ListAuditOrg`
      reorder, non-comment multiset identical); `just build`, `just
      vet`, `just testf '.' ./internal/db/...` green.
- [ ] 4. THE PINS AND THE CI LINE (R-S4; zone: `internal/db`, the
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
      red.
- [ ] 5. THE CODE REVIEW (sonnet, fresh context, against the diff of
      tasks 1 to 4 and this spec). ORACLE: the record.
- [ ] 6. THE MASTER LANDS (strict pathspec); the committed tree
      re-checked (`just check` with its new leg green); the change
      archived, its ADDED requirement folded into `ci-release`.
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
