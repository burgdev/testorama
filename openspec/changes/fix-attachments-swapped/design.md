# Design: each attachment opens its own file

Code is cited by symbol. The judge of every ruling is the brief's Why: a
reader must open the file they chose.

## 0. The surface, and what is wrong

A test's attachments show in four places that all read one document
(`Snapshot.Data("data/test-results/<id>.json")`, `testResult`): the step
tree on Results (a chip in the step that took the attachment), the
Attachments tab (every attachment once per place), the fullscreen
(`?fs=att:<hash>`) and the bare page (`/testruns/<run>/attachments/<hash>`).
The Awesome mount reads the same document. Every one of them addresses
BYTES by hash and is right about them: the server's route
(`handleResultDocumentAttachment`, keyed by hash) serves the bytes the id
names. What is wrong is the hash a STEP's link carries.

The document a reader sees for a result with a `notes.md` of its own and a
step's `notes.md` of other contents:

| place | the link's id | what the reader opens |
|---|---|---|
| the step's chip | the first row of the name (by hash order) | the other file, half the time |
| the result's own row | the other row | the other file |

Swapped, in both directions, whenever the step's own file is not the
first row of its name.

## 1. The identity's life

| stage | symbol | what it knows |
|---|---|---|
| the adapter's ref | the stored steps, raw | `name`, `source`, `type` |
| the ingest's walk | `collectStepAttachments` | every ref in document order, deduped on name+source |
| the link | `storeAttachments` (passes 1, 1b, 2), `commitAttachmentChunk` | the ref's source file and its content hash, together, once |
| the row | `attachments` (`UNIQUE (result_id, name, hash)`) | name, hash, mime, size, ref — the source is dropped |
| the registry | `upload_files` | a row for results, props, quarantine, late arrivals and legacy blob-keyed rows; a same-batch attachment file has NONE (REGISTRY-SKIP, add-storage-v3) |
| the document | `stepAttachmentLink` | the ref's name and source, the rows' names and hashes: it reads the name alone |

Nothing between the link and the document keeps the pair. The table has no
order to lean on either: `attachments.id` is `ids.New` (random bytes) and
`stored_at` is the one `now` of the pass.

## 2. The cure

**R1. A row keeps its ref's source.** `attachments.source TEXT NOT NULL
DEFAULT ''` (a portable migration; the `''` is the pre-change row). Every
writer fills it from the ref: `attStage` carries the source through
passes 1, 1b and 2 of `storeAttachments` (each holds `att.Source` or the
file's base name), `commitAttachmentChunk` writes it, and the tus
completion's own INSERT (`internal/server/tus.go`) writes it the same
way. The source is stored AS WRITTEN in the ref: the ingest pairs a
same-batch file by base name and an earlier batch's by the whole string;
the resolver tries both (R2). The UNIQUE key is untouched: two refs of
one name and one content under two sources stay one row (the blob is
what dedupes) and either ref finds it (R2's third sentence).

**R2. The resolver reads the pair.** `stepAttachmentLink(r, ref)` takes
`attRef{name, source}` (`refOf` reads it at the two call sites). The
rows of the ref's name (or of its hash, where a format names the hash)
are the candidates. One candidate is the answer. Several: the candidate
whose `Source` equals the ref's source, then its base name, is the
ref's. None by source — a ref without a source, or rows from before the
change — the FIRST row of the name stands: the pre-change answer, the
residual (R5). A ref whose source is not among the candidates but whose
content is (the deduped twin of R1) falls to the name match, which is
right: one row, one content.

**R3. A fixture's rows, not a fixture's name.** `attachmentLinks` leaves
out of the body's list the rows the fixture's own refs resolve to
through `stepAttachmentLink` (`fixtureAttachmentRefs` walks the same tree
`fixtureAttachmentNames` walked), never every row of the name: a note of
the test's own under a fixture's name is listed again. A result without a
paired container, or with unambiguous names, lists byte what it lists
today (the resolved set is the set of the name's rows).

**R4. A replaced file is the ref's newest row.** The same source uploaded
again with other bytes lands a second row (the old one is not rewritten:
no `UPDATE attachments SET hash` exists). Two candidates carry the ref's
source; the newest `stored_at` is the ref's — the ingest's own registry
rule (`attachmentFromRegistry`: `ORDER BY version DESC LIMIT 1`). The
report's stamp moves with the new row (`attStamp` reads `MAX(stored_at)`),
so a cached snapshot reads the new answer.

**R5. Runs from before keep the name match.** A row written before the
migration has `''`: R2's third sentence. The residual is the base's
behaviour on those runs, named. A backfill cannot recover most sources
(nothing kept them); where the registry still knows — a late arrival, a
legacy blob-keyed row — the storage backfill MAY copy the registry's
`filename` into rows of that run and hash (question 4.1).

## 3. The roads inside the small class, read and closed

The brief asked for an address by id or a disambiguated name, and to stop
on a changed contract. Each road below was read on the code; none cures.

- **(a) The upload registry as the identity.** `upload_files` maps a run's
  file name to its content hash — where it has a row. A same-batch
  attachment file has none (REGISTRY-SKIP: "the blob refcount plus the
  attachments table are the record"). The lane's probe
  (`probe-registry.log`): a result file with three attachments leaves one
  registry row, the result's. The common path has no answer.
- **(b) The declaration order.** Pair the k-th same-named ref with the
  k-th same-named row. No row order exists (`ids.New` random, one
  `stored_at` per pass); content dedupe collapses two sources into one
  row and shifts every later pair; a late batch links in another order.
- **(c) The declared type.** A ref's `type` against a row's mime tells
  apart a PNG from a log under one name — not two Markdown notes, the
  reported case. A truthful fraction, not the cure.
- **(d) A disambiguated display name** (`notes (2).md`). A response
  field's value changes, and the step still shows the other's bytes under
  the other's new name.
- **(e) Every candidate at the step, or none.** Each chip true to its
  bytes, a phantom in the step; or the step's own file gone from its
  step. A wrong file traded for a missing or an extra one: the owner's
  ruling, not a cure (question 4.3).

## 4. Questions for the spec review

1. The backfill of R5: a step in `internal/db/backfill.go` where the
   registry still knows, or none (the residual named, the past left)?
2. R4: newest by `stored_at`, or by the row's presence in the run's latest
   batch? (`stored_at` is the stamp the memo reads.)
3. Should (e) be ruled for the residual — a run from before with two rows
   of one name: all candidates at the step, or the first as now?
4. The Awesome mount and the terminal UI (`internal/tui/steps.go`) read
   the same document: confirm in the implementation that no other reader
   resolves a ref by name alone (the lane found `stepAttachmentLink` the
   one site in `internal/reports`).

## 5. The lane's reference material (not in the tree)

`/home/tobias/.tmp-ci/attachswap-impl-logs/full-road/`:
`attachment_identity_test.go` (the cells, red at the base `5c9d3c89`:
`go-cell-base.log`) and `resolver-reference.patch` (the synthesizer's
half as the lane wrote it against the registry, before the probe closed
road (a): `attRef`, `refOf`, `stepAttachmentLink`, the fixture skip of
R3 — reusable verbatim with `AttachmentRow.Source` in place of the
registry map).
