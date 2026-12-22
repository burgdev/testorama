# ingest Specification (delta)

## MODIFIED Requirements

### Requirement: Landed-hash probe (the resume seam)

The server SHALL answer a content-hash probe for a testrun: given a
set of sha256 hashes, it returns the subset that already landed in
that run — the per-run content-dedup identity, the union of
`upload_files` rows with a stored status (noop shadow rows never
landed) AND the run's live `attachments` rows by hash (blob-plane
landings keep no registry row; the attachments plane is their record;
tombstoned refs do not count — their bytes may be GC'd and a re-send
is a legitimate re-store; nor does a hash the blobs ledger flags
missing — its bytes are gone, and a re-send re-stores them). The probe
lets a resuming uploader skip already-committed files client-side
instead of re-POSTing them —
results AND attachment bytes alike: a re-run after a mid-upload
failure writes no new `upload_files` shadow rows for landed work,
re-sends zero bytes for landed attachments, and only the remaining
chunks are transmitted.

#### Scenario: A flagged hash is not landed

- **WHEN** an attachment's hash has a live `attachments` row in the run
  and its blobs ledger row is flagged missing
- **THEN** the probe does not answer that hash — a resuming uploader
  re-sends it, and the blob-plane path re-stores the bytes

#### Scenario: The probe after a partial upload

- **WHEN** an upload was interrupted after some chunks committed, and
  the uploader probes the run's landed hashes
- **THEN** the answer contains exactly the hashes whose bytes landed
  in that run (stored registry rows in that run, plus hashes with a
  live attachments row in that run), and nothing from other runs

#### Scenario: The probe answers blob-plane attachments

- **WHEN** a chunk committed a result file plus its attachment (the
  attachment landed on the blob plane, no `upload_files` row), and a
  resuming uploader probes the attachment's hash
- **THEN** the probe answers the hash — the CLI skips the attachment
  file and re-POSTs zero attachment bytes for landed chunks

#### Scenario: Tombstoned attachment bytes are not landed

- **WHEN** every `attachments` row carrying a hash in the run is
  tombstoned (retention-deleted)
- **THEN** the probe does not answer that hash — the bytes may no
  longer exist; a re-send is a legitimate re-store

#### Scenario: The probe on an unknown run

- **WHEN** the probe names a testrun that does not exist in the
  project
- **THEN** the response is the run-not-found 404 envelope

#### Scenario: The probe is additive

- **WHEN** an older server answers 404 for the probe route
- **THEN** the uploader degrades to today's idempotent full re-POST
  (server-side dedupe absorbs it) — resume is an optimization, never
  a requirement

### Requirement: Lone re-send of linked attachment bytes is a blob-plane noop

The ingest staging SHALL treat an attachment-class file (parsed as
nothing structured) whose content hash already has a live attachments
row in the same testrun — even with no same-batch result declaring it
— as a blob-plane no-op: no raw copy, no `upload_files` row, the
upload outcome reports noop; when the linked bytes' ledger row is
flagged missing, the attachment pass also re-lands the blob (one write,
no referrer row, no event). Files whose bytes are not linked (fresh
first uploads, orphans, late arrivals ahead of their results) keep
the raw copy and registry row exactly as before, and files that
parsed as anything structured keep their registry path regardless of
hash collisions with linked attachments.

#### Scenario: A stale client re-POSTs a landed attachment alone

- **WHEN** a client re-sends only an attachment file whose bytes
  already landed and are still linked in the same testrun (no result
  file in the batch)
- **THEN** the file reports noop, no raw object is written, and no
  `upload_files` mirror row appears — the blob plane keeps exactly
  one copy and one record of the bytes

#### Scenario: A pending declared ref still heals

- **WHEN** a lone re-send of linked bytes arrives while some earlier
  result still carries an unlinked declared ref for that source name
- **THEN** the late-arrival link pass links the ref to the blob (the
  no-op shape keeps the heal path reachable)

#### Scenario: An unreferenced binary keeps its raw row

- **WHEN** an attachment-class file's bytes have no live attachments
  row in the testrun
- **THEN** it lands via the raw path with its registry row, exactly
  as before

#### Scenario: A lone re-send of linked-but-flagged bytes repairs

- **WHEN** a client re-sends alone an attachment whose bytes are linked
  in the testrun and whose blobs ledger row is flagged missing
- **THEN** the file reports noop, no raw object is written, no
  `upload_files` mirror row appears, and the blob is written once and
  the flag cleared

### Requirement: Report snapshot artifact

`--include-report` MUST preserve the fetched location as a zip artifact
on the target testrun, stored in blob storage, subject to retention and
byte quotas, and linked as the run's report snapshot. The snapshot zips
exactly what the import fetched (static report hosts are not walkable:
the recorded open set is the faithful file list, plus the browsable root
document).

#### Scenario: Snapshot attaches to the run

- **WHEN** an import with `--include-report` completes
- **THEN** the testrun exposes a downloadable report-snapshot artifact
  whose bytes round-trip to the original location

#### Scenario: A snapshot whose blob is gone is stale at the open

- **WHEN** the report mount of a snapshot-linked testrun is asked for its
  base or its download and the snapshot's object is gone
- **THEN** the mount answers the stale-link error with its guidance from
  the download's own not-found, with one storage request for the
  download and none for a page load
