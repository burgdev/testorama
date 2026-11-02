# Spec 05 — Live updates

Status: draft v1 · Depends on: 01, 02 · Feeds: 07 (events → plugins), UI live views

## Scope

Real-time fanout during a run: SSE channels, event payloads, finish detection, watcher
mechanics, reconnect/resume, the live UI's data contract.

## Transport: SSE (one multiplexed stream)

```text
GET /api/v1/events?topics=testrun.42,project.acme
Headers: Accept: text/event-stream, Last-Event-ID: <id>  (resume after drop)
```

* **One stream per session** carrying all subscribed topics — dodges the HTTP/1.1
  6-connections-per-origin limit (or serve HTTP/2). Topic subscription is dynamic
  (query change; no per-topic connections).
* **Event ids**: single process-wide monotonic sequence assigned by the serialized writer at
  emit time; last N events (default 4096) persist in a DB `event_outbox` table (pruned past
  the window). Resume: replay `id > Last-Event-ID` from the outbox **filtered by the
  session's topics**; beyond the window → `resume: reset` + client refetches state. One id
  space, one store — composes and survives restarts.
* **T2 constraint (explicit, not optional):** multi-replica deployments **require** the
  shared outbox (Postgres) for resume and Redis pub/sub for fanout; single-node in-memory
  fanout is a T0/T1 implementation detail. Reconnects to a different replica resolve ids from
  the shared store (failure table).
* WebSocket rejected deliberately: fanout is one-way; ingest is plain POST.
* SSE payload versions resolve **at connection time** from the connecting key/header (10) —
  not registration-pinned.

## Event stream — canonical registry = spec 01; this spec defines wire framing only

SSE events use the **canonical names** from 01: `testrun.started`, `result.ingested`,
`testcase.first_seen`, `testcase.status_changed` (kind order per 01: regression|new_failure|recovered|flaky),
`testrun.finished` {reason: explicit|implicit-batch|heartbeat|timeout}, `defect.*`,
`ingest.quarantine` (02). (Breaking rename on the v1 line: the case events were
`case.first_seen`/`case.status_changed` before the testcase rename — SSE consumers
subscribing by name must use the `testcase.*` names.) Two **view-only** additions exist
solely on the SSE wire and are
never webhook-delivered (07): `testrun.progress` {counters} (coalesced ≤ 1/s per test run) and
`project.activity` {test run summary} (feed badge).

Framing: SSE = `{id, event, data}`; webhook/plugin = the 07 envelope — one registry, two
framings. `result.ingested` drops optional fields on the wire; all events carry
configured+promoted properties only (bounded payload).

## Finish detection (ordered, explicit-first)

1. `POST …/finish` (agent step, CI job end) — primary for live modes.
2. **Implicit batch finish**: project-level `/uploads` auto-finishes the resolved test run when
   the request completes successfully, unless `?live=1` (02) — the default path never waits
   out a heartbeat.
3. Heartbeat timeout: no batch/heartbeat for `HEARTBEAT_TIMEOUT` (default 15 min) → auto-finish
   with `reason: timeout` (covers crashed agents/watchers; configurable per project).
4. `executor.json` arrival is a **hint only** (some executors write it at start; PoC-verified
   hazard) — it enriches metadata, never finishes a test run alone.
Closed test runs reject late results → quarantine + event (01 failure table).

## Watcher mechanics (shared-volume mode)

* fsnotify/inotify first; **polling fallback** (default 2 s) automatically on mounts that
  misreport (NFS, Docker Desktop, SMB) — same reason `allure watch` polls; force via config.
* Debounce 500 ms + settle delay 300 ms quiet-window (half-written files); parse failures
  quarantine (02), watcher keeps running.
* Dir → (project, external_ref template) mapping in config (09): e.g.
  `/watch/acme-nightly/{BUILD}` → project `acme`, ref from env file in dir.
* Attachments may arrive after their referencing result: refs resolve lazily (03), UI shows
  pending state — order tolerance is idempotent-upsert-driven (02).

## Live UI data contract

The live test run view is **our SPA** (not the Allure report): streaming status grid (case ×
latest status), arrival feed, current failure list with known-failure badges (defects from 12),
counters/progress bar, ETA from rolling duration stats. Report generation happens at finish
(06). Polling fallback (`/api/v1/testruns/{id}?since=` ETag) for environments where SSE is
stripped by proxies — detected automatically, no client config.

## Failure modes

| Failure | Behavior |
|---|---|
| Proxy buffers SSE (no flush) | `X-Accel-Buffering: no` + docs; client auto-falls back to ETag polling |
| Client reconnect after outbox window | `resume: reset` → client refetches full state |
| T2 multi-replica without shared outbox/Redis | Resume ids meaningless across replicas — T2 **requires** PG outbox + Redis fanout (constraint, arch §4) |
| Fan-out storm (500 viewers × 50 test runs) | Per-session coalescing; go channels per session; load test in CI |
| Missed finish (agent died) | Heartbeat timeout closes the test run; late finish → 409 + audit note |
| Duplicate events after at-least-once retry | Consumers must be idempotent (documented in plugin SDK, 07) |

## Security notes

Event stream requires read scope for the project; topics outside scope are silently dropped
(no existence leak). No attachment bytes on the stream — refs only.

## Open questions

1. Live **log tailing** via agent stdout streaming (ReportPortal parity) — additive event type
   `log.line` (chunked, capped); v2 with gRPC lane?
2. Redis pub/sub fanout for multi-replica T2 (architecture §4) — interface reserved now.
3. Per-shard breakdown + ETA in `testrun.progress`: counters in v1; ETA with M1 duration
   aggregates (01).
