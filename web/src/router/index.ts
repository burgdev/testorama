/**
 * Router: createWebHistory instance over the shared route table
 * (router/routes.ts — the pure-data module tests rebuild their own
 * routers from).
 */
import { createRouter, createWebHistory } from 'vue-router'
import { routes } from './routes'
import { installLoginDoorGuard } from './loginDoor'

export { routes }

export const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  },
})

// The SPA half of the SSO front door (add-sso-onboarding task 4):
// client-side navigations to /login pass through the server door when
// single sign-on is configured. See router/loginDoor.ts.
installLoginDoorGuard(router)
