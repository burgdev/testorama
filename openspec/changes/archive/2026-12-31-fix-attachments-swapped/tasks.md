# fix-attachments-swapped tasks

Rulings live in `design.md`; the cells and their mutants in `proposal.md`.
Each cell is written first and is red, then the code, then it is green.
Never commit. `dev lint` once, at the end. This change opens as a full
road (A20: a migration): its spec is reviewed (opus, two rounds, A5)
BEFORE any implementation.

THE ZONE, BY LOT (nothing else is touched; a need outside it goes back to
the master):

| Lot | Files |
|---|---|
| 1, the migration alone | `internal/db/migrations/00071_attachment_sources.sql`, `sqlc.yaml`, `internal/db/queries/models.go` (by `dev sqlc`), `internal/db/upgrade_00071_test.go` (both engines, up and down) |
| 2, the writers | `internal/ingest/service.go`, `internal/ingest/containers.go`, `internal/ingest/attachment_sources_test.go`, `internal/ingest/profile_harness_test.go`, `internal/db/upload_registry_index_test.go`, `internal/server/tus.go`, `internal/server/it_tus_test.go` |
| 3, the reader | `internal/reports/store.go`, `internal/reports/synthesize.go`, `internal/reports/attachment_identity_test.go`, `web/tests/journey/attachmentsSameName.e2e.ts`, `docs-site/docs/guides/testruns.md` |

In this order; each lot is safe on `main` without the next.

The migration's number is the next free one at the landing (00071 today);
no applied migration is edited. The journey cell takes A18's cheap form.

## 1. The before, first (the cells land with lot 3)

- [x] 1.1 The cells of `proposal.md` for the reader are written in
      `internal/reports/attachment_identity_test.go`, from the lane's logs
      (`attachswap-impl-logs/full-road/`): the two red at the base, the
      run from before, those of M5, M7 and M8, and each step's own link in
      R7's three orders. The two are red at the base:
      `dev test 'SameNamed|AFixtureAndTheResult' ./internal/reports`.
- [x] 1.2 The journey cell uploads its own fixture (a result with a note of
      its own and a step's note of one name; a passed test; its own
      project) and shoots BEFORE it asserts. The fixture's contents are
      chosen so that the step's file is NOT the first of its name by hash;
      it also holds a fixture's note of that name, whose result row the
      base leaves out. The before shots at this change's base on `main`
      (A18: the lane's pair, one committed recipe, each log naming its
      commit and the shots' sha256).

## 2. The table and its writers (R1, R4, R6, R7)

- [x] 2.1 Lot 1. The migration `00071_attachment_sources.sql`, one portable
      file, its line in `sqlc.yaml`'s schema list, then `dev sqlc`. The
      upgrade test on both engines: up on a run from before leaves its
      attachments rows as they were and the new table empty; a deleted
      result takes its rows; down drops the table. `org_id` as R1 writes
      it: the tenancy stamp gate green on both engines.
      Lot 1 note (2026-12-31): the migration, its `sqlc.yaml` line, the
      `models.go` of `dev sqlc` and `upgrade_00071_test.go`; the index is
      `ix_attachment_sources_run`. No writer and no reader yet: a server at
      this lot behaves as before, and the reader's two cells stay red until
      lot 3. 1.1 and 1.2 are lot 3's (section 1's heading and the lot
      table), so no cell of theirs and no pair is in this lot.
- [x] 2.2 Lot 2. `attStage`, `attLink` and `attLinkTus` carry the source as
      written, through the three passes, `refIndexFor` and
      `foldAttRefLinks`; `commitAttachmentChunk` and the tus
      `insertAttachment` upsert the ref's row in their transaction, also
      after an attachments insert that was a no-op. The cells of
      `storage/spec.md`'s added requirement, by batch and by tus: two files
      under one name; one content under two sources (the blob counted
      once); a ref linked again to other bytes, new and seen before. M2
      red, and its tus twin. The bound of R1's second limit
      (`ingest.AttRefKeyMax`, both writers):
      `TestAttachmentRefPastTheStorageBoundLinks` and its tus
      twin `TestTusAttachmentRefPastTheStorageBoundLinks`, on both engines.
      M12 red.
- [x] 2.3 Lot 2. The retirement by name and source (R6): `recordLinkedRef`,
      `retireRefs`, `pruneAttRefIndex`, `foldAttRefLinks`,
      `RetireAttachmentRefs` and the tus `linked` set. The cell of M6: two
      refs of one name, the files in two later batches, and again by tus.
      The tus half reads the two rows and no `no-result-references`; each
      step's own file is read in lot 3. M6 red on both lanes.
- [x] 2.3b Lot 2. A file skipped as known content links (R7): pass 2 and
      `attachmentFromRegistry`. The cell's three orders in
      `attachment_sources_test.go` (one row, two sources), each step's own
      link in lot 3. The harness's pinned "NO link" becomes a link. M10 and
      M11 red. The noop read's plan is pinned on both engines
      (`TestUploadRegistryIndexPlannerSQLite` and its Postgres twin).
      Lot 2 note (2026-12-31): every cell runs on both engines, and R7's
      three orders on both storage planes too (one object per file, and the
      pack the server runs: the twin links from the anchor's member, else
      the blob plane). The bound is `ingest.AttRefKeyMax` in Go, exported
      for the tus writer. An explicit tus `resultFile` link retires exactly
      the pair it writes, (base name, base name). The bound's cells name an
      INCOMPRESSIBLE 3 kB source: a compressible one is TOASTed into the
      Postgres key, and M12's refusal would not show.
- [x] 2.4 Lot 3. `attStamp` folds the run's `attachment_sources` into
      `flags`. The cell of M9: a container landed again with its
      attachment's bytes A, B, then A, the snapshot read through the cache
      between the landings and the last A arriving alone, after its changed
      container and a read (`proposal.md`); the fixture opens A. M9 red. (The same source
      uploaded again alone lands no row: its ref was retired.)

## 3. The resolver (R2, R3), lot 3

- [x] 3.1 `AttachmentRow.Sources` read by the store; `stepAttachmentLink`
      takes `attRef{name, source}` and reads the pair in R2's order. The
      step cell, the run from before, the cells of M5 and M7 and R7's
      three orders green; M1, M4, M5 and M7 red.
- [x] 3.2 `attachmentLinks` leaves out the rows the fixture's refs resolve
      to (`fixtureAttachmentRefs`), and the rows that keep no source and
      bear a fixture's name. The fixture cell and the cell of M8 green; M3
      and M8 red.
- [x] 3.3 The journey cell green at the tip; the after shots; the pair in
      the handoff.
      Lot 3 note (2026-12-31): nine cells in `attachment_identity_test.go`, every
      one on SQLite and Postgres; the stamp folds the run's source rows as a
      `s<count>:<max>` segment of `flags`, a run without them byte for byte as
      before. M9's cell carries the RESULT in every batch but the last A's: a
      replacement container's file is registry-skipped only beside its result,
      and a container landing without its file links the registry's copy where
      one is kept (design R4's named limit), which retires the ref before the
      last A. The
      journey cell is the pair's recipe: every leg shoots first and asserts
      soft, so the base leaves all five pictures.

## 4. The handoff

- [x] 4.1 `dev build`; `dev web types` (the journey cell is TypeScript);
      the gates of each lot named in `proposal.md`; `dev lint` once.
- [x] 4.2 Docs, lot 3: `docs-site/docs/guides/testruns.md` names the limit
      for runs from before, in one sentence.
