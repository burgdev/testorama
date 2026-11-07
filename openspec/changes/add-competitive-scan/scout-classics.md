# Scout report: the classic open-source TCMs (Kiwi TCMS, TestLink, Squash TM) vs Testorama

Read-only competitive scan. Sources: vendor sites/docs/repos (kiwitcms.org + readthedocs + GitHub, testlink.org + GitHub DDL, squashtm.com + tm-en.doc.squashtest.com v15), fetched 2026-02. Testorama side grounded in local `PRODUCT.md` and `internal/db/migrations/` (tables listed below are the live schema, not plans).

Testorama today (for comparison): orgs/spaces/projects, `testruns` (identity = project + external_ref, lifecycle, derived verdict, gate outcome, counts), `testrun_properties` (kv w/ provenance), `test_results` + `test_labels`/`label_kinds`, `test_cases` (inferred) + `case_aggregates` + `case_status_history`, `defects`/`defect_occurrences`/`defect_scopes` (fingerprints), `mutes`, `triage`/`triage_suggestions`, `trackers`/`tracker_issues`, `requirements`/`requirement_links`/`requirement_sources` (extraction + manual), `dashboards`, `saved_filters`, `gate_policies`, `schedules`, `metric_rows`/`metric_run_summaries`/`metric_history`, `attachments`/`blobs`, `audit_log`, api keys, plugins, RSQL query API, SSE live runs, AGPL-3.0 + plugin exception.

---

## 1. KIWI TCMS (kiwitcms.org)

Django app shipped as a container. Vendor: Open Technologies Bulgaria Ltd. Current ~v17.

### License / business model

- Community container (`pub.kiwitcms.eu/kiwitcms/kiwi`): **GPL-2.0** (legal page: codebase is "mostly GPLv2+ and AGPLv3+"; features matrix pins free + `kiwitcms/version` at GPL-2.0).
- `kiwitcms/version` subscription: same GPL code, but **private registry access to version-tagged builds** (upgrade pinning) + aarch64 — the paid "stable versions" tier.
- **Kiwi TCMS Enterprise** (AGPL-3.0+ distribution): per-instance flat subscription; adds LDAP/OAuth login, **multi-tenancy (unlimited namespaces)**, full Django admin access, RHEL-based image guarantee, metrics/error-logging, Let's Encrypt, SES, extra storage backends, less-common bug-tracker integrations. All add-ons remain open source.
- Also sells Self-Support, Private Tenant (SaaS), Managed Hosting. Everything is a flat recurring rate.

### Features (results/report lens)

- **Model**: TestPlan (product, doc text, tags, cloning, history, review workflow) → TestRun per **build × environment** (manager, default tester, CC list, planned start/stop, tags, notes) → TestExecution (1:1 to a TestCase in that run).
- **Results**: execution statuses incl. IDLE/PASSED/FAILED/WAIVED/BLOCKED/ERROR; assignee + tested_by; start/stop + durations; comments; user-defined hyperlinks (LinkReference) per execution; bugs filed/attached per execution; attachments; per-run and per-execution **properties** (kv); test-case **parameters** with **combinatorial matrix generation** into executions.
- **Reporting**: "Telemetry" is a plugin surface (`kiwitcms.telemetry.plugins` entry point, installable as Django apps). Built-ins: *Testing Breakdown, Execution Dashboard, Status Matrix, Execution Trends, Test Case Health* (from `tcms/telemetry/views.py`). Personal dashboard of assigned runs/plans with progress. Docs themselves warn the generic reporting views "query the entire database and are very inefficient".
- **Traceability**: plan→case→execution→bug only. **No requirements module at all** — its only classic-TCM gap, and the reason Kiwi pairs with external req tools.
- **Integrations**: bug trackers built-in: Azure Boards, Bitbucket, Bugzilla, GitHub (+ GitHub App), GitLab, Jira, Mantis, OpenProject, Redmine, Trac + internal tracker; 1-click bug report, automatic bug update, show bug details. Automation plugins: JUnit5, junit.xml, TestNG, PHPUnit, py.test, Robot Framework, TAP, Django. Auth: password (+ disable), Kerberos in community; LDAP/OAuth/multi-tenant enterprise.
- **API**: XML-RPC + JSON-RPC (django-modern-rpc), Python client (`tcms-api`), personal API tokens; v17 added machine-readable API docs and an **MCP server** for agents.

