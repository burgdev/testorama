# Scout — Katalon True Platform, deep dive (Analytics / AI / MCP)

Scout date: 2026-11-08. Parent change: `add-competitive-scan`. This file
complements the entry-page + analytics-overview scout; it covers the depth:
AI assistant internals, the 12-report inventory, smart tags / flakiness math,
release-readiness + live dashboards, the MCP server, and what the manual-test
AI runner feeds into analytics.

All facts from docs.katalon.com (Katalon True Platform docs, "Last updated
October 2026" unless noted). Primary sources listed per section. Scope law for
recommendations: report management, learnings, reporting, AI — never
running/building tests.

## 1. The AI Assistant in detail

Sources:
- https://docs.katalon.com/katalon-platform/katalon-ai-assistant
- https://docs.katalon.com/katalon-platform/analyze/reports-and-analytics-features (AI features section)
- https://docs.katalon.com/katalon-platform/analytics/test-results-failures/investigate-failures
- https://docs.katalon.com/katalon-platform/analyze/view-test-results
- https://docs.katalon.com/katalon-platform/tool-permissions-and-approvals-in-katalon-ai-assistant
- https://docs.katalon.com/katalon-platform/proof-of-concept/virtual-data-analyst (predecessor PoC)

### 1.1 Architecture

One conversational UI that routes requests across multiple agents and uses
"platform skills and tools" (the Katalon True MCP Server underneath). Two
modes: full-screen chat tab, or a side panel that stays "aware of the current
page you're on" (context awareness as you navigate). Quick-start prompt groups:
Manual Testing / Automation Testing / Quality & Release.

Permission model: **the assistant reads freely but never writes without an
explicit approval** — a create/update/delete/move/run action produces an
"Approval needed" card with the exact request; trusted tools can be added to an
always-approve list. Approval does not grant permissions the user lacks
(entity/connected-app permissions still apply).

### 1.2 AI Analysis (per-failure triage) — what it produces

Trigger: from a failed test result, click **Analyze** in the **AI Analysis
tab** (failed results only; unavailable for manual tests), OR chat with the
agent from any dashboard/report that shows a result ID / run ID and give it
the ID.

Inputs (stated verbatim across pages): "logs, stack traces, screenshots,
scripts, and result pattern" — i.e. full execution context plus the case's
historical result pattern.

Output shape: a **failure analysis with (a) failure summary, (b) likely root
cause, (c) impact, (d) recommendation / suggested remedy**. Docs describe it
as "root cause, impact, and recommendation to troubleshoot this failure."
There is **no fixed machine-readable schema** — it's a narrative with
category-level signals (e.g. AI says "Broken Selector" → you cross-check for
`NoSuchElementException`; AI says "Environment Issue" → you check
browser/device/OS/profile).

**Bug / script / flaky verdict**: on request, the assistant classifies whether
the failure "indicates a bug, a test script issue, or a flaky test,
especially if the initial analysis does not already call it out." This
3-way verdict is the input to their workflow guidance: Product Defect →
create defect with evidence; Test Issue → assign fix + re-run; flaky → follow
the flaky workflow first. Their own docs keep it advisory: "Treat the AI
response as an investigation pointer, not the final conclusion."

Bug filing: from a failed result, the assistant drafts a Jira/ADO ticket from
execution context, attaches screenshots, links the ticket to the failure.
Title/description auto-generated from execution logs if not given.

### 1.3 AI Failure Grouping + the failure-category taxonomy

From a failed result, the **Analyze** feature (or direct chat) "analyzes the
execution context (logs, stack traces, screenshots, and scripts) to identify
root-cause signals, determine whether the issue looks **flaky or
script-related**, and **assign the failure to common categories**" for the
Common Automation Errors report (section 2.3).

The category taxonomy (from the Common Automation Errors Report page) is
8-valued:

| Category | Meaning |
| --- | --- |
| Application Under Test (AUT) Issue | functional/UI issues in the app |
| Test Script Issue | runtime errors, element not found, wait issues, assertion failures |
| Test Data Issue | incorrect/missing/outdated/invalid data |
| Automation Issue | framework, libraries, tooling |
| Integration Issue | components not working together |
| Configuration Issue | wrong setup, browser versions, execution parameters |
| Environment Issue | env/server/network/DB/third-party instability |
| Others | unspecified, investigate further |

Clustering itself: "Katalon True's internal error-pattern recognition system
automatically clusters similar failure messages into common error types" —
AI groups identical/similar errors, displays one representative message per
group, clicking reveals the individual errors. Same-family but
different-text errors under one representative are a documented manual
review step ("recognize these similar patterns by scanning group names").

### 1.4 Insights (contextual NL Q&A) + project-health questions

**Insight button** on any dashboard/report: "the assistant uses the current
page context, such as the selected view, scope, and filters, to explain
trends, summarize notable changes, and highlight anomalies relevant to that
data," then **suggests follow-up questions** for continued exploration in the
same view ("why failures increased, which segment contributed most, what
shifted between releases").

Project-level Q&A via chat: ask "How are failures today?", "Why is this test
failing?" without navigating. Data drawn on: "your project's tests, runs,
results, and related entities" (plus current page context when opened from a
view). Documented analysis-topic matrix:

- Overall: release readiness, project health
- Test patterns: flaky test causes, test case health, automation progress,
  run/result trends, failure trends, test publishing trends
- Defects: defect trends, defect status
- Coverages: configuration coverage, traceability, requirement coverage

Early-access "charts in chat": data questions can be answered with a chart
page in-chat (Table-view toggle, saved under Artifacts, ≤2 MiB inline).

Predecessor (context): **Virtual Data Analyst** PoC — 3 preset questions on
the project dashboard, AI-generated answer blocks, and — notable — "to see
the individual data points that were used to reach the conclusions presented,
simply scroll down": answers are backed by visible underlying data.

### 1.5 AI Briefing

"Condenses report data into concise, insight-ready text for stakeholders. It
captures key achievements, risks, and trends to support executive briefings
and retrospectives." Per the quick-guides page it is an **"AI Executive
Briefing" that generates 3-part summaries — Quality Snapshot, Risk
Assessment, Recommendations — for a release.** Positioned for PO/QA-Manager
audiences.

### 1.6 Write with AI (share descriptions)

In the share/share-by-link flow of any dashboard/report: "Click **Write with
AI** to prompt the agent to write a description for you before sharing."
Sharing itself: export to PDF/CSV/Excel, or share directly via link; the
quick-guides describe external sharing as "secure, time-limited links … with
customizable expiration."

### 1.7 AI knowledge base (context for generation, read-side)

Project Settings → AI → Knowledge Base: ingested PRDs/specs (document
storage, ingestion status). Used for "Potential conflicts" checks when
generating test cases: Conflict found (clause + contradicting source + fix) /
None found (with the list of sources checked) / Could not check (KB empty or
stale — explicitly not reported as "None found"). Read-only; AI never edits
docs. Mostly test-authoring scope, but the **"show what was checked and what
could not be checked" honesty states** are a good pattern for any
AI-over-data feature.

## 2. Reports inventory (the 12)

Enumerated from the docs sitemap under
`/katalon-platform/analyze/reports/` (12 report pages; plus manage/upload
pages). Universal mechanics (features page):

- **Scoping**: Time-based / Iteration-based (Release or Sprint) / Current —
  per report.
- **Filtering**: default entity filters per report + **customizable-field
  filters** (project-defined attributes on entities, e.g. regression tag,
  execution type, execution hour) usable in every report.
- **Custom views**: save any filter set as a named view, switch instantly,
  set a default, clone/edit/delete — every report becomes a personalized
  workspace.
- **Interactive widgets**: widgets are static in dashboards but the
  correlated report view is interactive — clicking a chart segment filters
  the data table below (visual overview → analytical evidence).
- **Export/sharing**: PDF/CSV/Excel + share link (+ Write with AI
  description).

### 2.1 Test Runs Analysis Report
https://docs.katalon.com/katalon-platform/analyze/reports/test-runs-analysis-report

Run-level health. Widgets: Test Execution Results Trend by Test Run (stacked
bars Passed/Failed/Incomplete per interval, clickable segments);
Test Run Distribution by Status (donut); Test Runs Summary by Type
(Automated vs Manual table). Data table columns: timestamp + run identifier,
run type, duration, outcome status, inline result indicators
(passed/failed/warning/skipped), execution context (**Profile, Executor**).
Sortable/filterable; exportable.

### 2.2 Test Results Analysis Report
https://docs.katalon.com/katalon-platform/analyze/reports/test-results-analysis-report

Result-level trends "across builds, sprints, and releases"; aggregates by
intervals (daily/weekly/monthly) and dimensions (project, release, tester,
platform). Widgets: results trend stacked bars; results distribution pie;
executions summary by type (manual vs automated comparison). **Execution
Detail Table: per-test-case rows — test cases, their latest statuses, and
historical execution results; clicking a case shows its trend, recent runs,
failure causes.** Filters: time period/interval, tester/executor, execution
type, **platform/configuration**, release/sprint. Explicitly pitched for
isolating flaky tests and environment-specific issues.

### 2.3 Common Automation Errors Report (error-signature clustering)
https://docs.katalon.com/katalon-platform/analyze/reports/common-automation-error-analysis-report
https://docs.katalon.com/katalon-platform/analytics/test-results-failures/analyze-automation-error-patterns

The failure-clustering surface. Two view modes:

- **Latest Error Only (default)**: one latest instance per grouped error;
  charts reflect only latest failed result per case; "Impacted Test Cases"
  counts tests hit by the latest instance; selecting an error opens the most
  recent failed run.
- **All Errors**: all occurrences across range/iteration; selecting an error
  opens the Test Results Analysis report **filtered by that error**.

Widgets: **Error Distribution by Failure Category** pie (the 8-category
taxonomy from 1.3); impact metrics (aggregated totals per error type: tests
and runs affected); data table: **error message text (representative),
occurrence count, affected tests, time distribution (recent vs historical)**,
+ Failure Category label per row. Filters: Failure Category, Environment
(Execution Profile), Test Suite / Collection, time range. Guided
prioritization by "% of total failures" (fix the 40% pattern first).
Recommended: 10–20+ failures for meaningful patterns.

Cross-cutting pattern recipes in the tutorial: compare patterns **between
suites** (auth suites failing together → shared login utility), **between
environments** (all-Firefox WebDriver refused → driver version; 2am-only
failures → overnight maintenance), **between time periods** (failure jump vs
deployment dates — deployment cross-referencing), and combined
(error × browser × suite).

### 2.4 Test Failures Analysis Report
https://docs.katalon.com/katalon-platform/analyze/reports/test-failure-analysis-report

Failure-rate distribution. Widgets: **Test Failures Frequency Distribution**
(histogram of cases across failure-rate ranges — "hot zones" of stable/flaky/
broken); Test Failures Summary (**distinct cases executed, total failure
count, average failure rate = failed runs / total runs**). Table columns:
ID, Name, **Last Failure Timestamp, Failed/Total ratio, Failure Rate %**,
clickable IDs, sort by failure rate. Clicking histogram bars shows tests in
that range. Filters: time range, Profile, Test Suite/Collection, Executor,
**Build Label**.

### 2.5 Test Case Health Analysis Report (per-case health + flakiness)
https://docs.katalon.com/katalon-platform/analyze/reports/test-case-status-analysis-report

Widgets: **Stability Counts** (4 big numbers: flaky / new failure / always
fail / slow — smart-tag counts in scope); Test Case Breakdown by Execution
Status (pie of latest result); **Test Case Breakdown by Flakiness Status**
(Stable / Potentially Flaky / Highly Flaky / **Uncategorized — insufficient
data**; clicking a segment filters the table). Data table columns: **Test
Case ID + Name, Latest Result, Type (Automated/Manual), Failure Rate %, PFS
Score, Median Duration (P50), Executor, Tags, Last Executed At, Source**.
IDs/results link to case or result detail.

### 2.6 Test Case Publishing Activity Analysis Report
https://docs.katalon.com/katalon-platform/analyze/reports/test-case-activity-analysis-report

Authoring funnel: counts by publishing status (Draft / Ready to review / In
Review / Published) over time (stacked bars); summary table (count + % per
status); Published distribution by type (Manual only / Automated only /
Manual & Automated). Table columns: Create Date, Test Case ID, Name, Status,
Type, Creator; filter by status/type/creator. Excludes TrueTest-generated
autonomous cases and INACTIVE cases.

### 2.7 Automation Progress Analysis Report
https://docs.katalon.com/katalon-platform/analyze/reports/automation-progress-analysis-report

Automation coverage %, pending count, pending-critical count — each compared
against **preset goals (targets + due dates)**; 90-day automation coverage
trend (explicitly unfiltered for a consistent long-term view); distribution
by automation status (To Be Assessed / In Progress / Complete); Top 10
published automated tests by assignee; manual-case table (priority, status,
assignee).

### 2.8 Requirement Coverage Analysis Report
https://docs.katalon.com/katalon-platform/analyze/reports/requirement-test-coverage-report

Coverage trend bars per interval with three series: **Test Coverage % / 
Execution % / Pass %** (definitions in the coverage-metrics reference: test
coverage = % requirements with all linked cases published; execution
coverage = % with all published cases executed; pass coverage = % with all
published+executed passed). Coverage Status Summary: **Not Covered / Partially
Covered / Fully Covered** counts. Requirement table: ID+name (links to ALM),
linked case/execution counts, published/executed/passed/failed counts,
linked defect count, coverage status; default sort coverage-status ascending;
filter by coverage status.

### 2.9 Requirement Traceability Report
https://docs.katalon.com/katalon-platform/analyze/reports/requirement-traceability-report

Hierarchical matrix: Requirement → linked test cases → executions → defects,
each entity with short summary + status (e.g. failed/passed, configuration),
each linking to its detail page in Katalon True or Jira. Filters: scope
(release/sprint/current), coverage status.

### 2.10 Configuration Coverage Report (the environment dimension)
https://docs.katalon.com/katalon-platform/analyze/reports/configuration-coverage-report
https://docs.katalon.com/katalon-platform/analytics/references/test-coverage-metrics

Grouping by **OS Name / Browser Name / OS & Browser** (UCC = unique
configuration combination). Widgets: Top-10 coverage bars (max 15 shown,
sorted desc, click filters table); executions summary (unique executed cases
× unique UCCs); paginated distribution. Table columns: latest executed date,
OS (icon+name), Browser (icon+name, "Unknown" when undetectable), executed
test cases, passed/failed counts + pass rate, coverage rate (sorted desc).

Coverage Rate = executed unique cases per UCC / total unique cases; Pass
Rate = passed unique executed per UCC / total unique executed per UCC.

### 2.11 Defects Activity Analysis Report
https://docs.katalon.com/katalon-platform/analyze/reports/defects-activity-analysis-report

Hybrid chart: created (bar) / closed (bar) / **accumulated open (line)** —
open = created in scope with undefined resolved_at. Summary snapshot
(created/closed totals); open defects distribution by priority (P1–P3).
Table columns: Created At, Key (defect ID, clickable), Summary, Priority,
Status, Closed Date, Assignee. Requires ALM sync (Jira/ADO); priority and
severity are Katalon-native terms with ALM field mapping.

### 2.12 Defect Status Analysis Report
https://docs.katalon.com/katalon-platform/analyze/reports/defect-status-analysis-report

Three donuts — by Severity (Critical/High/Medium/Low), by Priority (1–4), by
Resolution State (Unresolved/Resolved) — sharing one uniform total count at
center; segments show % + count and filter the table on click. Filters: scope
(time/release/sprint), resolution state (Unresolved default), severity,
priority. Table: Created At, Key, Summary, Severity, Priority, Status,
Resolved At, Assignee; 10 rows/page.

## 3. Smart tags and the flakiness math

Sources:
- https://docs.katalon.com/katalon-platform/analytics/references/test-quality-metrics
- https://docs.katalon.com/katalon-platform/analyze/probabilistic-flakiness-score
- https://docs.katalon.com/katalon-platform/analyze/configure-smart-tags
- https://docs.katalon.com/katalon-platform/analytics/test-results-failures/investigate-flaky-tests

Four tags auto-labeled on executed cases (hover on a tag shows how it was
calculated; run-list rows also show tags with hover summaries of troubled
cases inside):

- **Slow**: ≥ minimum executions (default 5) within time window (default 30
  days) and most recent duration above the **99th or 95th percentile** of the
  case's own durations in the window.
- **New failure**: first failure within the window, with ≥ min executions.
- **Always fail**: repeatedly failed within the window.
- **Flaky**: driven by **PFS**.

**PFS (Probabilistic Flakiness Score), 0.0–1.0** (0 = stable, 1 = highly
flaky), "calculated by analyzing pass-to-fail transition patterns across your
test execution history." Components:

1. **Flip rate** — how often the outcome changes between consecutive runs
   (volatility, not success rate).
2. **Retry rate** — how often the case had to be rerun to pass (operational
   instability; passing-after-retry still counts against trust).
3. **Probability of flakiness** — max of two independent estimators:
   (a) **time-based instability** (randomness of the pass/fail sequence, not
   averages), (b) **pass/fail balance adjusted for uncertainty** (closeness
   to a 50/50 split; few runs widen uncertainty so early conclusions are
   damped). "Whichever method returns a worse result is used… flakiness is
   never underestimated."
4. **Uncertainty interval** — confidence based solely on amount of data;
   shrinks as runs accumulate. Exposed alongside the score.

Bands: 0–0.2 consistent; 0.2–0.8 potentially flaky; 0.8–1.0 highly flaky.
Admin config (True Enterprise): time window, minimum executions, slow
percentile (99th/95th), and whether the Flaky tag shows both bands or only
highly-flaky.

Surfaces: case rows in Executions (flaky filter), the Flakiness widget on
Analytics & Trends, the Test Case Health report (score column + distribution),
and the **historical results trend line** on result details (10 most recent
runs before the current one, oldest→newest, hover per node) with the
explicitly documented heuristic: pass/fail oscillation with no discernible
logic = flaky; failures that track deployments = regression, not flaky.

## 4. Release Health + Live Monitor + Analytics & Trends dashboards

### 4.1 Release Health Dashboard (readiness)
https://docs.katalon.com/katalon-platform/analyze/about-the-release-quality-dashboard
https://docs.katalon.com/katalon-platform/analyze/configure-readiness-criteria

Single sprint/release readiness view consolidating execution results, defect
status, requirement coverage, configuration coverage. Header: **Readiness
status, iteration dates, description, Configure button**.

**Readiness verdict: Ready (green) / At Risk (orange)** — criteria are
**non-compensatory**: any failed gate ⇒ At Risk. (The quick-guides page
markets it as `Go/Caution/Stop` signals.)

Quality gates (per release/sprint; Project Admin configures; per-iteration
settings stop being overwritten by project-level defaults once set):

- **Requirement Test Coverage (%)** — min % of requirements with linked cases.
- **Test Execution Pass Rate (%)** — min % of executed tests passed (out of
  total planned).
- **Blocking Defects** — count thresholds of unresolved defects by
  **priority** and by **severity**, each level toggleable on/off (requires
  ALM integration; ALM fields are mapped to Katalon-native priority/severity
  terms).

Widgets: Requirement Coverage / Test Execution Pass Rate / Blocking Defects
by Priority / by Severity (the gate metrics); Test Case Distribution by
Execution Status; Open Defects Distribution by Priority and Severity;
Requirement Coverage Summary (Fully / Partially / Not Covered); Requirement
Coverage Trend (weekly test/execution/pass coverage); Test Coverage by
Configuration. Every widget: expand icon → linked detailed report; **pencil
icon on threshold metrics highlights the widgets that contribute to that
metric** (gate → contributing-widget traceability).

### 4.2 Live Monitor Dashboard
https://docs.katalon.com/katalon-platform/analyze/live-monitor-dashboard

Real-time tab for standups / release planning / audits. Widgets:

- **Automation Coverage** (% cases Automation Complete) with **target +
  due date** set by Test Lead; **Automation Pending** (Candidate + In
  Progress counts) and **Automation Pending – Critical** subset, also
  goal-bearing.
- **Automation Coverage Trend (last 90 days)**.
- **Test Case Distribution by Automation Status** donut (complete / in
  progress / candidates / manual-only).
- **Test Run in Progress** and **Today's Test Runs** — today's runs with
  per-status breakdown (passed, failed, error, blocked, skipped,
  incomplete).
- **Unresolved Defects** by severity, by priority (ALM-mapped), by
  resolution state.
- **Contributor Activity** — top 10 contributors to automated test
  development.

### 4.3 Analytics & Trends Dashboard
https://docs.katalon.com/katalon-platform/analyze/about-the-analytics-and-trends-dashboard

Default scope past 4 weeks, weekly buckets. Default widgets: **Test Health
big numbers (flaky / always failing / new failing / slow counts)**; results
distribution pie (+ total + %); daily results trend stacked bars; Test
Coverage by Configuration; Defects Activity Trend (created bar / closed bar /
accumulated-open line); Open Defects Distribution by Priority; Test Cases
Publishing Activity (stacked by Draft/Review/Published); Published Test Cases
Distribution by Type. Fully customizable (add/remove/rearrange widgets
pulled from reports); refresh per-widget or all; widget details popup links
to the underlying full report. Docs ship three example dashboards (Sprint
Quality Overview; Release Readiness / Stabilization; Coverage & Platform
Gaps) as named widget recipes.

## 5. The MCP server

Source: https://docs.katalon.com/katalon-platform/testops-mcp-server

Endpoint `https://platform.katalon.io/mcp` (streamable HTTP; browser OAuth
sign-in then workspace/account picker; dedicated domains
`<sub>.katalon.io/mcp`). Separate public **docs MCP** at
`https://mcp.katalon.com/mcp` (no auth; search/fetch Katalon docs as
Markdown) — included by default in their assistant.

Entities: Test Cases, Test Suites, Test Runs, Test Folders, Requirements,
Defects, Iterations (Sprints/Releases), Repositories, Projects. Release-note
highlights: **consolidated tool set (retired 20+ legacy tools)**, **entity ID
responses for action chaining**, ZIP-project support.

Tool groups (names verbatim):

- Workspace context: `list_projects`, `list_repositories`,
  `find_iterations`, `find_execution_profiles`, `get_user_context`.
- ALM requirements: `find_requirements`, `read_requirement`,
  `link_requirements_to_test_case`, `unlink_requirements_from_test_case`,
  `find_test_cases_by_requirement`, `find_alm_integration_projects`.
- ALM defects: `create_defect` (bug in ALM, linked to a specific failed test
  result — defects cannot exist without a failed result).
- Test artifact CRUD: `find/read/create/move/duplicate/delete/update_test_case`,
  `find/read/manage_test_suite`, `find_test_suite_collections`,
  `find_test_folders`, `manage_test_folder`. Mutating tools return
  `result`, `id`, **`resource_url`** (deep link; one link per case for bulk
  updates).
- Automated runs: `build_run_configuration`, `build_schedule` (**local,
  dry-run payload builders** — "runs locally and creates nothing"),
  `create_test_run`, `read_execution_test_results`, `rerun_execution`,
  `list_schedule`, `update_schedule_configuration`, `read_schedule_detail`.
- Manual runs: `read_auts`, `create_test_run` (mode="manual"),
  `create_manual_ai_session`, `read_manual_ai_session`,
  `read_manual_test_run_detail_by_order`.
- Cloud execution: environments/agents/apps/tunnels management (10 tools).
- Result queries: `find_test_results`, `read_test_result`, `list_executions`,
  `read_execution`, `list_execution_outputs`.
- **Result updates: `update_test_results`** (records a manual result or
  reviews an automated one; requires an active assigned run / completed run;
  "does not run tests or change test cases"), `prepare_artifact_upload` +
  `confirm_artifact_upload` (signed URLs, ≤10 MiB; only `applied` and
  `unchanged` count as success).
- **Insights**: `get_defect_insights`, `get_requirement_insights`,
  `get_test_case_insights`, `get_test_configuration_insights` (per
  iteration/time-range), `analyze_test_case_stability` (flaky /
  consistently-failing / new-failure / slow), `analyze_test_flakiness`
  (lookback window + min runs).
- TrueTest (session-capture → test generation; incl. element-pattern and
  mapping-rule CRUD).

Boundaries (explicitly out of scope via MCP): creating requirements (ALM
first, then sync), inspecting the live AUT (use browser/Playwright tools),
creating a defect without a failed result.

**Skills layer**: open-source `katalon-labs/true-skills` playbooks installed
into the agent (Claude Code/Codex/Copilot/Cursor/…), e.g.
`katalon-release-analyze` — "assesses release readiness from coverage,
execution health, defect risk, and stability data, with a **Ready / Ready
with risk / Not ready verdict**"; `katalon-upload-report` (JUnit/Playwright
upload + verify); plus a one-line agent onboarding URL
(`docs.katalon.com/agent-setup/prompt.md`) that self-installs and verifies by
listing real projects.

