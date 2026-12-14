# Scout report: collaboration + manual test execution (QuAck, TestCollab, QA Touch, TestBench)

Read-only competitive scan feeding `add-competitive-scan`. Sources: vendor sites,
help docs, changelogs, GitHub repos (retrieved 2026-11); Testorama baseline read
from this worktree (`openspec/specs/`, `internal/db/migrations/`, `internal/case/`,
`internal/live/`, `internal/mcp/`). Treat vendor claims as marketing unless a help
doc or repo backs them.

## Tag legend

- **[DB-EARLY]** — schema/table decision that is painful to retrofit once manual
  case data accumulates; belongs in the FIRST migration of a manual-authoring
  lane, not a follow-up.
- **[UI]** — presentation/UX work on tables that already exist or arrive with the
  feature; cheap to iterate later.
- **[LATER]** — deliberately deferred; note it so it is not lost, but it should
  not block or shape the first schema.

## Testorama baseline (what exists today)

| Area | State | Evidence |
| --- | --- | --- |
| Case identity | Cases are **observed entities** deduplicated from automated results; aggregates (flaky%, p50/p95, last_seen, status transitions) maintained incrementally | `openspec/specs/case-layer/spec.md`, `internal/case/doc.go`, migration `00005` |
| Case collaboration | Comments (markdown ≤16 KiB, soft-delete placeholders, edit flags), attachments via content-addressed blob plane (5×4 MiB, ledger-refcounted), membership (owner/reviewer/watcher, 0-or-1 owner), per-case changelog as a **VIEW over the append-only audit plane**, outbox events in-transaction | `openspec/specs/case-collaboration/spec.md`, migration `00024` |
| Defects | Failure-derived (`defect_occurrences`, `triage_suggestions`) + external tracker links | migration `00006`, `internal/tracker` |
| Requirements | Requirements + links + scanned sources | migrations `00014`, `00025` |
| Filters/organization | RSQL filter surface incl. set filters (`owner==`, `member==`, `comment==<term>`), saved filters, virtual projects | migration `00003`, case-collaboration spec |
| Real-time | Live event layer (websockets) | `internal/live` |
| AI surface | MCP server (hosted) — agent surface exists | `internal/mcp` |
| **Missing** | No authored case spec (steps/preconditions), no case versioning, no custom fields, no review/approval states, no manual test runs, no per-result evidence | — |

The strategic point every scanned tool confirms: in manual test management, the
**case is an authored document**, and its hard problems are versioning,
field-extensibility, review states, and per-execution evidence. Testorama's case
is currently an observed identity. Adoption below assumes a future "authored case
spec" entity; the DB-EARLY tags are about not painting that entity into a corner.

---

## 1. QuAck — quack.cc / github.com/greatbit/quack

### License & model
- **Apache-2.0, open source** (GitHub `greatbit/quack`, ~139 stars, Java WAR +
  **MongoDB**, Docker Compose deployment). Small community; help docs call the
  tool free-of-charge with a paid cloud SaaS (`cloud.testquack.com`, entry
  listing ~$9.95).
- Java/Maven multi-module (`com.testquack`), REST API mirrors the whole UI,
  pluggable auth (DB/LDAP/Jira-login/custom) and pluggable tracker integration
  (Jira, Bugzilla, GitHub, custom).

### Test case management
- Case = description, **preconditions**, **steps each with description +
  expectations** (at least one required), **key-value properties** (for
  automation executors), **attributes** (key → list of values), linked tracker
  issues, comments. Sequential numeric ids "like tickets".
- The signature feature: **the suite tree is not a container**. A "testsuite" is
  a *saved filter + grouping preset over attributes*; trees are built at runtime
  from attribute keys (levels) and values (nodes). Any number of trees over the
  same cases; no copying; editing via any view edits the original case.

### Collaboration
- Thin. Per-case comments and tracker-issue linking existed in docs as "still in
  development"; no mentions, no review/approval workflow, no case versioning.

