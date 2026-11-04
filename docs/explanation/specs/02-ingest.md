# Spec 02 — Ingest

Status: draft v1 · Depends on: 01 · Feeds: 03 (storage writes), 05 (live events), 07 (transform hooks)

## Scope

Everything that gets result data into Testorama: transport modes, file formats, normalization,
idempotency, the transform pipeline, attachments, size limits, agent protocol.

## Transport modes (defaults per architecture §7)

| Mode | Live? | Install | Use |
|---|---|---|---|
| **Batch upload** `POST /api/v1/projects/{p}/uploads` (zip or multipart) | no | none (curl) | default; end-of-run |
| **Shared-volume watcher** (server watches bind-mounted dirs) | yes | none (mount) | single-node CI (Jenkins/compose) |
| **Agent** `testorama watch` (single static binary, npm shim, GH Action, Jenkins step) | yes | one binary | distributed CI (GH Actions, cloud runners) |
| **Per-result POST** `POST …/testruns/{l}/results` | yes | any | manual/API integrations |

All modes end in the same pipeline; all are idempotent.

The three upload paths in one line: **batch POST** (end-of-run zip/multipart), **watcher
client** (`testorama watch` / agent), and **volume mount** — the shared-volume watcher runs
server-side: directories mapped in the config dir's `volumes.yaml`
(`{dir, project, testrun_ref, options}`) are watched by the worker role and ingested
directly into the pipeline (no HTTP hop), one watcher per mapping behind a jobs-registry
lease, with file activity as the heartbeat — a quiet volume auto-finishes by the shared
staleness rules (05). See the how-to: *Ingest from mounted volumes*
(docs/how-to/volume-mount.md).

## Idempotency (PoC-proven)

Upsert keyed by `(testrun_id, filename)` + content hash. Identical re-upload → 200, no-op.
Changed content for same filename → new **immutable version under `raw/`** (suffix `#v2`, …),
counters recomputed — never duplicate-counted. `derived/` is exclusively transform output (03).
Out-of-order arrival tolerated (results before test run create / executor.json at end).

## Formats (registry; v1 = allure2 + junit)

**allure2** directory (the results format is shared with Allure 3 — the generations differ
in report UI and history shape, not in adapter output; Testorama ingests both unchanged and
is **allure3-ready by design**, synthesizing v3 JSONL history for the embedded viewer and
v2 history.json for external consumers): `*-result.json` (uuid, name, fullName, status, statusDetails.message/
trace, stage, steps, parameters, labels, links, start/stop, historyId, testCaseId),
`*-attachment.*`, `executor.json` (CI context), `environment.properties`, category definitions.
Parser hardening from PoC: malformed labels skipped (not fatal), missing fields defaulted.

**junit** XML: `<testsuites>`/`<testsuite>` roots, nested suites, Ant/JUnit4/5, Surefire/
Failsafe, pytest, Jest, Cypress dialects; `<failure>`→failed, `<error>`→broken,
`<skipped>`→skipped, Surefire `<flakyFailure>/<rerunFailure>` → passed+flaky;
`<properties>` → test run properties; suite `timestamp` (UTC when offset-less) for ordering.
No CI metadata in JUnit → caller must pass `external_ref` (CLI does from env).

Later (registry, no core change): allure3 results, CTRF, TRX, Go test2json.

## Pipeline (order is normative)

```text
receive → virus-ish sanity (zip guards) → store RAW (03) unchanged
  → parse+normalize (format@version, recorded per record)
  → transform hooks in declared order: [wasm/js-action/sidecar]   (sync, batched)
       (phase-gated: M0 ships the hook step as a no-op placeholder — interface day one,
        lanes land per roadmap §8.7; nothing in M0 depends on a transform existing)
       policy per step: fail-open (pass through) | fail-closed (reject batch, 409)
       chain recorded: [{kind, id, version/config-hash}]
  → case resolution (01 stable keys)
  → DB upserts (counters, aggregates) + events (05)
```

Transforms mutate the **normalized** view; raw bytes stay unchanged (rebuild replays the chain,
spec 03). A transform may add properties/labels — they land in the same tables (marked
`source: transform:<id>` so UI can show provenance).

## Attachments

Stored content-addressed (03) with the result's storage ref; type sniffed (declared type wins,
fallback magic bytes); size caps per file + per upload; videos/traces count against retention
first. `attachment.stored` event (dedup hit or new).

## Limits & hardening (PoC lessons, now spec'd)

