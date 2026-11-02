## 1. Structure

- [ ] 1.1 Nav rename + order (Test cases first, Test runs, Defects, Reports,
      Settings; Dashboards placeholder); Live nav item REMOVED (live table covers
      it); launch->Test runs UI-label mapping (API untouched); glossary line in docs
- [ ] 1.1b URL anatomy: /projects/{name} leads (replaces /p/{project}/);
      /projects = the selection landing; report NESTS:
      /testruns/{id}/report + /testruns/{id}/results/{rid}/report (replaces
      /report-viewer/ — NO redirects, alpha); every internal link + docs updated;
      deep links (?r=, hash routes) preserved; metrics presence badge/filter on cases
- [ ] 1.2 Project landing + top-bar selector prominence
- [ ] 1.3 Filter builder rewrite: chip pairs + popover (search/checkbox/No-value/
      conditions submenu); power-RSQL mode toggle; saved-filter + URL interplay
      preserved (single-navigation fix holds); component tests (popover flows)
- [ ] 1.4 Defects overview depth: launch health bars (red/green stacked),
      provenance lines, Open|Closed tabs, sortable + bulk-select
- [ ] 1.5 DESIGN.md shared-dialect note + teal-emphasis pass (nav/empty states)

## 2. Verify + ship

- [ ] 2.1 web-test + live browser both themes + screenshots; review, fix, commit
