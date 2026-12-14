/**
 * The login door guard (add-sso-onboarding task 4): the SPA half of
 * the server's GET /login law (routes_oidc.go handleLoginDoor).
 *
 * Full-page loads of /login already hit the server, which 302s into
 * the OIDC flow when single sign-on is configured. CLIENT-side
 * navigation never did: the auth-guard bounce after an in-app 401
 * (App.vue onUnauthorized), the sign-in chip and sign-out all
 * router.push onto the login route, which rendered the local form
 * next to the SSO button. Two doors on one path. This guard sends
 * those navigations through the server door instead: a full-page
 * /login whose 302 chain is issuer-config-only, exactly the hand a
 * plain browser visit is dealt. The SPA names no issuer, builds no
 * authorize URL; it only hands the browser to the server's own door.
 *
 * The three shapes that keep the SPA surface, mirrored from the
 * server door:
 *   - ?sso=… (the callback landing): a finished or failed flow must
 *     never bounce back to the issuer;
 *   - ?local=1 (the local-form hatch): valid while local password
 *     logins exist; the shared probe answers configured=true only
 *     when the user login plane is on, which is that exact condition
 *     (lib/ssoDoor.ts);
 *   - single sign-on off, or the probe failed: the door is the SPA's
 *     own, exactly as before this change.
 */
import type { Router } from 'vue-router'
import { firstScalar, loginDoorUrl, ssoStatus } from '@/lib/ssoDoor'

/** install on the app router: every SPA navigation to the login route
 *  honors the server door's law (see the module header). */
export function installLoginDoorGuard(router: Router): void {
  router.beforeEach(async (to) => {
    if (to.name !== 'login') return true
    // the callback landing and the local hatch render the SPA surface
    if ('sso' in to.query || firstScalar(to.query.local) === '1') return true
    const status = await ssoStatus()
    if (!status.configured) return true
    // Full-page pass through the server door: the 302 chain (flow
    // start, state, PKCE) is built server-side, never here. replace()
    // keeps the login detour out of the history stack; returning false
    // cancels the SPA route so the form never flashes first.
    window.location.replace(loginDoorUrl(to.query.next))
    return false
  })
}
