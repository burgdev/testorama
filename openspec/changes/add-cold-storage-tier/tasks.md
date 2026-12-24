# Tasks: add-cold-storage-tier

The implementer's list. Starts when `add-access-aware-retention` is on `main`
(rebase first; check that 00070 is still the next free migration number). The
design states the behaviour; test mechanics are yours. Every mutant is an edit
that is run, logged red and restored. Focused cells through the devtool;
`dev lint` once, at the end; never commit.

## The zone (complete)

- `internal/storage`: the pair's constructor and resolver, the disjoint check,
  the marker and the probe
- `internal/blobstore`: `reader.go`, `packreader.go`, `blobstore.go`
- `internal/blobledger`: `Standing`, `Registered`, `Landed`, the clear, the
  move's guarded UPDATE
- `internal/ops`: a new tier pass file, `gc.go`, `gc_packs.go`, `defaults.go`,
  `retention.go`
- `internal/config` (with `cfgfile`), `schemas/`
- `internal/db/migrations/00070_cold_storage_place.sql`, sqlc output, the
  migration cells
- `internal/obs` (the label), `internal/server` (the wiring,
  `handleStorageDelete`, the settings guard)
- `internal/commands/full` (serve, job, doctor, init), `cmd/testorama-srv`
  (serve, jobs, usage text)
- `docs-site/docs/self-hosting/{database-storage,configuration,troubleshooting}.md`
- the change's own folder

Not in the zone: `web/`, the TUI, `api/`, the stamp's recorder and its call
sites.

## 1. The ledger

- [ ] 1.1 The migration (design §5.1) and its cells. K24.
- [ ] 1.2 `Standing` carries the place; `Registered` is true for a hot row
  only; `Landed` sets the place hot and `placed_at`, and matches a cold row and a row with no
  live reference. K15.
- [ ] 1.3 Clearing a flag gets its own statement; `verifyBlobs` uses it. K16.

## 2. The roots

- [ ] 2.1 `cold_url` through every plane of `storage.url`: TOML, env, config
  dir, export, redaction, freeze and pending, the settings lock and its 409,
  the generated schema, the init scaffold.
- [ ] 2.2 The constructor and the resolver (design §2.4), with one gate per
  root. K23. The disjoint check and the capability check. K19.
- [ ] 2.3 The marker and the probe (design §2.1, §2.3). K14, K19.
- [ ] 2.4 Both binaries' serve and jobs, and doctor, open the pair; the boot's
  ERROR line; the metrics label; the wire reporter stays with the hot root.

## 3. The readers

- [ ] 3.1 The place-aware seam for blobs and packs, the second look, the error
  without a cold root (design §5.3). K11, K12, K13, K14.
- [ ] 3.2 No extra query or request without a cold root. K6.

## 4. The sweep

- [ ] 4.1 `cold_after_days`: retention.yaml, env, `RetentionView`; the project
  file refuses it.
- [ ] 4.2 The tier pass: the condition, the order, the guarded UPDATE, the
  failures, the hour's bound (design §3.2, §4, §6.1). K1 to K5, K7 to K10, K22.
- [ ] 4.3 The object sweeps over two roots, the residues, the corrected places,
  a run's death, the manual delete (design §6.2). K12, K17, K18.
- [ ] 4.4 The summary keys, the job payload, the dry run (design §6.3). K21.
- [ ] 4.5 The Garage leg. K20.

## 5. The docs

- [ ] 5.1 The three pages (design §9).

## 6. The gates

- [ ] 6.1 The focused cells of design §10, each mutant logged.
- [ ] 6.2 `openspec validate add-cold-storage-tier --strict`; the assembler
  `--check --root` rc 0; `bash scripts/check-vocabulary.sh`; `dev typos`.
- [ ] 6.3 `dev lint`, once.
- [ ] 6.4 The handoff proves an empty diff under `web/src` and `api/`.
