## ADDED Requirements

### Requirement: An attachment row keeps its ref's source

The system SHALL store on every attachments row the source of the ref it
was linked for — the file name the adapter's ref names, as the ref writes
it — on every lane that links an attachment: the batch ingest (a file of
the same batch, a file of an earlier batch, a fixture's ref, a file that
arrives after its result) and the tus completion. A row written before this
law SHALL read as having no source (the empty string), and the law SHALL NOT
rewrite such a row unless the run's upload registry still names its file. The
uniqueness of a reference SHALL stay (result_id, name, hash): two refs of one
name whose files hold the same bytes are one row, and either ref finds it.

#### Scenario: Two files under one name

- **WHEN** a result declares two refs of one name under two source files of
  different contents
- **THEN** two rows stand for it, each carrying its own source

#### Scenario: One content under two sources

- **WHEN** two refs of one name name two source files of the same bytes
- **THEN** one row stands, with the source of the first-linked ref, and a
  document resolves either ref to it

#### Scenario: A file after its result

- **WHEN** an attachment file arrives in a batch later than the result that
  declares its ref
- **THEN** its row carries the source the ref names

#### Scenario: A run from before

- **WHEN** a run was ingested before this law
- **THEN** its rows read as having no source, and no step of the migration
  rewrites them
