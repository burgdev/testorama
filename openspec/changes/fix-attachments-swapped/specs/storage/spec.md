## ADDED Requirements

### Requirement: An attachment ref keeps the file it was linked to

The system SHALL store, for every attachment ref it links, the ref's result, name and source (the file name as the ref writes it) with the content hash linked.
Every lane SHALL do so in the transaction that links: the batch ingest (a
file of the same batch, of an earlier one, of a later one, a fixture's ref)
and the tus completion. Two refs of one name whose files hold the same
bytes SHALL share one attachments row and keep one source each. This SHALL
hold in every arrival order: a file whose bytes the testrun already holds
under another name is stored once and SHALL still link. One known limit: a
file sent alone whose bytes are already linked, before the result that
names it, may keep no registry row, and is then not known later. A ref
linked again to other bytes SHALL name the bytes of its latest link. A run
ingested before this law SHALL keep no source, and no migration SHALL
invent one.

#### Scenario: Two files under one name
- **WHEN** a result declares two refs of one name under two source files of different contents
- **THEN** two attachments rows stand, and each ref's source names its own hash

#### Scenario: One content under two sources
- **WHEN** two refs of one name name two source files of the same bytes
- **THEN** one attachments row stands, its blob counted once, and both sources name its hash

#### Scenario: The same bytes in a later batch
- **WHEN** a result declares two refs of one name and their two files, of the same bytes, arrive in a later batch, together or one after the other
- **THEN** one attachments row stands, both sources name its hash, and no declared ref is left

#### Scenario: A ref linked again to other bytes
- **WHEN** a ref is declared again and its source file arrives with other bytes, new or seen before
- **THEN** the ref's source names the bytes that arrival linked

#### Scenario: A run from before
- **WHEN** a run was ingested before this law
- **THEN** its refs keep no source, and no step of the migration writes one

## MODIFIED Requirements

### Requirement: attachments_json keeps only the linking state

The system SHALL retain in attachments_json only declared attachment
refs that are not linked yet (matched on result_id + name + source);
linked refs live in the attachments table alone, on BOTH upload lanes:
the batch ingest pass (bounded chunk rewrite post-link) and the tus
completion consumer (the same bounded chunk pass over the links that
landed in the promote, add-storage-v3). Linking one ref SHALL NOT retire
another ref of the same name.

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

#### Scenario: Two refs of one name, two arrivals

- **WHEN** a result declares two refs of one name and their files arrive one after the other, by batch or by tus
- **THEN** the first arrival retires its own ref alone, and the second links to the result
