# Competitive scan: what Testorama should adopt (and what not)

Status: Synthesized (orchestrator) from five scout reports —
scout-classics.md (Kiwi TCMS, TestLink, Squash TM), scout-reporting-rivals.md
(Allure TestOps, Qase, Zebrunner), scout-collab-manual.md (QuAck, TestCollab,
QA Touch, TestBench), scout-saas-enterprise-ai.md (TestQuality, Tuleap, RF
tools, Testkube, AI-native), scout-katalon-deep.md (Katalon True). Sources
linked per-report. Scope law (user): report management, learnings, reporting,
AI — NEVER running/building tests.

## Where we already win (the scouts' verdict)

1. **Ingest-time aggregates + live verdicts** beat TestOps (dashboards see
   nothing until a launch closes) and Qase (no live at all).
2. **The fingerprint/defect model** (auto signatures, confidence tiers,
   overrides, the no-resurrection lifecycle) beats TestOps's hand-written
   regex rules, Qase's nothing, and Zebrunner's unconfirmed message-hash
   grouping (ours groups AND confirms with a human workflow).
3. **case_aggregates** (exact p50/p95, windowed flaky%) beats their
   per-case stored stats; our RSQL + query-builder v2 beats QQL and
   TestOps's AQL in expressiveness.
4. **Self-hosted single binary, AGPL, no seat math** vs TestOps $39/user/mo
   (min 5 seats, 1-yr term) / Qase $35+ / Squash €4k-87.5k/yr.

