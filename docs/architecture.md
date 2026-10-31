# testorama — architecture (v2)

Self-hosted, Allure-native test-results platform: aggregation + query + live launches + reports + plugins.
Evolved from the v1 doc after design review (see §0). PoC: `lib/testorama` (Python/Litestar) — concept
source, not a schema/architecture constraint.

Research date: 2026-10. License and product claims verified against the linked sources.

---

## 0. Decision log v1 → v2

| Topic | v1 | v2 (this doc) | Why |
|---|---|---|---|
| Report generation | allure3 embedded in-process (TS) | **Decoupled**: CI build step, optional renderer sidecar, or fully dynamic data mode | Backend language becomes free; user's Jenkins already generates reports |
| Report integration | generate per launch | **Three modes**: link-only / artifact / dynamic (§2) | "just link" must stay a first-class mode |
| Backend language | TypeScript | **Go recommended** (TS documented as close second, §3) | Polyglot plugins via RPC free the core; smallest/fastest container |
| Plugins | in-process TS + iframe UI | **Polyglot**: out-of-process RPC plugins (any language) + in-process fast lane + iframe UI (§8) | Company plugins are often closed, company-language, must not force publication |
| License | "AGPL-3.0 repo" (as-is) | **AGPL-3.0 core + plugin-API exception + Apache-2.0 plugin SDK**; alternatives compared (§11) | Goal: SaaS contributes back; internal use + closed plugins stay free |
| Config | DB-backed (PoC) | **Config-as-code**: file/git first, DB as runtime overlay; S3 = source of truth, DB rebuildable (§6) | Config in git, test data in S3, reproducible infra |
| History extras | server-side history.json | same + **cross-branch / merged-launch history** as the first backend-only report extension (§2.3) | Differentiator "only possible with our backend" |

---

## 1. Landscape (what we must beat / approach)

### Paid reference: Allure TestOps (qameta.io)

Production architecture (docs.qameta.io/server/architecture-and-planning): stateless service +
**PostgreSQL** (execution data), **RabbitMQ** (async), **S3-compatible storage** (artifacts),
**Redis** (sessions). Features: live launches (agent `allurectl` watches allure-results, uploads
per test in real time), test cases as stable entities (`Allure ID`/`testCaseId`, auto+manual),
test plans, milestones, **defects** (triage queues, automation rules, tracker links),
dashboards/widgets, teams/roles, SSO, retention, webhooks, integrations (Jira, CI, Slack/Teams).

### Open source

