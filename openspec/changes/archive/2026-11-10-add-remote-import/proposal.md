# Remote import — static-host fixes (two owner-reported bugs)

Update to the archived `add-remote-import` change (2026-11-02): two
owner-reported bugs on **static report hosts** — hosts like nginx or
GH-Pages serving a built Allure report with directory indexes off, the
`staticFetcher` path in `internal/importfmt`.

Update 2 (2026-11-09, mid-work — three further owner reports): the
total-cap semantics, the progress line's result dimension, and the
mid-walk transient fetch retry — see the "Update 2" section below.

## Why

Two owner reports against published-report URLs:

**BUG 1** — uploading an **Allure 3** report URL fails classification
with `probed GET …/test-results.json → json (not a test-results index)`.
Our 3.16.0 fixture's index is `{byId:{id:…}}`; the owner's report (a
different CLI version — it also 404s `widgets/summary.json`, which
allure2-style marker probing leans on) emits a different index shape, so
the static allure3 marker never fires and classification dies naming
every probe.

**BUG 2** — uploading an **Allure 2** report URL does NOT carry
environment properties + executor info into the run. `report.go`'s
widget reader converts `widgets/executor.json` (+ the `executors.json`
array variant) and `widgets/environment.json` when it can read them; the
suspicion was that the static fetcher's known-path set never fetches
those widget files on static hosts (listing hosts find them by walk).

## What Changes

- **Index-shape tolerance (bug 1a)** — `parseA3IndexBody` accepts the
  index shapes allure3 CLI versions emit: the 3.16.0 `{byId:{}}` map,
  `{results:[{id}…]}`, a bare array of `{id}` objects, and
  `{testResults:…}` variants (entry array, byId map, or an object
  wrapping byId). Ids are charset-validated (`validUID`) whatever shape
  delivered them — hostile ids are dropped selectively, never a fetch
  path; a body yielding no valid id is not an index. The same parse
  drives classification, sniffing, and static enumeration.
- **Root summary.json marker (bug 1b)** — `openLocation` probes
  `summary.json` at the report root as an additional static-report
  marker (both a3 fixtures carry it; the allure3 CLI writes it there).
  It COMPLEMENTS, never replaces, the `widgets/summary.json` probe,
  which stays first and strongest for allure2. The estimate preflight
  (`estimateStaticReport`) learns the same marker, projecting `~` from
  the summary's `stats.total`.
- **Static known-path set (bug 2)** — `staticFetcher` enumerates the
  widget files the report formats read (`widgets/executor.json`,
  `widgets/executors.json`, `widgets/environment.json`,
  `widgets/allure_environment.json`, `widgets/summary.json`) and the
  known root files (`index.html`, `summary.json`, `test-results.json`),
  existence-checked per List — a static listing only ever names files
  the host actually serves. A Walk from the root covers exactly that
  set (the `data/` tree keeps its index-driven enumeration; hash-named
  attachments stay unlistable by construction).
- **Pins** — shape table for every accepted index shape + refusals
  (empty, junk, id-less, hostile-only), an owner-shaped static-host
  classification+import e2e (results-wrapper index, no root summary), a
  root-summary marker test, a known-path-set/Walk test, a classify-error
  test naming the whole marker chain, an estimate branch test, and the
  ordered static-host e2e asserting `environment.properties` +
  `executor.json` land in the INGESTED batch and apply to the run's
  property rows (executor-source executor facts + file-source
  environment keys).

## Verification result for bug 2's hypothesized mechanism

