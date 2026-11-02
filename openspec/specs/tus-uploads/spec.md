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

