# Spec 07 — Plugins & extensions

Status: draft v1 · Depends on: 01, 02, 05 · Feeds: 12 (tracker adapters), 13 (plugin docs)

## Scope

The extension system: manifest & registration, hook taxonomy and payloads, the four lanes
(sidecar / in-process / WASM / JS Actions), UI mounts, versioning & security, SDK. One
contract — lanes are implementations of it (a plugin can change lanes without changing hooks).

## Manifest & registration

```yaml
# plugin manifest (sidecar: served at /.well-known/testorama-plugin.json; wasm/js: front-matter)
id: tracker-gitlab            # reverse-DNS optional, unique per install
name: GitLab tracker
version: 1.4.2
contract: 1                   # plugin-contract major
api_versions: ["2026-11-14"]  # tested API versions (spec 10)
capabilities: [events, transform, render, ui, tracker]
hooks:                        # which hooks it subscribes to
  - result.ingested
  - defect.state_changed
schedules:                    # cron is config, NOT a domain event — payload {schedule, fired_at}
  - {cron: '*/5 * * * *', name: poll_tracker}
transforms:                   # pipeline position (02), fail policy
  - {hook: transform_results, position: post-normalize, fail: closed}
ui:
  mounts: [{slot: test run-tab, entry: /ui/index.html}]
settings_schema: {…json-schema…}
```

Registration: sidecars register via `POST /api/v1/plugins/register` (or config-declared URL +
shared token); wasm/js are config-listed files (09). Registry is per-project or global.

## Hook taxonomy & payloads

| Class | Hooks | Delivery |
|---|---|---|
| **Events** | `testrun.started/finished`, `result.ingested`, `testcase.first_seen/status_changed`, `defect.*`, `attachment.stored`; **schedules** (`cron`, config-defined, not a domain event) | host→plugin webhook push, **at-least-once**, retries w/ backoff, dead-letter queue + redelivery UI |
| **Transforms** | `transform_results(batch) → batch`, `transform_testrun` | **synchronous**, inline in ingest (02); batched; per-plugin timeout (default 5 s) |
| **Render** | `allure3_renderer_plugins` (npm list), `postprocess_report(test run, manifest)` | at render time (06) |

Payloads = versioned JSON envelopes: `{event, delivery_id, occurred_at, attempt, actor,
data:{…}}` (webhook framing). SSE framing (05) = `{id, event, data}` — **one registry
(spec 01), two framings**; same names, same payloads. Field-level payload schemas are defined
once as Go types and **generated into the SDK as JSON Schema** — normative for the wire
format.
Consumers must be idempotent (documented; delivery ids enable dedup). Host API callbacks
(plugin→Testorama) use a **scoped plugin token** (least privilege: declared scopes in manifest,
e.g. `defects:write project:acme`).

**Backpressure (normative):** sync transforms share a per-batch budget (default 10 s across
the chain). Budget exceeded → the batch drops to the **async worker** path: ingest returns
`202 + upload id`, transforms run there, results commit when done (02 poll). Circuit breaker:
3 consecutive per-plugin failures → auto-disable + alarm. Keeps the serialized-writer worst
case (CI-matrix burst, 03) from compounding plugin latency with 409 retries.

## Lanes

1. **Sidecar (v1 default)** — self-registered service, any language, HTTP/JSON (OpenAPI-
   described); gRPC variant of the identical contract in v2. Crash isolation, closed source.
2. **In-process** — first-party only (compiled into the Go binary; TS dynamic-import if the
   core were ever TS). Writes go **through the same recorded pipeline** as every other lane
   (transform-chain records, canonical model, version shapers) — trust ≠ license to bypass
   determinism (03) or API versioning (10). Not a distribution mechanism.
3. **WASM (v1.x)** — compute transforms: module exports hook functions (`transform_results`),
   executed via wazero (pure Go). Content-hashed; deterministic replay (03). **No host
   functions in v1** (no network/fs) — pure compute.
4. **JS Actions (v1.x, scripting)** — admin-authored scripts, same hooks, embedded JS engine:
   **goja** first (pure Go, ES5.1/ES6+), quickjs-on-wazero as upgrade path (ES2023 + unified
   sandbox). Guards: per-run timeout w/ interrupt, size caps, no I/O (admin-approved
   `ctx.fetch` allowlist later), audit log + OTel span per run. Context API `ctx.test run/result/
   props/labels/defect` (read-only), return value = effect. Optional **RSQL condition** per
   action ("only if props.env==prod;test.status==failed"). Stored as `actions/*.js` in the
   config dir (09), content-hashed into the transform chain.

## UI mounts (iframe lane v1; import-map web components v2)

Manifest-declared slots: `dashboard-widget`, `test run-tab`, `case-tab`, `defect-tab`,
`settings-page`. Host provides postMessage bridge: scoped API client (token exchange),
theming tokens (CSS variables), event subscription (SSE relay), resize protocol. Sandboxed
iframe (`sandbox="allow-scripts"`, CSP `frame-src`), origin-allowlisted. v2 adds web
components via import map (same-origin trust, Grafana-style opt-in flag).

## Lifecycle

Enable/disable per project; health checks (sidecar: heartbeat + version probe); upgrade =
version bump in manifest, host checks `contract` major compat + `api_versions`; disable never
drops data — hooks simply stop firing (DLQ preserved). Uninstall = config removal + optional
state purge (`plugin_{name}_*` tables / S3 namespace).

## Security model (summary; full threat notes in repo SECURITY)

* Trust tiers: **sidecar = untrusted-but-isolated** (own process/container, full I/O — that's
  their purpose, e.g. tracker sync, 12); **wasm/js = untrusted + no-I/O sandbox**;
  **in-process = trusted**.
* Tokens: plugin tokens scoped per manifest; rotated on re-register; never admin-scoped by default.
* Supply chain: sidecars pin digests (config `sha256:`), wasm/js content-hashed; marketplace/
  signing deferred (open question).
* Resource: per-hook timeouts, event rate limits per plugin, DLQ cap.

## Failure modes

| Failure | Behavior |
|---|---|
| Sidecar down (events) | Retries → DLQ; redelivery UI; test run flow never blocked |
| Sidecar down (transform) | Declared fail policy: open (pass-through + `transform_skipped` flag) or closed (409 retryable) |
| Slow hook (>timeout) | Cancel, count as failure, circuit-breaker after N (auto-disable + alarm) |
| Contract mismatch on upgrade | Registration rejected with clear diff; old version keeps running until cutover |
| JS action runaway loop | Timeout interrupt; action auto-disabled after 3 strikes |

## Open questions

1. Plugin marketplace / signing (Grafana-style) — deferred until ecosystem pressure.
2. `ctx.fetch` allowlist design (per-host + egress proxy?) — v2 with security review.
3. Should transforms be able to *reject* individual results (not just mutate)?  v1: no —
   quarantine via effect return is safer; revisit.
