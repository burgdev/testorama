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
      path: '/p/:project/launches',
      name: 'launches',
      component: () => import('@/views/LaunchesView.vue'),
    },
    {
      path: '/p/:project/launches/:launchId',
      name: 'launch-detail',
      component: () => import('@/views/LaunchDetailView.vue'),
    },
    // The singular /launch/<id> guess (QA repro: hard-navigated deep link
    // 404'd) redirects to the canonical plural route instead of falling
    // through to NotFound — the URL bar updates, share links normalize.
    {
      path: '/p/:project/launch/:launchId',
      redirect: (to) => ({ name: 'launch-detail', params: to.params }),
    },
    { path: '/p/:project/live', name: 'live', component: () => import('@/views/LiveView.vue') },
    { path: '/p/:project/triage', name: 'triage', component: () => import('@/views/TriageView.vue') },
    { path: '/p/:project/cases', name: 'cases', component: () => import('@/views/CasesView.vue') },
    {
      path: '/p/:project/cases/:caseId',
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
