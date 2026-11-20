# tus-uploads Specification

## Purpose
TBD - created by archiving change add-tus-uploads. Update Purpose after archive.
## Requirements

### Requirement: Resumable large-artifact uploads
Large artifacts SHALL upload through a tus-protocol endpoint (embedded tusd)
with byte-level resume, checksum verification, and staged completion into the
content-addressed blob store via the standard attachment pipeline, while small
files continue on the batch path.

#### Scenario: Interrupted video upload resumes
- **WHEN** a 2GB recording upload drops at 60% and the client reconnects
- **THEN** tusgo Sync() resumes from the server offset without re-sending bytes,
  and the finished file lands in the blob store with an attachments row

#### Scenario: Small files stay batched
- **WHEN** a results batch of 30 small JSONs uploads
- **THEN** it uses the existing batch POST unchanged (journal retry, idempotent
  upserts)


### Requirement: Completion-pool lifecycle
The tus completion consumer SHALL run on the server's lifecycle context
(worker pool over tusd's completion events): cancellation stops accepting
new events, waits out in-flight workers, and — before `Server.Close`
returns — the whole consumer (recovery pass + pool) SHALL have returned,
bounded by a close wait (a few seconds) so a wedged pool cannot hang
shutdown; on the bound's expiry Close SHALL log-and-proceed. A completion
canceled mid-promote SHALL keep its staged bytes (never delete the only
recoverable copy of a client-acknowledged upload), EXCEPT a fully
successful promote, which SHALL remove its staged bytes even under a
canceled context.

#### Scenario: Close waits for the drain

- **WHEN** a worker is mid-promote and the caller runs `Server.Close`
- **THEN** Close returns only after the worker observed the cancel and
  returned (or the bounded wait expired), never with a promotion still
  running against the caller's next teardown step (DB close)

#### Scenario: Successful promote cleans up even at shutdown

- **WHEN** the promote fully landed but the context is already canceled
- **THEN** the staged file is removed anyway — the next boot must not
  re-feed a finished upload through recovery


### Requirement: Boot-time recovery of completed leftovers
A server boot over an existing tus staging directory SHALL run a recovery
pass before the completion pool consumes live events: every staged upload
whose data file holds its full declared size (the durable offset — tusd's
filestore never re-persists the `.info` offset after chunks) SHALL be fed
through the same promote path as live completions (binding, checksum and
linkage resolved from the staged metadata). Recovery SHALL be idempotent
without a database pre-check (blob and row dedup make re-feeding safe),
SHALL log one line per recovered upload, and SHALL NOT touch partial
uploads (the client resumes those via the protocol) or foreign/corrupt
staging entries (the TTL sweep owns those).

#### Scenario: Shutdown-mid-drain salvaged by the next boot

- **WHEN** a burst of completed uploads is interrupted by server close
  mid-drain and a fresh server boots over the same staging directory
- **THEN** every interrupted upload eventually appears as an attachment
  row — promoted before the shutdown or recovered at boot — and its
  staged bytes are cleaned up by the successful recovery

#### Scenario: Partial uploads are never boot-recovered

- **WHEN** a boot finds a staged upload whose data file is short of the
  declared size
- **THEN** recovery leaves it untouched; the client resumes it through
  the tus protocol (byte-exact HEAD offset across the restart)
