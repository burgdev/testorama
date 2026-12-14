# The fable deep-review plan (opus-reviewed 2026-11-13)

## The verbatim brief (pasted into EVERY fable lane, in this order)
1. Project context: Testorama is a self-hosted, Allure-native
   test-results platform: Go single static binary (SQLite default,
   Postgres optional), embedded Allure-compatible viewer, Vue 3 SPA,
   TUI + CLI, MCP for AI agents. Teams send results (Allure JSON, JUnit,
   OTR, plugins; CLI, CI, remote import); Testorama stores them per
   org/space/project and gives dashboards, the two-panel report (tree +
   detail: history, matrix, retries, compare), triage/defects, cases,
   milestones, RSQL filtering, SSE live, RBAC. Product truth PRODUCT.md;
   design law DESIGN.md; parity oracle the vendored AWESOME report.
2. The owner's mandate: the three proposal.md quotes, verbatim.
3. Product laws that bound findings: vocabulary (testrun/testcase only),
   Allure parity (reuse @allurereport/web-components), DESIGN.md
   tokens, raw SQL no ORM, single binary.
4. This block's card (below) + the Block 0 strategy (from block 1a on).
5. Prior blocks' verdict lines + open cross-block findings (≤1 page).

## Run order (highest value first for a young product)
0 → 1a → 2 → 4 → 3 → 1b → 5 → 6.
Mobile/IA law first (it reshapes every surface); then the core journey
users actually touch; the design system while surface findings are
fresh; security before more surface grows on it; architecture; the
secondary surfaces against the settled patterns; perf with the known
numbers; the CLI/TUI edges last.

## The blocks (one fable lane each)

### Block 0 — Mobile + information-architecture strategy (FIRST)
Why first: it reshapes every surface review ("does this work at 390?"
needs a rule to judge against). Evidence: the full 390 + 1440 sweep
(one theme), App.vue shell, router, the two-panel report layout.
Ask: breakpoints; per-surface pattern (stack / drawer / sheet /
horizontal-scroll / reduced); what functionality reduces vs. what must
stay visible; nav model on mobile; the refactor list ranked by cost.
Output: block-0-strategy.md = the mobile law later blocks review against
(→ spec delta; refactor lanes follow the normal pipeline).

### Block 1a — Core journey: upload → testrun → report → triage
Zone: TestRuns*, TestRunReport*, Report*, Defects, BareAttachment,
LoginView, AppLanding + their components; first-run / empty / error states.
Focus: does each step do its job simply; advanced features reachable
without clutter; Allure-parity pairs (ours vs awesome, same run).

### Block 1b — Secondary surfaces
Zone: Cases*, CaseMetrics, Milestones, Dashboards*, Compare*, Space,
Storage, Settings (orgs/spaces/RBAC/tokens/integrations admin).
Focus: same as 1a + consistency with 1a's patterns (filters, tables).

### Block 2 — Design system + accessibility
Zone: web/src/styles, tokens, shared components, DESIGN.md.
Evidence: light+dark pairs, focus/hover/open-overlay captures,
token-lint output. Focus: token discipline, contrast both themes,
keyboard paths, focus rings, motion + reduced-motion, copy laws.

