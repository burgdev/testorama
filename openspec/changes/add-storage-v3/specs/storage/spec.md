# storage Specification

## MODIFIED Requirements

### Requirement: attachments_json keeps only the linking state

The system SHALL retain in attachments_json only declared attachment
refs that have no attachments row yet (matched on result_id + name);
linked refs live in the attachments table alone — on BOTH upload lanes:
the batch ingest pass (bounded chunk rewrite post-link) and the tus
completion consumer (the same bounded chunk pass over the links that
landed in the promote, add-storage-v3).

#### Scenario: link retires the ref

- **WHEN** an attachment is linked to a result
- **THEN** its declared ref is removed from that result's
  attachments_json in the same transaction and late-link scans no
  longer see it

#### Scenario: tus promote retires the ref

- **WHEN** a tus-uploaded attachment promotes and its attachments row
  links to the declaring result
- **THEN** the declared ref is retired from that result's
  attachments_json by the same chunked pass the batch lane runs — the
  tus and batch lanes leave identical linking state for identical input
