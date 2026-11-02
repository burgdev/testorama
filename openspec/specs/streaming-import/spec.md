# streaming-import Specification

## Purpose
TBD - created by archiving change add-streaming-import. Update Purpose after archive.
## Requirements
### Requirement: Preflight sizing (best-effort, transport-aware)

After classification and BEFORE fetching any body, the import MUST
report what the transport can know: zip archives (one HEAD for total
bytes — the bytes cap decided instantly; file count via a Range-fetched
central directory when the server supports ranges), Apache-style
listings (exact count and size sum), nginx-style bare listings (exact
count, sizes unknown), static reports (approximate count from the
report's own index, marked ~), tar.gz (total from HEAD; count only by
streaming). Estimates MUST be marked; the mid-stream caps always remain
as the backstop; refusal when over MUST carry the projected numbers —
unless the operator's explicit --max-* overrides accommodate them.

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

