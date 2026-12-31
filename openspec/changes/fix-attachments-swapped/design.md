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

A second defect stands behind the first: where the two files arrive apart,
the second is never linked at all (R6), and the step that owns it opens
the first.

## 1. The identity's life

| stage | symbol | what it knows |
|---|---|---|
| the adapter's ref | the stored steps, raw | `name`, `source`, `type` |
| the ingest's walk | `collectStepAttachments` | every ref in document order, deduped on name and source |
| the link | `storeAttachments` (passes 1, 1b, 2), `commitAttachmentChunk`; by tus `resolveLinks`, `insertAttachment` | the ref's source file and its content hash, together, once |
| the row | `attachments` (`UNIQUE (result_id, name, hash)`) | name, hash, mime, size, ref: the source is dropped |
| the retirement | `recordLinkedRef`, `retireRefs`, `pruneAttRefIndex`, the tus `linked` set | the name alone: every ref of the name goes with the first one linked |
| the run's content dedupe | the staging, pass 2 of `storeAttachments`, `attachmentFromRegistry` | a file whose bytes landed under another name is `deduped`, a `noop` row: linked only in one batch with the ref that names it, a gap the name match hides today (R7) |
| the registry | `upload_files` | a row for results, props, quarantine, late arrivals and legacy blob-keyed rows; a same-batch attachment file has NONE (REGISTRY-SKIP, add-storage-v3) |
| the document | `stepAttachmentLink` | the ref's name and source, the rows' names and hashes: it reads the name alone |

Nothing between the link and the document keeps the pair. The table has no
order to lean on either: `attachments.id` is `ids.New` (random bytes) and
`stored_at` is the one `now` of the pass.

## 2. The cure

**R1. A ref keeps its file.** A new table, one portable migration:
`attachment_sources (org_id, testrun_id, result_id, name, source, hash,
stored_at)`, all NOT NULL, `org_id` with the house's default and its
REFERENCES `orgs(id)` (the tenancy stamp gate; both writers name it, never
the default), `PRIMARY KEY (result_id, name, source)`, `result_id`
REFERENCES `test_results(id)` ON DELETE CASCADE, index `(testrun_id,
stored_at)`. `attachments` is untouched. In the transaction that links a
ref, both writers (`commitAttachmentChunk`, the tus `insertAttachment`)
upsert its row, also when the attachments insert was a no-op: `ON CONFLICT
(result_id, name, source) DO UPDATE SET hash = excluded.hash, stored_at =
excluded.stored_at WHERE attachment_sources.hash <> excluded.hash`. The
blobs ledger still counts new attachments rows alone. The source is the
ref's as written: `attStage`, `attLink` and the tus `attLinkTus` carry it.
An explicit tus `resultFile` names no ref: its source is the file's base
name. A ref without a source writes no row.

A second named limit: a ref whose name and source together exceed
`ingest.AttRefKeyMax` bytes (2048) writes no row either. Postgres refuses
an index row over about 2.7 kB, and the key holds both strings where
`attachments` holds the name alone; over the bound the link lands as at the
base (its attachments row, its event, its ref retired), never a failed
chunk, and the step resolves as a ref without a row does (R2's third step,
else no link). SQLite knows no such limit: one rule, in both writers, on
both engines.

Why a table and not a column: section 3, the migration's shapes. Three
steps attach `screenshot`, the first with bytes A, the second and third
with bytes B: two attachments rows stand and three rows here, so the third
step finds B by its own source. The carriers: `attStage` takes `att.Source`
in pass 1, the container job's source in pass 1b and `attLink`'s in pass 2
(never the arriving file's base name, which is not the ref as written);
`attLink` takes it from both of its builders, `refIndexFor` and
`foldAttRefLinks`. `storeAttachmentBlob`, the one-link form, names no ref
and writes no row. The rows die with their result, by the CASCADE that
takes the attachments rows.

**R2. The resolver reads the pair.** `AttachmentRow.Sources` holds the
sources whose row names that result, name and hash. `stepAttachmentLink(r,
ref)` takes `attRef{name, source}`; its candidates are the rows of the
ref's name (or hash). In this order: the candidate that keeps the ref's
source as written; the one that keeps its base name; the first candidate
that keeps no source (a run from before: the base's answer); for a ref
without a source, the first candidate; else no link.

One candidate is therefore not an answer by itself: with the first step's
file landed and the second's not, the second step's one candidate keeps
another source, and the step carries no link, as a ref with no row at all
does today. The store reads the run's `attachment_sources` once, beside
the attachments, and folds them into `AttachmentRow.Sources`.

A named limit: a replaced file's old row keeps no source, so the third step
can answer it for a same-named ref whose own file has not arrived. Limiting
that step to results that keep no source would take the link from a run
half linked before the upgrade.

**R3. A fixture's rows, not a fixture's name.** `attachmentLinks` leaves
out of the body's list every row a fixture's own ref resolves to through
`stepAttachmentLink`, and every row that keeps no source and bears a
fixture's name (a run from before, or a replaced file's old row: the base's
rule).

`fixtureAttachmentRefs` walks the same tree `fixtureAttachmentNames`
walked and answers the refs; the names stay for the second half of the
rule. A row is its name AND its hash: a result's own attachment of another
name with the same bytes as a fixture's stays in the body's list, as at
the base. So a note of the test's own under a fixture's name is listed
again, and a fixture's two files of one name stay under their fixture on
runs from before too. A result without a paired container lists byte for
byte what it lists today.

**R4. A replaced file is the ref's.** The upsert moves the ref to the new
bytes, whichever they are; no clock is compared. A changed container that
lands without its file links the registry's copy, which can be older than
bytes a batch linked straight to the blob plane: a named limit. `attStamp`
folds the run's `COUNT(*)` and `MAX(stored_at)` of `attachment_sources`
into its `flags` when the run has any: a ref can move with no new
attachments row, and a cached document must follow. `synthesizerRevision`
stays: unchanged inputs give unchanged bytes.

The fold comes before the stamp's early answer for an instance with
nothing flagged, so every path carries it. A run with no row here keeps
its `flags`, and so its ETag, byte for byte.

**R5. Runs from before keep the name match.** An attachments row linked
before the migration keeps no source: R2's third step answers it, and R3's
second half leaves a fixture's rows out. The residual is the base's
behaviour on those runs, named. No backfill: most sources were kept
nowhere, and a part-recovered past would be a second rule to explain.

**R6. A ref is retired by its name and its source.** `recordLinkedRef`,
`retireRefs`, `pruneAttRefIndex`, `foldAttRefLinks` and the tus
completion's `linked` set key on the pair; a same-named ref whose file has
not landed stays declared and links when it does. A tus link by explicit
`resultFile` writes the pair (base name, base name) and retires that pair
alone: a declared ref of that name under another source stays declared
too, and R2's second step resolves it to the link's row until its own file
lands. The one-time storage_v2 backfill is untouched.

The pair is the ref's as written, the identity `collectStepAttachments`
and `declareRefsTx` already dedupe on. `RetireAttachmentRefs`, the door
the tus completion calls, takes the pairs with it. The second file reaches
the linker without a `resultFile` on the CLI's own road: `scanAllResultRefs`
reads the top-level refs alone, so a step's big attachment is resolved by
its declared ref or not at all.

**R7. A file skipped as known content still links.** The run's content
dedupe keeps one copy of the bytes; it does not make the file absent. Pass
2 of `storeAttachments` takes a `deduped` file as it takes a stored one:
the staged bytes, the anchor's member where `memberRef` names one, else the
blob plane. `attachmentFromRegistry` answers a name with no stored row from
that name's newest `noop` row by `created_at` (its `version` is the anchor's,
never an order), which carries the hash and the anchor's key; the read spells
`status = 'noop'`, so `ix_upload_files_noop` serves it;
a name with a stored row answers as today. No raw copy, no new registry
row, the outcome stays noop. Its link is a link like any other: a twin on
another result adds its own attachments row and ledger count, emits
`attachment.stored` and reaches the metrics hook. The pass for run
artifacts reads the same door and gains the same answer.

