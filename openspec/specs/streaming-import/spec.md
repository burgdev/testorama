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

Listing estimates MUST count through every listable page: a subtree
whose page will not list is skipped and named in the notes, the rest
of the tree is still counted, and a partial walk NEVER claims
exactness. Static-report estimates MUST account for attachments by
bounded sampling: a few index-listed case files are read (each capped
at a listing page's budget) and their attachment density extrapolated,
marked ~, with the sampling evidence in the notes — never a case-only
denominator that hides an order of magnitude of attachment files.

#### Scenario: Oversized source fails before download

- **WHEN** a source projects over the file-count cap
- **THEN** the import refuses with projected numbers and zero body
  bytes fetched

#### Scenario: One unlistable subtree does not freeze the count

- **WHEN** a listing tree's walk hits a subdirectory whose page is
  not a parseable listing
- **THEN** the estimate keeps counting every other page, marks the
  count approximate (~) and names the skipped subtree count in its
  notes

#### Scenario: Static report projects attachments

- **WHEN** a static-host report's index names cases whose bodies
  reference attachments
- **THEN** the estimate samples a bounded set of cases, extrapolates
  the attachment files into an ~-marked projection, and carries the
  sampling evidence in its notes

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


### Requirement: `testo upload` speaks the lease handshake

Every upload lane SHALL begin the lease handshake (plain batch,
tus-routed, URL streaming — including the `--resume` path and the
static-report snapshot):
upload lease on the resolved run, ride the refresh on its batches
(`X-Testrun-Lease: 1`), keep the lease warm with a background refresh
during quiet phases (fetch, zip build, between batches), and close the
session with the explicit finish (`finish_reason: explicit`). A server
without the lease endpoint (older deployment) degrades to today's
implicit-finish semantics — the handshake is additive and never fails
an otherwise-successful upload.

#### Scenario: Multi-batch upload stays uploading then finishes

- **WHEN** `testo upload` streams a large source in many batches
- **THEN** the run reads `uploading` for the whole session (begin +
  per-batch refresh + background refresh through quiet phases) and
  finishes explicitly at the end

#### Scenario: Resume re-begins the lease

- **WHEN** `--resume` re-runs a partially-journaled upload
- **THEN** the lease re-begins on the resolved run (idempotent open)
  and the session finishes explicitly; a run the finisher already
  lapsed (409 on begin) degrades to a leaseless straggler upload —
  never a CLI failure