The dispatch asked to "verify whether the static fetcher's known-path
set includes those widgets files; on listing hosts the walk finds them,
on static hosts it likely does not." Verified **disproven as the
mechanism**: `staticFetcher.Open` serves any validated path, and
`importReportWidgets` / `importA3Environment` read the widget files by
exact path on every transport — before this change, both `ImportURL`
and `StreamURL` over a no-listing static host (the `report-static`
fixture double) already landed `executor.json` and
`environment.properties` in the batch, and the real ingest service
applied them to the run (executor-source `build.*` rows, file-source
environment rows). The delivered path-set change makes that vocabulary
explicit and enumerable (List/Walk now cover it) and the e2e pin holds
the owner-visible behavior; if the owner's host still drops the facts,
the residual causes are host-side (a publish step or ACL that strips
404s `/widgets/*` while `/data/*` serves — readWidget then correctly
reads absent) or run-level application outside `internal/importfmt`
(out of this lane's zone).

## Zone

`internal/importfmt/*` + its tests + this change directory. Not touched:
`internal/triage/*`, `internal/server/routes_*`, `internal/auth|mcp|config`,
`web/**`, `internal/query`.

(Update 1's zone. Update 2's zone, below, extends to the named server
and CLI files.)

## Update 2 — total-cap semantics, progress results, fetch retry

Three further owner reports (each recorded verbatim):

**OWNER REPORT A (total cap)** — 'Why this error? I set it to 10mb? And
it should not fail, just give a warning and not upload the attachment?'
— the user set `--max-attachment 10mb` but the import failed on the
TOTAL cap (`imports.max_total_mb`, default 512MB; their report's
attachments sum past it).

**OWNER REPORT B (progress line)** — during a remote import the CLI
spinner shows `import: ↓ 3,398/~757 files (27036869b)`. Owner: 'Would
it not be better to show number of tests instead of file (this should
be accurate?)'.

**OWNER REPORT C (mid-walk throttle)** — a 3.5k-file remote import
died at file ~3,501 with `fetch data/test-cases/<id>.json: Get
"http://10.0.3.30/...": dial tcp 10.0.3.30:80: connect: connection
refused (code import-failed)` — the origin (their artifact nginx)
throttled/refused a new connection mid-burst; the URL works again
after the burst. Owner: 'Maybe it was a throttle issue?'

### What changes

- **Total cap: soft for attachments, hard for results** (report A) —
  results (and perf files) ALWAYS land; once the remaining budget
  cannot fit an attachment, that attachment and every subsequent
  attachment are SKIPPED and recorded in the ImportReport's
  `skipped_attachments` (the MaxAttachmentBytes precedent: skipped and
  recorded, never fatal — one lane-closure warning narrates it); the
  import succeeds with an honest report, and the count + bytes skipped
  surface in the job summary (`skipped_attachments`,
  `skipped_attachment_bytes`) and the CLI output line. The cap stays
  HARD (`ErrTooManyBytes`) for non-attachment streams only —
  results/perf/context bytes crossing the cap is still a
  hostile-or-misconfigured source refusal.
- **Preflight split** — the estimate separates projected attachment
  bytes from result bytes (`Estimate.AttachmentBytes`) wherever the
  transport carries names+sizes (zip central directory, sized
  listings, fully streamed tar.gz; unknown splits stay conservative —
  total decides, unchanged). `OverCap` refuses only on the
  result-byte crossing; a total overage that is attachment-shaped
  PROCEEDS with a warning in the preflight event (`OverCapNote`).
- **Failure guidance** — the `ErrTooManyBytes` envelope the owner saw
  named neither the setting nor the flag; every total-cap failure
  envelope (preflight 413 and mid-stream) now carries the same
  guidance shape the snapshot path uses, naming `imports.max_total_mb`
  AND `--max-total`.
- **Progress result dimension** (report B) — the estimate carries TWO
  dimensions: Files/Bytes (transport truth) and Results (meaning,
  `Estimate.Results`). Static-report branches project results honestly
  and leave the FILE total unknown when attachment density is
  unmeasurable — the owner's `~757 files` was the RESULT count
  projected as files (actual: 3,398); the root-summary branch never
  had a file figure at all. Job progress carries `resultsSoFar` as
  batches land; the CLI lines render `↓ N/~F files · R/~R test results
  (B)` — the file TOTAL renders only when it is a file-kind projection.
- **Transient fetch retry** (report C) — per-fetch bounded retry
  inside importfmt's fetch layer for TRANSIENT failures only
  (connection refused/reset/aborted, EOF, 429/502/503/504 — honoring
  Retry-After when present, capped 30s; 3 attempts default,
  exponential backoff 250ms→5s; `--retries` bounds it on the CLI
  lane). Non-transient (404, 403, DNS, TLS, other statuses) stay fatal
  immediately. A per-host pacing knob is noted as a future option,
  not gated on.

### Open question (owner's call)

The 512MB default for `imports.max_total_mb` stays unchanged (config
is read-only for this lane) — with the soft attachment lane the
default is far less likely to bite (attachments beyond it skip, not
fail), but whether 512MB remains the right default is the owner's
call, not this change's.

### Update 2 zone

`internal/importfmt/*` + tests,
`internal/server/routes_remoteimport.go` (+ its IT tests),
`internal/commands/upload.go` (+ `progress.go`), and the minimal seam
population in `internal/commands/full/urlsource.go` (new
URLEstimate/URLStreamBatch/URLStreamResult/FetchRetries fields —
adjacent, flagged to the orchestrator), plus this change directory.
`internal/config/config.go` read-only.
