# add-spaces-first-class: tasks

## 1. The URL law (routes + the reversed redirect)

- [x] 1.1 Every project-scoped route moves under
      `/spaces/:spaceId/projects/:project/…` (routes.ts: the dashboards
      shell + children, board-widget, cases/case-detail/case-metrics,
      testruns, testrun-report/testrun-compare/report-external,
      compare-mode/compare-results, defects/defect-detail, milestones,
      the project-home and both in-table redirects carry the segment)
- [x] 1.2 The c21ece6 redirect is REVERSED: the spaced catch-all record
      is removed (space-scoped paths resolve directly) and
      `/projects/:pathMatch(.*)*` mounts ProjectSpaceRedirect, which
      resolves the project's own space from the visibility-scoped
      listing and replaces onto the spaced URL (path, query and hash
      preserved; unknown projects degrade to `general`)
- [x] 1.3 `web/src/lib/spaceNav.ts`: the segment law (GENERAL_SPACE,
      spaceSegmentOf, useSpaceNav's projectParams — the current URL's
      segment for same-project navigation, data-derived otherwise;
      tolerant of router-only mounts)

## 2. Internal navigation

- [x] 2.1 Every router-link / router.push onto a project route carries
      the space segment (App.vue rail + crumbs + switchers; the views:
      AppLanding, ProjectHomeRedirect, ReportRedirectView, SpaceView,
      DashboardView, the dashboards cluster, TestRuns/Report/Compare,
      Cases/CaseDetail/CaseMetrics, DefectsView + the defects
      components, the compare views, the report components)
- [x] 2.2 reportUrls.ts: reportRoutePath / resultReportPath /
      externalResultPath gain the space segment (default `general`);
      every caller passes the known space
- [x] 2.3 comparePicker.ts builders accept the space segment; callers
      pass it (RunsSurface, DefectComparePicker)
- [x] 2.4 API calls unchanged (project IDs direct); the server's 301
      redirect untouched

## 3. The selector

- [x] 3.1 The rail's space selector above Dashboards (expanded: a
      labeled select in the rail's control grammar; mini: the `boxes`
      icon button + dropdown), rendered exactly when the listing spans
      more than one space; the current space marked (route segment,
      project-derived for slug-healed URLs)
- [x] 3.2 Switching navigates to the space landing (`space` route);
      SpaceView maps the reserved `general` segment to the ungrouped
      scope (the default space is a real landing)
- [x] 3.3 The `boxes` icon joins the TorIcon registry (the space
      concept; allureIcons has no container glyph)

## 4. Tests + specs

- [x] 4.1 spaceRouting.spec.ts: the route-table law (every
      project-scoped name resolves spaced), the reversed redirect
      (own space, general for ungrouped/unknown, path/query/hash
      preserved, the bare project landing), spaceSegmentOf
- [x] 4.2 spaceSelector.spec.ts: renders above Dashboards when >1
      space, hidden at one space, general counts as a space, the
      current space selected, switching opens the space landing
- [x] 4.3 The neighbor specs updated for the space prefix (route,
      navigation, shell, dashboard, defects, report families)
- [x] 4.4 specs/spaces + specs/ui-shell deltas (this change)
