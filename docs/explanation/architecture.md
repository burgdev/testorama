# Testorama — architecture (v2.6, working draft)

Self-hosted, Allure-native test-results platform: aggregation + query + live test runs + reports + plugins.
Evolved from v1 after design review, independently **reviewed by Claude Opus** (folded into v2.1),
refined through the Go/plugin/report (v2.2), WASM/DB/grouping/observability (v2.3),
API-versioning (v2.4), issue-tracking / JS-actions / spec-structure (v2.5), and the
defect-data-ownership round (v2.6) — see §0. Spec suite 01–13 drafted under `_work/specs/`
**Working draft — lives in `_work/` until the repo structure is settled.** PoC: `lib/testorama` (Python/Litestar) — concept source,
not a schema/architecture constraint.

Research date: 2026-10. License and product claims verified against the linked sources.

---

## 0. Decision log

| Topic | v1 | v2 | v2.1 (after Opus review) | Why |
|---|---|---|---|---|
| Report generation | allure3 embedded in-process (TS) | decoupled: CI step / sidecar / dynamic | **decoupled only**; "dynamic mode" cut to history-synthesis (§2.3) | Renderer decoupling frees the backend language; reverse-engineering Awesome's internal widget layout is a permanent tax |
| Report integration | generate per test run | 3 modes | **2 modes + sanctioned input** (§2): link-only, artifact (+ server-side history.json synthesis); differentiators live in our SPA; in-report extensions only via upstream plugin | Cosmetic gain vs silent breakage on every Awesome upgrade |
| Backend language | TypeScript | Go recommended | **Go confirmed** (TS close second — see §3 for when TS wins) | Static binary + low idle RAM; decoupled renderer removed TS's structural edge |
| Plugins | in-process TS + iframe UI | polyglot: go-plugin headline + HTTP fallback | **HTTP/JSON (OpenAPI) contract is the commitment**; plugins are self-registered sidecars (own container/process); gRPC = optional typed variant; WASM = later compute-hook lane; in-process = first-party-only in Go (§8) | A server shouldn't fork/exec-supervise plugins (go-plugin is a CLI pattern); registration fits K8s/compose reality |
| License | AGPL as-is | AGPL + exception + Apache SDK | **same, claims corrected** (§10): AGPL deters rehosting & forces source-offer to users but does NOT route contributions to us — that's dual-licensing behind a real CLA grant; exception is belt-and-suspenders | Honest about what AGPL buys |
| Config / data | DB-backed | config-as-code, DB rebuildable | **same + determinism rules** (§5.4, §6): pin normalizer version, rebuild by raw timestamps, test run-lifecycle state is non-derivable (snapshot it), reports = derived cache | "Rebuildable" was silently false across versions otherwise |
| Storage GC | refcount column | refcount + TTL | **mark-and-sweep with grace period**, delete-time = max retention over referrers; no mutable refcount as truth (§5.3) | DB↔S3 has no atomicity; a wrong refcount deletes live blobs |
| Live | polling | agent + batch + volume watch, SSE | defaults reordered (§7): **batch publish = default, shared-volume watcher = preferred live mode, npm agent = distributed CI**; SSE multiplexed single stream + Last-Event-ID; `executor.json` demoted as finish signal | Zero-install first; inotify hazards; some executors write it at start |
| Auth / triage | M1 opt / M3 | M1 opt / M2 plugin | **pulled forward & made core**: minimal auth gate in M0; OIDC/SAML + project RBAC + triage queue + flaky-mute in M1 (§12) | Auth is a day-0 deployment gate for corporate self-hosters; triage is the daily driver, not a plugin |
| Plugin capabilities | v2.1: sidecars framed as pull-ish | v2.2: sidecar contract = **push events + synchronous pipeline transforms + render hooks** (§8.1) | "pull-only" was the wrong frame; mutation needs an explicit sync contract, and events are host→plugin webhooks |
| Report dynamic mode | v2.1: cut | v2.2: **restored as opt-in vendored-shell mode** (§2.4): pin & vendor one Awesome build, golden fetch-contract tests, brand via renderer options, artifact fallback | results JSON is the standard; freezing the UI build makes its internal data contract stable — with owned upgrade discipline |
| UI plugins | iframe only | two lanes: **iframe mounts + web components via import map** (§8.5) | Grafana/Strapi-style panel extensions need more than iframes |
| Plugin lanes | v2.2: all four at once | v2.3: **phased** (§8.7): v1 = sidecar HTTP + UI iframe; WASM transforms + JS Actions next; gRPC variant + import-map UI later | too many simultaneous surfaces; one contract, staged implementations |
| Database | implicit | v2.3: **SQLite + Postgres, both from day one** — portable SQL, sqlc, goose (§3.1); no ORM lock-in | Postgres + object storage is the industry-canonical answer for this data |
| Language | Go recommended | v2.3: **Go confirmed**, Rust comparison documented (§3.2); one binary = server + agent + publish (§3.3) | workload is I/O-bound; iteration speed and contributor pool win |
| Grouping model | implicit | v2.3: **projects + test runs + auto-created test cases; branch/env/platform = test run properties** (§9.1) | flexibility via the PoC's property system — no hardcoded dimensions |
| DB access (ADR) | implicit | **No ORM**: hand-written portable SQL (both dialects); **sqlc for static queries** (adopted from add-auth-config onward); **internal parameterized-fragment emitter for dynamic RSQL** (no external builder — squirrel is Unsupported, the whole builder ecosystem is in maintenance mode); both-dialect parity tests are the guardrail. Flip condition: relation-heavy compile-time-known query domain (→ ent) | dominant query is a user grammar (RSQL→SQL), dialect diffs must be explicit+tested, hot path is batch upserts, rebuild determinism needs fewest layers |
| Reports (2026-10-31) | artifact render + dynamic mode | **No report building**: vendored Allure 3 Awesome embedded in the web UI, backend synthesizes the fetched data files (incl. cross-branch history); allure2 via link-only; CI gets a tiny watch+upload script instead of the agent binary by default | results JSON spec is stable; embedding beats generating; pin + golden fetch-contract per re-vendor |
| Observability | PoC `/metrics` | v2.3: Prometheus **product** metrics + OTel SDK for the app itself; **no** OTel-test-transport in v1 (§11) | two planes: cheap, standard, no NIH |
| API versioning | none planned | v2.4: **Stripe-style pinned date versions** (§4.1): `/api/v1` stable + per-API-key pinned `Testorama-Version` + header override, request upgraders / response shapers, golden fixtures | nearly free if built in from M0; expensive to retrofit once agents/CI-steps/plugins depend on whatever endpoints return |
| Scripting | implicit | v2.5: **JS Actions lane (Zitadel-style)** — admin-authored scripts on the same hooks, executed in-process by an embedded JS engine with hard guards (§8.4) | instantly-editable company glue without building a plugin; Zitadel proved the pattern in Go (V1), and its V2 externalization validates our sidecar lane |
| Issue tracking | v2.2: tracker = plugin | v2.5: **core defect/triage model + generic tracker-adapter contract (§8.9)**; GitHub/GitLab as maintained bundled plugins; prefill-link tier needs no plugin at all | trackers differ only in URL shapes + auth — one adapter contract covers them; core stays tracker-free |
| Defect data | open question | v2.6: **local projection, tracker authority** — defect entity/links/scopes local; the issue itself stays in the tracker. Webhook-first/poll-open-only sync; fingerprint + marker + search matching; N:M case links **and** scoped (category) defects (§8.9.1–2) | list/analytics must not fan out to tracker APIs; "known at run time" must survive tracker deletions; `verified` can only come from test runs, never from a tracker |
| Docs | single architecture.md | v2.5: **spec suite** of numbered capability specs building on this overview; OpenSpec changes per feature once implementing (§0.1) | full architecture before implementing; each spec reviewable in one sitting |

