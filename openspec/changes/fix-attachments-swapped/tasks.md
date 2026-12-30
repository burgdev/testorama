# fix-attachments-swapped tasks

Rulings live in `design.md`; the cells and their mutants in `proposal.md`.
Each cell is written first and is red, then the code, then it is green.
Never commit. `dev lint` once, at the end. This change opens as a full
road (A20: a migration): its spec is reviewed (opus, two rounds, A5)
BEFORE any implementation.

THE ZONE (nothing else is touched; a need outside it goes back to the
master):

| | Files |
|---|---|
| `internal/db/migrations/` | `00071_attachment_source.sql` (the next free number at the landing; a SQLite twin if the statement is not portable) |
| `internal/db/` | `backfill.go` (question 4.1 only, if ruled), the migration's shape cells |
| `internal/ingest/` | `service.go` (`attStage`, `storeAttachments` passes 1, 1b, 2, `commitAttachmentChunk`, `storeAttachmentBlob`), tests |
| `internal/server/` | `tus.go` (the completion's INSERT) |
| `internal/reports/` | `store.go` (`AttachmentRow.Source`, the attachments SELECT), `synthesize.go` (`stepAttachmentLink`, `attachmentLinks`, `convStepList`, `convStageList`, the fixture refs), tests |
| `web/tests/journey/` | `attachmentsSameName.e2e.ts` (new; A18's cheap form) |

## 1. The before, first

- [ ] 1.1 The cells of `proposal.md` land in `internal/reports/`
      (`attachment_identity_test.go`, from the lane's logs:
      `attachswap-impl-logs/full-road/`), and the residual cell is written
      with the column present. Red at the base: `dev test
      'SameNamed|AFixtureAndTheResult' ./internal/reports`.
- [ ] 1.2 The journey cell uploads its own fixture (a result with a note of
      its own and a step's note of one name; a passed test; its own
      project) and shoots BEFORE it asserts. The before shots at this
      change's base on `main` (A18: the lane's pair, one committed recipe,
      each log naming its commit and the shots' sha256).

## 2. The column and its writers (R1, R4)

- [ ] 2.1 The migration; `dev sqlc` where a query names the table's columns.
- [ ] 2.2 `attStage` carries the source; the three passes fill it; the
      INSERT writes it. The tus completion's INSERT writes it.
- [ ] 2.3 The ingest cells of `storage/spec.md`: two files under one name;
      one content under two sources; a file after its result. M2 red.
- [ ] 2.4 R4's cell: the same source uploaded again with other bytes; the
      newer row is the ref's.

## 3. The resolver (R2, R3)

- [ ] 3.1 `AttachmentRow.Source` read by the store; `stepAttachmentLink`
      takes `attRef{name, source}` and reads the pair; the residual's
      sentence stands. Cells 1.1 green; M1 and M4 red.
- [ ] 3.2 `attachmentLinks` leaves out the fixture's resolved rows
      (`fixtureAttachmentRefs`). The fixture cell green; M3 red.
- [ ] 3.3 The journey cell green at the tip; the after shots; the pair in
      the handoff.

## 4. The handoff

- [ ] 4.1 `dev build`; `dev web types` (the journey cell is TypeScript);
      the touched families named in `proposal.md`; `dev lint` once.
- [ ] 4.2 Docs: `docs-site/docs/guides/testruns.md` names the limit for
      runs from before, in one sentence.
