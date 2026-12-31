# fix-attachments-swapped: the full road (a migration)

## Why

Two attachments of one test under one name and different contents open
swapped: the reader clicks a step's `notes.md` and is shown the result's
own `notes.md`, and the other way round (`QUEUE.md`, HIGH; the alpha.8
confirmation's Q3). A reader must open the file they chose.

## The mechanism (code by symbol)

- A step's attachment ref is stored as the adapter wrote it: a `name` and
  a `source`, the file it was uploaded under. The ingest finds the file by
  the source (`collectStepAttachments` dedupes on name and source) and
  `commitAttachmentChunk` lands `(result_id, name, hash)`.
- The row drops the source, and nothing else keeps it: a same-batch
  attachment file is REGISTRY-SKIPPED (add-storage-v3: no `upload_files`
  row, no raw copy); the table has no order (`ids.New` is random,
  `stored_at` is one stamp per pass); `attachments_json` retires a linked
  ref (storage: "attachments_json keeps only the linking state").
- The synthesizer has the ref's name and source and the rows' names and
  hashes. `stepAttachmentLink` reads the ref's `name` alone and answers
  the first row of that name (`convStepList`, `convStageList`);
  `fixtureAttachmentNames` leaves every row of a fixture's name out of
  the body's list, a note of the test's own under that name included.
- The linking itself retires a ref by its name alone (`recordLinkedRef`,
  `retireRefs`, `pruneAttRefIndex`, the tus completion's `linked` set):
  the first file of a name to land retires every ref of that name, and a
  second file that arrives later is never linked; by tus it is dropped
  with `no-result-references`.
- The run's content dedupe skips a file whose bytes already landed under
  another name, and links the skipped file only when it shares a batch with
  the ref that names it. Today the name match hides the gap; a step that
  asks for its own file (R2) would lose its chip.
- The client is faithful: `resultAttachments.ts` places by id and name.

## Why this is not the small class (the lane's finding, 2026-12-30)

The cure is an address by the ref's own identity, and the identity is not
in the store. Every road inside A20 was read and closed (`design.md`
section 3): the registry (no row on the common path: the lane's probe
`probe-registry.log` shows one `upload_files` row, the result file), the
row order (none), the declared type (different-type pairs alone), a
disambiguated display name (a response change, and the association stays
wrong), all candidates or none at the step (a wrong file traded for a
phantom or a missing one: the owner's to rule, not a cure). The cure
needs one new table: a migration, out of A20.

## What changes

- **R1**: a ref keeps its file. A new side table, `attachment_sources`,
  keyed by the ref (its result, name and source), names the content hash
  linked. Both writers upsert it in the transaction that links the ref;
  `attachments` is untouched. One storage bound: a ref whose name and
  source together exceed 2048 bytes writes no row; its link lands as at the
  base (design R1).
- **R2**: the synthesizer resolves a ref by its name AND its source. A ref
  whose own file has not landed carries no link, never another ref's file
  (one named limit, a replaced file's old row: `design.md` R2); a run from
  before keeps the name match.
- **R3**: a fixture's attachments are left out of the body's list by the
  rows its own refs resolve to, never by its name at large; a row that
  keeps no source keeps the base's rule.
- **R4**: a replaced file is the ref's: the upsert moves the ref to the
  bytes of its latest link, new or seen before, and the report's stamp
  moves with it.
- **R5**: runs from before keep no source, and nothing invents one: no
  backfill.
- **R6**: a ref is retired by its name and its source, so a second file of
  one name still links when it arrives later.
- **R7**: a file the run's content dedupe skips still links under its own
  source: the bytes are stored once, the ref keeps its file.
- No route, response field or client change: a link's `id` is a hash, as
  today, and only its value is corrected. `UNIQUE (result_id, name, hash)`
  stays; the blob is what dedupes.

## Acceptance

The cells red at the base `5c9d3c89` (the lane ran them there:
`attachswap-impl-logs/go-cell-base.log`; the file is in
`attachswap-impl-logs/full-road/` for the implementing lane):

- `TestSameNamedAttachmentsEachOpenTheirOwnFile` (`internal/reports`):
  the result's own note and two steps' notes share a name; each step's
  link names its own file. Red at the base: `the step "write the step
  note" carries [1410ac7f…], want its own file 14e838d3…`.
- `TestAFixtureAndTheResultEachKeepTheirOwnNote`: a fixture's note and
  the result's own share a name; the fixture's node carries the
  fixture's file, the body's list the result's alone. Red at the base:
  `the body's attachments = [], want the result's own note alone`. The
  implementing lane changes the cell's contents so that the fixture's file
  is NOT the first of its name by hash: with the lane's contents it is the
  first, and M1 would leave the cell green.
- `TestSameNamedAttachmentOfARunFromBeforeKeepsTheFirstRow` (written at
  the implementation: the run's `attachment_sources` rows deleted): the
  first row of the name stands, the residual's bound.
- The journey cell `attachmentsSameName.e2e.ts` (A18's cheap form): a
  step's `notes.md` opened shows its own text, the result's own its own;
  the pair's shots before the assertions.

The cells of the two spec reviews' findings, each with its mutant:

- Three steps, one name, the second and third with the same bytes: each
  opens its own bytes, whichever hash sorts first (two fixtures, one per
  order). **M5** one source per row: red.
- Two refs of one name, the files in two later batches, and again by tus:
  two rows, each step its own file, no `no-result-references`. **M6**
  retirement by name: red.
- One of two same-named files not landed: its step carries no link; the
  other's is right. **M7** a single candidate always answers: red.
- A run from before whose fixture holds two files of one name: neither is
  in the body's list. **M8** the no-source rule dropped: red.
- A container landed again with its attachment's bytes A, B, then A: the
  fixture opens A, read through the cached snapshot. **M9** the stamp
  without `attachment_sources`: red.
- Two refs of one name whose two files hold the same bytes, in three
  orders: both files in one later batch; one each in two later batches;
  both in one batch before the result. One attachments row, two sources,
  and each step's link opens the bytes. **M10** pass 2 skips a `deduped`
  file: the first two orders red. **M11** the registry read ignores `noop`
  rows: the third red.
- `TestIngestProfileHarness`: its deliberate twins now link, and no
  declared ref is left over.
- A ref whose name and source together exceed the storage bound, by batch
  and by tus: the link lands (its attachments row, its event, the ref
  retired) and no source names it. **M12** the bound dropped: red on both
  engines (Postgres: the index row is refused and the chunk fails;
  SQLite: a row landed).

M9 reds only where nothing else moves the stamp. A landed container moves
the run's container stamp, so the last A arrives ALONE, after its changed
container and a read of the snapshot; in one batch with the container the
mutant would stay green. A and B each arrive with their container BESIDE
THE RESULT (with B re-sent: a noop): a fixture's file is registry-skipped
only in a batch that carries its result, so the registry keeps no row that
would link the ref before the last A does.

The storage delta's scenarios have their cells beside the writers
(`internal/ingest`, `internal/server`), the migration's own beside the
migration (`internal/db`).

The other named mutants, each red:

- **M1 the source ignored** (`stepAttachmentLink` never reads
  `AttachmentRow.Sources` and answers the first row of the name): the two
  cells red at the base red.
- **M2 the writer drops it** (`commitAttachmentChunk` upserts no
  `attachment_sources` row): the same two red, and the batch cells of the
  storage delta; the tus twin (`insertAttachment` upserts none) reds the
  tus cell.
- **M3 the fixture skip by name** (`attachmentLinks` skips a name): the
  fixture cell red at "the body's attachments".
- **M4 the step for a run from before removed** (`stepAttachmentLink`
  answers no candidate that keeps no source): the residual cell red.

## Evidence

The cheap UI form (A18): the server's data moves, and no markup, style or
control does. The pair is the journey cell's: the before at the change's
base on `main`, the after at the tip, one committed recipe, each side's
log naming its commit and every shot's sha256.

Gates, by lot (`tasks.md`): lot 1, `dev sqlc`, `dev test
'00071|Sqlc|Migrat|TenancySchema' ./internal/db`; lot 2, `dev test
'Attach|Retire|Container|Ledger|Dedupe|Noop|ProfileHarness'
./internal/ingest`, `dev test Tus ./internal/server`,
`dev test UploadRegistry ./internal/db`; lot 3, `dev test
'SameNamed|AFixtureAndTheResult|Attach|Stamp|Revision' ./internal/reports`
and `dev web types`. The whole packages are the quiet-window committed-tree
check.
