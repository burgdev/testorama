# Design — the topic taxonomy and the merge

Method: all 92 capability dirs were digested (Purpose + every
requirement header), and every ambiguous dir was read in full before
placement (link-templates, grouping-presets, state-snapshots,
offline-report, config-ux, static-ui, scheduling, demo, js-actions,
plugin-ui, api-vocabulary, defect-automation, tracker-security). The
taxonomy follows the owner's sketch (TUI; Web UI per surface; API per
domain; the non-UI domains) filled out from content, not names.

## Laws applied

- **Dominant home, no splits.** No capability dir is split across
  topics (proposal rule 3): each of the 92 dirs lands whole in exactly
  one topic; where a capability spans topics, its secondary homes are
  named in the topic's source index.
- **Wording is the law.** Requirement blocks are copied verbatim; only
  the grouping moves. Verified per-requirement (normalized body
  equality), not just per-header.
- **One known duplicate.** `Report styles namespace` exists in BOTH
  `ui-refactor` and `report-surface`. They land in different topics
  (web-ui-shell vs web-ui-reports), so no within-spec name collision;
  the nothing-lost check counts occurrences (multiset), keeping both.

## The taxonomy — 24 topics, 578 requirements, 92 sources

Sizes are requirements counts. 15 topics sit inside the 20-100 target;
each below-20 topic is an owner-named domain or a crisp surface where
merging would blur (justifications inline).

| # | Topic | Reqs | Source capabilities (reqs) |
|---|-------|------|----------------------------|
| 1 | `tui` | 6 | tui-dashboard (4), offline-report (2) |
| 2 | `web-ui-shell` | 71 | ui-shell (43), ui-refactor (18), design-system (5), ui-complete (2), web-brand (2), ui-nav (1) |
| 3 | `web-ui-reports` | 41 | report-surface (28), reports (10), report-grouping (3) |
| 4 | `web-ui-compare` | 12 | compare (10), result-compare (2) |
| 5 | `web-ui-dashboards` | 26 | dashboards (26) |
| 6 | `web-ui-defects` | 40 | defect-view (23), triage-defects (17) |
| 7 | `web-ui-settings` | 15 | requirements-sources (7), settings-planes (6), link-templates (2) |
| 8 | `web-ui-query-builder` | 16 | query-builder (7), query-builder-v2 (7), grouping-presets (2) |
| 9 | `api-platform` | 4 | api-versioning (3), api-vocabulary (1) |
| 10 | `api-query` | 24 | query-api (17), live-events (4), typed-dimensions (3) |
| 11 | `ingest` | 43 | ingest (16), remote-import (18), tus-uploads (3), failure-projection (3), import-formats (2), volume-watcher (1) |
| 12 | `testruns` | 24 | deletion-hiding (9), gates (5), run-verdict (4), case-collaboration (4), case-layer (2) |
| 13 | `storage` | 33 | storage (16), storage-ops (9), run-artifacts (4), storage-quotas (2), fs-sharding (1), state-snapshots (1) |
| 14 | `server-ops` | 13 | scheduling (5), static-ui (4), observability (3), tls (1) |
| 15 | `security` | 39 | security-invariants (11), web-hardening (9), security-scanning (8), tenancy-isolation (5), dependency-policy (3), security-audit-skill (3) |
| 16 | `auth-tenancy` | 28 | auth-tenancy (16), virtual-projects (8), spaces (4) |
| 17 | `analytics` | 24 | analytics (7), milestones (7), metric-history (5), analytics-rollup (5) |
| 18 | `integrations` | 21 | ci-feedback (6), defect-automation (5), notifications (5), issue-tracking (4), tracker-security (1) |
| 19 | `cli` | 21 | cli-logging (4), thin-client (4), streaming-import (4), cli-git-capture (3), run-autodiscovery (3), watch-cli (2), cli-restructure (1) |
| 20 | `plugins` | 14 | plugin-system (6), plugin-platform (6), js-actions (1), plugin-ui (1) |
| 21 | `mcp` | 7 | mcp-server (7) |
| 22 | `config` | 7 | config-ux (3), config-ops (2), config-file (1), config-schema (1) |
| 23 | `ci-release` | 25 | ci-test-tiers (9), integration-hardening (5), project-scaffolding (4), dogfood-tests (3), ci-build-labels (2), ci-release (2) |
| 24 | `docs` | 24 | documentation (14), examples (6), docs-screenshots (3), demo (1) |

