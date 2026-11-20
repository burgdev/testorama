# thin-client Specification

## Purpose
TBD - created by archiving change add-thin-client. Update Purpose after archive.
## Requirements

### Requirement: Thin client binary

The repo MUST ship a `testo-client` binary that registers only the
run/watch/upload/version/help commands with IDENTICAL flags, exit codes,
and `--` semantics to the fat binary, and MUST NOT compile in the
server, charm, mcp, or query/triage surfaces. Command implementations
MUST live in one importable package shared by both binaries (no
duplication); styled output MUST be a build-tag overlay so the thin
build contains no charm packages.

#### Scenario: CI uploads with the thin client

- **WHEN** `testo-client upload …` runs in CI
- **THEN** behavior and flags match `testorama upload` exactly and the
  binary contains none of the server/report/charm packages

#### Scenario: Fat binary unchanged

- **WHEN** `testorama --help` runs after the restructure
- **THEN** the command surface is identical to before

#### Scenario: Size budget

- **WHEN** the thin client is built with release flags
- **THEN** it is under 10 MB (target ~5 MB)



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



### Requirement: The response cap scales with the batch the client posted
The shared API client's bounded-read guarantee (an explicit error on oversized responses, never silent truncation) SHALL
hold, but the cap SHALL be per-client configurable, and the CLI upload lanes SHALL size it
to the batch they just posted: a batch POST ack carries one per-file outcome per uploaded
file, so the cap for that call is the default plus a per-file budget. A committed batch must
never report upload failure because its own ack exceeded a fixed 4 MiB default — the false
failure that made CI go red on landed data and triggered full re-POSTs (the upload_files
shadow-row multiplier).

#### Scenario: A 56k-file batch ack reads through
- **WHEN** the CLI posts a 56,250-file batch and the server answers 200
  with ~56k per-file outcomes (~10 MiB)
- **THEN** the client reads the ack in full (cap sized to the batch),
  the upload exits 0, and the retry loop never re-POSTs the committed
  batch

#### Scenario: The bounded-read guarantee survives
- **WHEN** any response exceeds the client's configured cap
- **THEN** the read fails with the explicit cap error naming the limit
  — never silently truncated bytes