### 0.1 From architecture to spec suite (documentation plan)

This doc stays the **map** (concepts, decisions, rationale). Before implementing, each capability
gets its own spec — small enough to review in one sitting, building on each other in dependency
order (numbering mirrors the sections here):

```text
00 architecture      this doc — concepts, decision log, ADRs
01 core-concepts     projects, test runs, cases, properties, defect model
02 ingest            formats, idempotency, transforms, agents/watchers
03 storage           layout, GC, retention, rebuild
04 query             RSQL, endpoints, CSV, paging
05 live              SSE, finish detection, watcher hazards
06 reports           modes, history synthesis, vendored shell, renderer hooks
07 plugins           contract, lanes, phasing, SDK, UI mounts, JS Actions
08 auth-tenancy      keys, RBAC, SSO (schema now, full UI later)
09 config-ops        config-as-code, env, rebuild, snapshots, deployment tiers
10 api-versioning    pins, shapers, golden fixtures
11 observability     /metrics, OTel
12 integrations      tracker adapters, notifiers (per-tracker specs later)
13 documentation     Zensical site, Diátaxis, guides-first, generated API/plugin reference
```

Each spec contains: scope, data model, API + events, config, failure modes, security notes,
open questions. Contested decisions get an ADR entry in 00. When implementation starts,
features go through **OpenSpec changes** (proposal → design → tasks, layered as deltas on these
specs) so the suite stays the living source of truth. Draft index: `_work/specs/INDEX.md`.

---

## 1. Landscape (what we must beat / approach)

### Paid reference: Allure TestOps (qameta.io)