Two limits, named. A resumed CLI upload skips a file by its hash alone
(`probeLandedHashes`), so a twin that was never sent has not arrived: its
step carries no chip. A lone file whose bytes are already linked, arriving
before its own result, keeps no registry row (ingest: "Lone re-send of
linked attachment bytes is a blob-plane noop"), so its name is not known
later.

## 3. The roads read and closed

The brief asked for an address by id or a disambiguated name, and to stop
on a changed contract. Each road inside the small class was read on the
code; none cures.

- **(a) The upload registry as the identity.** `upload_files` maps a run's
  file name to its content hash, where it has a row. A same-batch
  attachment file has none (REGISTRY-SKIP: "the blob refcount plus the
  attachments table are the record"). The lane's probe
  (`probe-registry.log`): a result file with three attachments leaves one
  registry row, the result's. The common path has no answer.
- **(b) The declaration order.** Pair the k-th same-named ref with the
  k-th same-named row. No row order exists (`ids.New` random, one
  `stored_at` per pass); content dedupe collapses two sources into one
  row and shifts every later pair; a late batch links in another order.
- **(c) The declared type.** A ref's `type` against a row's mime tells
  apart a PNG from a log under one name, not two Markdown notes, the
  reported case. A truthful fraction, not the cure.
- **(d) A disambiguated display name** (`notes (2).md`). A response
  field's value changes, and the step still shows the other's bytes under
  the other's new name.
- **(e) Every candidate at the step, or none.** Each chip true to its
  bytes, a phantom in the step; or the step's own file gone from its
  step. A wrong file traded for a missing or an extra one: the owner's
  ruling, not a cure (section 4, answer 3).

The migration's shapes, beside R1's table:

- **One `source` column on `attachments`.** One row holds one source, and
  two refs of one content share the row: the third step above matches no
  source and falls to the first row of the name, the wrong file half the
  time. Bytes that go A, B, A leave B the newest row, since the third
  insert is a no-op.
- **The source in the UNIQUE key.** It rebuilds the table on SQLite and
  doubles the blobs ledger's refcounts.
- **A list of sources in the column.** A read-modify-write that races on
  Postgres.

## 4. The questions of round 1, ruled

1. The backfill of R5: no backfill.
2. Which row is a replaced file's, by `stored_at` or by the latest batch?
   Neither: the upsert (R1).
3. Road (e) for the residual? The first row, as now, on runs from before
   only; road (e) stays closed.
4. Is `stepAttachmentLink` the only place that resolves a ref by name?
   Confirmed: the terminal UI reads the document's links, the offline
   export walks rows by hash.

## 5. The lane's reference material (not in the tree)

`/home/tobias/.tmp-ci/attachswap-impl-logs/full-road/`:

- `attachment_identity_test.go`: the cells, red at the base `5c9d3c89`
  (`go-cell-base.log`). Its third cell, written for the registry, becomes
  the run from before; the fixture cell's contents change (`proposal.md`).
- `resolver-reference.patch`: the synthesizer's half as the lane wrote it
  against the registry, before the probe closed road (a). `attRef`,
  `refOf`, `attachmentLinkOf` and `fixtureAttachmentRefs` stand. Three
  parts do NOT: its registry read (R1's table instead), its resolver's
  fall to the first row whenever no source matches (R2's order instead),
  and its fixture skip, keyed by the hash alone and without the rule for a
  row that keeps no source (R3 instead).
