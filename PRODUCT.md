# PRODUCT.md — what Testorama is and is not

One-liner: **self-hosted, Allure-native test results platform** — aggregate every run,
query anything, watch test runs live, embed Allure reports, extend with plugins. One small
binary, SQLite by default, Postgres/S3 when you grow.

## The problem

Teams already generate Allure results from dozens of framework adapters — but the results
die inside per-CI-job static reports. Cross-run questions ("does test X fail on device Y
since branch Z?"), live watching, triage, and issue linking need a *system*, not another
report generator. Allure TestOps solves this commercially (Postgres+RabbitMQ+S3 fleet);
ReportPortal solves it with ~8 JVM services. Self-hosters get nothing in between.

## Who it's for

* **QA lead / self-hoster** — wants TestOps' daily value (test run history, triage queue,
  trends, reports) without operating a platform. Runs one container on a VM.
* **Platform / DevOps engineer** — wants boring ops: static binary, config in git, data in
  S3, DB rebuildable, Prometheus metrics, one Dockerfile.
* **Plugin author / company** — wants to extend (issue trackers, notifiers, custom
  transforms) in any language, without open-sourcing company-specific code.

## Positioning

| | Testorama | Allure TestOps | ReportPortal | allure-docker-service |
|---|---|---|---|---|
| Self-host footprint | 1 binary (~30 MB) | service + PG + RabbitMQ + S3 + Redis | ~8 JVM services | report-in-a-box |
| Queryable per-test history | ✅ | ✅ | ✅ | ❌ |
| Live test runs | ✅ SSE | ✅ | ✅ | ❌ |
| Allure reports | embedded, no build | own UI | own UI | generates (Java) |
| Plugins (closed OK) | ✅ any language | limited | extensions | ❌ |
| License | AGPL + plugin exception | commercial | Apache + paid features | MIT |

Not competing on: manual test-case management (deliberate), AI failure triage (plugins can
add), test selection/ML.

## Core value props

**Command family** (mirrors `allurectl`): `testo run -- <cmd>` — wrapper + live upload,
the primary CI workflow (like `allurectl watch`); `testo upload` — batch one-shot (like
`allurectl upload`); `testo watch` — standalone results-dir watcher. **Platforms**: Linux,
macOS, Windows — single pure-Go static binary (no cgo).

1. **Ingest anything** — the Allure results format (v2/v3 share it — adapters unchanged
   across generations; **allure3-ready today**), plus JUnit; any CI via a ~200-line script
   or the static `testo` watch CLI.
2. **Ask anything** — RSQL filters over every test run dimension (branch/env/device/…),
   group-by, facets, CSV — the PoC-proven query UX.
3. **Watch live** — SSE test run streams with resume; finish detection that tolerates dying
   watchers.
4. **Reports without building** — Allure 3's viewer embedded, fed by synthesized data
   (cross-branch history included); external/pre-generated reports stay first-class links
   or attachments.
5. **Triage that sticks** — fingerprint matching stops re-triage; mutes with reason +
   expiry; defect lifecycle incl. auto-verified.
6. **Own your data** — raw bytes immutable in S3/fs, DB is a rebuildable index, config in
   git. `git + storage = everything`.

## CLI alias

The binary is `testorama`; the documented short alias is `testo` (shell alias or Docker
symlink). Not renaming the binary (brand consistency); the alias is first-class in docs
and the Docker image ships `/usr/local/bin/testo -> testorama`.

## Product principles

* Storage-first: S3/filesystem is truth; every DB row is derivable.
* Core stays small; companies extend via plugins (closed-source friendly, any language).
* Allure format is the standard — embrace, never fork the ecosystem.
* APIs are born versioned (Stripe-style pins); docs are generated, not hand-copied.
* Boring ops: one binary, one config dir, one job registry — cron optional.

## Future (specced, post-1.0)

Terminal dashboard (`testorama dash`): test run tables, drill-down, live SSE in a
terminal — nobody in the space has a TUI; optional SSH serving (`ssh dash@host`).

## Non-goals (v1)

Test runner/orchestration · manual test-case editor · ML triage · server-side report
generation of any kind · multi-tenant SaaS mode (T2 roles exist, hosting is yours).

## Milestones

M0 ingest+query+live+auth ✅ → M1 cases/triage/reports/UI → M2 plugins/JS actions/trackers
→ M3 scale tiers + storage ops. Status: `openspec/changes/README.md`.

## License & brand

AGPL-3.0 core + plugin-API exception + Apache-2.0 SDK (SaaS must contribute core changes;
internal use and closed plugins unburdened). "Allure" is qameta's trademark — we are
"Allure-compatible", never branded Allure. Details: `docs/explanation/specitecture.md` §10.