Production architecture (docs.qameta.io/server/architecture-and-planning): stateless service +
**PostgreSQL** (execution data), **RabbitMQ** (async), **S3-compatible storage** (artifacts),
**Redis** (sessions). Features: live test runs (agent `allurectl` watches allure-results, uploads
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
per-test history → live test runs → reports (link-only or artifact) → polyglot plugins.
Better than every OSS aggregation option; ~80% of TestOps' daily-use surface at ~1% ops cost.
Deliberately not matching (state as such, no FOMO): manual test case editing/smart cases,
test run-vs-test run diff, milestone/release dashboards (M3+ at best).

---

## 2. Report integration (never write a viewer)

Two supported modes, one sanctioned input, one opt-in dynamic mode. Per project:
`report.mode: link | artifact | dynamic`.

### 2.1 Link-only (PoC mode, keep forever)

Test run carries `report_url` to wherever CI already published (Jenkins, file server, Report
Storage). Testorama indexes results for query/history, links out for viewing.

### 2.2 Artifact mode (decoupled render)

A report is an artifact of a test run, produced by:
* **CI build step** — the job runs the renderer (`allure` CLI) and uploads both results and the
  generated report dir (`testorama upload`). The core needs no Node, no Java — ever.
* **Renderer sidecar** (optional small Node image, enabled per project) for server-side
  rendering of every testrun.
* Backend serves stored reports immutable at `/r/{testrunId}/` with deep links per test.

### 2.3 The sanctioned input: server-side history synthesis (kept)

We own cross-run history: before/at render time Testorama **synthesizes `history.json` (allure2)
/ JSONL (allure3)** from DB aggregates — single-branch, cross-branch, or merged-shard — and feeds
it to the renderer as an *input*. This is a documented input contract (low risk) and delivers the
"history is ours" differentiator inside genuine Allure reports.

**v2.1 cut this; v2.2 restores it in a hardened form (see §2.4):** the inputs *are* standardized
(allure results JSON + history), and the Awesome UI build is only a consumer of data files — so
**pinning/vendoring one shell build makes its internal contract stable**. Cross-branch trends,
merged test runs, live grid, triage still live in **our SPA**; the report remains a per-test run view.

### 2.4 Opt-in: vendored-shell dynamic mode

Serve the Awesome shell **prebuilt once** (vendored, version-pinned) and synthesize the data
files it fetches (`widgets/…/tree.json`, test-case files, attachments; `singleFile` inlines them)
from storage/DB — a live, query-backed report ("prebuilt Allure, live data"), including data only
our backend can inject (cross-branch history, merged shards).

Guardrails that answer the "unversioned internal contract" objection (why v2.1 cut it):

* **Freeze = version**: vendor the exact build (semver-pinned, shipped with Testorama); it
  changes only when Testorama upgrades it, on our schedule.
* **Golden contract test**: on each re-vendor, run the vendored build headless against a fixture,
  record every network fetch (file list + shapes) and assert the synthesizer covers it. The
  recorded fetch set *is* the contract — versioned together with the build.
* **Escape hatches**: per-test run fallback to artifact mode if synthesis misses; externally built
  reports (any Allure version) remain first-class via link/artifact mode.
* **Upgrade discipline**: re-vendor deliberately for fixes; if a v4 ecosystem lands, old test runs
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

### 3.1 Database strategy

**SQLite and Postgres both, from day one** — same schema, same migrations, env switch
(`TESTORAMA_DB=sqlite://data/t.sqlite3 | postgres://…`).

* **No ORM lock-in:** hand-written portable SQL; **sqlc** for static queries (compile-time
  checked, adopted from add-auth-config onward); the RSQL→SQL compiler emits its own
  parameterized fragments (no external query builder — squirrel is Unsupported). Migrations
  with **goose**; schema kept as portable SQL (no PG-only types on the core path).
* **Engines: SQLite + Postgres are the supported pair** (parity-tested). MySQL: deliberately
  not a v1 promise — different upsert syntax (ON DUPLICATE KEY), no partial indexes, no
  RETURNING, InnoDB lock semantics — each dialect is a permanent parity-test lane; the
  portable-SQL discipline keeps the door open if demand appears.
* **Drivers:** `modernc.org/sqlite` (pure Go, CGO-free → keeps the static cross-compiled binary);
  `pgx/v5` via its stdlib adapter for Postgres. MySQL technically possible via the same
  `database/sql` layer — not a v1 promise.
* **SQLite discipline (from Opus review):** single serialized writer, WAL, `busy_timeout`,
  `max-open-conns=1` for writes, checkpoint tuning — CI-matrix bursts are the worst case.

**What this data lives on elsewhere:** Allure TestOps = PostgreSQL + S3; ReportPortal =
PostgreSQL; Allure Report Storage = SQLite / Cloudflare D1; sorry-cypress = MongoDB.
I.e. Postgres + object storage is the canonical answer; SQLite covers the self-host default.
Time-series/columnar stores (TimescaleDB, ClickHouse) are not needed — rollup/aggregates tables
cover the trend queries at any realistic self-host scale.

### 3.2 Go vs Rust

| | Go | Rust |
|---|---|---|
| Dev iteration | **fast** (compile in seconds) | slower (compile times, borrow-checker) |
| Contributor / hiring pool for an OSS project | **large, mainstream** | smaller, specialized |
| HTTP/S3/SQLite/SSE ecosystem | **mature stdlib + libs** (net/http, aws-sdk-go-v3, modernc sqlite) | excellent but heavier (axum, sqlx, tonic, rusqlite+cgo or bundled) |
| Binary / footprint | ~20–40 MB static, tiny idle RAM | ~10–25 MB static, comparable RAM |
| Performance ceiling | plenty (workload is I/O-bound) | higher — GC-free — but the advantage is unrealized here |
| Concurrency | **goroutines/channels** — trivial for SSE fanout, watchers | async/threads — capable, more ceremony |
| Error handling / verbosity | some `if err != nil` noise | richer types, more boilerplate elsewhere |
| Plugin host (WASM/gRPC) | wazero (pure Go), grpc-go — embeds in the static binary | wasmtime (cgo/native), tonic — equally capable |

**Verdict: Go** (also your preference). Nothing in Testorama is CPU-bound enough to pay Rust's
iteration tax; Rust's wins (size ceiling, no GC) don't matter for an I/O-bound daemon at this
scale. Revisit only if a hot path emerges (e.g. massive in-process fingerprinting — which the
WASM lane would handle anyway).

### 3.3 One binary, many entrypoints (the standalone-app bonus)

Same Go codebase builds: `testorama serve` (the server), `testorama watch` (**standalone live
push** for CI agents — watch a results dir and stream per-file, single ~15 MB static binary,
`GOOS/GOARCH` cross-compiled, no node/python runtime needed on the CI box), `testorama upload`
(batch upload + optional report render wrapper), `testorama admin job run gc` (retention ladder
purge + blob sweep), `testorama config export`. One artifact family, zero shared-runtime
assumptions. (The `testorama rebuild` S3 → fresh-DB command is planned — see
[Storage and rebuild](storage-and-rebuild.md).)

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
│ API: ingest (test runs/results/attachments) · RSQL query · SSE /events        │
│      auth (admin login, project-scoped API keys) · admin · /r/{test run}       │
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

### 4.1 API versioning (Stripe-style) — yes, this works in Go

**What Stripe does** (docs.stripe.com/api/versioning): a stable URL major; **date-named versions**;
since 2024 a cadence of **monthly non-breaking releases + biannual majors with breaking changes**;
each account has a **pinned default version** (dashboard), overridable **per request** via the
`Stripe-Version` header or CLI flag — that's how you *preview/test* an upgrade before switching
the pin; **webhook endpoints get their own pinned version at creation**; typed SDKs ship pinned
to the version current at their release.

**The pattern is architecture, not a language feature** — Go needs no framework for it:

* **Version resolution middleware** (first in the chain): effective version = `Testorama-Version`
  header > **API-key pin** > project default > latest stable. Pins live on `api_keys` — already
  project-scoped in the schema (§9), the natural carrier (our "accounts" are projects/keys).
  An `apiversion` package holds the registry of dated versions + changelog metadata; unknown
  header value → 400.
* **One routing tree, versioned edges**: handlers speak a **canonical model**; at the boundary sit
  per-version **request upgraders** (old payload → canonical) and **response shapers**
  (canonical → versioned view). Genuinely forking semantics get a small, tested
  `if v.Before(x)` gate — kept few on purpose. Go's explicit types make the translator layer
  pleasant (struct → struct, no reflection magic needed).
* **Golden fixtures per live version**: CI replays a fixed scenario suite against every supported
  version; a diff must be either zero or come with a new dated version. **The fixtures are the
  contract** — this discipline is what makes the model real.
* **Cadence** (adapted, calmer than Stripe): additive changes (new fields/endpoints) anytime —
  never a bump; behavior/shape changes cut a dated version; removals only after a 12-month
  deprecation window, signalled via response headers (`Testorama-Version-Deprecated`) + a
  changelog page per version.
* **Events/webhooks/plugins**: webhook registrations carry their own pinned version (Stripe's
  model); the plugin contract keeps its separate versioning (§8). Our `agent`/CLI pins the
  version it was released with — same rule as stripe-go.
* **Data interplay**: versions shape *representation & semantics*, never stored data — safe
  because raw + aggregates persist; if an old semantic needs a value we no longer compute, keep
  computing both variants through the transition (cheap here).

Why day one: with a canonical model + shapers from the first endpoint, the whole mechanism is a
few hundred lines; retrofitting after CI steps, agents and plugins have hardcoded expectations is
the expensive path.

---

## 5. Data: DB vs storage — the core decision

**Split by mutability; S3 is the source of truth, DB is a rebuildable index.**

1. **Raw files → object storage, immutable, content-addressed**
   (`p/{project}/l/{testrunId}/raw/…`): every `*-result.json`, attachment, `executor.json`,
   `environment.properties`, JUnit XML, uploaded zips. Dedup by hash; retention per project.
   ⚠️ The PoC discards bytes today (`run_files` keeps only hashes) — closing this is task #1.
   **Rendered reports are derived cache, not source** — stored and served, but excluded from
   "git + S3 = everything" (re-producible by re-rendering).
2. **DB = queryable index only**: test runs, flattened result rows, test-case entities,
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
     and not written into raw (test run `status` finished/closed via explicit-finish or
     heartbeat-timeout, triage decisions, mutes, defect links & scopes) → nightly **state
     snapshots** to S3
     (`s3://…/state/{date}/…`), which double as the backup story.
   * **Aggregates drift:** incremental flaky%/p95 vs full recompute diverges (late results,
     retries, GC) → periodic reconcile job + golden test asserting
     `rebuild == steady-state incremental`.
5. **History is ours**: synthesize `history.json`/JSONL from aggregates (§2.3).
6. **Idempotency** (proven in PoC): upsert keyed `(test run, filename)` + content hash — safe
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
| **Event hooks** (`result.ingested`, `testrun.started/finished`, `case.statusChanged`, `attachment.stored`, cron) | host → plugin **webhook push**, async, at-least-once + retries + DLQ | reactions: notify, tracker sync, annotations |
| **Pipeline transforms** (`transform_results(batch) → batch`, `transform_testrun`) | host → plugin, **synchronous, inline in ingest**, batched, per-plugin timeout + fail-open/closed policy declared in the manifest | **mutate every uploaded JSON** before normalization: scrub secrets, add labels, rewrite names, enrich |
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

### 8.3 WASM lane — explained

**What it is:** plugins compiled to a WebAssembly module (`.wasm` file) and executed **inside
the Testorama process** by an embedded runtime — in Go that's **wazero** (pure-Go WASM runtime,
no cgo, still one static binary) or **Extism**, a thin framework on top of wazero that adds
plugin manifests, host functions, and language PDKs.