### 5.1 Comparison vs Testorama's internal/mcp

Ours (internal/mcp/tools.go): `list_testruns`, `get_testrun`,
`get_test_results`, `get_case_history`, `search_failures`, `get_defects`,
`mute_case`, `unmute_case`, `confirm_suggestion`, `dismiss_suggestion`,
`get_report_data`, `get_metric_series` (+ report-styles namespace). Scope
model: read tools vs triage:write; viewer keys 403 on write.

| Dimension | Katalon True MCP | Testorama MCP today |
| --- | --- | --- |
| Read/query runs+results | ✓ (find/read/list) | ✓ equivalent |
| Case history | via read_test_result | ✓ get_case_history |
| Defect/failure search | ✓ | ✓ search_failures/get_defects |
| Write actions | entity CRUD, runs, defects, schedules | triage only (mute/unmute/confirm/dismiss) — correct for our scope law |
| Computed insights tools | ✓ 6 (incl. stability/flakiness analyzers) | ✗ — insights are implicit in get_report_data/metric series |
| Response ergonomics | `resource_url` deep links, entity IDs for chaining, idempotent outcome enums (`applied`/`unchanged`) | JSON payloads; no deep links in results |
| Upload artifacts | signed-URL prepare/confirm | ✗ (we have Tus uploads on the HTTP side, not MCP) |
| Playbooks/skills packaging | open-source skills + agent-setup prompt.md | ✗ (skills live in repo `.agents/skills`, not shipped to users' agents) |
| Approval model | read-free / write-needs-approval cards | scope-enforced (403), no interactive approval step |
| Docs MCP | public unauth endpoint | ✗ |

Gaps worth noting for us: **insights-style computed tools** (stability,
flakiness, per-dimension rollups) are exactly the kind of tool an agent
calling Testorama wants — deterministic SQL, no LLM needed server-side; and
**deep links (resource_url) in every mutating/read response** cost almost
nothing and make agent output clickable.

## 6. Manual-test AI runner — what result DATA it produces

Source: https://docs.katalon.com/katalon-platform/execute/manual-executions/create-a-manual-test-run
(+ katalon-ai-assistant "Execute and monitor manual tests")

Out of Testorama's scope to *run* tests, but the **output contract** is what
feeds their analytics and is instructive for our ingest formats:

- Per-step results (passed/failed, live counters), case status derived from
  steps (any Failed ⇒ Failed; any Blocked ⇒ Blocked; any Skipped ⇒ Skipped;
  manual override possible), run status derived from cases.
- **AI Verdict panel**: per failed step, the AI's assessment + suggested next
  action; on infra failures an explicit "Why this test case did not pass"
  cause (tunnel not ready / AI model service 503 / quota 429 / environment
  setup failed) + Rerun.
- **AI Log**: AI actions taken, generated scripts, step results, failure
  details.
- **Video** (not on Windows yet) + **Screenshots**; human-input instructions
  injected mid-run ("Your Instruction"); secrets/variables resolved from
  project settings (never hardcoded).
- Statuses enum: skipped / blocked / passed / failed; evidence attachments
  (images/docs ≤15 MB-ish, videos ≤100 MB, logs).
- Result review flow: pending-review banner before ending the run; "End Test
  Run" finalizes aggregated results. Deletion is permission-gated and
  audit-logged, and deleted runs disappear from lists/dashboards/metrics.
- Where it lands: same Executions list (smart tags shown per run), run
  details Overview (status distribution + linked defects) and Test Results
  tab, all analytics reports (manual vs automated is a first-class dimension
  everywhere), ADO test-plan push (manual / auto-all / auto-passed-only).
  Notably: **AI triage analysis is unavailable for manual results** — the
  AI Analysis tab is automated-only; manual execution logs are "plain
  language."

## 7. What Testorama should adopt

Scope law applied: report management, learnings, reporting, AI. Never
running/building tests. Tags: [DB-EARLY] cheap schema/SQL-level wins that
should land early; [UI] web-surface work; [LATER] bigger bets for later.

### 7.1 [DB-EARLY] — computed quality signals (Katalon's smart tags + PFS)

- **Per-case PFS-style flakiness score** over result history. We already
  store per-run `flaky` (retries disagreed) + `flakyHint`; Katalon's insight
  is scoring the *case across runs*, not the run: flip rate, retry rate,
  pass/fail balance with an uncertainty term for low-N, max-of-estimators,
  exposed score + band (stable / potentially / highly) + "insufficient data"
  state. Materialize on finish (same transaction style as our gates) —
  columns or a rollup table.
- **New-failure / always-fail / slow tags** with the same cheap definitions
  (window default 30d, min executions default 5, slow = latest duration above
  own-history P95/P99). Our metric-history infra already has the series;
  this is a per-case percentile job.
- **Median duration (P50) per case** as a first-class column in case
  metrics/APIs (Katalon exposes it in the health table).
- **Defect-category vocabulary growth**: our `product/test/env/known` vs
  their 8 (add test-data, integration, configuration, automation/tooling).
  At minimum reserve the enum + display mapping; their "Others" bucket keeps
  it honest.
- **Signature rollups**: occurrence count, affected-case count, % of total
  failures, latest-vs-all-occurrences toggle — over our existing
  fingerprints/signatures. We have the grouping engine; the deltas are the
  aggregate metrics + the two view modes.

### 7.2 [UI] — report/dashboard surfaces

- **Case Health view** (their strongest report): 4 stability big numbers
  (flaky/new-fail/always-fail/slow) + flakiness-band distribution + a case
  table with Failure Rate, score, P50 duration, last executed, tags. Clicking
  a chart segment filters the table (their universal widget→table drill-down
  contract).
- **Failure-rate histogram** ("hot zones") on the defects/failure surface —
  cases bucketed by failure-rate range, click-through to the bucket's cases.
- **Custom views** on every report: save/switch/default/clone named filter
  sets (we have Filter Builder + dims; the saved-view layer is the missing
  UX).
- **Insight button pattern** on dashboards/reports: context-aware (current
  view/scope/filters) NL summary of trends/anomalies + suggested follow-up
  questions. Can be implemented agent-side via MCP first (see 7.3) with a
  thin UI button later.
- **AI Briefing** on dashboards/share: 3-part release summary (Quality
  Snapshot / Risk Assessment / Recommendations) + **Write-with-AI share
  descriptions** — composes naturally with our existing external report
  links.
- **Release-readiness board** delta: our gates are per-run counter/metric
  rules; Katalon's are *iteration-level* (coverage %, pass rate %, blocking
  defects by priority/severity, non-compensatory, per-release overrides) —
  and the **pencil-icon "highlight contributing widgets"** trick for
  explaining a gate verdict in the UI. We have ci-release + requirements
  sources + defects; the rollup verdict is the missing piece.
