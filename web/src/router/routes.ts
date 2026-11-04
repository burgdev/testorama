/**
 * The route table as data — project-scoped paths so every view is
 * shareable by URL.
 *
 * URL anatomy (openspec add-ui-nav + add-ui-refactor, user decisions):
 *   /projects                     Dashboard (the promoted projects overview
 *                                 — health + recent runs; the app landing)
 *   /projects/{name}              project home → redirects to Test runs
 *   /projects/{name}/testruns     Test runs (+ /{testrunId} detail)
 *   /projects/{name}/testcases    Test cases
 *   /projects/{name}/defects      Defects (?tab=defects|queue|mutes)
 *   /settings                     key + theme + connection
 * The report VIEWER nests under its owner server-side
 * (/testruns/{id}/report, /testruns/{id}/results/{rid}/report — routes_reports)
 * and is never an SPA route: it opens in-place as the report dialog or
 * the per-result pane (add-ui-refactor — Reports is not a destination).
 * No legacy redirects: alpha, nothing released.
 *
 * meta.filterable marks the routes whose list reads ?filter= — the topbar
 * filter builder (App.vue) shows itself exactly there.
 *
 * This module is PURE DATA (no createRouter call): tests rebuild a real
 * router (memory history) from the SAME array to resolve nav targets
 * against the router's truth — the nav-link contract test: every
 * NAV_ITEM must land on its named route, never the catch-all. Route
 * NAME ≠ URL segment (cases → /testcases), so only the router itself can
 * build honest hrefs.
 */
import type { RouteRecordRaw } from 'vue-router'

export const routes: RouteRecordRaw[] = [
  { path: '/', redirect: { name: 'dashboard' } },
  { path: '/projects', name: 'dashboard', component: () => import('@/views/DashboardBoardView.vue') },
  {
    // project home: the default-dashboard redirect (M5) — a real landing
    // component (vue-router redirects are sync; the default check is a
    // fetch): ProjectHomeRedirect resolves the settings seam and replaces
    path: '/projects/:project',
    name: 'project-home',
    component: () => import('@/views/ProjectHomeRedirect.vue'),
  },
  {
    path: '/projects/:project/dashboards',
    name: 'dashboards',
    component: () => import('@/views/DashboardsView.vue'),
    meta: { filterable: false },
  },
  {
    path: '/projects/:project/dashboards/:dashboardId',
    name: 'board',
    component: () => import('@/views/DashboardBoardView.vue'),
  },
  {
    path: '/projects/:project/testcases',
    name: 'cases',
    component: () => import('@/views/CasesView.vue'),
    meta: { filterable: true },
  },
  {
    path: '/projects/:project/testcases/:caseId',
    name: 'case-detail',
    component: () => import('@/views/CaseDetailView.vue'),
  },
  {
    path: '/projects/:project/testcases/:caseId/metrics',
    name: 'case-metrics',
    component: () => import('@/views/CaseMetricsView.vue'),
  },
  {
    path: '/projects/:project/testruns',
    name: 'testruns',
    component: () => import('@/views/TestRunsView.vue'),
    meta: { filterable: true },
  },
  {
    path: '/projects/:project/testruns/:testrunId',
    name: 'testrun-detail',
    component: () => import('@/views/TestRunDetailView.vue'),
    // the run-detail view uses FULL WIDTH (work order: long tracebacks,
    // the matrix, wide tables need it — a sensible cap comes from the
    // design system's content-width, not the default 1440px centering)
    meta: { wide: true },
  },
  // The report style namespace (add-ui-refactor D0.4) is DEEP-ROUTE
  // mounted: the server serves the SAME SPA shell at these paths
  // (routes_reports.go), the router resolves the style view here. The
  // hash (#rid) and ?layout=single are the view's own semantics.
  {
    path: '/testruns/:testrunId/report',
    name: 'report-style',
    component: () => import('@/views/ReportStyleView.vue'),
  },
  {
    path: '/testruns/:testrunId/report/testorama',
    name: 'report-style-testorama',
    component: () => import('@/views/ReportStyleView.vue'),
  },
  {
    path: '/testruns/:testrunId/report/compare-awesome-testorama',
    name: 'report-compare',
    component: () => import('@/views/ReportCompareView.vue'),
    // bare: the dev parity harness renders WITHOUT the app chrome (no
    // sidenav, no topbar — App.vue serves the embed shell; the compare
    // view carries its own header + theme toggle)
    meta: { bare: true },
  },
  {
    path: '/projects/:project/compare',
    name: 'compare-results',
    component: () => import('@/views/CompareResultsView.vue'),
  },
  {
    path: '/projects/:project/defects',
    name: 'defects',
    component: () => import('@/views/DefectsView.vue'),
  },
  { path: '/settings', name: 'settings', component: () => import('@/views/SettingsView.vue') },
  // the login door (M2): bare-route mounted (own centered panel, no
  // sidenav/topbar chrome — the shell renders the embed shell for it)
  { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { bare: true } },
  // bare attachment viewer (attachment batch item 4): shareable, no shell
  {
    path: '/testruns/:testrunId/attachments/:hash',
    name: 'bare-attachment',
    component: () => import('@/views/BareAttachmentView.vue'),
    meta: { bare: true },
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFoundView.vue'),
  },
]
