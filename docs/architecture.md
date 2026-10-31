# testorama — architecture (v2.2)

Self-hosted, Allure-native test-results platform: aggregation + query + live launches + reports + plugins.
Evolved from v1 after design review, independently **reviewed by Claude Opus** (folded into v2.1),
then refined in the Go/plugin/report discussion (v2.2 — see §0). PoC: `lib/testorama` (Python/Litestar) — concept source,
not a schema/architecture constraint.

Research date: 2026-10. License and product claims verified against the linked sources.

---

## 0. Decision log

| Topic | v1 | v2 | v2.1 (after Opus review) | Why |
|---|---|---|---|---|
| Report generation | allure3 embedded in-process (TS) | decoupled: CI step / sidecar / dynamic | **decoupled only**; "dynamic mode" cut to history-synthesis (§2.3) | Renderer decoupling frees the backend language; reverse-engineering Awesome's internal widget layout is a permanent tax |
| Report integration | generate per launch | 3 modes | **2 modes + sanctioned input** (§2): link-only, artifact (+ server-side history.json synthesis); differentiators live in our SPA; in-report extensions only via upstream plugin | Cosmetic gain vs silent breakage on every Awesome upgrade |
| Backend language | TypeScript | Go recommended | **Go confirmed** (TS close second — see §3 for when TS wins) | Static binary + low idle RAM; decoupled renderer removed TS's structural edge |
| Plugins | in-process TS + iframe UI | polyglot: go-plugin headline + HTTP fallback | **HTTP/JSON (OpenAPI) contract is the commitment**; plugins are self-registered sidecars (own container/process); gRPC = optional typed variant; WASM = later compute-hook lane; in-process = first-party-only in Go (§8) | A server shouldn't fork/exec-supervise plugins (go-plugin is a CLI pattern); registration fits K8s/compose reality |
| License | AGPL as-is | AGPL + exception + Apache SDK | **same, claims corrected** (§10): AGPL deters rehosting & forces source-offer to users but does NOT route contributions to us — that's dual-licensing behind a real CLA grant; exception is belt-and-suspenders | Honest about what AGPL buys |
| Config / data | DB-backed | config-as-code, DB rebuildable | **same + determinism rules** (§5.4, §6): pin normalizer version, rebuild by raw timestamps, launch-lifecycle state is non-derivable (snapshot it), reports = derived cache | "Rebuildable" was silently false across versions otherwise |
| Storage GC | refcount column | refcount + TTL | **mark-and-sweep with grace period**, delete-time = max retention over referrers; no mutable refcount as truth (§5.3) | DB↔S3 has no atomicity; a wrong refcount deletes live blobs |
| Live | polling | agent + batch + volume watch, SSE | defaults reordered (§7): **batch publish = default, shared-volume watcher = preferred live mode, npm agent = distributed CI**; SSE multiplexed single stream + Last-Event-ID; `executor.json` demoted as finish signal | Zero-install first; inotify hazards; some executors write it at start |
| Auth / triage | M1 opt / M3 | M1 opt / M2 plugin | **pulled forward & made core**: minimal auth gate in M0; OIDC/SAML + project RBAC + triage queue + flaky-mute in M1 (§11) | Auth is a day-0 deployment gate for corporate self-hosters; triage is the daily driver, not a plugin |
| Plugin capabilities | v2.1: sidecars framed as pull-ish | v2.2: sidecar contract = **push events + synchronous pipeline transforms + render hooks** (§8.1) | "pull-only" was the wrong frame; mutation needs an explicit sync contract, and events are host→plugin webhooks |
| Report dynamic mode | v2.1: cut | v2.2: **restored as opt-in vendored-shell mode** (§2.4): pin & vendor one Awesome build, golden fetch-contract tests, brand via renderer options, artifact fallback | results JSON is the standard; freezing the UI build makes its internal data contract stable — with owned upgrade discipline |
| UI plugins | iframe only | two lanes: **iframe mounts + web components via import map** (§8.4) | Grafana/Strapi-style panel extensions need more than iframes |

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
| [ReportPortal](https://github.com/reportportal/reportportal) | Apache-2.0 + 2 paid features | Live log streaming, AI triage/auto-analysis, analytics | ~8 JVM services + PG + RabbitMQ + MinIO; GBs RAM |
| [allure-docker-service](https://github.com/fescobar/allure-docker-service) | MIT | allure2-in-a-box, keep-history | No cross-run query, no cases, no live, no plugins |
| [sorry-cypress](https://github.com/sorry-cypress/sorry-cypress) | MIT | Cypress dashboard (MongoDB) | Cypress-only |
| Kiwi TCMS / TestLink | FOSS TMS | Manual-first test management | Not automation-native |

**Positioning:** Allure-native, single-container TestOps-lite — ingest anything → queryable
per-test history → live launches → reports (link-only or artifact) → polyglot plugins.
Better than every OSS aggregation option; ~80% of TestOps' daily-use surface at ~1% ops cost.
Deliberately not matching (state as such, no FOMO): manual test case editing/smart cases,
launch-vs-launch diff, milestone/release dashboards (M3+ at best).

---

## 2. Report integration (never write a viewer)

Two supported modes, one sanctioned input, one opt-in dynamic mode. Per project:
`report.mode: link | artifact | dynamic`.

### 2.1 Link-only (PoC mode, keep forever)

Launch carries `report_url` to wherever CI already published (Jenkins, file server, Report
Storage). testorama indexes results for query/history, links out for viewing.

### 2.2 Artifact mode (decoupled render)

A report is an artifact of a launch, produced by:
* **CI build step** — the job runs the renderer (`allure` CLI) and uploads both results and the
  generated report dir (`testorama publish`). The core needs no Node, no Java — ever.
* **Renderer sidecar** (optional small Node image, enabled per project) for server-side
  rendering of every launch.
* Backend serves stored reports immutable at `/r/{launchId}/` with deep links per test.

### 2.3 The sanctioned input: server-side history synthesis (kept)

We own cross-run history: before/at render time testorama **synthesizes `history.json` (allure2)
/ JSONL (allure3)** from DB aggregates — single-branch, cross-branch, or merged-shard — and feeds
it to the renderer as an *input*. This is a documented input contract (low risk) and delivers the
"history is ours" differentiator inside genuine Allure reports.

**v2.1 cut this; v2.2 restores it in a hardened form (see §2.4):** the inputs *are* standardized
(allure results JSON + history), and the Awesome UI build is only a consumer of data files — so
**pinning/vendoring one shell build makes its internal contract stable**. Cross-branch trends,
merged launches, live grid, triage still live in **our SPA**; the report remains a per-launch view.

### 2.4 Opt-in: vendored-shell dynamic mode

Serve the Awesome shell **prebuilt once** (vendored, version-pinned) and synthesize the data
files it fetches (`widgets/…/tree.json`, test-case files, attachments; `singleFile` inlines them)
from storage/DB — a live, query-backed report ("prebuilt Allure, live data"), including data only
our backend can inject (cross-branch history, merged shards).

Guardrails that answer the "unversioned internal contract" objection (why v2.1 cut it):

* **Freeze = version**: vendor the exact build (semver-pinned, shipped with testorama); it
  changes only when testorama upgrades it, on our schedule.
* **Golden contract test**: on each re-vendor, run the vendored build headless against a fixture,
  record every network fetch (file list + shapes) and assert the synthesizer covers it. The
  recorded fetch set *is* the contract — versioned together with the build.
* **Escape hatches**: per-launch fallback to artifact mode if synthesis misses; externally built
  reports (any Allure version) remain first-class via link/artifact mode.
* **Upgrade discipline**: re-vendor deliberately for fixes; if a v4 ecosystem lands, old launches
  keep rendering with the vendored v3 shell (data compatibility is frozen per shell).

Residual risk (accepted by opting in): you own a de facto fork — upstream fixes arrive only when
you re-vendor; the shell is browser JS rendering our data (low server risk, non-zero).

**Branding & extension:** branding needs no fork — Awesome renderer options already include
`logo`, `theme` (light/dark/auto), `reportName`, `reportLanguage` — set per project at render /
synthesis time. Extra tabs inside the vendored shell = a small **owned patch set** on top of the
vendored build (e.g. an iframe slot for plugin-provided tabs), maintained like a vendor branch.
The no-fork alternative stays: an upstream `@allurereport/plugin-awesome` extension.

---

## 3. Stack & language

With rendering decoupled, the core backend is: HTTP API + SSE, ingestion/parsing, SQLite/Postgres,
S3, background jobs, plugin host. Any of Go/TS/Python/Rust can do this.

| Criterion | Go | TypeScript (Node/Bun) | Python | Rust |
|---|---|---|---|---|
| Image / footprint | **~20–40 MB static binary**, no runtime; <50 MB RAM idle | ~100–180 MB image | ~80–150 MB | smallest/fastest, slowest to build |
| Third-party plugins | out-of-process only (HTTP/gRPC sidecars) | out-of-process **+ trivial in-process JS** (biggest author pool) | out-of-process + pluggy in-process | out-of-process + tonic |
| Dev speed for a small team | high (stdlib covers HTTP/S3/SQLite) | highest full-stack | high, weakest runtime | lower |
| Allure synergy | none needed (§2) | can embed allure3 in-process | reuse PoC code | none |

**Recommendation: Go core.**
* Single CGO-free static binary (`modernc.org/sqlite`) → smallest self-hostable artifact,
  cross-compilation trivial, lowest idle resources.
* All plugins out-of-process via the HTTP contract (§8) — crash isolation, any language, closed
  source-friendly. In-process lane is **first-party-only** (compiled in; Go runtime `.so` plugins
  are linux-only, version-locked, can't unload — not a plugin distribution mechanism).
* SQLite discipline for CI-matrix bursts: single serialized writer (WAL, `busy_timeout`,
  `max-open-conns=1`, checkpoint tuning) in front of it.
* Mature: SSE, multipart, S3 SDKs, fsnotify+polling fallback.

**Choose TypeScript instead if** you expect most plugins to be written by web teams in JS
(in-process JS is the lowest-friction plugin lane of all) or want the renderer embedded. The
plugin contract (§8) is identical either way — **the contract, not the language, is the
commitment.** Python: PoC stays as ingest reference. Rust: only if you want the project in Rust.

**UI:** own SPA (Vue or React — start from the PoC's no-build Vue) served by the backend + iframe
plugin mounts. Live grid + query results are UI deliverables, not just APIs.

### Image size / speed — honest weighting

Idle RAM + operational simplicity > image MBs (30 vs 150 MB changes nobody's life; 512 MB vs
32 MB RSS on a CI box changes some). Go wins both; don't let it veto ecosystem fit — the real
fork is the plugin lane (in-process JS vs polyglot RPC), and §8 keeps both open.

---

## 4. System overview

```text
              CI job / dev machine
  ┌────────────────────────────────────────────────────────┐
  │ tests + any allure adapter → allure-results/           │
  │   │ batch publish at end (default, zero-install)       │
  │   │ shared volume watch (live, single-node CI)         │
  │   │ agent (live, distributed CI: GH Actions, runners)  │
  │   │ optional: render report (`allure` CLI) in-job      │
  └───┼──────────────────────────────┼─────────────────────┘
      ▼                              ▼ results (+ optional report artifact)
┌─────────────────── testorama core (Go, one static binary) ───────────────────┐
│ API: ingest (launches/results/attachments) · RSQL query · SSE /events        │
│      auth (admin login, project-scoped API keys) · admin · /r/{launch}       │
│      /plugins/{name}/... mounts                                              │
│ Ingest: format registry (allure2, junit; allure3/ctrf later) → normalizer →  │
│         case resolution (testCaseId/historyId) → DB + storage writers        │
│ Core workflows: triage queue + defect matching, flaky mute/quarantine,       │
│         per-case stats → history.json synthesis                              │
│ Plugin host: HTTP/JSON contract, self-registered sidecars (+gRPC variant)    │
│ Storage: fs://data (default) | s3:// (any provider)  — source of truth       │
│ DB: SQLite (default) | Postgres — rebuildable index (§5, §6)                 │
└──────────────────────────────────────────────────────────────────────────────┘
        optional renderer sidecar (Node + npm `allure`) — per deployment
```

Deployment tiers — same binary, env switches:

| Tier | Setup | Resources |
|---|---|---|
| T0 self-host | 1 binary/container + SQLite + `data/` volume | ~30 MB image, <50 MB RAM |
| T1 team | compose: core + Postgres + MinIO/S3/R2 (+ renderer sidecar) | grows with users |
| T2 SaaS | K8s: stateless replicas, managed PG, S3, Redis pub/sub SSE fanout, render queue | horizontal |

(Mirrors TestOps' PG+RabbitMQ+S3+Redis shape — validated pattern, minus mandatory microservices.)

---

## 5. Data: DB vs storage — the core decision

**Split by mutability; S3 is the source of truth, DB is a rebuildable index.**

1. **Raw files → object storage, immutable, content-addressed**
   (`p/{project}/l/{launchId}/raw/…`): every `*-result.json`, attachment, `executor.json`,
   `environment.properties`, JUnit XML, uploaded zips. Dedup by hash; retention per project.
   ⚠️ The PoC discards bytes today (`run_files` keeps only hashes) — closing this is task #1.
   **Rendered reports are derived cache, not source** — stored and served, but excluded from
   "git + S3 = everything" (re-producible by re-rendering).
2. **DB = queryable index only**: launches, flattened result rows, test-case entities,
   labels/params, aggregate stats, triage/defects, users, keys. **Never blobs.**
3. **GC = mark-and-sweep with grace period** (no mutable refcount column as truth — DB↔S3 has no
   atomicity): derive the referenced-hash set from the index, diff against stored objects, never
   delete objects younger than T or newly referenced within T; per-object delete time =
   **max retention over all referrers**. Add a crude disk-cap + manual-delete before full
   retention lands, so a pilot box can't silently fill.
4. **Rebuild semantics (be explicit or "rebuildable" is false):**
   * Rebuild = re-ingest raw **sorted by a timestamp inside the raw bytes** (not S3 listing
     order), with **current** normalizer logic; case keys/aggregates may legitimately shift after
     a normalizer upgrade — pin the normalizer version per raw record and document that history
     can move on rebuild-after-upgrade.
   * **Non-derivable state is broader than defects/saved-views:** anything set by an API action
     and not written into raw (launch `status` finished/closed via explicit-finish or
     heartbeat-timeout, triage decisions, mutes) → nightly **state snapshots** to S3
     (`s3://…/state/{date}/…`), which double as the backup story.
   * **Aggregates drift:** incremental flaky%/p95 vs full recompute diverges (late results,
     retries, GC) → periodic reconcile job + golden test asserting
     `rebuild == steady-state incremental`.
5. **History is ours**: synthesize `history.json`/JSONL from aggregates (§2.3).
6. **Idempotency** (proven in PoC): upsert keyed `(launch, filename)` + content hash — safe
   re-uploads, live re-publishes, retries; tolerates out-of-order arrival.

---

## 6. Config-as-code and rebuildability

* **Sources & precedence:** defaults < `config/` dir (YAML, in git: `testorama.yaml`,
  `projects/*.yaml`, `retention.yaml`, `link-templates.yaml`, `property-config.yaml`, …) < env
  (`TESTORAMA_*`) < DB runtime overrides (marked as such in the admin UI).
* Config dir watched (hot-reload, fsnotify **with polling fallback**), validated on load;
  bad file = keep last-good + alert.
* **Export:** `testorama config export > config/testorama.yaml` writes the effective config in
  the same git-friendly schema (PoC's YAML/JSON export-import format carries over).
* **Rebuildability contract:** `testorama rebuild --storage s3://bucket` re-ingests raw into a
  fresh DB per §5.4 semantics. **git (config) + S3 (raw + state snapshots) = everything**;
  the DB is a cache.

---

## 7. Live updates during a run

Adapters never change — they keep writing `allure-results/`. Ingestion modes (defaults reordered):

1. **Batch publish (default, zero-install):** zip/multipart POST at end of run + optional
   in-job report render (PoC path, formalized).
2. **Shared-volume watcher (preferred live mode for single-node CI):** bind-mount the results
   dir; server-side watcher ingests as files appear — agent-less *and* live.
3. **Agent (live for distributed CI — GH Actions, cloud runners):** `testorama-agent`
   (npm bin / GH Action / Jenkins step) watches the dir (chokidar), POSTs per file,
   debounced+batched — allurectl's model.

Watcher hazards (documented, handled): inotify is unreliable on NFS/bind/Docker-Desktop mounts →
**polling fallback**; half-written `*-result.json` / attachment-not-yet-there → debounce + settle
delay + out-of-order tolerance via idempotent upsert.

**Finish detection:** explicit `POST …/finish` (primary) or heartbeat timeout. `executor.json`
arrival is *not* a reliable finish signal (some executors write it at start, some never).

**Fanout:** one multiplexed SSE stream per session (all subscribed topics — avoids the HTTP/1.1
6-connections-per-origin limit; or serve HTTP/2), with `Last-Event-ID` resume. The live view is
**our own UI** (status grid streaming, current failure list) — same as TestOps; the Allure report
is not the live view. Optional later: agent streams stdout for live logs (ReportPortal-style).

---

## 8. Plugin system (polyglot, closed plugins allowed)

**The commitment is the HTTP/JSON (OpenAPI) contract, versioned** — any language, any process
model, survives backend rewrites.

**The commitment is the versioned HTTP/JSON (OpenAPI) contract** — any language, any process
model, survives backend rewrites. And it is **not pull-only**: the host pushes to plugins,
and plugins can mutate data and reports synchronously.

### 8.1 Out-of-process lane — registered services (default for company plugins)

A plugin registers a manifest (name, capabilities, hook URLs, auth, versions). Three hook classes:

| Hook class | Direction & timing | Use |
|---|---|---|
| **Event hooks** (`result.ingested`, `launch.started/finished`, `case.statusChanged`, `attachment.stored`, cron) | host → plugin **webhook push**, async, at-least-once + retries + DLQ | reactions: notify, tracker sync, annotations |
| **Pipeline transforms** (`transform_results(batch) → batch`, `transform_launch`) | host → plugin, **synchronous, inline in ingest**, batched, per-plugin timeout + fail-open/closed policy declared in the manifest | **mutate every uploaded JSON** before normalization: scrub secrets, add labels, rewrite names, enrich |
| **Render hooks** (`allure3_renderer_plugins` registration, `postprocess_report(manifest)`) | at render time (renderer sidecar / CI step) | **add content to the generated report**: install company allure3 npm plugins (private registry), post-process the report dir before storage |

Synchronous external calls in a hot path are a solved pattern (Kong external plugin server,
Envoy/OPA sidecars): localhost HTTP is ~ms per batch; a down transform-plugin either passes
through (fail-open) or queues/rejects (fail-closed) per its declared policy.

**Transforms vs rebuildability (§5):** original raw bytes are always stored **unmodified**; the
transform chain (plugin id + version + config hash) is recorded with each result; the transformed
data is stored alongside raw (`derived/`) or replayed at rebuild — `rebuild` stays deterministic.

Optional **gRPC variant** of the same contract for typed/performant cases. Crash isolation and
closed-source friendliness by construction.

### 8.2 In-process lane (first-party fast path)

Compiled/loaded into the core at boot: direct DB access, sub-app mounts
(`/plugins/{name}/api/…`), full-speed hooks. First-party and trusted-contributor code only
(Go: compiled in; TS if chosen: dynamic import — the one ecosystem where third-party
in-process is realistic). Not a plugin *distribution* mechanism.

### 8.3 WASM lane (compute transforms)

Extism-style WASM modules are the sweet spot for **per-JSON transforms** (scrub, fingerprint,
classify, redact): in-process speed, real sandbox, no HTTP hop, language-flexible — the fast lane
for the "change something on every uploaded JSON" case without trust or latency. WASI networking
is immature, so integrations (trackers, chats) stay in §8.1.

### 8.4 UI lane — two lanes, any stack, with precedent

| System | Backend plugins | UI plugins | Isolation |
|---|---|---|---|
| Jenkins | in-process Java (.hpi), `ExtensionPoint` discovery | same jar: Stapler/Jelly views + fragments into fixed UI slots | none (in-process) |
| WordPress | in-process PHP hooks (actions/filters) | same plugin, server-rendered + admin JS | none |
| Grafana | out-of-process gRPC, signed | npm frontend package, **runtime module loading (SystemJS / import map)**, `plugin.json` manifest (app/panel/datasource) | weak (same-origin), signing = trust |
| Directus / Strapi | in-process JS extensions / npm | hybrid package: admin bundle injected at runtime/build (Strapi "injection zones") | weak |
| Backstage | separate packages, composed at build | compiled into the frontend monorepo | none (trusted repo) |

**Recommendation — manifest + two lanes:**
* **iframe + postMessage** for full pages/tabs (Grafana-app-like): strongest isolation, any
  stack, theming via CSS tokens; best for company plugins.
* **Web components via import map** for panel/widget extensions (Grafana/Strapi-style): native
  UX, themed, runs same-origin — opt-in per plugin like Grafana's unsigned-plugins flag.

Mounts: dashboard widget, launch tab, test-case tab, admin/settings page. Host provides a scoped
API client, theming tokens, and the event bus (§7).

### 8.5 Contract contents

Versioned hooks across the three classes of §8.1 (`result.ingested`, `launch.started/finished`,
`case.statusChanged`, `attachment.stored`, `transform_results`, render hooks, cron). Capabilities:
plugin state (S3-namespaced or plugin tables), settings schema (rendered in admin UI), UI
manifests (both lanes), link-template/defect providers. **Plugin SDK + OpenAPI spec published
under Apache-2.0** (§10).

### 8.6 Reference plugins

* **issue-tracker**: failure fingerprint → search/match GitHub/GitLab/Jira issues →
  suggest/auto-link, bi-directional sync. (Built *on top of* the core defect/triage workflow —
  which is core product, §11 — the tracker link is the plugin part.)
* **notifier** (Slack/Teams), **flaky-annotator** (PR comments), **rerun-failed** (plans).

---

## 9. Data model (v1 sketch)

```text
projects
launches          id, project, status(live|finished|closed), finish_reason, build info,
                  executor json, started/finished, counters, report_ref, report_mode
launch_properties (launch_id, key, value)            ← environment.properties etc.
test_cases        id, project, stable_key (testCaseId, historyId fallback),
                  full_name, current_status, stats (flaky%, duration p50/p95, last_seen),
                  muted (reason, expiry)
test_results      id, launch_id, case_id, uuid, status, message, stage, start/stop,
                  retry_of, storage_ref, steps_json?, normalizer_version
test_labels       (result_id, name, value)
attachments       hash PK, size, mime, first_seen, last_seen
defects           id, project, fingerprint, title, state, category, tracker, tracker_key
defect_links      (defect_id, case_id | result_id)
triage            result/defect assignments, categories (product|test|env|known)
users, api_keys (project-scoped), settings, saved_filters, link_templates   ← from PoC
plugin_{name}_*                                                            ← plugin-owned
```

Hot queries (proven in PoC): "results of test X across devices/properties"
(`test_results.case_id` ⨝ `launch_properties`), launch feed with RSQL filters.

---

## 10. Licensing (verified 2026-10)

Goals: **(a)** SaaS/hosted competitors must contribute back; **(b)** internal/corporate use
free; **(c)** closed company plugins; **(d)** near-zero plugin ecosystem friction.

**Recommendation: AGPL-3.0 core + plugin-API exception + Apache-2.0 SDK/contract.**

What each piece actually buys (stated honestly):
* **AGPL-3.0 deters AWS-style rehosting and forces a SaaS to offer its modified source to its
  own users** — that is its real value. It does *not* force anyone to contribute upstream; a
  competitor can comply via a public fork. The mechanism that routes value to the project is
  **dual-licensing**, which requires a **real CLA grant (relicensing rights) — a DCO sign-off
  alone is not enough.** Plan: AGPL public + commercial dual-license later.
* **Plugin exception + Apache-2.0 SDK:** with out-of-process plugins (separate process, defined
  protocol) the derivative-work claim against closed plugins is already weak — the exception is
  belt-and-suspenders, and load-bearing only if third-party in-process plugins are ever allowed.
  Keep it explicit (Grafana precedent: core → AGPLv3 in 2021, "plugins, agents, and certain
  libraries" stayed Apache; a proprietary plugin market exists on an AGPL core —
  grafana.com/blog/grafana-loki-tempo-relicensing-to-agplv3).
* Internal use: AGPL's network clause reaches a company's own employees/machines — no external
  obligation; state in FAQ. Self-hosted AGPL *applications* carry far less procurement friction
  than AGPL libraries.
* Housekeeping: CLA with relicensing grant + DCO, trademark policy (name "testorama";
  "Allure" is qameta's brand — nominative use only).

Alternatives: FSL-1.1 (bans competing SaaS, converts to Apache/MIT in 2 yrs, **but no
give-back and non-OSI** — costs exactly the community goodwill a plugin ecosystem feeds on);
BSL/Elastic v2 (restrict production/SaaS use — wrong default for a dev tool); SSPL (toxic);
Apache-2.0 (zero protection).

Third-party components (verified): allure2, allure3 (incl. plugin-awesome),
allure-report-storage, ReportPortal = Apache-2.0; sorry-cypress, allure-docker-service = MIT.
All compatible with an AGPL core (one-way), ship with NOTICE attributions. The allure-results
JSON format is an open de-facto standard (qameta frames Report as an open standard "with or
without TestOps").

---

## 11. Roadmap

Users/teams/RBAC: schema keys and API scoping are designed in from the start (§9) — the full
UI/SSO ships only after the first usable version.

* **M0 — core + day-0 deployability:** Go core: ingest **allure2 + JUnit only** (allure3/CTRF →
  M1), storage abstraction with **raw bytes persisted (task #1)**, SQLite schema + serialized
  writer, RSQL query API (keep if cheap to port; else fixed filters first), SSE multiplexed
  stream, **shared-volume watcher (live)**, batch `publish` CLI, **minimal auth gate** (admin
  login + project-scoped ingest API keys + project scoping stub), **thin own UI** (live grid +
  query results from the PoC's Vue), link-only + artifact report modes, disk-cap/manual-delete.
* **M1 — case layer + daily workflows:** stable cases, aggregates + reconcile, flaky stats and
  **mute/quarantine with reason+expiry**, **core triage queue + defect matching**
  (categorize failures, recurring-failure auto-match), history.json synthesis, dashboards,
  OIDC/SAML + project RBAC, `testorama-agent` (distributed CI), allure3/CTRF formats.
* **M2 — plugins:** versioned HTTP/JSON contract (events + transforms + render hooks) +
  registration + SDK (Apache-2.0) + UI lanes (iframe + import map) + gRPC variant; ship
  `issue-tracker` + `notifier`.
* **M3 — scale & TestOps-lite:** Postgres/S3 tier, retention + mark-and-sweep GC, teams/roles,
  webhooks, renderer sidecar, **vendored-shell dynamic report mode (§2.4)**, test
  plans/milestones, rerun-failed, manual runs via API.