**How it works concretely:**

1. Plugin author writes a normal program in **Go, Rust, TS/JS, Python, C#, Java, Ruby, PHP, Zig…**
   (Extism PDKs exist for all of these), exports a function per hook — e.g.
   `transform_results(json_string) -> json_string` — and compiles to `scrubber.wasm`.
2. Testorama registers the module (config: path/URL + content hash + declared hooks). On each
   ingest batch the host **instantiates** (pooled — instantiation is the only real cost, ~µs-ms),
   writes the JSON payload into the module's memory, calls the export, reads the result back.
3. **Sandbox by construction:** the module gets CPU + a memory cap, and *nothing else*. No file
   system, no network, no DB — unless the host explicitly grants a host function (v1: none).
   A buggy or malicious transform can waste CPU at worst.

**Why this lane is ideal for per-JSON transforms (the "change something on every upload" case):**

* **Speed:** no HTTP hop, no process — near-native execution, safe to call per batch (or per file).
* **Determinism & rebuildability:** the module is **content-hashed** — the transform chain record
  (§5.4) pins `wasm@sha256…`, so replaying a rebuild years later reproduces the exact transform.
  This is strictly *better* than a sidecar for rebuild semantics.
* **Trust-free distribution:** no ports, no secrets, no supervisor — the safest thing a stranger
  can hand you.

