/**
 * The route table as data — project-scoped paths so every view is
 * shareable by URL.
 *
 * URL anatomy (openspec add-ui-nav, user decisions):
 *   /projects                     the project-selection landing
 *   /projects/{name}              project home → redirects to Test cases
 *   /projects/{name}/testcases    Test cases (first nav item)
 *   /projects/{name}/testruns     Test runs (+ /{testrunId} detail)
 *   /projects/{name}/defects      Defects (?tab=defects|queue|mutes)
 *   /projects/{name}/reports      Reports
 *   /settings                     key + theme + connection
 * The report VIEWER nests under its owner server-side
 * (/testruns/{id}/report, /testruns/{id}/results/{rid}/report — routes_reports)
 * and is never an SPA route. No legacy redirects: alpha, nothing released.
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
import type { RouteLocation, RouteRecordRaw } from 'vue-router'

export const routes: RouteRecordRaw[] = [
  { path: '/', redirect: { name: 'projects' } },
  { path: '/projects', name: 'projects', component: () => import('@/views/ProjectsView.vue') },
  {
    path: '/projects/:project',
    redirect: (to: RouteLocation) => ({ name: 'cases', params: to.params }),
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
  },
  {
    path: '/projects/:project/defects',
    name: 'defects',
    component: () => import('@/views/DefectsView.vue'),
  },
  {
    path: '/projects/:project/reports',
    name: 'reports',
    component: () => import('@/views/ReportsView.vue'),
  },
  { path: '/settings', name: 'settings', component: () => import('@/views/SettingsView.vue') },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFoundView.vue'),
  },
]