### Manual execution
- Any filtered list/tree converts to a test run; users mark cases
  **Passed / Failed / Broken / Skipped**. **Parallel multi-user execution of one
  run without interference** is an explicit design goal. External executors
  (e.g. Jenkins) can create/update runs via API. Runs get statistics and a
  testcase heatmap.

### Data model
- Document store (MongoDB). The interesting decision is conceptual, not SQL:
  - `attributes` (key → multi-value enum) = the organizing axis — effectively
    user-defined faceted classification, and the reason the tree can be rebuilt
    freely;
  - `properties` (key → value) = machine-facing custom fields for executors;
  - suites stored as **queries**, never as containment — no tree surgery, no
    orphans.
- No version rows, no review states, no threaded comments.

### AI features
- None.

### Takeaway for us
QuAck is the strongest argument that **organization is a query, not a tree**.
Testorama already has RSQL + saved filters + virtual projects; the missing piece
is only the faceted attribute payload on cases (DB-EARLY-light) and a
grouping-preset UI. Also: parallel claim-safe execution of one run is a real
differentiator worth copying early in manual runs.

---

## 2. TestCollab — testcollab.com

### License & model
- **Proprietary SaaS** (PHP heritage, per-user plans). Historical self-hosted
  edition (Docker image, 2017) is **deprecated**; today self-hosting survives
  only as Enterprise "private deployment in your own AWS account". SOC 2 Type II,
  HIPAA-ready; SSO/2FA on Enterprise. Feature gating matters as a signal of what
  vendors consider premium: **test case versioning = Premium+; review &
  approvals + AI CoPilot = Elite+**.

### Test case management
- Rich editor: steps with expected results, attachments, data tables;
  **reusable steps**; **parameters & datasets** (one case, many data rows);
  custom fields and tags; hierarchical suites with powerful filters; copy, bulk
  edit "with safeguards"; risk-based testing; configurations.
- **Test case versioning** (help doc): every edit keeps a revision; a Change Log
  tab shows history; **diff against the preceding revision**; **revert to a
  previous version** (revert itself is an operation that can require review).

### Collaboration
- Comments with **@mentions** on test cases, test plans, and issues; email +
  real-time in-app notifications; comment-count column and latest-comment
  preview in the execution grid; defect threads match the case comment system,
  with a 5-minute author edit/delete window and admin moderation (May 2026
  changelog) — a deliberate anti-abuse detail.
- **Review & approval workflow** (Elite+): per-project toggle; approval
  **optional or mandatory**; when mandatory, a **primary reviewer** must be
  named and a **secondary reviewer** handles operations performed by the
  primary; **reviewer groups** (saved lists — author sends to the group, any
  member claims); explicit reviewer selection on add/edit/bulk-edit, falling
  back to primary/secondary for bulk/copy/revert where no reviewer can be
  chosen; optional merge of review comments into the case thread after
  approval.
- No true concurrent co-editing (no OT/CRDT claims); "real-time" = notifications
  and live traceability.

### Manual execution
- Test plans with suites/filters; **per-step OR per-case status**, each with
  comment + file attachments; **time per test recorded**; to-do list and
  automatic work assignment; **per-dataset-iteration status/comments/
  attachments preserved when the overall result changes** (a changelog-fixed
  regression — evidence that iteration-level rows are load-bearing); create an
  issue from a failed test into Jira/GitHub/GitLab/Azure DevOps/Linear/Asana/
  ClickUp/ServiceNow; testers, CI pipelines, and AI agents all append results
  to the same plan.

### Data model (inferred from docs)
- Custom fields: **admin-defined**, attached per entity type (test case, test
  plan, issue, requirement) — a definitions table + per-entity values.
- Versioning: revision rows per case with field-level change log; diff and
  revert as operations on those rows.
- Review: reviewer assignment (user or group) + decision history + review
  comments as first-class rows (mergeable into case comments); fallback chain
  resolved at write time.
