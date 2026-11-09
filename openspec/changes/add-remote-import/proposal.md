# Remote import — static-host fixes (two owner-reported bugs)

Update to the archived `add-remote-import` change (2026-11-02): two
owner-reported bugs on **static report hosts** — hosts like nginx or
GH-Pages serving a built Allure report with directory indexes off, the
`staticFetcher` path in `internal/importfmt`.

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