### Data model highlights (schema-level, hard to retrofit)

- `tcms_testplans/testruns/testexecutions/testcases` with **`case_text_version` on every execution** (pins which case revision was executed) and `build` FK on both run and execution.
- **Weighted status table**: `TestExecutionStatus(name, weight, icon, color)` — progress/failure percentages are computed from weights; statuses are data, not enums.
- `Environment` + `EnvironmentProperty` (run-scoped), `Property` rows on runs and executions, case `parameters` + `property_matrix()` fan-out.
- **History on everything**: `KiwiHistoricalRecords()` (django-simple-history) on plans, cases, runs, executions, products, priorities → shadow `historical_*` tables = audit trail baked into schema.
- Attachments via generic FK (`django-attachments`); comments via django-comments; `TestRunCC` notification list per run; `Bug` rows tie (execution, case, tracker) with tracker-type registry (`Kiwi TCMS bug system` model).

### AI

None in-product (no clustering/triage AI; third-party comparisons confirm "not documented"). Strategy = **agent-facing plumbing**: machine-readable API docs (v17), official MCP server, community MCP servers exist. Blog interviews position Kiwi as the system-of-record context that AI coding/testing assistants read.

---

## 2. TestLink (testlink.org)

PHP web app, MySQL/MariaDB/Postgres. Community project, ~1.6k GitHub stars, initial release 2003.

### License / business model

- **GPL-2.0**, fully free, no paid edition or vendor. Community support only (the "business model" is none — relevant to us only as a data point: classic TCM as a pure commons project).

### Status

Stable **1.9.20 "Raijin"** (re-rolled 2025-12-08); 1.9.x is declared the last family; 2025 revival work ("with the help of AI") ported the codebase to PHP 8.x. Aging but alive.

### Features

- **Organization**: Test Project → Test Suites → Test Cases (steps, preconditions, importance); Test Plans → **Builds** (with `commit_id`, `tag`, `branch`, `release_date`!) → executions; **Platforms** dimension; keywords; test-case **versioning**; per-plan **milestones** with priority-bucket targets; **risk/importance/urgency** priority model; tester **assignments** (per plan/build/platform, deadlines); step-level execution results incl. a `wip` table for in-progress step executions; manual vs automated `execution_type`.
- **Results/reports**: built-in report pages (results per build/plan/platform, test report matrix, coverage reports, charts); execution history per case-version.
- **Traceability (strongest of the three)**: requirement spec trees; requirement **versions + revisions** (two layers); **version-pinned coverage links** with author/review workflow; typed **requirement↔requirement relations**; external **requirement manager sync** (`reqmgrsystems` binding per project); requirement watchers; code-tracker links (`testcase_script_links`: repo/branch/commit per case version).
- **Custom fields**: typed/validated fields bound per project, with distinct design-time, **execution-time**, plan-design and build contexts.
- **Integrations**: issue trackers (Jira, Bugzilla, Mantis, Redmine, GitHub, GitLab, YouTrack, …) bound per project; **XML-RPC API** with per-plan `api_key` (automation reports results into plans); REST surface referenced in current docs.
- **Inventory** table for devices under test (rare feature).

### Data model (read straight from `install/sql/mysql/testlink_create_tables.sql`)

- `nodes_hierarchy` + `node_types`: **one polymorphic tree** for projects, suites, cases, case-versions, plans, req specs, requirements, req versions — versions are child nodes.
- Versioning pairs: `testcases`/`tcversions`/`tcsteps`; `requirements`/`req_versions`/`req_revisions`; `req_specs`/`req_specs_revisions`.
- `executions` (`testplan_id, build_id, platform_id, tcversion_id, tcversion_number, tester_id, execution_ts, status, execution_duration`) + `execution_tcsteps` (+ `_wip`) + `execution_bugs` (**bug per execution AND per step**).
- `req_coverage`: unique `(req_id, req_version_id, testcase_id, tcversion_id)` + `link_status/is_active/author/review` — the canonical version-pinned coverage table.
- Custom fields: `custom_fields` (show/enable per context, validation) + `cfield_node_types` + `cfield_testprojects` + **four value tables split by context**: `cfield_design_values`, `cfield_execution_values` (keyed field+execution+testplan+tcversion), `cfield_testplan_design_values`, `cfield_build_design_values`.
- `attachments`: generic `fk_id`+`fk_table`, **content as longblob in the DB**.
- Audit: `transactions` + `events` (structured log: level, activity, object_id/type).
- Roles: `roles`/`rights`/`role_rights` + **per-project and per-plan role overrides** (`user_testproject_roles`, `user_testplan_roles`).
- Query-side: SQL **views** for latest case version / latest execution per context (`latest_exec_by_testplan`, `latest_tcase_version_id`, …).

