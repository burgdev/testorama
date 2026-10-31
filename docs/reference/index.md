# Reference

Dry facts, tables, and shapes — no narratives. What exists today:

- [Result formats](formats.md) — Allure2 and JUnit field mapping, status
  mapping, launch resolution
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
| `POST /api/v1/projects/{p}/launches` | Create launch (`{external_ref, title?}`); idempotent re-create → 200 |
| `POST /api/v1/projects/{p}/uploads` | Batch upload: zip \| multipart \| result JSON; auto-resolve launch, auto-finish (unless `?live=1`) |
| `POST /api/v1/projects/{p}/launches/{l}/uploads` | Upload into an explicit launch (live transports) |
| `POST /api/v1/projects/{p}/launches/{l}/results` | Per-result lane: one result object or an array |
| `POST /api/v1/projects/{p}/launches/{l}/finish` | Explicit finish (`{executor?, finish_reason?}`); idempotent |
| `POST /api/v1/projects/{p}/launches/{l}/close` | finished → closed (uploads then 409 + quarantine) |
| `DELETE /api/v1/projects/{p}/launches/{l}/storage` | Drop the launch's stored objects (blobs survive); index keeps history |
| `GET /api/v1/uploads/{id}` | Batch status: per-file outcomes (`stored`/`noop`/`quarantined`) |
| `GET /api/v1/health` | Liveness, DB reachability, disk-cap alarm state |
| `GET /files/{ref…}` | Stream stored bytes (ref = storage key) |

How to drive each endpoint: [Upload results](../how-to/upload-results.md) ·
[Inspect uploads and health](../how-to/seed-and-inspect.md).

**Launch view** (returned by create/finish/close and embedded in batch
responses):

```json
{"id":"lda32ac7f…","projectId":"demo","externalRef":"ci-tests#42",
 "title":"Nightly #42","lifecycle":"finished","verdict":"passed",
 "finishReason":"implicit-batch",
 "counters":{"passed":2,"failed":0,"broken":0,"skipped":0,"unknown":0,
             "total":2,"flaky":1},
 "createdAt":1793464197516,"startedAt":1793464197000,"endedAt":1793464199000,
 "finishedAt":1793464197526}
```

- `lifecycle`: `live` → `finished` → `closed`
- `verdict` (derived, in precedence order): `failed` > `broken` > `unknown` >
  `passed` > `skipped`; empty while the launch has no results
- `counters` are de-duplicated per test case (latest attempt of a retry chain
  wins); `flaky` counts cases whose attempts disagreed

**Errors**: `{"status":409,"error":"launch-closed","message":…,"guidance":…,"batchId":…}` —
`error` is a stable code, `guidance` the fix, `batchId` present when files
were quarantined. Internal errors are opaque with a correlation id.

### Landing later

- Query API (list launches/results, RSQL filters, facets, CSV export) — lands
  with the `add-query-live-api` change
- Live SSE stream (launch events) — lands with the `add-query-live-api` change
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
- Glossary (lifecycle/verdict/status/state, launch ≠ run ≠ job) — with the
  first generated reference batch