**Limits (why integrations stay in §8.1):** no network I/O (WASI networking immature — a tracker
  sync can't live here), harder debugging, instantiation pooling to design once, and plugin
  authors must target a PDK. So: WASM = compute hooks (scrub, fingerprint, classify, redact,
  format); sidecars = anything that talks to the world.

### 8.4 JS Actions — scripting lane (Zitadel-style)

Small **admin-authored JavaScript functions** attached to the same hooks (events, transforms,
even render prep), executed **in-process by the Go server** — no plugin project, no compile,
editable in the settings UI. Zitadel calls this Actions + Flows/Triggers (their V1 ran JS
embedded in the Go runtime with a function timeout; their V2 moved execution to external HTTP
targets — which is exactly our sidecar lane: both models coexist here, same hooks).

* **Engine:** embedded interpreter. Options, both CGO-free (static binary preserved):
  **goja** (pure Go, ES5.1 + most ES6+; k6 runs it in production at scale) or **QuickJS
  compiled to WASM on wazero** (`fastschema/qjs`, `wazero-quickjs`: full ES2023, async/await,
  WASM-sandboxed). Start with goja (simplest, proven for exactly this use case); quickjs-wasm
  is the upgrade if we need modern JS or want the sandbox unified with the WASM lane.
* **Guards (the part that makes it safe):** per-execution **timeout** (Zitadel's model — the
  runtime interrupts), script size + result size caps, **no I/O by default** (no network, no
  files; a host-function allowlist — e.g. `ctx.fetch` against admin-approved hosts — is a later,
  opt-in grant), execution budget per test run, admin-only authoring, full audit log + OTel span
  per action run.
* **Context API (`ctx`), versioned like everything (§4.1):** read-only `ctx.test run`,
  `ctx.result`, `ctx.props`, `ctx.labels`, `ctx.defect`; return value = effect (mutated JSON for
  transform hooks, `{mute: true, days: 14}` for `case.statusChanged`, etc.). No secrets in ctx.
* **Conditions for free:** actions attach with an optional **RSQL condition** (same engine as
  saved filters) — "only if `props.env==prod;test.status==failed`" — no JS needed for common gating.
* **Storage & determinism:** actions live in the config dir (`actions/*.js` + YAML frontmatter:
  name, hook, condition, enabled) — config-as-code (§6), exported/imported like everything;
  content-hashed into the transform chain record so rebuilds replay the exact script version.
  UI editor writes the same files (via settings API).
* **Positioning:** JS Actions = the **low-ceremony middle** between link templates (no logic)
  and plugins (full programs). Same hook dispatcher as all other lanes — the engine is an
  implementation detail, a script can graduate to WASM or a sidecar unchanged semantically.

### 8.5 UI lane — two lanes, any stack, with precedent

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

Mounts: dashboard widget, test run tab, test-case tab, admin/settings page. Host provides a scoped
API client, theming tokens, and the event bus (§7).

### 8.6 Contract contents

Versioned hooks across the three classes of §8.1 (`result.ingested`, `testrun.started/finished`,
`case.statusChanged`, `attachment.stored`, `transform_results`, render hooks, cron). Capabilities:
plugin state (S3-namespaced or plugin tables), settings schema (rendered in admin UI), UI
manifests (both lanes), link-template/defect providers. **Plugin SDK + OpenAPI spec published
under Apache-2.0** (§10).

### 8.7 Phasing — not all lanes at once

Yes, four lanes is too much surface for v1. **One contract, staged implementations** — the hook
names/payloads are identical across lanes, so a later lane is additive, never a rewrite:

| Phase | Ships |
|---|---|
| **v1** | Sidecar HTTP/JSON (events + transforms + render hooks) + UI **iframe** lane |
| v1.x | **JS Actions** (scripting lane, §8.4) + **WASM transforms** (same `transform_results` semantics, sandboxed, deterministic replay) |
| v2 | gRPC variant of the sidecar contract; UI **import-map web components**; host-function grants |
| ever | In-process lane stays **first-party-only** (core + trusted contributors) |

### 8.8 Reference plugins

* **issue-tracker**: failure fingerprint → search/match GitHub/GitLab/Jira issues →
  suggest/auto-link, bi-directional sync. (Built *on top of* the core defect/triage workflow —
  which is core product, §12 — the tracker link is the plugin part.)
* **notifier** (Slack/Teams), **flaky-annotator** (PR comments), **rerun-failed** (plans).

### 8.9 Case study: tracker adapters (issue tracking)

**Core owns the domain; plugins own the trackers.**

* **Core (no plugin, no token):** defects (fingerprint, category, state machine new → known →
  fixed → verified), defect↔case/result links, triage queue, mute/quarantine — and the
  **prefill-link tier**: link templates with `test`/`defect`-scope placeholders open the
  tracker's "new issue" URL with title/description prefilled (`…/issues/new?title=…&body=…`).
  Works for GitHub, GitLab, Jira, YouTrack alike; human submits; zero secrets, zero API.
* **Tracker-adapter plugins (API tier):** a specialization of the plugin contract with four
  capabilities — `search`, `create`, `read`, `updateState` — plus a settings schema: base URL,
  **token (server-side settings only, never exposed to templates/JS contexts)**, project
  mapping (Testorama project → tracker project), **title/body templates** (same template
  engine as link templates), state mapping, policies (auto-create vs suggest-only).

**Generic flow (any tracker):** failure → fingerprint match → existing defect? attach result +
stop re-triage : triage suggestion → (policy) `create` via API → store `tracker_key` →
poll/webhook → state mapping → defect state machine → `case.statusChanged` (auto-unmute on
"fixed", …).

#### 8.9.1 Data ownership & sync — local projection, tracker authoritative

* **The tracker stays authoritative for the issue** (title, description, discussion, lifecycle).
  **Testorama's DB is authoritative for everything around it**: the defect entity (fingerprint,
  category, triage state), links to cases/results/scopes, occurrence history, analytics.