Request body ≤ 100 MB (`TESTORAMA_MAX_BODY`, default 100), multipart parts ≤ 20 000,
per-file ≤ 50 MB default, zip entry paths sanitized (no `../`, no absolute), zip bomb guard
(total uncompressed ≤ 10× body cap), UTF-8 enforced with replacement on malformed JSON strings
*after* raw storage (raw keeps bytes).

## Live upload protocol (watch)

Watches `--results-dir` (chokidar-style: fsnotify + **polling fallback** on network mounts),
debounce 500 ms, batch ≤ 50 files / 2 s; `POST /uploads` batches with `X-Testrun-Ref` header
(or explicit test run create first); ack contains per-file status; agent retries with backoff;
the create body (and every upload) carries the wrapper `executor` context — it pins at
creation, before any results (see the executor/props law below); on finish (CI step end)
sends `POST …/finish` with the same `executor` context (idempotent). Agent pins its API
version (spec 10). Heartbeat every 60 s while watching (keeps test run `live`).

## API (v1, canonical paths; versioning per spec 10)

```text
POST /api/v1/projects/{p}/testruns                    {external_ref?, metadata…} → test run
POST /api/v1/projects/{p}/testruns/{l}/uploads        zip|multipart (results+attachments)
POST /api/v1/projects/{p}/testruns/{l}/results        one/many result JSONs (live)
POST /api/v1/projects/{p}/testruns/{l}/finish         {executor?, status?} (explicit finish)
POST /api/v1/projects/{p}/uploads                     batch (auto-resolve test run by ref)
GET  /api/v1/uploads/{id}                             batch status (per-file results)
```

Auth: project-scoped ingest key (spec 08). Commit granularity (normative): **raw storage
commits immediately (append-only)**; **DB indexing commits per batch** — a fail-closed
transform aborts the whole batch (409, nothing indexed, retried as a unit), while parse errors
are per-file (other files in the batch proceed). Partial-success responses reflect that split.

**Test run resolution (normative):** every upload MUST carry a resolvable `external_ref`
(header `X-Testrun-Ref`, explicit test run create, or `executor.buildOrder`); unresolvable →
**400 with guidance**. The project-level `/uploads` endpoint (auto-resolve by ref) is the
canonical default path; the explicit `…/testruns/{l}/uploads` variant serves live agents.
(01's NULL-ref WARN rule covers only API-created test runs.)

**Batch finish:** project-level `/uploads` **auto-finishes** the resolved test run when the
request completes successfully, unless `?live=1` — live modes (agent/watcher) finish
explicitly and heartbeat (05).

**Executor / run properties (normative):** the wrapper's executor context attaches
**at run creation / first batch — before any test results import** — so a run is never
blank mid-flight and **every finish path** (explicit, implicit-batch, heartbeat timeout)
inherits it. Carriers: the create-body `executor` field (`POST …/testruns`), the
`X-Testrun-Executor` header on any upload (zip POSTs have no form fields; the first
batch may itself create the run), `executor.json` in the batch, and the finish body
(same context, idempotent). `environment.properties` lands as source=`file` props on
the arrival of whatever batch carries it. Precedence: the **wrapper executor wins on
its keys** (it knows the real CI context; first executor write wins, and it claims its
keys from file rows whatever the arrival order); **file props fill the rest**, with
source=`file` rows updating in place on re-upload (a CI retry reusing the ref must not
keep attempt 1's `ci.exit_code`).

## Failure modes

| Failure | Behavior |
|---|---|
| Half-written result file (watcher mode) | Debounce + settle delay (default 300 ms quiet); parse failure → quarantine dir + `ingest.quarantine` event; retried next batch |
| Same upload, two agents racing | Idempotent upsert; last-write-wins per file version |
| Results for a `closed` test run | 409 + quarantine + `ingest.quarantine` event (01) |
| Transform plugin down | Per declared policy: fail-open (flag `transform_skipped`) or fail-closed (409, retryable) |
| Test run ref unknown on volume watch | Dir mapping config decides: auto-create (flag) or quarantine |
| Disk full | 507, ingest paused, heartbeat alarm (never silently drop) |

## Security notes

Ingest keys are write-only (never read scopes). Zip entry names sanitized. No HTML execution
anywhere in ingest (attachments served with `Content-Disposition: attachment` except
image/video/zip-report types — strict allowlist). Executor URLs validated scheme http(s).

## Open questions

1. Should agent stream live **logs** (stdout tail) during run? Deferred (05 open question).
2. CTRF before allure3? Registry makes order non-blocking; pick by user demand.
3. Direct gRPC ingest lane for the agent (skip HTTP/JSON)? Only if profiling demands it.