`spec-governance` (this change's delta) joins the tree as the 25th
spec at archive time — it is not one of the 92 merged sources.

### Placement rationale and secondaries

- **tui (6).** The only TUI content that exists. Under target but
  owner-named. `offline-report` lands here because its dominant half
  is `testo tui` offline mode; its result-document API requirement is
  noted as secondary to the API plane (the TUI consumes
  `/api/v1/.../results/{rid}/document`).
- **web-ui-shell (71).** The app shell, navigation spine, rail,
  projects landing, shared component laws (buttons, glyphs, tokens),
  AND the test-runs list surface (live run view, filterable list,
  last-runs strip, uploading state). `ui-shell` is the runs surface
  and the shell in one spec — its dominant home is the shell because
  the shell/nav/frame laws anchor it; the index notes the runs-list
  share. Secondaries: report-surface laws inside ui-refactor and
  ui-shell (→ web-ui-reports), spaces UI bits (→ auth-tenancy).
- **web-ui-reports (41).** The Allure report viewer: report-surface,
  reports, report-grouping. Merging compare in was rejected — reports
  are per-run surfaces, compare is cross-run.
- **web-ui-compare (12).** Under target; kept as its own crisp
  surface (the dispatch sketch names Compare). compare + result-compare.
- **web-ui-dashboards (26).** Exactly the dashboards change spec.
- **web-ui-defects (40).** defect-view (pure defect UI) + triage-defects
  (UI-dominant: registry, tabs, popovers, deep links — roughly 10 UI
  vs 7 engine requirements). The engine/API laws inside triage-defects
  (fingerprint matching, mute, MERGE verb, knob planes, pattern
  re-triage) are noted as secondary to the API plane. A separate
  `api-defects` topic was rejected: the API share of the defects
  domain lives inside triage-defects and cannot be split out without
  splitting a capability (forbidden by the dominant-home law).
- **web-ui-settings (15).** The settings system: planes, traceability
  sources, and link-templates (whose template variables ARE the
  settings-plane template variables; the engine requirement is noted
  secondary to the API plane). Under target; crisp owner-named surface.
- **web-ui-query-builder (16).** The one-filter-component-every-surface
  law is its own concern: query-builder + query-builder-v2 +
  grouping-presets (grouping pickers follow the same favorites/
  templates pattern). Secondary: hidden-properties settings row
  (→ web-ui-settings), saved-filter storage (→ settings planes).
- **api-platform (4).** Cross-cutting public-API laws (version
  resolution, fixture gate, deprecation, the testrun/testcase
  vocabulary). Folding them into any one domain would misplace laws
  that bind every domain; the tiny size is the honest shape.
- **api-query (24).** The RSQL read plane + its SSE live transport
  (live-events) + typed-dimensions (typed RSQL comparisons are the
  sharpest hook; the property/label typing also serves analytics and
  the settings registries — noted).
- **ingest (43).** Everything that puts results INTO the server:
  core ingest, remote URL import, tus resumable uploads, import
  formats, volume-watcher, failure-projection (ingest-time
  projections: message_key, defect_id snapshot, AI-verdict contract).
  Within 100; splitting remote-import out would separate the SSRF/
  caps laws from the lease/dedup laws they share vocabulary with.
- **testruns (24).** Run & case lifecycle: verdicts (run-verdict),
  quality gates, hide/purge (deletion-hiding — product hide
  semantics dominate; its purge-ladder requirement is noted secondary
  to storage-ops), and the case layer (case-layer aggregates +
  case-collaboration).
- **storage (33).** Blob/DB storage: core storage, storage-ops,
  quotas, fs-sharding, run-artifacts (secondary: ingest convention),
  state-snapshots (versioned state in blob storage; DR import).
- **server-ops (13).** Serving & running the server: static-ui (SPA
  serving, CORS, container), tls, observability (health/metrics),
  scheduling (the durable jobs tick; its `schedule.failed` alert
  event is noted secondary to integrations' notify plane). Under
  target; folding config in would blur file-config with ops.
- **security (39).** The security plane: invariants, web hardening,
  scanning gates, tenancy-isolation matrices, dependency policy,
  the security-audit skill. tracker-security rides with
  issue-tracking in integrations (its domain), noted here.
- **auth-tenancy (28).** Identity and isolation: keys/PATs/roles/
  org stamps (auth-tenancy), virtual-projects (WHERE-seam member
  views), spaces (the container/grant model). Secondary: spaces URL/
  admin UI bits live in web-ui-shell.
- **analytics (24).** The analytics plane: product telemetry
  (analytics — includes the TUI proxy lane, noted secondary to tui),
  milestones, metric-history trends, usage rollups.
- **integrations (21).** Everything that talks to external systems:
  CI check-run feedback, issue trackers (+tracker-security),
  notification channels, defect-automation (plugin on the event hook;
  its defect policies are noted secondary to web-ui-defects).
- **cli (21).** The `testo` command surface: structure, logging,
  git-capture, run autodiscovery, thin-client uploads, streaming
  import's `testo upload` handshake (server half noted secondary to
  ingest), the watch agent.
- **plugins (14).** The plugin platform: system (sidecars, tokens,
  heartbeats), platform (capability grammar, conversion, versions),
  js-actions, plugin-ui mounts.
- **mcp (7).** Owner-named; the MCP tool server + its OIDC lanes.
- **config (7).** The testorama.toml world: file, precedence/secrets,
  generated schema, `testo init` UX/dotfiles/[cli] section.
- **ci-release (25).** Building and releasing the repo: test tiers,
  integration hardening, bootstrap scaffolding, dogfooding, label
  gates, changelog/release automation.
- **docs (24).** The documentation site, screenshots, examples
  gallery, demo suite.

## File format of a topic spec

```
# <topic> Specification

## Purpose
<real purpose paragraph, >= 50 chars>

## Source capabilities

<one bullet per absorbed dir, in merge order:>
- `<dir>` — <N> requirements — <what it contributed> [— secondary: <note>]

## Requirements

<requirement blocks, verbatim, in source order: dir by dir, each
dir's requirements in their original file order>
```

The parser (openspec 1.2.0) reads only Purpose/Requirements sections;
the Source capabilities section is inert to validation and is the
provenance index the governance law requires.

## Verification (the nothing-lost method)

1. Snapshot the OLD tree: every `### Requirement:` header + its body
   (whitespace-normalized) per dir — 578 entries.
2. Build the NEW tree; extract the same multiset.
3. Assert: sorted multisets identical (every old requirement appears
   exactly once in the new tree, same wording, same count — the
   duplicate `Report styles namespace` pair lands twice, in two
   topics).
4. Per-topic counts table sums to 578; 92 old dirs removed; `git
   status` shows only openspec/specs/ churn.
5. `openspec validate --all --strict` green over the new tree
   (baseline before: 93/93).
6. Vocabulary gate: `grep -ri launch` over the tree minus
   archive/_work/node_modules/_site/vendor = 0.
