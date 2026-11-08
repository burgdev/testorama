# Scout: SaaS, enterprise ALM & AI-enhanced test platforms

Read-only competitive scan for `add-competitive-scan`. Scope: TestQuality, Tuleap,
Robot Framework companion tooling, container-ready/cloud-native test management, and
AI-enhanced / AI-native platforms. Compared against Testorama (repo at the time of
writing: `internal/` — MCP server, plugins, migrations 00001–00033).

**Article caveat**: the dispatch referenced "the article's category 14 (container-ready)
and 15 (AI-enhanced)". No single scannable article with those numbered categories could be
identified (checked: Testmo "Top 15 Best Test Management Tools" — numbered entries are
individual tools, no container/AI sections; Augment Code "15 Enterprise Test Management
Tools Compared (2025)" — likewise per-tool sections). Per instructions, concrete tools for
those two categories are named by this scout directly.

---

## 1. TestQuality — SaaS test management for GitHub/Jira teams

Site: <https://testquality.com/> · features: <https://testquality.com/features/> ·
pricing: <https://testquality.com/pricing/>

**License / model**: closed-source SaaS only. Free tier (1 user; visual plan builder,
test cycles, story linking) + Team / Business / Enterprise subscriptions from
**$8/user/mo annual ($9 monthly)**; Enterprise adds SSO, test parameterization,
auditing, project-admin permissions. No self-hosted option.

**Test-report / analytics features**

* Unified dashboards combining **manual + automated + exploratory** results in one place.
* GitHub-native testing: PR workflows can **create test runs and assign human testers**;
  test/defect statuses sync to GitHub issues and show on PRs in real time (2-way).
  30+ story integration for Jira; Selenium/Playwright/Cypress/PyTest/JUnit/Jenkins.
* Requirement coverage tracked **directly on issues** (Jira/GitHub), not only in QA's own UI.
* **100% history log of every user and database action** — audit as a first-class feature.
* Personalized test-run statuses; branch support; native BDD/Gherkin; REST API + CLI.

**Data-model highlights**

* **Test-plan-driven**: a plan is a rich document object with Objectives, Scopes, Test
  Strategy, Roles & Responsibilities, Requirements, Deliverables, Risks & Mitigations,
  Tasks, Entry/Exit Criteria — **plus Milestones** — with versioning, hosting and
  sharing. Plans power runs/cycles rather than being an afterthought artifact.
* Entities: Plan → (Cases) → Runs/Cycles → Results, with defects linked from cases,
  cycles and issues. Hierarchical test organization + labels + attachments + comments.

**AI features (concrete)**

* **TestStory.ai** test-case generator (preview): generates manual test cases from user
  stories, epics or issues imported from Jira, **Linear or GitHub**. 500 generation
  credits/mo included; engine ("QAMind") runs on Gemini + OpenAI/Anthropic foundation
  models, or bring-your-own key.
* New adjacent free product "**Levr**" aimed at AI-agent / Gherkin / Playwright teams —
  a signal that even small SaaS vendors are repositioning around agentic QA.

---

## 2. Tuleap — enterprise open-source ALM (the artifact/tracker masterclass)

Docs: <https://docs.tuleap.com/> · code: <https://github.com/Enalean/tuleap> ·
Test Management: <https://docs.tuleap.com/user-guide/testmanagement.html>

**License / model**: core is **GPLv2** (verified in repo `LICENSE`; small QPL-1 exception
for the bundled JPGraph library). *Tuleap Community Edition* is free self-hosted;
*Tuleap Enterprise* (Enalean, 4 tiers) adds support, tooling and some plugins — notably
the **Test Management plugin (TTM) is an Enterprise feature**. Enalean was **acquired by
Dassault Systèmes** (announced 2026) — sovereign-EU-ALM positioning strengthened.

**The tracker/artifact schema pattern (the reason it's in this scan)**

* Everything user-visible is an **artifact** in a **tracker** — tracker ≈ a user-defined
  entity type (bugs, tasks, user stories, test cases…), artifact ≈ a row. Trackers are
  admin-defined, not code-defined: fields, permissions, workflow and semantics are data.
* **Field types**: string, text (HTML/Markdown, images via paste/drag), selectbox,
  radio, multiselect, checkbox, date, int, float, file, **computed**, **artifact links
  (cross-references, typed: _is_child, _covered_by, …)**, burndown, per-field
  permission overrides.
* **Semantics**: each tracker declares *which* field is its title, contributor, assignee,
  and open/closed status — the UI and API adapt to the declaration rather than to
  hardcoded column names (<https://docs.tuleap.com/user-guide/trackers/administration/configuration/semantics.html>).
* **Workflow**: one selectbox field per tracker drives a state machine — per-transition
  permissions, guards, and **post-actions** (e.g. freeze a field, add a comment)
  (<https://docs.tuleap.com/user-guide/trackers/administration/configuration/workflow.html>).
* **Tracker reports**: saved, shareable queries per tracker + **cross-tracker search**
  across trackers *and projects*; DocGen/Artidoc turn reports into docx/documents.
* **Baselines plugin**: snapshot the whole project state at a release marker and diff
  later — versioned "what did we know then".
* REST API for everything (auto-documented `/api/explorer/`), CSV/XML/REST import.

**Test Management (TTM) on top of trackers**

* **Test Case, Test Campaign and Test Execution are three trackers** — so test entities
  inherit the full tracker power: custom fields, workflows, reports, imports, links.
* Steps live in a `steps` field (Action / Expected result text blocks, reorderable);
  execution results land in `steps_results` on the execution tracker. Roll-up is
  ordered: any blocked → blocked; any not-run → not run; all done → passed.
* **Snapshot-on-selection**: when a test is added to a campaign, TTM snapshots the test
  definition — later edits to the case don't rewrite history inside past campaigns
  (audit-consistent reporting).
* On failure: create-or-link a bug (artifact link), images/comments on executions,
  realtime concurrent execution.
* **Milestones own a Tests tab**: per-release test plan = backlog items ↔ tests with a
  **traceability matrix** and **XLSX export for ISO/SOX audit** (requirements, tests,
  results, who/when, failure justification zone). The backlog item's own status is
  *computed* from covering tests with ordered rules (failed > blocked > not-run > passed).
* Non-regression suites = just tracker reports ("Test Suite" field: Simple/Full) —
  dynamic campaign membership from saved queries.
* Automation: CI pushes **JUnit XML directly via REST** into a campaign
  (`PATCH /api/testmanagement_campaigns`); 1:1 testsuite↔test-definition mapping; a
  button on the campaign triggers the Jenkins job back; mixed manual+automated campaigns
  roll up automatically.

**AI**: essentially none native (positioning is sovereignty/compliance/on-prem, not AI).
No MCP server.

---

## 3. Robot Framework companion tools

The RF ecosystem's test-*management* layer is thin and mostly third-party; the canonical
forum thread "Test Management Tools and Robot Framework Native Support"
(<https://forum.robotframework.org/t/test-management-tools-and-robot-framework-native-support/9214>)
shows teams cobbling integrations together. Concrete companions:

### 3a. TestBench (imbus AG) — <https://www.testbench.com/>

* **License**: commercial (on-prem/SaaS, vendor-managed).
* Keyword-driven test management: test cases designed in TestBench, automated in **VS
  Code via a dedicated extension**; TestBench keywords sync into `.resource` template
  files that RF consumes — a two-way design↔code loop (case study: Creditplus Bank).
* **TestBench 4.0** (2026): Web iTORX becomes a PWA; **AI assistant integrated** —
  reviews test-case sets, documents keywords, and **translates technical error messages
  into plain language**; AI positioned as documentation/review assistance, not
  generation theater (<https://www.imbus.de/en/software-test-blog/blog-post/testbench-40-die-naechste-generation-des-testmanagements>).

### 3b. TestMonitor — <https://www.testmonitor.com/>

* **License**: commercial SaaS; Starter/Professional/Enterprise, from ≈ **$11/user/mo**.
* Entities: test cases, **milestones**, test runs, requirements, risks, issues.
  **Milestone = container that groups test runs, exploratory sessions and automation
  runs under one tracking entity** — a genuinely good shape (see adopt list).
* v8.1: **CLI feeds automated results from GitHub/GitLab/CircleCI pipelines** into runs
  — same "CI pushes results" pattern as ours.

### 3c. Ecosystem notes

* **Robocorp pivoted away from RF** (2024, joined Sema4.ai → "Control Room" is now
  agentic automation with work items; RF orchestration story abandoned) — the RF world
  lost its best-funded champion, leaving management/reporting gaps that generic
  platforms now fill.
* SpiraTest advertises **native RF integration**; Xray/TestRail/Qase ingest RF's
  output.xml/JUnit via plugins or scripts. Kiwi TCMS ships an official **Robot Framework
  plugin** (PyPI) — see below.
* RF results are increasingly exported as **Allure results** (allure-robotframework) —
  our existing ingest already covers RF teams better than most companions.

---

## 4. Container-ready / cloud-native test management (named tools)

### 4a. Testkube — <https://testkube.io/>

* **License**: open-source core (**MIT per vendor's own open-source explainer**;
  execution engine, CRDs, CLI, agent/API server) + **commercial control plane**. Notably
  the **dashboard, analytics/flakiness detection, RBAC/SSO, multi-cluster and all AI
  features are commercial-only** (dashboard was removed from OSS in v1.17). $8M Series A
  (Insight Partners) to scale "AI-driven testing".
* **Model**: tests as **Kubernetes CRDs** — TestWorkflows (container+steps+artifacts in
  YAML), WorkflowTemplates, TestTriggers (K8s events), webhooks (Slack/Jira/PagerDuty,
  including state-change events like failing→passing). Runs any containerized test
  (Playwright, k6, Cypress, Postman). Storage: MongoDB/Postgres, MinIO, NATS.
* **AI**: commercial tier only; plus an **MCP server (Dec 2025)** letting AI agents
  orchestrate workflows across clusters
  (<https://testkube.io/blog/testkube-mcp-server-ai-powered-test-orchestration-for-k8s>).
* Relevant read: they monetize **exactly the layer Testorama gives away** (dashboard +
  analytics + flakiness) while the OSS core is orchestration plumbing.

### 4b. Kiwi TCMS — <https://kiwitcms.org/> · <https://github.com/kiwitcms/Kiwi>

* **License**: **GPL-2.0**, Docker-first (2M+ pulls), self-hosted or **Private Tenant
  SaaS on GitHub Marketplace** (tenants isolated via PostgreSQL schemas).
* **Model**: classic TCM — TestPlans → TestRuns → TestCase/executions; manual +
  automated via **plugins installed in the test environment** (TAP, JUnit XML, Robot
  Framework, …) that push results back over API; internal + external bug trackers;
  telemetry plugin; "ethical advertising" and enterprise image in paid tiers.
* No analytics beyond reporting; no AI.

### 4c. Context anchors (already in PRODUCT.md's table)

* **allure-docker-service** (MIT): container-in-a-box Allure *report generator* — not a
  system; exactly the gap we occupy.
* **ReportPortal** (Apache-2.0 + paid): cloud-native-by-containers but ~8 JVM services —
  the "heavy self-hosted" foil we already position against.

---

## 5. AI-enhanced / AI-native platforms

### 5a. testRigor — <https://testrigor.com/> (AI-native test *automation*)

* **License**: SaaS; free public tier (all tests/results public), private from ~$5/mo,
  enterprise custom.
* **What it actually does**: tests are written in **free-flowing plain English** and a
  generative engine expands them ("purchase a Kindle" → enter/click steps); claims of
  ~200x less maintenance because tests are expressed from the end-user perspective
  (no locators). Includes **testing of AI features** (summaries, chatbots, charts).
  It is a *generator/executor*, not a management/report store — results live in their
  cloud reports.

### 5b. TestGorilla — <https://www.testgorilla.com/> (category-adjacent, per dispatch)

* **Not a test-management tool at all**: AI-powered **talent screening** — 350+ skills
  tests, AI interviews, resume scoring, 900M-profile sourcing. Included here only
  because the category name invites the confusion; note their assessment engine
  (structured tests + AI evaluation of free-form answers) is the closest analogue to
  "AI grading unstructured evidence", which maps loosely onto AI triage of failure
  artifacts.

### 5c. AI-native test *management* (the real category 15)

* **Qase** (<https://www.qase.io/>): AI in every paid plan via **credit system**
  (Startup 1,000 / Business 2,000 credits/mo; pay-as-you-go $30/250) — AI test-case
  generation, manual→automated conversion, step analysis. **Qase ships an MCP server**
  letting Claude/Copilot *read test cases and create test runs* inside Qase. Pricing
  free≤4 users, Teams $35–42/user/mo.
* Incumbents' AI add-ons (from the Augment 2025 comparison,
  <https://www.augmentcode.com/tools/test-management-tools-comparison-2025>): Zephyr
  Enterprise — **ML defect-leakage prediction + regression-depth prescription**; ALM
  Octane — **AI defect clustering + ownership handoff** + DORA command center; qMetry —
  **AI coverage-gap analysis** (journey heatmaps vs suites); Panaya — **change-impact
  analysis** for ERP transports; Kualitee — AI risk scoring; SpiraTest — AI anomaly
  detection; Tricentis qTest — GenAI test designer from epics; Xray — **Gherkin
  generation from acceptance criteria with human review**; PractiTest — GPT test writer
  + xBot; Testmo — GPT assistant drafting reusable cases from stories.
* Pattern: 2025–26 AI features cluster into four buckets — **(1) authoring**
  (story→case), **(2) triage** (clustering, plain-language failure explanation,
  flakiness prediction), **(3) coverage analytics** (gap finding), **(4) agentic access**
  (MCP servers; Testkube and Qase both have them now).

---

## 6. Testorama comparison

**What we already have that this scan validates:**

* **MCP server** (`internal/mcp`): 10 typed tools (`list_testruns`, `get_testrun`,
  `get_test_results`, `get_case_history`, `search_failures`, `get_defects`,
  `get_metric_series`, `get_report_data`, `mute_case`, `unmute_case`) + a
  **failure-analysis prompt** that pre-assembles run + failing results + defect
  correlation + per-case history with flakiness math. Qase's and Testkube's MCP servers
  are shallower (read cases / trigger workflows) — **but they exist**: the "nobody in
  the space has this" line in the add-mcp-server proposal is now stale as a *moat*
  claim, even though our depth remains differentiated.
* **Plugin platform** (any language, closed-source OK): junit, cucumberjson, xcresult,
  otr, wire, conformance format plugins; trackers, notifiers, plugin UI mounts — this is
  the seam where every "AI add-on" bucket above can land without core bloat.
* **Data plane**: orgs→spaces→projects, `testruns` with **derived verdict** +
  known/new-fail counts, `testrun_properties` (branch/env/device dimensions),
  `test_cases` with stable-key chain (our answer to Tuleap's snapshot consistency),
  hot-plane `test_results`, defects/`defect_occurrences`/`triage_suggestions`,
  requirements + `requirement_links`, saved filters, metric history, dashboards,
  **schedules**, **quality gates**, notifications, run artifacts.
* Flakiness math already computed for the MCP prompt (Testkube sells this).

**What we lack** (confirmed against migrations 00001–00033):

* **Milestone/release grouping entity** — nothing groups testruns (and gates) into a
  release/sprint container; TestQuality (plan milestones), TestMonitor (milestone =
  runs+sessions+automation), Tuleap (milestone Tests tab) all treat it as core.
* **Test-plan object** (objectives/scope/roles/entry-exit criteria, shareable,
  versioned) — deliberate opt-out today (no manual TCM), but plans-as-documents is
  where competitors anchor planning.
* **Custom fields / user-defined schema** — we have labels + typed run properties only;
  Tuleap demonstrates the ceiling of this pattern (its whole product).
* **Workflow state machines** — defect `state` is a vocabulary, not a configured
  transition graph with guards/post-actions.
* **Traceability surface** — requirements and links exist; no matrix view/audit export
  like Tuleap's XLSX.

---

## 7. What Testorama should adopt

### [DB-EARLY]

1. **Milestone entity** (`milestones` per project: name, target date, status; join
   `testrun ↔ milestone`; optional gate binding). Compute a **milestone verdict with
   Tuleap's ordered rules** (any-fail > any-blocked/known-fail > incomplete > passed) —
   it maps 1:1 onto our derived verdict vocabulary and onto quality-gate semantics.
   Retrofit pain grows with every run stored; the join is cheap now. (TestMonitor,
   Tuleap, TestQuality all converge on this shape.)
2. **Constrained custom-field registry** per project (small type enum: string, int,
   enum, bool, text; applicable-to: testrun/testcase/defect), values in a JSONB/EAV-lite
   column — *not* full Tuleap trackers. Tuleap's real lesson is narrower: let users
   declare **semantics** (which field is the grouping key, which is the status) over a
   fixed core. Our stable-key chain and `testrun_properties` already carry the
   heavyweight version of this for runs; the registry extends it to defects/cases where
   tracker-style flexibility actually pays. Deciding the storage seam early avoids an
   unbounded migration later.
3. **Defect/triage state machine config** per space (`from_state → to_state`, allowed
   roles, optional post-action hooks that plugins can serve). Keeps `state` vocabulary
   law intact while making the lifecycle configurable like Tuleap workflows — and it is
   the natural plugin surface for "auto-transition on tracker sync".

### [UI]

4. **Traceability matrix + audit export**: requirements ↔ cases ↔ runs ↔ defects view
   (data all exists in `requirements`/`requirement_links`/defects) plus a CSV/XLSX
   export in Tuleap's audit spirit (who ran what, when, failure justification). Pairs
   naturally with milestones from item 1.
5. **Flakiness/known-fail surfaces**: the flakiness math behind the MCP prompt should
   be a first-class metric card + facet (Testkube gates this behind their commercial
   tier; ours is core) — and a quality-gate predicate if not already.
6. **Milestone progress view** (runs + gates + coverage per milestone) — the payoff UI
   for item 1; Tuleap's milestone Tests tab is the reference interaction.

### [LATER]

7. **Test-plan documents** (TestQuality's plan builder): a milestone-scoped markdown doc
   with structured sections (objectives, scope, entry/exit criteria). Only if manual
   workflows creep in; keep out of core data plane until then.
8. **Manual test-case authoring with steps** (Action/Expected, Tuleap `steps` shape):
   PRODUCT.md deliberately opts out; note that steps are also the substrate AI
  *authoring* tools (TestStory/Qase/Testmo bucket) generate — revisit as a plugin, not
   core.
9. **AI authoring bucket** (story→case generation): belongs in a plugin + an MCP prompt
  /template, writing through existing ingest — the platform already has every seam
   (`triage_suggestions` table, plugin UI mounts, MCP). No core schema needed.
10. **Coverage-gap / change-impact analytics** (qMetry/Panaya bucket): out of scope;
    plugin platform territory.

### Strategic notes (no tag)

* **MCP moat needs refreshment, not just defense**: Qase (read/create) and Testkube
  (orchestrate) shipped MCP servers; our edge is *depth of context* (defect correlation,
  flakiness, histories in one typed call). Next differentiators: **write-path tools**
  (create/link defect, file triage_suggestions, set milestone verdict), a
  milestone/report resource, and exposing the live SSE stream to agents.
* **Tuleap schema pattern ≠ clone it**: adopt the *semantics declaration* idea (fields
  with declared roles, computed statuses from ordered rules, snapshots for historical
  consistency) — we already do snapshots-per-run via results and stable keys; milestones
  + custom-field registry + state machine complete the pattern at a fraction of EAV
  complexity.
* **RF ecosystem is underserved** post-Robocorp pivot; our Allure-native ingest already
  accepts RF via allure-robotframework — cheap win to document/position explicitly
  (format plugin or how-to, no code).