| Project | License | What it is | Gap we fill |
|---|---|---|---|
| [Allure Report 3](https://github.com/allure-framework/allure3) | Apache-2.0 | TS report: plugin system (Awesome UI), `allure watch`, JSONL history, npm `allure` CLI | Local single-run report, no server, no cross-run query |
| [Allure Report Storage](https://github.com/allure-framework/allure-report-storage) | Apache-2.0 | Publishes finished HTML reports + history; SQLite+disk or D1+R2, optional S3 | Stores reports, not rows; no query, no live |
| [ReportPortal](https://github.com/reportportal/reportportal) | Apache-2.0 + 2 paid features | Live log streaming, AI triage, analytics | ~8 JVM services + PG + RabbitMQ + MinIO; GBs RAM |
| [allure-docker-service](https://github.com/fescobar/allure-docker-service) | MIT | allure2-in-a-box, keep-history | No cross-run query, no cases, no live, no plugins |
| [sorry-cypress](https://github.com/sorry-cypress/sorry-cypress) | MIT | Cypress dashboard (MongoDB) | Cypress-only |
| Kiwi TCMS / TestLink | FOSS TMS | Manual-first test management | Not automation-native |

**Positioning:** Allure-native, single-container TestOps-lite — ingest anything → queryable
per-test history → live launches → reports in any of three integration modes → polyglot plugins.
Better than every OSS aggregation option; ~80% of TestOps' daily-use surface at ~1% ops cost.

---

## 2. Report integration: three modes (never write a viewer)

The Allure report UI just renders generated data files (`widgets/*.json` — e.g.
`widgets/default/tree.json` — plus test-case, attachment, global files; `singleFile` mode inlines
them — verified from plugin-awesome source & issues). That gives us three integration modes:

### 2.1 Link-only (PoC mode, keep forever)

Launch carries `report_url` to wherever CI already published a report (Jenkins, file server,
Report Storage). testorama indexes results for query/history, links out for viewing.
Zero rendering, zero coupling. Plugins can still decorate the link row (icons, badge counts).

### 2.2 Artifact mode (decoupled render)

A report is an artifact of a launch, produced by *any* of:
* **CI build step** — the job that runs tests also runs the renderer and uploads both
  `allure-results` **and** the generated report dir to storage (`testorama publish`). This is the
  PoC's existing Jenkins flow, formalized. The core needs no Node, no Java — ever.
* **Renderer sidecar** (optional small image, only if a team wants server-side rendering of every
  launch): consumes results from storage, runs the npm `allure` CLI, writes the report back.
  Can be globally absent; enabled per project.
* The backend serves stored reports immutable at `/r/{launchId}/` with deep links per test.

### 2.3 Dynamic mode (the "backend-only" extensions)

Serve the report UI shell **once** and synthesize its data files per request from storage/DB.
Because the data files are plain JSON, any backend language can write them. This unlocks what a
static report cannot do — the differentiators that are "only possible with our backend":

* **Cross-branch / cross-env history** injected into the trend & history widgets
  (history.json / JSONL synthesized from DB aggregates, not from one branch's runs).
* **Merged launches** (same logical run across CI matrix shards) rendered as one report.
* **Live-ish report** during a run (regenerate data files on demand while viewers watch).
* **Extra tabs**: extend the served UI by injecting a small script/iframe overlay at serve time
  (script injection into the shell, not a fork). An upstream `@allurereport/plugin-awesome`
  extension stays the preferred path; injection is the escape hatch. Keep a contract test suite
  pinning the data layout per Awesome version (it is an internal contract — treat as such).

Default deployment = **integrated artifact mode with optional extensions**; link-only and dynamic
are configuration choices per project (`report.mode: link | artifact | dynamic`).

---

## 3. Stack & language

With rendering decoupled (§2), the core backend is just: HTTP API + SSE, ingestion/parsing,
SQLite/Postgres, S3, background jobs, plugin host. Any of Go/TS/Python/Rust can do this.

| Criterion | Go | TypeScript (Node/Bun) | Python | Rust |
|---|---|---|---|---|
| Image / footprint | **~20–40 MB static binary**, no runtime; <30 MB RAM idle | ~100–180 MB image | ~80–150 MB | smallest+fastest, slowest to build |
| Plugin lanes | in-process (compiled-in) + **native gRPC host** (hashicorp go-plugin) | in-process JS (trivial, huge author base) + gRPC lanes possible | in-process via pluggy | in-process + tonic gRPC |
| Dev speed for a solo/small team | high (stdlib covers HTTP/S3/SQLite) | highest for full-stack (one language incl. UI) | high, but weakest runtime | lower |
| Allure synergy | none needed (§2) | can embed allure3 in-process | can reuse PoC code | none |

**Recommendation: Go core.**
* Single static binary (CGO-free via `modernc.org/sqlite`) → the smallest, most self-hostable
  artifact; trivial cross-compilation; lowest idle resources — matches "small container, low
  resources" without compromise.
* hashicorp go-plugin (Terraform/Vault/Nomad pattern, battle-tested) gives a **first-class
  out-of-process, any-language plugin host** — this is the hard part of the plugin story, solved.
* SSE, multipart upload, S3 SDKs, fsnotify hot-reload: all mature in Go.

**Close second: TypeScript** — choose it instead if (a) you expect most plugins to be written by
web teams in JS (in-process JS plugins are the lowest-friction lane of all), or (b) you want the
renderer embedded rather than decoupled. A TS core can still host gRPC/HTTP sidecar plugins, so
the plugin contract below stays identical either way — **the contract, not the language, is the
commitment.**

Python: keep the PoC running as ingest reference and for the port; `pluggy` is a fine in-process
hook system, but the runtime is the weakest fit for an always-on small container. Rust: only if
you want the project to be Rust.

**UI:** SPA (Vue or React) served by the backend, plus iframe plugin mounts (§8). The PoC's
no-build Vue approach can carry into early versions; move to Vite when it hurts.

### How much does image size / speed actually matter?

Judge honestly: for a always-on self-hosted daemon, **idle RAM and operational simplicity matter
more than image MBs** (a 150 MB vs 30 MB image changes nobody's life; 512 MB vs 32 MB RSS on a
CI box changes some). Go wins both anyway; don't let it veto ecosystem fit — the plugin lane
decision (in-process JS vs polyglot RPC) is the real fork in the road, and §8 keeps both open.

---

## 4. System overview

```text
              CI job / dev machine
  ┌────────────────────────────────────────────────────────┐
  │ tests + any allure adapter → allure-results/           │
  │   │ per-test (agent watches dir, POSTs file)           │
  │   │ end-of-run: batch zip  ──  optional: render report │
  │   │                    (`allure` CLI step) and publish │
  └───┼──────────────────────────────┼─────────────────────┘
      ▼                              ▼ results (+ optional report artifact)
┌─────────────────── testorama core (Go, one static binary) ───────────────────┐
│ API: ingest (launches/results/attachments) · RSQL query · SSE /events        │
│      admin (users/keys/retention) · /r/{launch} report serving               │
│      /plugins/{name}/... mounts                                              │
│ Ingest: format registry (allure2/3, junit, ctrf…) → normalizer →             │
│         case resolution (testCaseId/historyId) → DB + storage writers        │
│ Aggregates: per-case stats, flaky, duration trends → history.json synthesis  │
│ Plugin host: in-process lane + RPC lane (gRPC/HTTP sidecars, any language)   │
│ Storage: fs://data (default) | s3:// (any provider)  — source of truth       │
│ DB: SQLite (default) | Postgres — rebuildable index (§6)                     │
└──────────────────────────────────────────────────────────────────────────────┘
        optional renderer sidecar (Node + npm `allure`) — per deployment
```

Deployment tiers — same binary, env switches:

| Tier | Setup | Resources |
|---|---|---|
| T0 self-host | 1 binary/container + SQLite + `data/` volume | ~30 MB image, <50 MB RAM |
| T1 team | compose: core + Postgres + MinIO/S3/R2 (+ renderer sidecar) | grows with users |
| T2 SaaS | K8s: stateless replicas, managed PG, S3, Redis pub/sub SSE fanout, render queue | horizontal |

(Mirrors TestOps' PG+RabbitMQ+S3+Redis shape — validated pattern, without mandatory microservices.)

---

## 5. Data: DB vs storage — the core decision

**Split by mutability; S3 is the source of truth, DB is a rebuildable index.**

1. **Raw files → object storage, immutable, content-addressed**
   (`p/{project}/l/{launchId}/raw/…`): every `*-result.json`, attachment (screenshots, traces,
   videos), `executor.json`, `environment.properties`, JUnit XML, uploaded zips, rendered reports
   (`…/report/`). Dedup by hash; TTL/retention per project with refcounted GC.
   ⚠️ The PoC discards bytes today (`run_files` keeps only hashes) — closing this is task #1.
2. **DB = queryable index only**: launches, flattened result rows, test-case entities,
   labels/params, aggregate stats (flaky %, duration p50/p95), defects/issues, users, keys.
   **Never blobs** — DB stays small; backup = copy file; **whole DB is rebuildable** (§6).
   Steps tree stays in raw JSON (optionally a compressed column for drill-down).
3. **History is ours**: synthesize `history.json`/JSONL from aggregates at render/publish time —
   single-branch, cross-branch, or merged-launch (§2.3). Trend data is queryable SQL, not
   trapped in report files.
4. **Idempotency** (proven in PoC): upsert keyed `(launch, filename)` + content hash — safe
   re-uploads, live re-publishes, agent retries.

Not rebuildable from raw (defect triage state, saved views, annotations): nightly **state-snapshot
export** to S3 JSON (§6) — that also is the backup story.

---

## 6. Config-as-code and rebuildability

* **Sources & precedence:** defaults < `config/` dir (YAML, in git: `testorama.yaml`,
  `projects/*.yaml`, `retention.yaml`, `link-templates.yaml`, `property-config.yaml`, …) < env
  (`TESTORAMA_*`) < DB runtime overrides (explicitly marked as such in the admin UI).
* The config dir is **watched** (hot-reload), validated on load; bad file = keep last-good + alert.
* **Export:** `testorama config export > config/testorama.yaml` writes the effective config back
  in the same schema (the PoC already has YAML/JSON export-import — keep that format as the file
  format, git-friendly).
* **Rebuildability contract:** `testorama rebuild --storage s3://bucket` re-ingests all raw
  prefixes into a fresh DB. Combined with the git config dir, a full environment is reproducible:
  **git (config) + S3 (raw + report artifacts + state snapshots) = everything.** The DB is a cache.
* State snapshots (§5.4) to S3 nightly: `s3://…/state/{date}/defects.json`, `saved_views.json`, …

---

## 7. Live updates during a run

Adapters never change — they keep writing `allure-results/`. Ingestion modes:

1. **Agent (live):** `testorama-agent` (npm bin / GH Action / Jenkins step) watches the dir
   (chokidar), POSTs each file as it appears, debounced+batched — allurectl's model
   ("upload results in real time"; qameta's blog: don't drown the server with per-file HTTP).
2. **Batch upload (zero-agent):** zip/multipart at end of run (PoC path).
3. **Shared volume (zero-agent, live):** bind-mount the results dir; server-side watcher.

Server: ingest → event bus → **SSE** `launch.{id}` (counters, new results, status flips) and
`project.{id}` feeds (replaces the PoC's 10s polling). **Live view = our own UI** reading the DB
(status grid streaming, current failure list) — same as TestOps; the Allure report is not the
live view. Launch finish = `executor.json` arrival | explicit finish | heartbeat timeout →
freeze counts, update aggregates, fire hooks/webhooks, (optionally) trigger render.
Optional later: agent streams stdout for ReportPortal-style live logs.

---

## 8. Plugin system (polyglot, closed plugins allowed)

Three lanes behind **one manifest + one versioned API contract**. The contract — not the host
language — is the commitment, so the backend language can change later without breaking plugins.

### 8.1 RPC lane (any language, default for company plugins)

Out-of-process plugins as **local sidecar processes** speaking gRPC — the
[hashicorp go-plugin](https://github.com/hashicorp/go-plugin) pattern (Terraform, Vault, Nomad):
host spawns, health-checks, restarts, negotiates versions over a protobuf contract; plugins in
Go, TS, Python, Java, Rust, C#… equally first-class.
* Simpler variant for low-ceremony shops: **HTTP/JSON lane** — plugin is any service (even an
  existing internal one) registered by URL; host calls hooks, plugin calls back a scoped host API.
* Sandbox/crash isolation for free; closed-source company plugins trivially.

### 8.2 In-process lane (fast path, host language)

Loaded at boot (config-listed packages): direct DB access, sub-app mounts
(`/plugins/{name}/api/…`), full-speed hooks. Per the host choice: Go (compiled-in or the
`plugin` build tag route), TS dynamic-import, or Python `pluggy`-style entry points.

### 8.3 UI lane (any stack, sandboxed)

Manifest-declared mounts + **iframe + postMessage bridge** (Grafana model): dashboard widget,
launch tab, test-case tab, settings page. Host provides auth-scoped API client, theming, events.

### 8.4 Contract contents

Versioned event hooks: `result.ingested`, `launch.started/finished`, `case.statusChanged`
(regression/new-failure/flaky), `attachment.stored`, cron. Capabilities: register plugin tables
(namespaced) or plugin state in S3, register settings schema (rendered in admin UI), register UI
manifests, add link templates/defect providers. **Plugin SDK published under Apache-2.0** (§11)
so closed plugins have zero license friction.

### 8.5 Reference plugins

* **issue-tracker** ("issue collection and resolving"): failure fingerprint → search/match issues
  (GitHub/GitLab/Jira) → suggest/auto-link, bi-directional status sync, defect triage queue with
  state machine (new → known → fixed → verified). Builds on PoC link templates.
* **notifier** (Slack/Teams launch summaries), **flaky-annotator** (PR comments),
  **rerun-failed** (test plans / `--rerunfailed` selection).

---

## 9. Data model (v1 sketch)

```text
projects
launches          id, project, status(live|finished|closed), build info, executor json,
                  started/finished, counters, report_ref, report_mode
launch_properties (launch_id, key, value)            ← environment.properties etc.
test_cases        id, project, stable_key (testCaseId, historyId fallback),
                  full_name, current_status, stats (flaky%, duration p50/p95, last_seen)
test_results      id, launch_id, case_id, uuid, status, message, stage, start/stop,
                  retry_of, storage_ref, steps_json?
test_labels       (result_id, name, value)
attachments       hash PK, size, mime, refcount
defects           id, project, fingerprint, title, state, tracker, tracker_key
defect_links      (defect_id, case_id | result_id)
users, api_keys, settings, saved_filters, link_templates      ← from PoC
plugin_{name}_*                                              ← plugin-owned
```

Hot queries (proven in PoC): "results of test X across devices/properties"
(`test_results.case_id` ⨝ `launch_properties`), launch feed with RSQL filters over properties.

---

## 10. Licensing (verified 2026-10)

Goals: **(a)** SaaS/hosted competitors must contribute back; **(b)** internal/corporate use
completely free, no disclosure burden; **c)** company plugins may stay closed; **(d)** plugin
ecosystem friction near zero.

**Recommendation: AGPL-3.0 core + plugin-API exception + Apache-2.0 plugin SDK & proto contract.**

* AGPL-3.0 network copyleft = the strongest practical "SaaS contributes back" mechanism (§13).
* **Plugin exception** (Grafana precedent): Grafana relicensed core → AGPLv3 in 2021 while
  keeping "plugins, agents, and certain libraries" Apache-licensed; a proprietary plugin market
  exists on an AGPL core (grafana.com/blog/grafana-loki-tempo-relicensing-to-agplv3,
  grafana.com/licensing). We encode it explicitly: linking/using the documented plugin API and
  proto contract does **not** make a plugin a derivative work of the core; the SDK + `.proto`
  files are Apache-2.0. Closed company plugins: explicitly fine.
* Internal use: AGPL's network clause technically triggers source-offer to interacting users —
  inside a company that's the company's own employees/machines; no external obligation. State
  this in the FAQ.
* Housekeeping: CLA + DCO for contributions, trademark policy (name "testorama"; "Allure" is
  qameta's brand — nominative use only, never brand outputs as "Allure X").

Alternatives compared:

| License | SaaS contribution back | Internal use | Closed plugins | Notes |
|---|---|---|---|---|
| **AGPL-3.0 + exception (rec.)** | ✅ strongest | ✅ (FAQ'd) | ✅ explicit | Grafana precedent; dual-license option later |
| FSL-1.1 (Sentry) | ❌ (bans competing SaaS only) | ✅ | ✅ | Converts to Apache/MIT after 2 yrs; friendlier but no give-back |
| BSL 1.1 (HashiCorp) | ⚠️ via paid license | ⚠️ non-production default | ✅ | Wrong default for a dev tool; converts after 4 yrs |
| Elastic License v2 | ❌ (restricts offering as service) | ✅ | ✅ | No give-back, non-OSI |
| SSPL 13 | ✅✅ | ❌ | ✅ | Non-OSI, toxic to adopters |
| Apache-2.0 | ❌ | ✅ | ✅ | v1 default; zero protection — rejected given goals |

Third-party components (verified): allure2, allure3 (incl. plugin-awesome), allure-report-storage,
ReportPortal = Apache-2.0; sorry-cypress, allure-docker-service = MIT. All compatible with an
AGPL core (one-way), ship with NOTICE attributions. The allure-results JSON format is an open
de-facto standard (qameta frames Report as an open standard "with or without TestOps").

---

## 11. Roadmap

* **M0 — core:** Go core (or TS per §3 decision): ingest allure2/3 + junit, storage abstraction
  with raw bytes persisted, SQLite schema, RSQL query API, SSE, agent CLI, `publish` command
  (results + optional report artifact), link-only mode.
* **M1 — case layer & history:** stable cases, aggregates, flaky & duration trends, history.json
  synthesis, dashboards/widgets, users + API keys (+ OIDC opt).
* **M2 — plugins:** manifest + RPC lane (go-plugin/HTTP) + UI lane + SDK (Apache-2.0);
  ship `issue-tracker` + `notifier`.
* **M3 — scale & TestOps-lite:** Postgres/S3 tier, retention, teams/roles, webhooks,
  dynamic report mode + cross-branch history, test plans/milestones, rerun-failed.
