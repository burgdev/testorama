# testorama — architecture

Self-hosted, Allure-native test-results platform: aggregation + query + live launches + reports + plugins.
This doc defines the target architecture for v1 and the migration from the Python PoC (`lib/testorama`).

Research date: 2026-10. Sources cited inline; license claims verified against the repositories' LICENSE files.

---

## 1. Landscape (what we must beat / approach)

### Paid reference: Allure TestOps (qameta.io)

Production architecture (docs.qameta.io/server/architecture-and-planning): stateless TestOps service +
**PostgreSQL** (execution data), **RabbitMQ** (async processing), **S3-compatible storage** (artifacts),
**Redis** (sessions). Feature set:

* Launches with live view, close/rerun, history; upload via `allurectl` agent that **watches
  allure-results and uploads per test in real time** (help.qameta.io upload flow; qameta.io/blog/allure-ctl).
* Test cases as stable entities (auto + manual, `Allure ID` / `testCaseId`), smart test cases
  (docs auto-update from runs), project trees, tags/labels/layers/custom fields.
* Test plans, milestones, environments, parameters, retries.
* **Defects**: link failures to issues, triage queues, automation rules (docs.qameta.io deep dive).
* Dashboards/widgets, teams & roles, SSO, retention policies, public API, webhooks,
  integrations (Jira, Jenkins/GitLab/GitHub/CircleCI agents, Slack/MS Teams).

### Open source (what exists today)