* **Why a local projection, not fetch-per-request:**
  * a test run view with 40 failures must not fan out 40 tracker API calls (latency + rate limits);
  * trackers sit behind VPNs / go down — triage must not;
  * **history independence**: "was this failure known *at run time*" must survive the issue
    being closed, renamed or deleted in the tracker (TestOps' defect module exists precisely
    because "a single issue causes multiple failures over several runs" — centralized storage
    aggregates them; ReportPortal likewise keeps local issue categories);
  * MTTA/MTTR/reopen analytics need local timestamps the tracker doesn't give.
* **Sync = webhook-first, poll-fallback** (both already in the adapter contract): tracker
  webhook → adapter → host `defect.update`; else cron `read` **open defects only** (a defect
  that closes gets one final read, then stops polling). Store `tracker_state` +
  `tracker_synced_at`; UI marks stale when unreachable. On-demand `read` only for the triage
  detail view / manual-link resolution — never for list rendering or analytics.
* **Matching (the "pattern") — three idempotent mechanisms, in order:**
  1. **Fingerprint** (case key + normalized failure signature) → local defect — no tracker round-trip.
  2. **Marker round-trip**: issues created by templates embed `testorama-defect:<fingerprint>`
     (plus a deterministic label/prefix) — sync extracts the marker and links; survives renames
     and cross-posts; also catches issues a human created by hand from a prefill link if they
     kept the marker (template puts it in the description).
  3. **Adapter `search(pattern)`** for semi-automatic linking (open issues with label
     `testorama` + test name in title) → suggestions in triage UI, human confirms.
  Plus manual: paste an issue URL → adapter parses (project, iid) → link.