### AI

None in product. (Maintainers used AI to modernize the codebase itself.)

---

## 3. Squash TM (squashtest.com / squashtm.com)

Java web app (WAR) from Henix, France. Current v15. Part of a suite: Squash TM (management), Squash AUTOM/DEVOPS (automation, Apache-2.0), Xsquash (Jira app).

### License / business model — textbook open-core

- Core + community plugins: **LGPL v3** (source on their Bitbucket); AUTOM/DEVOPS Apache-2.0. **Premium/Ultimate features ship as proprietary plugins** (download-gated by license).
- Editions: **Community** (free) / **Premium** / **Ultimate**, each self-hosted (Server) or **Cloud** (Henix-hosted in France). 2026 price list (excl. VAT): Server Premium €4,000/yr @25 users → €35,000 @500 (+€15k/250u); Server Ultimate €10,000 @25 → €87,500 @500; Cloud Premium €2,000/yr @5 users; Cloud Ultimate €5,000 @5 (full table on /product/pricing).
- **Premium unlocks**: professional support; IAM (LDAP, AD, SAML 2.0, OIDC); **Admin REST API**; Jira/Azure DevOps/Redmine/Tuleap bugtrackers (Bugzilla/Mantis/GitLab are free); Jira test-details sync; admin **recycle bin**; campaign/iteration custom report templates; campaign wizard; test-case details in Jira.
- **Ultimate adds**: custom user profiles/permission matrices; **AI test-case design**; BDD action-word autocomplete + shared actions; proprietary test-studio automation (Katalon, UFT, Ranorex, Agilitest); real-time execution follow-up with failing-assertion identification; (roadmap) CI/CD triggering from Squash.

### Features

