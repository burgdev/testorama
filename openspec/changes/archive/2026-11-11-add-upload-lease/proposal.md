# Proposal: add-upload-lease (an explicit uploader handshake)

## Why (owner, verbatim)

> "i think the issue is live runs or if I upload an older run, then he
> thinks it is already finished, but I am still uploading. Maybe this
> needs an additonal signaling for the uploaded? Some handshake .."

## The problem

A long batched upload (tens of thousands of files, hours) is silent between
batches by design. The server's only signal is the last result's
`ended_at`; views (and any implicit-finish heuristic) read that silence as
"probably finished" - the UI's `ended?` flag is the crude symptom. There
is no positive in-flight signal from the uploader.

## What changes (the lease handshake)

1. **The lease:** the batch-upload flow gains an upload lease scoped to
   the run (by id / external_ref): the FIRST batch of an upload session
   opens it (or the CLI sends an explicit begin), every batch refreshes
   it, the CLI's explicit finish closes it. A lease also refreshes on tus
   activity where the tus path feeds the same run. No new endpoint
   REQUIRED if batches carry the refresh - but an explicit
   begin/heartbeat/finish triple is preferred where the CLI already has a
   session concept (the resume journal is the natural carrier).
2. **The law while the lease is warm:** the run is positively
   "uploading" - implicit finish NEVER fires (no implicit-batch, no
   timeout) while the lease is warm; the UI shows the uploading state
   (the live grammar: dot + "uploading", replacing both the bare `live`
   guess and the `ended?` flag for leased runs).
3. **The lapse:** if the lease goes cold (uploader died), the existing
   heartbeat/timeout law takes over after the grace window - a crashed
   uploader still ends with an honest finished run (finishReason carries
   it) instead of a forever-live zombie.
4. **The wire:** the run row exposes the lease state (uploading: true +
   last-lease refresh) so the runs list, the report header, and the TUI
   render it without heuristics. `ended?` remains ONLY for genuinely
   inconsistent rows (live, no lease, old ended_at).
5. **CLI:** `testorama upload` speaks the handshake (begin on start,
   per-batch refresh rides the existing requests, finish at the end -
   including on the --resume path and the static-report import).

## Impact

The batch/tus ingest flow (internal/ingest + the tus routes), the run-row
wire, the runs/report UI + TUI state grammar. Adversarial regression: an
upload that pauses between batches longer than every existing timeout
stays "uploading" (no implicit finish, no ended? flag); a killed uploader
lapses to an honest finished state inside the grace window.

## Dispatch note

internal/ingest/** is the perf lane's LIVE zone and the tus routes are the
security lane's - this change dispatches when both land.
