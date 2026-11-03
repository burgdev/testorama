## 1. Structure

- [x] 1.1 Nav rename + order (Test cases first, Test runs, Defects, Reports,
      Settings; Dashboards placeholder); Live nav item REMOVED (live table covers
      it); test run->Test runs UI-label mapping (API untouched); glossary line in docs
- [x] 1.1b URL anatomy: /projects/{name} leads (replaces /p/{project}/);
      /projects = the selection landing; report NESTS:
      /testruns/{id}/report + /testruns/{id}/results/{rid}/report (replaces
      /testruns/ — NO redirects, alpha); every internal link + docs updated;
      deep links (?r=, hash routes) preserved; metrics presence badge/filter on cases
      (badge deferred: the case list API carries no metric presence yet — lands with
      metric slice 2 / add-metric-history, per proposal)
- [x] 1.2 Project landing + top-bar selector prominence
- [x] 1.3 Filter builder rewrite: chip pairs + popover (search/checkbox/No-value/
      conditions submenu); power-RSQL mode toggle; saved-filter + URL interplay
      preserved (single-navigation fix holds); component tests (popover flows)
- [x] 1.4 Defects overview depth: test run health bars (red/green stacked),
      provenance lines, Open|Closed tabs, sortable + bulk-select
- [x] 1.5 DESIGN.md shared-dialect note + teal-emphasis pass (nav/empty states)

## 2. Verify + ship

- [x] 2.1 web-test + live browser both themes + screenshots; review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
      (web-test green 55/55; both-themes browser pass + screenshots under
      .demo/shots/; commit left to the orchestrator — parallel lanes share the tree)

## 4. Brand polish round (from the web-brand review — SHIP verdict, 10 findings)

- [x] 4.1 ResultReportPane tabs: roving tabindex + arrow keys + aria-controls
      (match FilterBar's keyboard bar)
- [x] 4.2 Dark row selection: neutral (not spring accent-bg-subtle) — green on
      a failed row reads passed-ish (design.md tension: note the deviation)
- [x] 4.3 Topbar per direction doc §3: breadcrumb + in-box global filter chips
      (PoC FilterInput pattern) + user chip (this lane's scope — brand lane cut it)
- [x] 4.4 @media print escape from body overflow:hidden (stack traces print)
- [x] 4.5 Light contrast: text-muted + skipped nudge over AA 4.5 (fix
      design.md values too); delete the dead --tor-control-radius alias
- [x] 4.6 Red chroma wall (dark failing rows): alpha-damp chart-fill ~75%;
      dark rail separation: stronger rail border
- [x] 4.7 Component tests for the new primitives: CounterBar order, StatusLabel
      fallback, ProjectsView redirect, nav collapse
