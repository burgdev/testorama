/**
 * Router: project-scoped paths so every view is shareable by URL.
 * / redirects to the first visible project once /api/v1/projects resolves
 * (kept in the route guard, not a component, so deep links never bounce).
 */
import { createRouter, createWebHistory } from 'vue-router'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'root', component: () => import('@/views/RootRedirect.vue') },
    {
      path: '/p/:project/testruns',
      name: 'testruns',
      component: () => import('@/views/TestRunsView.vue'),
    },
    {
      path: '/p/:project/testruns/:testrunId',
      name: 'testrun-detail',
      component: () => import('@/views/TestRunDetailView.vue'),
    },
    // The singular /testrun/<id> guess (QA repro: hard-navigated deep link
    // 404'd) redirects to the canonical plural route instead of falling
    // through to NotFound — the URL bar updates, share links normalize.
    {
      path: '/p/:project/testrun/:testrunId',
      redirect: (to) => ({ name: 'testrun-detail', params: to.params }),
    },
    { path: '/p/:project/live', name: 'live', component: () => import('@/views/LiveView.vue') },
    { path: '/p/:project/triage', name: 'triage', component: () => import('@/views/TriageView.vue') },
    { path: '/p/:project/testcases', name: 'cases', component: () => import('@/views/CasesView.vue') },
    {
      path: '/p/:project/testcases/:caseId',
      name: 'case-detail',
      component: () => import('@/views/CaseDetailView.vue'),
    },
    { path: '/p/:project/reports', name: 'reports', component: () => import('@/views/ReportsView.vue') },
    { path: '/settings', name: 'settings', component: () => import('@/views/SettingsView.vue') },
    { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/views/NotFoundView.vue') },
  ],
  scrollBehavior() {
    return { top: 0 }
  },
})