- **Today's runs strip** (per-status breakdown of today's runs) — small,
  high-traffic Live Monitor widget; our live-events backend already pushes
  the data.

### 7.3 [LATER] — AI + MCP depth

- **MCP insights tools** (their `get_*_insights`, `analyze_test_case_stability`,
  `analyze_test_flakiness`): deterministic computed tools over our
  SQL — stability, flakiness, per-dimension rollups, release-verdict
  summarizer — exposed alongside get_report_data. This is how "Ask AI about
  project health" works without server-side LLM plumbing: the agent
  synthesizes, the server computes.
- **resource_url deep links + entity-ID chaining** in every MCP response;
  idempotent outcome enums (`applied`/`unchanged`) on mutations.
- **AI failure triage** (bug vs script vs flaky + root-cause narrative +
  remedy + impact) as an agent workflow over our existing context tools —
  matching their honesty pattern: verdict is advisory, show the evidence
  points used (their Virtual Data Analyst precedent: answers expose the
  underlying data; their KB conflicts show none-found/could-not-check
  states).
- **Skills/playbooks packaging** for consumer agents (a `testorama-setup`
  playbook + one-line agent onboarding) — mirrors their true-skills, fits
  our plugin/skills story.
- **Charts-in-chat / saved AI artifacts** (bounded-size rendered chart pages
  as artifacts) once insights tools exist.

### 7.4 Explicitly NOT for us

Their run-creation/scheduling/cloud-execution/manual-runner MCP tools and the
entire AI-execution flow are running-tests territory — the user's
responsibility in Testorama's law. The only piece we keep from that world is
the *output contract* (7.5): their manual runner produces step-level results
+ AI Verdict + AI log + video/screenshots — i.e. **richer failure context as
ingest data**. Our import formats already capture logs/screens; an
"ai-verdict"-style optional field on results (free-text verdict + suggested
next action) would let any runner-side AI contribute learnings without us
running anything.

— end of scout —
