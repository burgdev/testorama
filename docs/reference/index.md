# Reference

Dry facts, tables, and shapes — no narratives. What exists today:

- [Result formats](formats.md) — Allure2 and JUnit field mapping, status
  mapping, test run resolution
- [HTTP API](#http-api) — every endpoint group, inline below
- [Configuration](#configuration) — pointer to the env-knob table
- [CLI](#cli) — the command map

The full machine-readable surface is the OpenAPI artifact
`api/openapi-v1.json` (regenerate with `just openapi`; `testo admin
openapi` prints it). The golden test `internal/server/openapi_test.go`
fails CI on drift, so the tables below are checked against it.

## HTTP API

All endpoints below are live in the current binary and are the ones the
guides use. Paths are `/api/v1`; bodies and responses are JSON. Auth
posture: the default `auth = "none"` mode is refused on non-loopback
binds — beyond your own machine, enable `keys` or `single-admin` and send
`Authorization: Bearer <key>`; every surface is scoped (`testruns:read`,
`requirements:write`, …). See
[Manage users, groups and roles](../how-to/users.md) and
[Configure the server](../how-to/configure-server.md).

### Ingest and testruns

| Method & path | Purpose |
| --- | --- |
| `GET,POST /api/v1/projects/{p}/testruns` | List (RSQL filters, `order=verdict` sorts by severity) / create (`{external_ref, title?}`); idempotent re-create → 200 |
| `GET /api/v1/projects/{p}/testruns/{l}` | One test run (the view below) |
| `POST /api/v1/projects/{p}/uploads` | Batch upload: zip \| multipart \| result JSON; auto-resolve test run, auto-finish (unless `?live=1`) |
| `POST /api/v1/projects/{p}/testruns/{l}/uploads` | Upload into an explicit test run (live transports) |
| `GET,POST /api/v1/projects/{p}/testruns/{l}/results` | List results / per-result lane (one object or an array) |
| `GET /api/v1/projects/{p}/testruns/{l}/results/tree` | The synthesized results tree (Allure-parity markers) |
| `GET /api/v1/projects/{p}/testruns/{l}/results/{r}/attachments` | A result's attachments |
| `POST /api/v1/projects/{p}/testruns/{l}/attachments/upload` | Attachment upload (`DELETE,PATCH …/attachments/upload/{id}` manage it) |
| `POST /api/v1/projects/{p}/testruns/{l}/finish` | Explicit finish (`{executor?, finish_reason?}`); idempotent |
| `POST /api/v1/projects/{p}/testruns/{l}/heartbeat` | Keep a live run alive (watchers) |
| `POST /api/v1/projects/{p}/testruns/{l}/close` | finished → closed (uploads then 409 + quarantine) |
| `DELETE /api/v1/projects/{p}/testruns/{l}/storage` | Drop the test run's stored objects (blobs survive); index keeps history |
| `GET /api/v1/uploads/{id}` | Batch status: per-file outcomes (`stored`/`noop`/`quarantined`) |
| `GET /api/v1/projects/{p}/properties` | Discovered test run property keys (filter building) |
| `GET /api/v1/health` | Liveness, DB reachability, disk-cap alarm state |
| `GET /files/{ref…}` | Stream stored bytes (ref = storage key) |

### Query, results and reports

| Method & path | Purpose |
| --- | --- |
| `GET /api/v1/projects/{p}/testruns/{l}/report` | Report-status JSON (`verdict`, `knownFails`, `newFails`, `knownFailsResolvedSince`) and the synthesized report data |
| `GET /api/v1/projects/{p}/results/group-by` | Results grouped by label/suite dimension |
| `GET /api/v1/projects/{p}/facets` | Facet counts over the RSQL filter grammar |
| `GET /api/v1/projects/{p}/testcases` | Case list (`GET …/testcases/{case}/results`, `/prefill` drill in) |
| `GET /api/v1/exports/{id}` | CSV export status (`GET …/download` fetches it) |
| `GET /api/v1/projects/{p}/snapshot` | Project snapshot (portable zip; `POST …/snapshot/import` restores) |
| `GET,PUT /api/v1/projects/{p}/report/settings` | Report-view settings plane |

### Remote import (URL sources)

| Method & path | Purpose |
| --- | --- |
| `POST /api/v1/projects/{p}/remote-import` | Project-scoped: the server fetches a URL; **no test run needed** — identity resolves during the import |
| `GET /api/v1/projects/{p}/remote-import/{id}` | Job status (202 → poll; project-bound) |
| `POST /api/v1/projects/{p}/testruns/{l}/remote-import` | Run-scoped variant (pre-201-shape, kept compat; `POST …/remote-import/snapshot` snapshots the fetched location) |
| `GET /api/v1/projects/{p}/testruns/{l}/remote-import/{id}` | Run-scoped job status |

**Import identity** (remote-import-identity tiers): an explicit
`testrun_ref` wins; otherwise the fetched report's **executor build
identity** derives the ref (`ci-tests#42`); with neither, the server
assigns **`UP-<8hex>`** — the first 8 hex of `sha256(normalized-url)` —
stable per (project, URL), so re-importing converges on the same test
run. Server-side fetches run the SSRF netguard: private destinations are
refused until `allow_private_hosts` is opted in (`[imports]` /
`imports.yaml`). Caps: `max_files` / `max_total_bytes` /
`max_attachment_bytes`; `include_report` snapshots the URL as the test
run's report artifact. Details: [Import from a URL](../how-to/remote-import.md).

### Requirements and traceability

| Method & path | Purpose |
| --- | --- |
| `GET,POST /api/v1/projects/{p}/requirements` | List with coverage rollup (`cases`, `passed`, `coveragePct`) / create (`source=manual`) |
| `GET,PATCH,DELETE /api/v1/projects/{p}/requirements/{id}` | Detail (id or key) / enrich / delete (409 while `source=code` claims live) |
| `POST /api/v1/projects/{p}/requirements/{id}/links` | Link cases (`source=manual` \| `import`; `DELETE …/links/{case}` unlinks) |
| `GET /api/v1/projects/{p}/requirements/matrix` | Traceability grid requirements × testruns (`?format=csv` streams it) |
| `GET /api/v1/projects/{p}/requirements/scan-notes` | Extraction values `keyPattern` ignored, with counts |
| `GET,PUT /api/v1/projects/{p}/requirements/config` | Compat single-config view of the first effective source |
| `GET,POST /api/v1/projects/{p}/requirements/sources` | Named extraction sources, project plane (`DELETE,PATCH …/sources/{id}`; `POST …/sources/{id}/hide` / `/unhide` for inherited globals) |
| `GET,POST /api/v1/config/requirements-sources` | The global base list every project inherits (admin `config:read`/`write`; `DELETE,PATCH …/sources/{id}`) |

### Testcases and collaboration

| Method & path | Purpose |
| --- | --- |
| `GET /api/v1/projects/{p}/testcases/{case}/comments` | Case comments (`POST` adds; `DELETE,PATCH …/comments/{id}` manage; `GET …/comments/{id}/attachments/{hash}` fetches) |
| `GET,POST /api/v1/projects/{p}/testcases/{case}/members` | Case membership (`DELETE,PUT …/members/{user}`) |
| `GET /api/v1/projects/{p}/testcases/{case}/changelog` | Case history |

### Defects, mutes and triage

| Method & path | Purpose |
| --- | --- |
| `GET,POST /api/v1/projects/{p}/defects` | The defect register / create (`POST …/defects/bulk` bulk) |
| `GET /api/v1/projects/{p}/defects/{id}` | One defect (`POST …/{id}/issues` tracker issues; `links`, `pattern`, `scopes`, `transition` manage it) |
| `GET,POST /api/v1/projects/{p}/mutes` | Case mutes (`DELETE …/mutes/{id}` lifts) |
| `GET /api/v1/projects/{p}/triage/queue` | The suggestion queue (`POST …/queue/bulk`; `POST …/queue/{id}/confirm` / `/dismiss` act) |

### Metrics, dashboards and settings

| Method & path | Purpose |
| --- | --- |
| `GET /api/v1/projects/{p}/metrics` | Discovered metric names (`GET …/metrics/series` plots them) |
| `GET,PUT /api/v1/projects/{p}/metrics/settings` | Extraction toggle + retention |
| `GET,PUT /api/v1/projects/{p}/metrics/{name}/chart` | Chart prefs per metric |
| `GET,POST /api/v1/projects/{p}/dashboards` | Custom dashboards (`GET …/templates`, `POST …/dashboards/data` runs widgets, `DELETE,GET,PUT …/dashboards/{id}`) |
| `GET,PUT /api/v1/projects/{p}/settings` | Project settings plane (`/effective`, `/export`, `/import`, `DELETE …/settings/{key}`, `label-kinds`, `filter-groups`) |
| `GET,POST /api/v1/projects/{p}/filters` | Saved filters (`DELETE,GET,PUT …/filters/{id}`) |
| `DELETE,GET,PUT /api/v1/projects/{p}/gates` | Quality-gate policies |
| `GET /api/v1/projects/{p}/links` | Link templates in effect (`GET,PUT /config/links` global; `POST /config/links/preview` renders) |
| `GET /api/v1/projects/{p}/trackers` | Issue trackers (`GET …/{name}/jobs` sync state; `GET,PUT /config/trackers` global plane, `/preview`) |
| `GET,PUT /api/v1/config/vars` | Config variables (global plane; per-project: `GET,PUT /projects/{p}/config/vars`) |
| `GET,POST /api/v1/projects/{p}/schedules` | Recurring imports (`DELETE,GET,PUT …/schedules/{id}`; `POST …/schedules/{id}/enable` / `/disable`) |

### Admin, auth and identity

| Method & path | Purpose |
| --- | --- |
| `POST /api/v1/auth/login` | Session login (`POST /auth/logout`; `GET /auth/sessions`, `DELETE …/sessions/{id}`) |
| `GET /api/v1/me` | Resolved identity + roles (`GET,POST /me/notifications`; `GET /me/notifications/channels`) |
| `GET,POST /api/v1/admin/users` | Users (`DELETE,GET,PUT …/admin/users/{id}`; `DELETE,PUT …/users/{id}/roles/{project}`) |
| `GET,POST /api/v1/admin/groups` | Groups (`DELETE,GET,PUT …/groups/{id}`; members, roles per project) |
| `GET,POST /api/v1/admin/keys` | API keys (`DELETE,GET …/admin/keys/{id}`) |
| `GET,POST /api/v1/admin/virtual-projects` | Virtual projects (`DELETE,GET,PUT …/{id}`; `GET …/{id}/visibility`) |
| `GET /api/v1/admin/audit` | Audit log |
| `GET /api/v1/admin/config/export` | Effective configuration (`GET …/config/status`; `POST …/config/reload` hot overlay) |

### Events, exports and plugins

| Method & path | Purpose |
| --- | --- |
| `GET /api/v1/events` | SSE stream (`?topics=project.<id>,testRun.<id>`; Last-Event-ID resume) |
| `POST /api/v1/plugins/{id}/token` | Plugin token mint (`DELETE` revokes) |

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

## Configuration

Every `TESTORAMA_*` environment knob — name, default, effect — lives in
[Configure the server](../how-to/configure-server.md) (single table, kept in
sync with `internal/config`). The JSON Schema artifacts for
`testorama.toml` are `schemas/config.v1.json` + `schemas/config.latest.json`
(served at `/schemas/` on the docs site; regenerate with
`just config-schema`).

## CLI

One binary, grouped subcommands (`testo help` prints the map, `<group> -h`
the full flags + examples): `run` / `watch` / `upload` (the CI lanes),
`test runs|cases|results|properties` (reads over the v1 API), `defect`,
`triage`, `set`, `admin migrate|doctor|reconcile|openapi|job`, `serve`,
`login` / `logout` / `whoami`, `init`, `mcp` (the stdio MCP server, 12
tools + the failure-analysis prompt), `config export|import`, `tui`
(the terminal dashboard), `version`. Reference pages:
[Use the CLI](../how-to/cli.md).