- Iteration-level result rows (dataset × case) each owning status, comment,
  attachments.

### AI features
- **QA CoPilot** (Elite+): test case generation from screenshots or
  requirements; automation script generation; **human-in-the-loop approval
  workflow with bulk accept/reject/edit of AI proposals**; AI-assisted
  execution; coverage-gap detection (May 2026). Publishes a
  Claude Code + MCP integration for agent-driven case generation — same
  agent-friendly posture we already have with `internal/mcp`.

### Takeaway for us
The most complete collaboration model of the four. The reviewer-fallback chain
and reviewer groups are governance polish; the structural insight is that
**review is a state + decision log on the case**, and that the same review
workflow doubles as the **approval gate for AI-generated content**.

---

## 3. QA Touch — qatouch.com

### License & model
- **Proprietary freemium cloud SaaS** (no self-hosting). Free plan exists;
  version history is **Professional/Enterprise only** — again, versioning is the
  paywalled asset.

### Test case management
- Case = title, **preconditions**, steps (action + expected result), tags,
  priority, type, status, **custom fields**; module tree organization;
  **reusable shared step library**; BDD scripts; bulk CSV/XLSX import including
  custom fields; TestRail/TestLink migration.
- **Test case & steps version history** (help doc): every change to title,
  description, precondition, tags, reference, test data, type, priority, or mode
  creates **a new version with a unique identifier**; change logs record who/
  what/when; **diff views** (previous / current / difference accordions); **step
  level version history** tracks edits to individual steps.
- **Audit log** (platform-wide): field-level before/after values, actor, module,
  timestamp — compliance-grade.

### Collaboration
- Comments on cases and results; **review management with statuses Pending /
  Approved / Rejected / Re-Verify** plus status timelines; review actions also
  exposed via API (release notes 2.6.8). No @mention culture advertised; no
  concurrent editing.

### Manual execution
- **Stepwise execution**: each step gets its own status with real-time updates;
  case statuses Passed / Failed / **Blocked** / **Hold**; screenshots attached
  per result; **log a defect directly from a failed step** (built-in defect
  module + Jira sync); **custom field values recorded per result** (definition
  on the run, values on each result — e.g. browser/device matrix per attempt);
  >500-case runs created via background queue.

### Data model (inferred from docs)
- Custom field definitions (admin) applying to **test cases and test runs**;
  values stored **per result** for run-level fields — a three-level chain
  (definition → run → result) that is easy to under-design.
- Version rows per case AND per step; audit log as separate append-only store.
- Review: enum status + timeline rows; API-driven transitions.

### AI features
- Heaviest AI marketing of the four: generation from prompts, **Jira stories/
  epics, BRDs, Figma designs (image-to-case)**; MCP server for Claude/Cursor;
  an **Android-MCP Claude skill that records workflows on an emulator/device
  and generates manual test cases from the recording** (Oct 2026 release notes);
  "reduce manual QA by up to 80%"; QA Touch Automate (automation platform
  add-on). Generated cases go through review before use.

### Takeaway for us
QA Touch proves **step-level granularity pays twice** — once in execution UX
(stepwise pass/fail) and once in versioning (step-level diffs). Their per-result
custom field values are the subtle DB-EARLY trap: if result rows don't carry
field values from day one, retrofitting breaks historical runs.

---

## 4. TestBench — testbench.com (imbus AG)

Note on the brief: the Augment Code listicle
("15 Best Open Source Test Management Tools") lists a "TestBench" as a
lightweight tool for small teams, **without naming a license**; no actual
open-source project of that name matches (Zeugwerk/Testbench is a PLC unit-test
library; test-bench/test-bench is a Ruby test framework — both MIT, neither is
test *management*). The listicle entry appears synthetic/unreliable. This
section covers the real product: **TestBench by imbus AG** (imprint), a
proprietary enterprise tool. TestBench 4.0 shipped 2026.