### Block 3 — Server, API + extension architecture
Zone: internal/{query,ingest,server,db,reports,live,ops,importfmt,
offline,notify,tracker,vcs,schedule,triage,case,snapshot,storage},
internal/{mcp,plugin,plugins}, plugins/, cmd/*, api/openapi-v1.json,
migrations. Focus: layering, query compiler, ingest pipeline, API
shape consistency + errors, MCP tool design, plugin contract, the
offline report export, embed strategy.

### Block 4 — Security (adversarial)
Zone: internal/{auth,orgs,netguard}, route scoping, SSRF (remote
import, notify/tracker webhooks), CSP, attachments + offline export,
plugin isolation, MCP tool authz. Evidence: threat model + prior audit
findings. Focus: audit-fixed classes stay fixed; what audits missed;
each must-finding names an adversarial test.

### Block 5 — Performance
Zone: storage programs, usage precompute, FTS, query paths, SSE
fan-out, bundle. Evidence: the known p95s (view 2.2s / 25k files,
usage 22.7ms), bundle sizes, DB stats on the big fixture, SQLite vs
Postgres plans for the hot queries. Focus: next bottleneck, memory
posture, bundle budget, mobile payload.

### Block 6 — CLI + TUI journey + docs
Zone: internal/{cli,commands,tui,apiclient,config}, cmd/testo-client,
docs/. Evidence: recorded terminal sessions (login → upload → verify;
TUI dashboard), docs build. Focus: the human CLI/TUI journey, error
messages, docs honesty vs. the shipped behavior.

## The evidence pack (built before Block 0; one capture serves all)
1. scripts/screenshot-sweep.mjs: every route × light/dark × 1440x900
   /390x844 × state (populated, empty, error; loading where it shows)
   + scripted interactions (overlay open, focus, hover) →
   .review/screens/<route>-<state>-<theme>-<vp>.png + manifest.json
   (route → view file → screenshots → block).
2. A seeded demo dataset (just demo) so screenshots are realistic and
   reproducible; the same seed for re-shows.
3. API: openapi summary (endpoints by tag) + 5–10 recorded traces of
   the core journey (request/response, trimmed).
4. Numbers: bundle report, perf p95s, DB row counts / index list.
5. Intent: PRODUCT.md, DESIGN.md, the threat model, the relevant docs pages.

## Context budget (fable lanes)
Per round: brief (≤2 pages) + block card + ≤40 screenshots (pairs,
chosen via the manifest) + the zone's file list; fable reads the code
itself. If a block overflows, split it (as 1a/1b) rather than trim the brief.

## The iteration protocol
- Findings: `B<n>-<id> | must/should/nice | surface/file | problem |
  proposed fix | owner-decision? y/n`.
- Round: fable reviews → we fix (normal lane pipeline) or answer each
  ID → re-show ONLY the changed evidence + the ID diff → fable re-reviews.
- Happy = a verdict line fable writes itself, recorded at the top of
  block-N-fable.md: `VERDICT: HAPPY (round k) — open: <IDs deferred>`.
  Must-findings must all be closed; should/nice may defer only with
  the owner's sign-off (recorded verbatim). Cap: 3 rounds, then the
  remainder goes to the owner as BLOCKED with fable's wording.
- Product decisions go to the owner verbatim, never silently dropped.
  Cross-block findings get logged and handed to the owning block.

## Mobile (rule)
Block 0 sets the law; refactor lanes implement it; every later
surface block checks against it. Desktop never regresses (the 1440
pairs before/after are the gate); mobile shows everything, and
functionality may reduce.

## The delegation ruling (owner, 2026-11-13, verbatim)

> "Let fable decide future decisions, i am away for many hours"

While the owner is away, fable's judgment STANDS for product decisions
(soft answers firmed — e.g. D3; new calls in any block; deferrals
beyond should/nice). Everything fable decides is recorded verbatim in
the block docs with a `FABLE-DECIDED:` prefix for the owner's review
on return. Nothing sits owner-BLOCKED during the absence; the board
runs autonomously per the pipeline.

## The advisor protocol (owner ruling, 2026-11-14, verbatim)

> "Can u improve token usage for fable? You can do the heavy work,
> fable is advisor .."

The blocks flip to advisor mode: the ORCHESTRATOR (or a cheap zai lane)
does the heavy reading and writes a compact evidence digest (the
surface summaries + file:line citations + verbatim excerpts of the
critical code + the prior findings' closure state). Fable receives the
digest and JUDGES it — spot-checking only the excerpts it distrusts,
never bulk-reading the repo. Fable's window spends on judgment, not
ingestion. Digest per block: block-N-evidence.md, capped ~400 lines.
