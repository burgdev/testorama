# streaming-import

## ADDED Requirements

### Requirement: Preflight sizing

After classification and BEFORE fetching any body, the import MUST
enumerate the source cheaply (listing sizes, zip central directory, or
index counts), report the projected file count and total size against
the caps, and refuse with an actionable error when over — unless the
operator's explicit --max-* overrides accommodate it.

#### Scenario: Oversized source fails before download

- **WHEN** a source projects over the file-count cap
- **THEN** the import refuses with projected numbers and zero body
  bytes fetched

### Requirement: Streaming batches with bounded disk

The import MUST upload in batches (N files / M MiB), deleting each
spooled chunk after its batch commits; attachments over the tus
threshold MUST ride the tus lane. Each batch commit fires the normal
SSE events, so the run grows live in the UI; the run finishes when the
last batch commits.

#### Scenario: Multi-GB import stays bounded

- **WHEN** a 4 GiB source imports with 64 MiB batches
- **THEN** spool disk never exceeds one batch and the UI shows results
  arriving during the upload

### Requirement: Resumable imports

The import MUST keep a journal of fetched/uploaded files keyed by
source; re-running the same import skips completed files and refetches
only the remainder, and a fully-completed re-run no-ops (idempotent).

#### Scenario: Interrupt and resume

- **WHEN** an import is interrupted mid-way and re-run
- **THEN** only the not-yet-uploaded remainder is fetched and uploaded
