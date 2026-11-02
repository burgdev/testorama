/**
 * Router: createWebHistory instance over the shared route table
 * (router/routes.ts — the pure-data module tests rebuild their own
 * routers from).
 */
import { createRouter, createWebHistory } from 'vue-router'
import { routes } from './routes'

export { routes }

export const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  },
})
