## Why

User's Allure TestOps reference round (screenshots + walkthrough): the nav vocabulary
and project flow should match what TestOps users expect; the filter builder should be
the chip-based pattern (TestOps and the PoC's proven UX); the defects overview should
carry TestOps-depth provenance and per-launch health bars.

## What Changes

- Nav restructure: **Test cases** (first item), **Test runs**, **Defects** (tabs:
  Open defects / Queue / Mutes), Reports, Settings; Dashboards slot reserved.
  **Live nav item REMOVED** (user decision — the live-updating Test runs table
  covers it; the SSE store stays).
- **URL vocabulary matches the CLI** (user decision): `/p/{project}/testruns/...`,
  `/p/{project}/testcases/...`, and the report viewer becomes
  `/testreport/{launch}/...` (replacing `/report-viewer/). **NO legacy
  redirects — alpha, nothing released** (user decision): rename in place, update
  every internal link + docs reference. API paths keep `launches` (Allure-format
  lineage, documented alias). One vocabulary everywhere: plural in URLs AND CLI
  (testo test runs == /testruns/) — GitHub/K8s/Stripe convention; list and
  detail share the segment (/testruns + /testruns/{id}).
- **Metrics: no separate nav item in v1** (user decision) — metric presence is a
  filter/badge on Test cases (`has metrics`), the case detail carries the
  metrics tab (metric slice 2); a dedicated Metrics/Dashboards view ships with
  the Dashboards slot later.
- Project flow: landing screen selecting a project when none in URL (>1 project:
  picker; 1 project: auto-redirect); prominent project selector in the top bar
  (breadcrumb-style, TestOps pattern).
- **Filter builder rewrite** (replaces current FilterBar affordance): chip pairs
  (field chip + bright value chip), `+` adds, popover per chip = search + checkbox
  value list + "No value" toggle + Filter conditions submenu (AND/OR); free RSQL
  stays as power mode. Same suggest API underneath.
- **Defects overview depth** (extends the master-detail pane): per-launch stacked
  red/green health bars, "created from launch X / last found at launch Y"
  provenance lines, Open|Closed lifecycle tabs, inline affected-cases counts,
  sortable columns, bulk-select.
- DESIGN.md: shared-status-dialect position documented (Allure-true colors are
  deliberate; own-identity via teal accent + type) + one teal-emphasis pass
  (nav/empty-states).

## Capabilities

### New Capabilities
- `ui-nav`: TestOps-informed navigation vocabulary, project flow, chip filter
  builder, defects overview depth