* **The state machine is local and extends the tracker's**: tracker state maps *into* it
  (opened→known, closed→fixed), but `verified` is Testorama's own — the next green run of a
  linked case confirms it and auto-unmutes. No tracker can answer that.

#### 8.9.2 Linking granularity — multiple tests, categories, scopes

* **N:M case links are the default**: one defect → many cases (shared root cause: a library bug
  failing 12 tests), one case → many defects over time. Materialized in `defect_case_links`;
  per-occurrence audit in `defect_result_links` (which run, branch, device).
* **Scoped ("category-based") defects — yes**: a defect may carry **scopes** in addition to (or
  instead of) explicit case links: `label=feature:checkout`, an **RSQL query** over test run
  properties (`props.env==staging;platform==Im910`), or whole project. On ingest, a failure
  that doesn't fingerprint-match is checked against open defects' scopes (label/query match +
  optional signature filter) → **suggest** by default, auto-attach only per explicit policy.
  Scope matching reuses the RSQL engine — no new DSL. Deliberate guardrail: scopes attach
  *evidence*; they never silently mute — muting is a policy decision, visible in the UI.
* **Display & mutes:** results linked to an open defect render as *known failure* (not a new
  failure); while a defect is open, affected cases can be flagged/muted per policy; `fixed` →
  unmute; next green run of the case → `verified`.

**`tracker-gitlab` sketch (the design generalizes to most trackers):**

```text
settings: gitlab_url, token (api scope), project_map, issue templates,
          labels, state_map (opened→known, closed→fixed)
on result.ingested(failed): fingerprint → host defect lookup
  hit:  link result to defect (optional comment, policy)
  miss: triage suggestion → on create: POST /api/v4/projects/{id}/issues
        {title, description, labels} → tracker_key = issue iid
cron 5m: GET /issues/{iid} → state_map → host API defect update (plugin→host call)
          (tracker webhook → same path where available)
```

GitHub is the same contract with different URL shapes; Jira/YouTrack/Azure Boards differ only in
auth + field names — **one adapter contract, N small plugins**. GitHub + GitLab ship as
**maintained bundled plugins** (installed by default in the compose bundle, still separate
artifacts — the core binary stays tracker-free, keeping "core simple").

---

## 9. Data model (v1 sketch)

```text
projects
test runs          id, project, status(live|finished|closed), finish_reason, build info,
                  executor json, started/finished, counters, report_ref, report_mode
testrun_properties (testrun_id, key, value)            ← environment.properties etc.
test_cases        id, project, stable_key (testCaseId, historyId fallback),
                  full_name, current_status, stats (flaky%, duration p50/p95, last_seen),
                  muted (reason, expiry)
test_results      id, testrun_id, case_id, uuid, status, message, stage, start/stop,
                  retry_of, storage_ref, steps_json?, normalizer_version
test_labels       (result_id, name, value)
attachments       hash PK, size, mime, first_seen, last_seen
defects           id, project, fingerprint, category, state(new|known|fixed|verified|invalid),
                  title, tracker, tracker_key, tracker_state, tracker_synced_at,
                  first_seen, last_seen, occurrences
defect_case_links   (defect_id, case_id)      N:M — one root cause, many failing tests
defect_result_links (defect_id, result_id)    occurrence audit trail (run/branch/device)
defect_scopes       (defect_id, kind=label|query|project, value)   category-based auto-attach
triage            result/defect assignments, categories (product|test|env|known)
users, api_keys (project-scoped), settings, saved_filters, link_templates   ← from PoC
plugin_{name}_*                                                            ← plugin-owned
```

Hot queries (proven in PoC): "results of test X across devices/properties"
(`test_results.case_id` ⨝ `testrun_properties`), test run feed with RSQL filters.