| Project | License | What it is | Gap we fill |
|---|---|---|---|
| [Allure Report 3](https://github.com/allure-framework/allure3) | Apache-2.0 (verified) | TS rewrite of the report: plugin system (Awesome UI), `allure watch` real-time local report, JSONL history, npm `allure` CLI | Local single-run report, no server, no cross-run query |
| [Allure Report Storage](https://github.com/allure-framework/allure-report-storage) | Apache-2.0 (verified) | Self-hosted publisher: finished HTML reports + history links; Docker (SQLite+disk) or Worker (D1+R2), optional S3 | Stores reports, not rows; no query API, no dashboards, no live |
| [ReportPortal](https://github.com/reportportal/reportportal) | Apache-2.0 + 2 paid features (verified) | TestOps platform: live log streaming, AI triage, analytics | ~8 JVM services + Postgres + RabbitMQ + MinIO; GBs of RAM — opposite of "small container" |
| [allure-docker-service](https://github.com/fescobar/allure-docker-service) | MIT | allure2-in-a-box: `send-results` → `generate-report`, projects, keep-history | No cross-run query, no test-case layer, no live, no plugins |
| [sorry-cypress](https://github.com/sorry-cypress/sorry-cypress) | MIT | Cypress dashboard alternative (MongoDB); Currents.dev is its SaaS sibling | Cypress-only, no allure |
| Kiwi TCMS / TestLink | FOSS test management | Manual-first TMS | Not automation-native, no allure ingestion |

### Positioning

**testorama = Allure-native, single-container TestOps-lite.**
Ingest any allure-results (or JUnit/CTRF) from any framework → queryable per-test history → live
launch view → on-finish Allure 3 report rendered in-process → plugins (issues, notifications, …).
Better than every OSS aggregation option (query + history + live + auth + retention + S3 + plugins),
~80% of TestOps' daily-use surface without its operational weight.

---

## 2. Stack decision: TypeScript (Node or Bun)

1. **Allure 3 is TypeScript** (github.com/allure-framework/allure3): the generator (`allure` npm
   CLI, Apache-2.0) runs in-process in the same runtime — **no JVM** (allure2 is Java), no shelling
   out, shared model code for parsing/normalizing allure results.
2. One language for server, UI, agent, and **plugins** (plugin authors get one target).
3. Small container: Bun or node:slim image ≈ 100–150 MB, idle RAM well under 100 MB for our workload
   (SQLite + file I/O + SSE). Allure 3 needs only Node.js itself.
4. SQLite first-class: `better-sqlite3` (sync, WAL) or `libsql`; **Drizzle ORM** with one schema that
   also runs on Postgres → the SaaS scale-out path without a rewrite.
5. SSE for live updates (proxy-friendly, trivial with Fastify/Hono); PoC already proved polling
   `/api/v1/changes` works — SSE is the same idea, push instead of poll.

Python (the PoC: Litestar) stays a valid fallback, but then report generation means spawning the
Java allure2 or the npm allure3 CLI as a subprocess — bigger image, two runtimes. TS wins on the
embed axis; porting the PoC's concepts (RSQL engine, schema, link templates) is days, not months.

**Keep from the PoC (assets, not throwaway):** RSQL/FIQL query engine + chip filter UI (a genuine
differentiator — nobody in OSS has it), property discovery + config, link templates & settings
namespaces, `(group, build_order)` idempotent run identity → becomes `(project, launch)`,
CSV + Prometheus `/metrics`, JUnit parser, no-build Vue dashboard (evolve to Vite when needed).

---

## 3. System overview

```text
                CI job / developer machine
   ┌───────────────────────────────────────────────────────┐
   │  tests + any allure adapter  →  allure-results/ dir   │
   │      │ (per-test, as each test finishes)   │ (end)    │
   │      ▼                                     ▼          │
   │  testorama agent                zip/multipart batch    │
   │  (watch dir → POST file)        (final files, retry)   │
   └──────┼────────────────────────────────────┼───────────┘
          ▼                                    ▼
┌───────────────────── testorama (one container) ─────────────────────┐
│  API  (Fastify or Hono)                                            │
│    POST /api/v1/projects/:p/launches/:l/results      (live ingest) │
│    POST /api/v1/projects/:p/uploads  (zip|multipart) (batch ingest)│
│    GET  /api/v1/{launches|results|cases|properties}  RSQL query    │
│    GET  /api/v1/events   (SSE: launch/result streams)              │
│    GET  /r/:launchId/    (served Allure 3 report, immutable)       │
│    /plugins/:name/...    (plugin mounts)                           │
│  Ingest pipeline                                                   │
│    format registry (allure2, allure3, junit, ctrf, …)              │
│    → normalizer → case resolution (testCaseId/historyId)           │
│    → DB writer + storage writer → event bus                        │
│  Report service                                                    │
│    allure3 in-process: raw files from storage + synthesized        │
│    history (from DB aggregates) → static report → storage          │
│  Plugin host (see §7)                                              │
│  Storage abstraction:  fs://data (default)  |  s3://bucket (any)   │
│  DB:  SQLite (default, WAL)  →  Postgres (same Drizzle schema)     │
└────────────────────────────────────────────────────────────────────┘
```

Deployment tiers — same image, env switches:

| Tier | Setup | Resources |
|---|---|---|
| T0 self-host | 1 container: app + SQLite + `data/` volume | ~150 MB image, <100 MB RAM |
| T1 team | compose: app ×1–2 + Postgres + MinIO/S3/R2 | grows with users |
| T2 SaaS | K8s: stateless replicas, managed PG, S3, Redis pub/sub for SSE fanout, render queue | horizontal |

This mirrors exactly what qameta built for TestOps (PG + RabbitMQ + S3 + Redis) and what
allure-report-storage chose as its defaults (SQLite + disk, optional S3) — validated pattern,
minus the mandatory microservices.

---

## 4. Where results live: DB vs storage (the core decision)

**Both — split by mutability, exactly like TestOps and ReportPortal do in production:**

1. **Raw files → object storage (immutable).** Every uploaded byte — `*-result.json`,
   attachments (screenshots, traces, videos), `executor.json`, `environment.properties`,
   JUnit XML, the uploaded zip — stored content-addressed under
   `p/{project}/l/{launchId}/raw/…`. Deduplicated by hash (Playwright traces repeat heavily).
   Retention: TTL per project (e.g. raw 90d, attachments 30d) with refcounted GC; aggregates
   survive forever. Today the PoC's `run_files` table keeps only `(kind, filename, content_hash)`
   and **discards the bytes** — closing that gap is the first migration task (user requirement:
   PoC content definitely goes to storage).
2. **Indexed, queryable rows → DB.** Launches, flattened result rows (status, duration, message,
   storage ref), test-case entities, labels/params, per-case aggregate stats (for flaky detection
   and duration trends), defects/issues, users/keys/settings/plugins.
   **Never** put attachment bytes or rendered reports in SQLite/Postgres — keeps the DB small
   (backup = copy one file), keeps blobs on cheap storage with range requests.
   Steps tree: keep raw JSON in storage; DB stores the flattened result row (+ optionally a
   compressed `steps` column for drill-down without a storage round-trip).
3. **History becomes server-side.** testorama is the source of truth for allure history: it
   synthesizes `history.json` (allure2) / JSONL (allure3) from DB aggregates at render time.
   No more CI-side history juggling; trend data is queryable in SQL, not trapped in report files.

Idempotency (proven in the PoC): upsert keyed by `(launch, filename)` + content hash — re-uploads,
live re-publishes and agent retries are all safe.

---

## 5. Live updates during a run

Adapters never change — they keep writing `allure-results/`. testorama adds three ingestion modes:

1. **Agent (primary, live):** `testorama-agent` (npm bin, also usable as GitHub Action / Jenkins
   step) watches the results dir (chokidar) and POSTs each file the moment it appears, debounced
   and batched (same model as TestOps' `allurectl` — "upload the test results in real time from a
   build job"; qameta's own blog warns against drowning the server with per-file HTTP, hence
   batching). Carries launch context: project, launch id or `(group, build_order)`.
2. **Batch upload (zero-agent):** zip/multipart POST at end of run — the PoC path.
3. **Shared volume (zero-agent, live):** bind-mount the results dir into the container;
   server-side watcher ingests as files appear.

Server side:

* Ingest → event bus → **SSE channels**: `launch.{id}` (counters, new results, status flips),
  `project.{id}` (launch feed). Replaces the PoC's 10s `/api/v1/changes` polling.
* **Live launch view = our own UI** reading the DB (status grid, arrivals in real time, current
  failure list) — this is precisely what TestOps does; the static Allure report is *not* the live
  view. Optional extension later: agent streams stdout for ReportPortal-style live logs.
* Launch finish = `executor.json` arrival, explicit `POST …/finish`, or heartbeat timeout →
  freeze counts, update case aggregates, enqueue report render, fire plugin hooks + webhooks.

---

## 6. Reports without writing a viewer

* On launch finish: pull raw result files from storage (original bytes), synthesize history from
  DB aggregates, run **Allure 3 in-process** (npm `allure` package — TS, Apache-2.0, Node-only),
  write static report to storage, serve immutable at `/r/{launchId}/`.
* The report is an *artifact of a launch*, opened from (or iframed in) testorama's UI. Deep links
  per test keep working (PoC already resolves allure uids via report history files).
* Compatibility extras, cheap because we hold the raw bytes: export `history.json` for teams that
  still run local allure; publish to qameta's Report Storage API if someone wants that view too.
* Optional "live report" for teams that insist on the Allure UI mid-run: re-render a launch's
  report on a timer *only while viewers are watching* (cache + debounce) — secondary to the SSE grid.

---

## 7. Plugin system

Two planes; **mount-first**, as requested.

### Server plugins (per mount, trusted)

npm packages or local dirs, listed in `TESTORAMA_PLUGINS=issue-tracker,flaky-annotator`:

* Register an **encapsulated HTTP sub-app** at `/plugins/{name}/api/…` (Fastify/Hono plugin
  semantics: own routes, own hooks, isolated 404/error namespace).
* **Event hooks**: `result.ingested`, `launch.started/finished`, `case.statusChanged` (regression,
  new failure, flaky), `attachment.stored`, plus cron scheduling.
* **Own tables** `plugin_{name}_*` via a migration hook; **own settings namespace** rendered in
  the admin UI (schema declared, not hand-built forms).
* Installation: volume-mounted dir or npm install at boot — the core image stays slim; plugins
  are opt-in.

### UI plugins (per mount, sandboxed)

Manifest-declared mounts + **iframe + postMessage RPC bridge** (Grafana-apps model): the host
provides an auth-scoped API client, theming, and event subscriptions; the plugin can be any stack.
Mount points: dashboard widget, launch tab, test-case tab, settings page. A server plugin may
ship its UI manifest in the same package → one install adds both.

### Reference plugins (showcase the platform)

* **issue-tracker** (the requested "issue collection and resolving"): failure fingerprint →
  match/search existing issues (GitHub/GitLab/Jira) → suggest or auto-link, bi-directional status
  sync, TestOps-style defect triage queue with state machine (new → known → fixed → verified).
  Builds directly on the PoC's link templates (create-issue URLs) + tracker tokens from settings.
* **notifier**: Slack/MS Teams launch summaries (parity with TestOps notifications).
* **flaky-annotator**: marks unstable cases in PR comments / commit statuses.
* **rerun-failed**: generate a "rerun only these" plan (allure test plans / `--rerunfailed`).

---

## 8. Data model (v1 sketch)

```text
projects
launches          id, project, started_by, status(live|finished|closed), build info,
                  executor json, started/finished, counters, report_ref
launch_properties (launch_id, key, value)            ← environment.properties etc.
test_cases        id, project, stable_key (testCaseId, historyId fallback),
                  full_name, current_status, stats (flaky%, duration p50/p95, last_seen)
test_results      id, launch_id, case_id, uuid, status, message, stage, start/stop,
                  retry_of, storage_ref, steps_json?
test_labels       (result_id, name, value)            ← severity, story, host, …
attachments       hash PK, size, mime, refcount
defects           id, project, fingerprint, title, state, tracker, tracker_key
defect_links      (defect_id, case_id | result_id)
users, api_keys, settings, saved_filters, link_templates   ← carried over from PoC
plugin_{name}_*                                             ← plugin-owned
```

Indexes shaped around the two hot queries the PoC already answers well: "results of test X across
devices/properties" (`test_results.case_id + launch_properties` joins) and "launch feed with
filters" (launch counters + RSQL over properties).

---

## 9. Licensing (verified)

| Component | License | Using it in testorama (AGPL-3.0 repo) |
|---|---|---|
| Allure Report 2 (allure2) | Apache-2.0 — verified (raw LICENSE) | OK; we don't even need it (Allure 3 is TS) |
| Allure Report 3 + Awesome UI | Apache-2.0 — verified (repo) | OK to embed/run in-process; keep NOTICE attributions in the image |
| Allure Report Storage | Apache-2.0 — verified | OK; optional publish target |
| allure-results JSON format | open de-facto standard, documented at allurereport.org | Unrestricted to read/write; qameta explicitly frames Report as an open standard ("with or without Allure TestOps") |
| Adapters (allure-js/python/java/go…) | Apache-2.0 family (spot-check each at adoption) | We only consume their output files anyway |
| ReportPortal | Apache-2.0 (+2 paid features) | OK as reference; do not copy their UI wholesale without attribution discipline |
| sorry-cypress / allure-docker-service | MIT | OK with attribution |

* AGPL-3.0 testorama + Apache-2.0 dependencies: one-way compatible, fine; ship third-party
  LICENSE/NOTICE files in the image and repo.
* **Trademark**: "Allure" is qameta's brand. Keep the product name *testorama*, describe it as
  "Allure-compatible / works with allure-results"; do not brand outputs as "Allure X". Nominative
  use in docs is fine.

---

## 10. Roadmap

* **M0 — core platform (TS port + close the storage gap):** monorepo (`apps/server`, `apps/agent`,
  `packages/core` model+ingest+query, `packages/ui`), storage abstraction (fs + S3), raw bytes
  persisted, SQLite schema above, allure2/3+junit ingest, RSQL query API, SSE, agent CLI,
  on-finish allure3 report render.
* **M1 — test-case layer:** stable cases, history aggregates, flaky & duration trends, synthesized
  history.json, dashboards/widgets, users + API keys (+ optional OIDC).
* **M2 — plugins:** server mounts + UI manifests + settings/migrations; ship `issue-tracker`
  (GitHub/GitLab/Jira) with defect triage; `notifier`.
* **M3 — scale & TestOps-lite:** Postgres/S3 tier, retention policies, teams/roles, webhooks,
  test plans & milestones, rerun-failed plans, manual runs via API (no rich editor).