## The adopt-list, ranked (DB-EARLY first — the fresh-schema law makes these
the time-sensitive decisions; rbac owns internal/* until it lands)

### Tier 1: schema foundations (ONE change, lands after rbac)

1. **[DB-EARLY] Milestones/releases** — all 5 scouts independently flagged
   it. Minimal Qase-shape: project-scoped entity (name, dates, status) +
   nullable `testruns.milestone_id`. Tuleap-style ordered verdict
   computation (failed > blocked > not-run > passed). NOT test plans.
   What's expensive later: history keyed to it (duration reports,
   coverage snapshots) needs the FK while data accumulates.
2. **[DB-EARLY] Daily run-grain rollup** (`analytics_daily`: project × day
   × status/verdict counts, duration sums, new/known fails, gate
   outcomes, optional promoted property). Zebrunner materializes per
   period; we aggregate raw rows per widget query — and once retention
   prunes results, pre-rollup history is gone forever. This is the
   single highest-regret-if-skipped item.
3. **[DB-EARLY] Result-grain known-issue projection** — either the
   verdict-time known/new projection stored on test_results (Zebrunner's
   KNOWN_ISSUE: one-index pass-rate buckets + a five-status widget family
   for free) or commit to the indexed EXISTS probe. Decide NOW while
   cnt_known_fails semantics are fresh.
4. **[DB-EARLY] Message-key index on test_results** — Zebrunner stores
   MESSAGE_HASH_CODE per execution for UNCONFIRMED failure grouping. We
   group only post-fingerprint-confirmation; the cheap message-key index
   feeds the "failures by reason" surface + the Katalon-style automation
   error patterns report pre-confirmation.
5. **[DB-EARLY] Computed quality signals, stored** (Katalon): PFS
   flakiness (0.0-1.0, flip rate + retry rate + uncertainty bands
   0.2/0.8) + smart tags (slow = own-history P95/P99, new-failure,
   always-fail; 30d/5-exec defaults) + P50-per-case — computed on
   ingest/rollup and stored, not on-the-fly. Our flaky_pct exists; this
   extends it to the Katalon math.
6. **[DB-EARLY] Failure category taxonomy** — the 8-value enum
   (AUT/Script/Data/Automation/Integration/Config/Environment/Other) on
   defects (Katalon's Common Automation Errors dimension). Additive
   column; feeds the error-patterns report + the AI triage seam.
7. **[DB-EARLY] Requirement version-pinning + verification state** —
   requirement_revision rows + coverage links pinning the version +
   verified-at-run/failed-at-run state (TestLink's 20-year lesson:
   unversioned links rot on the first edit; Squash's sprint verification
   turns coverage into a release-readiness signal).
8. **[DB-EARLY] Typed custom-field seam** — field-registry + typed-value
   rows (or typed JSON + projection indexes) on results/cases. Reserve
   the seam + RSQL plumbing day one; UI later. NOT TestLink's
   four-context split.
9. **[DB-EARLY] Case versioning + review states** — immutable version
   rows with results pinning the executed version (the paywall feature
   of both collab SaaS rivals); review state machine
   (draft→in_review→approved/rejected→re_verify) + append-only decision
   log on the existing audit plane. Doubles as the AI-approval gate.

### Tier 2: UI surfaces (over data that exists or arrives with Tier 1)

- Stability-score badges + flaky/slow/new-failure marks in the run grid
  + execution-time deviation chip (>2× vs case average — free from
  case_aggregates)
- Execution-history card strip (last-10 per case — the most-copied
  per-test surface across all three rivals)
- "Failures by reason / automation error patterns" report + widget
  (representative message, occurrence count, since, drill-down)
- Test Case Health view (failure rate, PFS, median duration — over the
  Tier-1 signals)
- Duration-analysis view (avg/median/P95 histogram → click interval →
  filtered table)
- Release-readiness dashboard template + milestone-scoped trends +
  contributing-widget highlighting (Katalon's pattern) + public share
  links (Qase's stakeholder pattern — rides the dashboard slice-E share
  work)
- Status matrix (case × run grid) + "latest result per case" as a
  saved-query preset (TestLink ships SQL views for exactly this)
- Coverage dashboard with per-requirement drill-down + expected-coverage
  targets
- AI Insight button on dashboards/reports (context-aware NL Q&A over
  the current view/scope/filters + follow-up suggestions — Katalon's
  Insights) + AI Briefing (3-part release summary: snapshot/risk/
  recommendations) — both ride the MCP/plugin seam

### Tier 3: [LATER] deliberate deferrals (seams noted)

- Write-path MCP tools + computed insight tools (Katalon ~60 tools vs
  our 12; Qase + Testkube ship MCP too — the moat is context depth, not
  MCP existence; our fingerprints/defects/verdicts are the context
  nobody else has)
- Agent-driven triage with evidence-exposing answers + skills packaging
- BYO-LLM agent bridge over internal/mcp (TestBench's Apache-2.0
  sidecar pattern)
- Environment registry + property-matrix fan-out (only if planned runs
  ever exist; automated ingest already carries env as labels)
- Manual test-case authoring / manual execution model — REAFFIRMED
  NON-GOAL per the scope law (the collab scout's DB-EARLY rows for
  manual runs are recorded in its report should the positioning ever
  change; the case versioning + review states above are the seams that
  keep that door open without building it)

### Explicit anti-adoption (the scouts' warnings)

- Stored-SQL widgets (TestOps) — injection surface + dialect lock
- Close-gated analytics (TestOps launches invisible until closed)
- Boolean flaky flags (Qase's is_flaky) — our windowed flaky_pct is
  strictly richer
- 30-day dashboard caps (TestOps)
- TestLink's four-context custom-field value-table split
- Open-core license splitting (Squash's €4k-87.5k plugin wall) —
  AGPL-all-or-nothing is the positioning

## Sequencing proposal

- **add-analytics-foundations** (Tier 1, items 1-8): ONE change behind
  rbac — the fresh-schema ruling applies (base migration edits, no
  deltas). Estimated the biggest schema change since orgs.
- **add-case-lifecycle** (Tier 1, item 9): versioning + review — rides
  after the defect-view program lands (S1-S5 in flight).
- Tier-2 UI items ride the dashboard program's remaining slices (D/E)
  + widget template additions; the report surfaces are new views.
- The Katalon-deep report's "runner-side AI-verdict output contract"
  idea: ingest-compatible LEARNINGS from external AI runners — a format
  doc + a plugin example, never a runner.