### 9.1 How tests and test runs are created and grouped (flexible by design)

**Creation is automatic, structure is metadata:**

* **Project** = top namespace (repo/product/whatever). Created explicitly (config or UI) or
  auto-created on first ingest (opt-in).
* **Test run** = one test-run occurrence (PoC `run` generalized). Idempotent identity:
  `(project, external_ref)` — `external_ref` defaults to CI job + build order (the PoC's
  `(group, build_order)`, proven), overridable (pipeline-id, matrix shard id + parent).
* **Test case** = auto-created on first sight of a result, keyed by **stable key**:
  `ALLURE_ID`/`testCaseId` label (allure3) → fallback `historyId` → fallback hash(fullName).
  Renames keep the entity stable when adapters send IDs (documented guidance: set IDs in tests).

**Grouping — two orthogonal axes, both metadata-driven (no hardcoded dimensions):**

* **Test runs group by *test run properties*** (key-values): branch, env, platform, device, os,
  PR, stage, runner… discovered from `environment.properties`, `executor.json`, CI env, agent
  flags — the PoC's property system as-is. Filter/group/trend = RSQL over properties; admins
  curate names/enabled/metric promotion (`property_config`). "Branch" is just a property — with
  one special-case: a per-project **baseline branches** list for trend comparisons. Cross-branch
  history in reports (§2.4) is then simply a property query.
* **Test cases group by *labels***: suite/feature/story/epic/severity/custom — indexed
  (`test_labels`), rendered as dynamic trees (TestOps "project trees" are exactly this: metadata
  navigation, not folders).

Test plans / milestones (later): **collections referencing** cases and test runs — layered on
top, not structural. Manual test runs (later): API-created test runs with results POSTed by a
runner — same model.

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
* Housekeeping: CLA with relicensing grant + DCO, trademark policy (name "Testorama";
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

## 11. Metrics & observability

Two planes — don't conflate them:

**Product plane (numbers *about tests*, for users' Grafana):** Prometheus exposition at
`/metrics` (kept from the PoC): ingest counters, upload outcomes, per-project/per-status run
gauges, per-case rollups — **cardinality controlled** by the PoC's promoted-property mechanism
(`property_config.metric`). Grafana owns time-series panels + alerting; Testorama owns drill-down.
CSV/JSON export on query endpoints stays for ad-hoc spreadsheets.

**Self plane (numbers *about Testorama*, for operators):** **OpenTelemetry SDK embedded in the Go
server** — traces + metrics + logs via OTLP, cheap and standard: spans for the ingest pipeline,
render jobs, and (important once sidecars exist) every **plugin hook call** with
plugin/hook/duration/outcome attributes. The Prometheus endpoint doubles as scrape target for
self-metrics. Enabled by config; near-zero cost when unused.

**Not in v1: OpenTelemetry as a *test-result transport*.** There are no OTel semantic
conventions for test results — a Datadog-CI-Visibility-style mapping would be a product of its
own. If ever wanted, it's an **exporter plugin**: the event hooks (§8.1) already carry exactly
the events an exporter needs.

## 12. Roadmap

Users/teams/RBAC: schema keys and API scoping are designed in from the start (§9) — the full
UI/SSO ships only after the first usable version.

* **M0 — core + day-0 deployability:** Go core: ingest the **Allure results format (shared
  v2/v3) + JUnit** (CTRF → later), storage abstraction with **raw bytes persisted (task #1)**, SQLite schema + serialized
  writer, RSQL query API (keep if cheap to port; else fixed filters first), SSE multiplexed
  stream, **shared-volume watcher (live)**, batch `publish` CLI, **minimal auth gate** (admin
  login + project-scoped ingest API keys + project scoping stub), **thin own UI** (live grid +
  query results from the PoC's Vue), link-only + artifact report modes, disk-cap/manual-delete,
  **Stripe-style versioned API layer from day one (§4.1)**.
* **M1 — case layer + daily workflows:** stable cases, aggregates + reconcile, flaky stats and
  **mute/quarantine with reason+expiry**, **core triage queue + defect matching**
  (categorize failures, recurring-failure auto-match), history.json synthesis, dashboards,
  OIDC/SAML + project RBAC, `testorama-agent` (distributed CI), CTRF formats.
* **M2 — plugins & actions:** versioned HTTP/JSON contract (events + transforms + render hooks) +
  registration + SDK (Apache-2.0) + UI lanes (iframe + import map) + **JS Actions scripting
  lane**; ship bundled `tracker-gitlab`, `tracker-github` + `notifier`.
* **M3 — scale & TestOps-lite:** Postgres/S3 tier, retention + mark-and-sweep GC, teams/roles,
  webhooks, renderer sidecar, **vendored-shell dynamic report mode (§2.4)**, test
  plans/milestones, rerun-failed, manual runs via API.
