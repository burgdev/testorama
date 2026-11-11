## ADDED Requirements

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