### License & model
- **Proprietary commercial**, vendor imbus AG (Germany); on-premise and cloud;
  positioning is regulated/audit-heavy industries (automotive, finance,
  medical). Claims effective management of ~10M test cases.

### Test case management
- Structure: **test topic trees → test elements → test sequences** with
  **keyword-driven composition** (reusable building blocks, no programming) and
  **parameter tables** for data-driven testing (strict separation of test
  description from test data). **Variant management**: product variants without
  duplicating tests. Mass-data changes propagate across topic trees with
  filters and locks. Custom fields + markers feed a filter engine where "almost
  all information" can be a filter condition.
- Every element carries a **management info block**: responsible person,
  **reviewer**, due date, priority, status, verdict, check-in/check-out.
- **Integrated version & configuration management** is the headline:
  "100% audit-proof", revision-safe results, full traceability
  requirements ↔ tests ↔ executions ↔ defects. Which exact spec version an
  execution ran against is a first-class fact.
- **Static analysis modules** check process conventions: 4-eye-principle
  violations, incomplete test cases, unfinished test sequences (error/warning
  severity) — lint for your testware.

### Collaboration
- No comment threads; collaboration is structural: task assignment, reviewer
  per element (dual control), check-in/check-out locking, filters like "reviews
  due in the next five days". This is the governance-first pole of the
  spectrum.

### Manual execution
- **iTORX execution assistant** (v4.0: a PWA — previously a Java app): guided
  stepwise manual execution; claims 24% faster manual execution via keyword
  driven testing. Execution statuses per case: not planned / planned /
  assigned / running / skipped / executed–to verify / executed–FAIL /
  executed–PASS. Defects link to test cases **and test steps**; bug retests
  hang under the affected executions.

### Data model (inferred)
- Versioned specification objects with check-in/check-out (optimistic/pessimistic
  locking), configuration/variant dimension on every object, execution records
  referencing the exact spec version + variant + parameter set, reviewer fields
  + verdicts with 4-eye enforcement by analysis jobs.

### AI features
- **Open-source AI bridge: `imbus/testbench-ai-service` (Apache-2.0, Python)** —
  an async REST service connecting TestBench to external LLM providers
  (OpenAI, Azure OpenAI, Anthropic, or bring-your-own `LLMClient`). Agents:
  **test case set reviews, description generation, defect explanations**,
  custom agents supported; YAML/Jinja2 prompts with per-project overrides;
  JWT auth against the TestBench API. Marketing page frames AI as assistance
  for design/execution, not autonomous testing. A proprietary vendor shipping
  its AI layer as an Apache-2.0 BYO-key sidecar is the most self-host-friendly
  AI pattern seen in this scan.

### Takeaway for us
TestBench is the audit maximalist. Two ideas travel well: **executions must
reference the exact case version they ran** (that's what makes results
revision-safe), and **convention checks as lint jobs** over the testware corpus
(incomplete cases, unreviewed changes) are cheap to build on an audit plane and
nobody else in this scan has them.

---

## Cross-tool comparison

