## ADDED Requirements

### Requirement: Chunked directory uploads

The CLI's `--results-dir` upload lane SHALL split large result sets
into bounded chunks uploaded as separate batches against the SAME
testrun: `--chunk-files` (default 5,000 files; env
TESTORAMA_CHUNK_FILES) and `--chunk-bytes` (default 20mb of
uncompressed file bytes; env TESTORAMA_CHUNK_BYTES), whichever bound
trips first; `--chunk-files 0` restores the classic single-batch lane.
Chunk composition keeps each result file in the same chunk as the
attachment files it references (the server's same-batch blob-plane
classification: one copy of the bytes, no registry mirror rows); an
attachment referenced by several results rides the first referencing
result's chunk. A result set that fits one chunk uploads exactly as
the classic lane did — one POST, zero wire change.

#### Scenario: A large directory uploads in bounded chunks

- **WHEN** a results directory exceeds a chunk bound and the upload
  runs with default flags
- **THEN** each chunk POSTs as its own batch, every chunk but the last
  carries `?live=1`, and the run finishes when the final chunk lands

#### Scenario: Result and attachment stay together

- **WHEN** a result JSON references attachment files present in the
  directory
- **THEN** they ride the same chunk; chunks partition the directory
  with no file posted twice

#### Scenario: A one-chunk directory is unchanged

- **WHEN** the result set fits within both bounds
- **THEN** the upload performs exactly one batch POST with the classic
  finish semantics

### Requirement: Chunked uploads resume after interruption

A re-run of a chunked upload against the same testrun ref SHALL resume:
the CLI probes the run's landed content hashes first and skips those
files — already-committed chunks are never re-POSTed (no new
upload_files shadow rows for landed work), and only the remaining
chunks transmit. A full resume (nothing left to send) still leaves the
ref's run existing and finished (the zero-batch explicit finish).
Servers without the probe endpoint degrade to the idempotent full
re-POST.

#### Scenario: Kill mid-upload, re-run

- **WHEN** an upload is interrupted after some chunks committed, and
  the same command runs again
- **THEN** the re-run skips the committed chunks' files, lands the
  remaining chunks, and the run finishes with one result set (no
  duplicated results, no shadow-row multiplier)

#### Scenario: Everything already landed

- **WHEN** a re-run finds every file's hash already landed
- **THEN** nothing is POSTed and the run resolves + finishes
  explicitly — the command exits 0

#### Scenario: The tus lane's small files chunk too

- **WHEN** big files route to tus and the remaining small files exceed
  a chunk bound
- **THEN** the small-file batches post as bounded chunks against the
  testrun-scoped lane (never auto-finishing; the tus lane's explicit
  finish owns the lifecycle)