- **Requirements**: tree repositories; standard + **high-level requirements** (multi-level); **versioned requirements**; coverage by test cases with verification statuses and per-requirement dashboards; **sprint verification** (validate reqs against an iteration's results); sync from Jira/GitLab/Redmine (OpenProject coming); admin-managed **typed links between requirements**; info lists (enum registries).
- **Test cases**: three script formats — classic (steps), **BDD action words** (keyword-driven, shared library), Gherkin; **datasets/parameterization** (incl. called-step datasets); modular call steps; versioned test cases; per-case execution history; **automation score** ("which cases to automate first"); automation workflow (request → transmit to SCM → execute via Orchestrator or CI/CD import → analyze) with a Jira-side variant.
- **Campaigns/execution**: campaign library → campaigns → **iterations** (sprint-shaped) → **test suites** → execution plan; **exploratory testing sessions**; environments + environment variables; manual step-by-step execution; automated result import from pipelines (parse + publish HowTo per technology: Playwright, Cypress, Robot Framework, JUnit, Postman, SoapUI…); DevOps mode **quality gates** on CI workflows.
- **Milestones**: cross-object (requirements, cases, campaigns), milestone "mode" lockdown, duplicate/sync, milestone reporting.
- **Issues**: bugtracker bindings, report issues from executions/steps, issue list per planned test.
- **Reporting**: campaign + sprint + requirement dashboards, **custom dashboard builder with charts**, custom campaign exports (editable templates), PDF reports, statistics incl. AI-usage stats.
- **API**: REST API plugin (bundled with the distribution) over the whole asset model; separate Admin REST API (Premium); API documentation links in admin.

### Data model highlights (DDL lives in the Bitbucket source, not the docs; entity model from docs/API/release notes)

- Three parallel **libraries + library nodes + relationship trees** (test-case, requirement, campaign) per project — tree position is data, not path.
- **Versioned core entities**: `TEST_CASE_VERSION`, `REQUIREMENT_VERSION` — coverage is **version-pinned** (`REQUIREMENT_VERSION_COVERAGE`: requirement-version ↔ test-case-version, verification state).
- Campaign side: `ITERATION`, `TEST_SUITE`, and crucially the **planned-test row** (`ITERATION_TEST_PLAN_ITEM`) decoupled from `EXECUTION` (one plan item → many executions; steps in `EXECUTION_STEP`, parameter replay via `EXECUTION_EXTENDER`). v10 release notes explicitly warn "database schema has been modified, affecting tables related to test plans and execution test plans" — this seam is load-bearing and was painful to change even for them.
- `CUSTOM_FIELD` + `CUSTOM_FIELD_BINDING` (per project × entity scope, incl. executions) + info lists; `BUGTRACKER` + per-project binding + `BUG` rows on executions; `AUTOMATION_REQUEST` workflow table; audit tables on entities; attachments (`ATTACHMENT_LIST`/`ATTACHMENT`, with an official tool to **outsource attachment blobs to the filesystem**); milestones bound across object types.

### AI

- **AI test-case generation** from requirement text — **Ultimate license only** (+ Premium plugin), experimental since TM 7.0 (2024); admin-configured AI servers (incl. custom/OpenAI-compatible), **prompt sets** managed by admins, project-level prompt management + AI usage statistics added in v15. This is their clearest paid upsell differentiator. No AI in triage/results analysis.

---

## 4. Side-by-side

| | Kiwi TCMS | TestLink | Squash TM | Testorama |
|---|---|---|---|---|
| License | GPL-2.0 core; AGPL-3.0+ enterprise distro + subs | GPL-2.0, no paid tier | LGPL-v3 core, proprietary paid plugins | AGPL-3.0 + plugin exception |
| Requirements/traceability | none | versions+revisions, version-pinned coverage, req↔req relations, reqmgr sync | versions, high-level reqs, version-pinned coverage, sprint verification | requirements + links (manual/code-extracted), no versioning yet |
| Plan/run/execution split | Plan → Run(build×env) → Execution | Plan → Build → Execution(+platform) (+ planned rows) | Campaign → Iteration → Suite → **planned item** → Execution(s) | testrun (allure run) only — deliberate |
| Custom fields | parameters/properties (untyped kv) | typed, per-context, 4 value tables | typed, bound per project+entity, incl. execution | labels + run properties (untyped) |
| Case versioning | text-version pin per execution | full tcversions tree + views | TEST_CASE_VERSION | none (cases inferred from results) |
| Reporting | 5 telemetry pages + plugin surface, slow ad-hoc views | many built-in report pages | dashboards + custom dashboards + exports (some paid) | dashboards (in flight) + metric history |
| Attachments | generic FK | **longblob in DB** | DB w/ outsource tool | S3/fs blobs, DB is index |
| Audit/history | django-simple-history everywhere | events/transactions log | audit tables | audit_log |
| API | XML-RPC + JSON-RPC + MCP | XML-RPC (+REST-ish), per-plan keys | REST (bundled) + Admin REST (paid) | versioned REST + RSQL + SSE |
| AI | agent-facing (API docs, MCP) | none | **paid AI case generation** (Ultimate) | none (deliberate; plugin seam) |

---

## 5. What Testorama should adopt

Marked [DB-EARLY] = needs schema foundation now (cheap now, expensive to retrofit/backfill), [UI] = pure frontend over existing data, [LATER] = deliberate deferral with the seam noted.

1. **[DB-EARLY] Milestones/releases as a first-class entity** (Squash + TestLink both prove it; Kiwi lacks it and it hurts). A project-scoped milestone (name, target date, optional status thresholds à la TestLink a/b/c buckets) + `testrun↔milestone` link (plus optional requirement-set membership). The tables are cheap; what's expensive later is **backfilled trend rollups** — metric_history/metric_rows queries keyed to release boundaries want the FK present from day one so history accumulates against it. Progress widgets are then [UI].
2. **[DB-EARLY] Version-pinning in `requirement_links`** (TestLink's `req_coverage(req_version_id, tcversion_id)` and Squash's `REQUIREMENT_VERSION_COVERAGE` are the 20-year-old lesson: unversioned links rot the moment a requirement changes). Minimal Testorama shape: a `requirement_revision` (or hash/updated_at snapshot) captured on the link + optional verification anchor (`verified_at_run`, `verified_at`). Without it, "covered" is only ever true of the *current* requirement text, and coverage widgets become dishonest after the first req edit.
3. **[DB-EARLY] Verification state on requirement coverage** (Squash's sprint-verification pattern): a small state (e.g. `linked → verified-at-run X / failed-at-run Y`) driven by existing gate/run data. Column + run FK now; dashboards later. This turns requirement_links from decoration into a release-readiness signal — nobody in the classics' league ships coverage without it.
4. **[DB-EARLY] Decide the typed-custom-field seam now, build later.** All three classics treat typed, validated, per-context fields (esp. **execution/result-time values** — TestLink's `cfield_execution_values`) as core schema. Testorama's labels + `testrun_properties` are untyped kv; that's fine for CI dimensions, but teams coming from TCMs will ask for "environment tier", "device pool", "severity" as *typed, filterable* fields on results. Reserve the seam: a field-registry table + typed-value rows (or a typed JSON column + projection indexes on `test_results`) so history starts accruing; expose in RSQL when built. Do **not** copy TestLink's four-context value-table split.
5. **[UI] Kiwi's five telemetry pages** — Status Matrix, Execution Trends, Testing Breakdown, Test Case Health, Execution Dashboard — map 1:1 onto `test_results` + `metric_rows` + RSQL group-bys. Status matrix (case × run, latest-status grid) and per-case "when did it start failing" history (`case_status_history` already holds it) are the two most-copied pages in this genre; ship them as dashboard widgets on the in-flight dashboard refactoring.
6. **[UI] Coverage dashboard + per-requirement drill-down** (TestLink/Squash reports) over the existing `requirements`/`requirement_links` tables, upgraded automatically once (2)/(3) land. Include TestLink's `expected_coverage` idea as a per-requirement target count.
7. **[UI] "Latest result per case in context" as a saved-query preset** — TestLink ships SQL views (`latest_exec_by_context`) precisely because everyone needs this; Testorama's RSQL should expose it as a one-click preset/facet rather than making users compose it.
8. **[LATER] MCP server + machine-readable API docs** (Kiwi v17 bet here; matches Testorama's versioned-API + plugin philosophy). An MCP facade over the RSQL/query + defects API is a plugin-sized follow-up once the API pins stabilize; no schema impact.
9. **[LATER] Environment registry + property-matrix fan-out** (Kiwi `Environment`/`EnvironmentProperty` + `property_matrix`). Only valuable if planned/curated runs ever exist; automated ingest already carries env as labels/properties. Revisit if a "planned testrun" concept is ever specced.
10. **[LATER / non-goal reaffirmed] Manual test-case authoring, case versioning, assignments, exploratory sessions, inventory.** Squash/Ultimate monetizes exactly this + AI generation; Testorama's positioning (results platform, cases inferred, AGPL-not-open-core) says stay out. The one caveat worth a spec someday: the planned-item/execution separation (Squash `ITERATION_TEST_PLAN_ITEM` vs `EXECUTION`; TestLink `testplan_tcversions` vs `executions`) is *the* structural thing a TCM has that a results platform doesn't — if Testorama ever groups runs into curated "test plans", add the planned row (run-independent case selection) rather than mutating testruns; that's the lesson both classics paid for in v10-era migrations.

### Anti-lessons (do not copy)

- TestLink stores attachment **blobs in the DB** (longblob) — Testorama's S3/fs-truth + rebuildable-index is strictly better; keep it.
- TestLink's single polymorphic `nodes_hierarchy` tree makes versioning and query planning awkward (views upon views) — explicit tables (current design) win.
- Kiwi's docs admit the general reporting views "query the entire database" — pre-aggregated `metric_rows`/`metric_history` is the right architecture; feed telemetry pages from those.
- Squash gates basic ops (recycle bin, admin API, SSO) behind paid plugins — Testorama's plugin exception + open core seams should never gate data safety (audit_log, recycle-style undelete are core table material).

### Sources (primary)

- Kiwi: features matrix + legal + enterprise/community/self-support posts (kiwitcms.org), readthedocs guide/introduction, `tcms/telemetry/views.py` and `tcms.testruns.models` (readthedocs modules), automation-plugins page, blog articles page (v17 API docs + MCP).
- TestLink: testlink.org, GitHub `TestLinkOpenSourceTRMS/testlink-code` README + `install/sql/mysql/testlink_create_tables.sql` (full DDL read), Wikipedia (release data), DeepWiki schema notes.
- Squash TM: squashtm.com `/product/pricing/` (full edition/price matrix), `tm-en.doc.squashtest.com` v15 downloads (plugin license table), admin/user guide nav (requirements/campaigns/AI/milestones), AI HowTo + v9 AI page, v10 release notes (schema-change warning), old squashtest.com source-code page (LGPL v3 + Bitbucket, old price points).