| Dimension | QuAck | TestCollab | QA Touch | TestBench | Testorama today |
| --- | --- | --- | --- | --- | --- |
| License | Apache-2.0 + paid cloud | Proprietary SaaS (private deploy = Enterprise) | Proprietary freemium SaaS | Proprietary (AI bridge Apache-2.0) | Open, self-hosted Go binary |
| Case authoring | steps+preconditions | steps, reusable steps, datasets, data tables | steps, shared step library, BDD | keyword sequences + parameter tables | none (observed cases) |
| Versioning | none | revisions + diff + revert (paid tier) | case + **step-level** versions, diff (paid tier) | integral, audit-grade, config-managed | none (audit plane records field edits) |
| Custom fields | attributes (facets) + properties | admin-defined on 4 entity types | cases + runs, **values per result** | custom fields + markers + variants | none |
| Review/approval | none | optional/mandatory, primary/secondary, groups, comment merge | 4 statuses + timeline | reviewer per element, 4-eye lint, check-in/out | reviewer role exists, no states/decisions |
| Comments | basic (was WIP) | @mentions, notifications, per-plan grid column | basic + result comments | none (structural instead) | rich (mentions missing) |
| Manual runs | pass/fail/broken/skip, parallel-safe | per-step or per-case, per-iteration evidence, time tracked | stepwise, per-result fields, defect-from-step | guided iTORX, verdicts, step-linked defects | none |
| Evidence | — | files per step + per iteration | screenshots per result | execution logging, step-linked defects | comment attachments + blob plane only |
| Organization | runtime attribute trees (suites = queries) | hierarchical suites + filters | module tree + tags | topic trees + filters + variants | RSQL + saved filters + virtual projects |
| AI | none | CoPilot, human-in-the-loop approvals, MCP | prompt/Jira/BRD/Figma→cases, Android-MCP recording, MCP | OSS BYO-LLM agent sidecar | MCP server exists |

## What Testorama should adopt

Ordered by retrofit pain, which is the scan's real lesson: every vendor walls
exactly these behind the top paid tier.

### 1. Authored-case versioning [DB-EARLY]
When the manual case spec entity arrives, it must be born versioned — adding
versioning after cases accumulate is the single most expensive retrofit in this
domain (TestCollab and QA Touch both sell it as the premium feature for that
reason).
- Schema: immutable version rows `(case_id, version, title, preconditions,
  steps[], fields snapshot, author, created_at)`; current spec is a pointer,
  never a mutable blob. QA Touch's step-level history argues steps live in the
  version row as an ordered list, so step diffs are computable.
