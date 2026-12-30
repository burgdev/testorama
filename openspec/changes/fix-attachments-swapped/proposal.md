# fix-attachments-swapped — handed back: the full road (A20: a migration)

## Why

Two attachments of one test under one name and different contents open
swapped: the reader clicks a step's `notes.md` and is shown the result's
own `notes.md`, and the other way round (`QUEUE.md`, HIGH; the alpha.8
confirmation's Q3). A reader must open the file they chose.

## The mechanism (code by symbol)

- A step's attachment ref is stored as the adapter wrote it: a `name` and
  a `source`, the file it was uploaded under. The ingest links the ref by
  that pair (`collectStepAttachments` dedupes on name+source;
  `commitAttachmentChunk` lands `(result_id, name, hash)`).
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
needs one new column: a migration, out of A20. The lane STOPS (A20) and
hands back this spec; nothing of its code is in the tree.

## What changes (the full road)

- **R1**: an attachment row keeps its ref's `source`: `attachments.source`,
  a new column, `''` on a row written before.
- **R2**: the synthesizer resolves a ref by its name AND its source; a
  row without a source (a run from before) keeps the name match.
- **R3**: a fixture's attachments are left out of the body's list by the
  rows its own refs resolve to, never by its name at large.
- **R4**: a replaced file (the same source, new bytes) is the ref's
  newest row.
- No route, response field or client change: the link's `id` is the hash
  today. `UNIQUE (result_id, name, hash)` stays; the blob is what dedupes.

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
  `the body's attachments = [], want the result's own note alone`.
- `TestSameNamedAttachmentOfARunFromBeforeKeepsTheFirstRow` (written at
  the implementation: the rows' source blanked): the first row of the
  name stands — the residual's bound.
- The journey cell `attachmentsSameName.e2e.ts` (A18's cheap form): a
  step's `notes.md` opened shows its own text, the result's own its own;
  the pair's shots before the assertions.

The named mutants, each red:

- **M1 the source ignored** (`stepAttachmentLink` never reads
  `AttachmentRow.Source`): the two cells red at the base's lines.
- **M2 the writer drops it** (`commitAttachmentChunk` lands `''`): the
  same two red.
- **M3 the fixture skip by name** (`attachmentLinks` skips a name): the
  fixture cell red at "the body's attachments".
- **M4 the name match removed** (`stepAttachmentLink` answers nil without
  a source): the residual cell red.

Gates: `dev test SameNamed|AFixtureAndTheResult ./internal/reports`; the
touched families `dev test Attachment ./internal/ingest` and the
migration's shape cells under `internal/db`; `dev sqlc` where the queries
change. The whole packages are the quiet-window committed-tree check.
