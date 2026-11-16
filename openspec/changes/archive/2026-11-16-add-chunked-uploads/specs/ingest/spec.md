## ADDED Requirements

### Requirement: Batch size cap

The server SHALL cap the number of files one ingest batch may carry
(`[limits] max_batch_files`, default 20,000), refusing an over-cap
batch with a **400 `batch-too-large`** that names the cap and the
chunking guidance, plus an `X-Max-Batch-Files` response header. The
cap is enforced at the HTTP routes (hot-reloadable limits) and at the
ingest seam (boot-time options) so every transport — foreign HTTP
clients, volume mappings, import jobs — gets the same bound. The
shipped CLI chunks below the default (2,000 files per chunk) and
adapts on refusal by re-chunking under the advertised cap.

Rationale (Block 5 B5-01): one batch is one write transaction; an
uncapped batch holds the instance-global SQLite writer for minutes
(288s–1,197.5s measured at the 50k shape), stalls every other write
on the instance, and grows the WAL un-checkpointable mid-transaction.

#### Scenario: A foreign client exceeds the cap

- **WHEN** a client POSTs a batch carrying more files than
  `max_batch_files`
- **THEN** the response is 400 `batch-too-large`, the message names
  the cap and the chunking guidance (split into smaller batches; the
  CLI chunks automatically), and `X-Max-Batch-Files` carries the cap

#### Scenario: A batch at the cap ingests normally

- **WHEN** a batch carries exactly `max_batch_files` files
- **THEN** it ingests exactly like any other batch — the cap refuses
  only strictly larger batches

#### Scenario: The CLI adapts to a lower operator cap

- **WHEN** the server refuses a chunk with `batch-too-large` and the
  advertised cap is below the CLI's current chunk bound
- **THEN** the CLI re-plans its remaining chunks under the cap and
  retries once; a single result+attachment unit larger than the cap
  fails with guidance (raise the server cap or split the directory)
  instead of looping

### Requirement: Landed-hash probe (the resume seam)

The server SHALL answer a content-hash probe for a testrun: given a
set of sha256 hashes, it returns the subset that already landed in
that run (the per-run content-dedup identity — `upload_files` rows
with a stored status; noop shadow rows never landed). The probe lets
a resuming uploader skip already-committed files client-side instead
of re-POSTing them: a re-run after a mid-upload failure writes no new
`upload_files` shadow rows for landed work, and only the remaining
chunks are transmitted.

#### Scenario: The probe after a partial upload

- **WHEN** an upload was interrupted after some chunks committed, and
  the uploader probes the run's landed hashes
- **THEN** the answer contains exactly the hashes whose bytes landed
  (stored registry rows in that run), and nothing from other runs

#### Scenario: The probe on an unknown run

- **WHEN** the probe names a testrun that does not exist in the
  project
- **THEN** the response is the run-not-found 404 envelope

#### Scenario: The probe is additive

- **WHEN** an older server answers 404 for the probe route
- **THEN** the uploader degrades to today's idempotent full re-POST
  (server-side dedupe absorbs it) — resume is an optimization, never
  a requirement

## MODIFIED Requirements

### Requirement: Test run resolution and finish

Uploads MUST carry a resolvable external_ref (else 400 with guidance);
project-level batch uploads auto-finish the test run unless `?live=1` —
EXCEPT while the run's upload lease is warm (the ADDED lease requirement
below): the implicit batch finish never fires under a warm lease; the
uploader finishes explicitly (the lease handshake's close).

A chunked upload (one logical report split into bounded batches against
one testrun) keeps the same law per batch: intermediate chunks carry
`?live=1`; the FINAL chunk carries the finish semantics — the implicit
batch finish when no lease session is armed, or the explicit close when
one is. An intermediate chunk never finishes the run.

#### Scenario: Batch upload finishes test run

- **WHEN** a batch upload succeeds without `?live=1` and the run has no
  warm upload lease
- **THEN** the test run lifecycle becomes `finished` with reason
  `implicit-batch`

#### Scenario: Warm lease suppresses the implicit batch finish

- **WHEN** a batch upload succeeds without `?live=1` on a live run whose
  upload lease was refreshed within the lease grace
- **THEN** the test run stays `live` (the upload session continues) and
  the batch's own response reports `lifecycle: live`

#### Scenario: Intermediate chunks never finish the run

- **WHEN** a chunked upload's intermediate chunk commits with `?live=1`
- **THEN** the run stays live and already-committed chunks are visible
  (progress per chunk); only the final chunk's landing can finish it
