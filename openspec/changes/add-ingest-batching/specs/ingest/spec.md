# ingest Specification

## ADDED Requirements

### Requirement: Attachment ingest is chunk-batched

The upload path SHALL resolve attachment→result mappings with one
query per chunk, write attachment rows and ledger emits in one
transaction per chunk, and parallelize parsing, hashing, and blob
staging on bounded workers while writes remain on the serialized
writer.

#### Scenario: The per-attachment round-trips are dead

- **WHEN** a 4000-result/975MiB batch uploads
- **THEN** the attachment loop issues O(chunks) queries and
  transactions, not O(attachments), with zero behavior change
  (dedup re-upload byte-identical)