- **Manual run results must reference the case version they executed**
  (TestBench's audit-grade rule) — this column is impossible to reconstruct
  later and is what makes historical runs trustworthy.
- Diff/revert UI is [UI]; revert-as-reviewable-operation is §3. Our audit plane
  already stores field-level before/after (case-collaboration spec), so the
  changelog VIEW generalizes to a version-history read model for free.

### 2. Custom field definitions + values [DB-EARLY]
- Schema: per-project/space field definitions `(key, type, enum values,
  applies_to)` + value rows per entity — NOT columns. TestCollab scopes fields
  to entity type; QA Touch additionally stores **run-field values per result**;
  the definition→entity→(result) chain must exist in the first migration or
  historical results lose their captured values forever.
- Filter plumbing: custom fields must join the RSQL surface day one (we already
  filter `owner==`, `comment==`; fields follow the same path). Admin-only
  management (both vendors' choice) matches our RBAC lane.
- UI editors/pickers are [UI].

### 3. Review/approval state machine + decision log [DB-EARLY core, UI later]
- Schema: review state on the case version (`draft → in_review → approved /
  rejected → re_verify` — QA Touch's four states + TestCollab's send-for-review
  shape), plus an append-only decision table `(case, version, reviewer,
  decision, comment, created_at)`. Decisions are audit rows; our audit plane and
  outbox events already give the audit/event halves for free.
- The DB-EARLY part is small (state column + decision table); reviewer groups,
  primary/secondary fallback chains, mandatory-vs-optional project policy, and
  review-comment merging are [LATER] governance polish (TestCollab ships them
  but only at Elite tier).
- Synergy: the same state machine is the **human-in-the-loop gate for
  AI-generated cases** (TestCollab's CoPilot pattern) — build once, use for
  humans and agents.
- TestBench's **convention-check lint jobs** (unreviewed changes, incomplete
  cases) become a cheap reconcile-style job over the decision log — [LATER],
  and a differentiator nobody but TestBench has.

### 4. Manual run execution model + evidence capture [DB-EARLY rows, UI heavy]
- Schema: manual run → assignment/claim rows (QuAck's parallel-safe execution:
  two testers must not stomp each other; claim semantics are a table decision),
  per-case execution rows with **status enum incl. blocked/hold** and
  **per-step status + actual-vs-expected + comment** (QA Touch stepwise,
  TestCollab per-step-or-per-case), and **evidence = attachment refs on the
  execution/step rows**. Our content-addressed blob plane + ledger refcounting
  already solves the hard storage part — evidence rows just hang off executions
  the way comment attachments hang off comments (missing-blob honesty rules
  apply verbatim). Per-iteration result rows (TestCollab datasets) fold into
  this: one result row per (case version × dataset iteration).
- Time-per-test capture is one column, cheap now, unrecoverable later — include
  it.
- The stepwise execution UI, defect-from-failed-step linking (our
  `defect_occurrences` + tracker links already exist as targets) are [UI].

### 5. Attribute-driven organization [DB-EARLY-light + UI]
- QuAck's insight: suites are saved queries over faceted attributes. We already
  have saved filters + RSQL + virtual projects; add **multi-valued attribute/
  tag rows on cases** (definition table from §2 doubles for this) and a
  grouping-preset UI that builds a runtime tree from attribute keys. No
  containment table, no tree surgery, no copy-on-move — deliberately.

### 6. Mentions + collaboration polish [UI]
- @mentions in comments with notification fan-out (TestCollab) rides the
  existing comment + notify (`internal/notify`) + live (`internal/live`)
  layers; comment-count/latest-comment columns in grids are pure [UI].
  QA Touch's per-step expected/actual accordion and TestCollab's 5-minute
  edit window are good UX precedents.

### 7. AI: BYO-LLM agent bridge over MCP [LATER]
- TestBench's pattern fits us best: a separate, open, pluggable-provider AI
  sidecar (agents: case-set review, description generation, defect
  explanation) authenticating against the main API — no cloud lock-in, matches
  our self-hosted law and the existing `internal/mcp` server. QA Touch's
  emulator-recording → manual test case skill is the creative high bar, and
  TestCollab's bulk accept/reject approval UX is the interaction model. All
  gated by §3's review workflow.

### Explicitly not adopting (watchlist)
- Keyword-driven test composition and parameter-table test design (TestBench):
  powerful but a different product religion; revisit only if manual authoring
  succeeds wildly.
- Variant management as a first-class dimension (TestBench): virtual projects +
  attributes cover 80% for now.
- True real-time co-editing: nobody in this scan actually ships it; live layer +
  claim rows (§4) give honest concurrency instead.

## Sources

- QuAck: github.com/greatbit/quack (repo, README, wiki: Testcases/QuAck pages),
  softwaretestingmagazine.com overview, saasworthy.com listing,
  cloud.testquack.com
- TestCollab: testcollab.com (/, /features, /pricing, /test-management-tool,
  /changelog, /llms-full.txt, blog 2026-05-11 release week, Claude Code MCP
  post), help articles: custom-fields, test-case-versioning,
  enabling-reviews-approvals-for-a-project, viewing-test-case-details-comments-
  and-history, managing-comments-added-during-test-execution
- QA Touch: qatouch.com (/, /features/, /features/test-case-review-management/,
  /features/stepwise-execution/, /features/test-management-software/),
  help.qatouch.com docs v2 (testcaseversion, testruncustomfield,
  custom-field-Import, testRun, auditlog), trust.qatouch.com (Product Service
  Specifications), release.qatouch.com (2.6.8), Playwright integration blog
- TestBench: testbench.com (/, /all-features/test-management/, /imprint/,
  /ai-assistance/, /testbench-4-0-… post, /latest-versions/), imbus.de
  TestBench pages, github.com/imbus/testbench-ai-service,
  augmentcode.com/tools/15-best-open-source-test-management-tools (listicle,
  flagged unreliable)
- Testorama repo: openspec/specs/case-collaboration/spec.md,
  openspec/specs/case-layer/spec.md, internal/case/doc.go,
  internal/db/migrations/ (00003, 00005, 00006, 00014, 00024, 00025),
  internal/live/, internal/mcp/
