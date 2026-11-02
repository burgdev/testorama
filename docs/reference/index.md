# Reference

Dry facts, tables, and shapes — no narratives. What exists today:

- [Result formats](formats.md) — Allure2 and JUnit field mapping, status
  mapping, test run resolution
- [HTTP API](#http-api) — endpoints that exist today, inline below
- [Configuration](#configuration) — pointer to the env-knob table

Sections marked *lands with …* do not exist yet; they arrive with the named
OpenSpec change and get their page then.

## HTTP API

All endpoints below are live in the current binary and are the ones the
guides use. Paths are `/api/v1`; bodies and responses are JSON. There is no
authentication yet (lands with the `add-auth-config` change — do not expose
the server beyond your CI network until then).

| Method & path | Purpose |
| --- | --- |
| `POST /api/v1/projects/{p}/testruns` | Create test run (`{external_ref, title?}`); idempotent re-create → 200 |
| `POST /api/v1/projects/{p}/uploads` | Batch upload: zip \| multipart \| result JSON; auto-resolve test run, auto-finish (unless `?live=1`) |
| `POST /api/v1/projects/{p}/testruns/{l}/uploads` | Upload into an explicit test run (live transports) |
| `POST /api/v1/projects/{p}/testruns/{l}/results` | Per-result lane: one result object or an array |
| `POST /api/v1/projects/{p}/testruns/{l}/finish` | Explicit finish (`{executor?, finish_reason?}`); idempotent |
| `POST /api/v1/projects/{p}/testruns/{l}/close` | finished → closed (uploads then 409 + quarantine) |
| `DELETE /api/v1/projects/{p}/testruns/{l}/storage` | Drop the test run's stored objects (blobs survive); index keeps history |
| `GET /api/v1/uploads/{id}` | Batch status: per-file outcomes (`stored`/`noop`/`quarantined`) |
| `GET /api/v1/health` | Liveness, DB reachability, disk-cap alarm state |
| `GET /files/{ref…}` | Stream stored bytes (ref = storage key) |

How to drive each endpoint: [Upload results](../how-to/upload-results.md) ·
[Inspect uploads and health](../how-to/seed-and-inspect.md).

**Test run view** (returned by create/finish/close and embedded in batch
responses):

```json
{"id":"lda32ac7f…","projectId":"demo","externalRef":"ci-tests#42",
 "title":"Nightly #42","lifecycle":"finished","verdict":"unstable",
 "finishReason":"implicit-batch",
 "counters":{"passed":2,"failed":0,"broken":2,"skipped":0,"unknown":0,
             "total":4,"flaky":1,"knownFails":2,"newFails":0},
 "knownFailsResolvedSince":1,
 "createdAt":1793464197516,"startedAt":1793464197000,"endedAt":1793464199000,
 "finishedAt":1793464197526}
```

- `lifecycle`: `live` → `finished` → `closed`
- `verdict` (derived): `passed` (zero failing results — `failed` or
  `broken`; an empty run finished honestly is passed, `skipped` never
  counts) · `unstable` (fails exist and every fail links to an **open**
  defect — `new`/`known`, via a result attachment or a case link) ·
  `failed` (at least one unknown fail: no link, or only resolved/closed
  links). `broken` counts as a fail. Empty while the test run has no
  results.
- `counters` are de-duplicated per test case (latest attempt of a retry chain
  wins); `flaky` counts cases whose attempts disagreed; `knownFails` /
  `newFails` are the fail-knowledge snapshot (defect state at the finish
  transition, never rewritten — TeamCity-style).
- `knownFailsResolvedSince` (live, omitted when 0): fails whose defects
  closed AFTER the finish snapshot — a read-time badge that never mutates
  the stored verdict/counters.

The same verdict + counter fields ride the SSE `testrun.finished` event
(`verdict`, `counters` alongside `reason`) and the report-status JSON
(`GET …/report`: `verdict`, `knownFails`, `newFails`,
`knownFailsResolvedSince`). RSQL filters: `verdict==unstable`,
`known_fails>N`, `new_fails>N` (snake_case, like every other field key);
`verdict` filters on the presented vocabulary only — `passed` /
`unstable` / `failed` — and coarse column values (`broken` and friends)
are rejected with 400. `order=verdict` sorts by **severity** —
`passed` < `unstable` < `failed`, so `desc` lists the worst runs first —
not alphabetically.

A straggler batch arriving after the finish (only closed runs reject
batches) refreshes the plain per-status counters but never the frozen
verdict / known-fail split: the counts may grow, the verdict stays the
finish-time fact. Defect closure times for the live badge are exact for
`fixed`/`verified`; an `invalid` defect's close time is approximated by
its last edit (the triage plane keeps no invalidated-at stamp), so a
later edit of an invalid defect can conservatively over-count the badge.
How defects drive it: [Connect issue trackers](../how-to/trackers.md#7-defect-state-drives-the-unstable-verdict).

**Errors**: `{"status":409,"error":"testrun-closed","message":…,"guidance":…,"batchId":…}` —
`error` is a stable code, `guidance` the fix, `batchId` present when files
were quarantined. Internal errors are opaque with a correlation id.

### Landing later

- Query API (list test runs/results, RSQL filters, facets, CSV export) — lands
  with the `add-query-live-api` change
- Live SSE stream (test run events) — lands with the `add-query-live-api` change
- API versioning (OpenAPI artifacts, generated pages) — lands with the
  `add-api-versioning` change

## Configuration

Every `TESTORAMA_*` environment knob — name, default, effect — lives in
[Configure the server](../how-to/configure-server.md) (single table, kept in
sync with `internal/config`).

## CLI

The binary has three subcommands today — `serve [--addr]`, `migrate`,
`version` (see `testorama help`). Full CLI reference pages land with the
`add-agent-publishing` change (`agent`, `publish`, `rebuild`, `doctor`).

## Coming with their changes

- Metrics reference — `add-observability`
- Plugin contract & JS Actions — `add-plugin-system`, `add-js-actions-ui`
- Auth & scopes — `add-auth-config`
- Glossary (lifecycle/verdict/status/state, test run ≠ run ≠ job) — with the
  first generated reference batch
