/**
 * The SSO front door, SPA side (add-sso-onboarding task 4).
 *
 * The server already answers full-page GET /login with a 302 into the
 * OIDC flow when single sign-on is configured (routes_oidc.go
 * handleLoginDoor, task 3, live-verified). The gap this module closes
 * is CLIENT-side navigation: the auth-guard bounce after an in-app 401
 * (App.vue onUnauthorized), the sign-in chip and sign-out all
 * router.push onto the login route, which used to render the local
 * form without a server round-trip. Two doors were visible on that
 * path; the router guard (router/loginDoor.ts) now sends those
 * navigations through the server door instead.
 *
 * This is the signal half: one cached probe of GET /api/v1/auth/oidc/
 * status (the same public surface the SSO button has always probed)
 * plus the full-page door URL builder. The SPA never builds an
 * authorize URL itself: state and PKCE live server-side, so the only
 * hop the SPA ever names is the server's own /login.
 *
 * The local-logins-exist condition rides the same signal: the status
 * endpoint answers configured=true only when the user login plane is
 * on (auth.mode keys or single-admin), which is exactly the server
 * door's condition for honoring the ?local=1 hatch. So whenever the
 * probe says configured, the local form behind the hatch has working
 * password logins; when it says not configured there is no hatch to
 * honor and the surface is unchanged.
 */
import { api } from '@/api/client'
import { safeNext } from '@/lib/safeUrl'

/** the public boot-config probe answer (GET /api/v1/auth/oidc/status) */
export interface SsoStatus {
  configured: boolean
  issuer?: string
}

let probe: Promise<SsoStatus> | null = null

/**
 * Is single sign-on configured, and under what issuer? Cached for the
 * page session: the answer is boot config (a flip needs a server
 * restart), the router guard and the login view share one request,
 * and every pass through the door is a full-page load that resets the
 * cache anyway. A failed probe resolves configured=false WITHOUT
 * caching, so a later navigation re-probes; callers treat failure as
 * SSO off, which keeps the password door reachable (the login door's
 * best-effort precedent).
 */
export function ssoStatus(): Promise<SsoStatus> {
  if (!probe) {
    probe = api<SsoStatus>('/api/v1/auth/oidc/status')
      .then((res) => ({ configured: res.configured === true, issuer: res.issuer }))
      .catch(() => {
        probe = null
        return { configured: false } satisfies SsoStatus
      })
  }
  return probe
}

/** tests only: the probe cache is page-session scoped; specs reset it
 *  between cases so one spec's server never answers the next one's. */
export function resetSsoStatusCache(): void {
  probe = null
}

/** first value of a query param, scalar or repeated (the server's
 *  q.Get takes the first value too); undefined when absent/non-string */
export function firstScalar(v: unknown): string | undefined {
  if (Array.isArray(v)) return typeof v[0] === 'string' ? v[0] : undefined
  return typeof v === 'string' ? v : undefined
}

/**
 * The full-page door URL: /login plus a sanitized ?next= resume path.
 * safeNext (the App.vue bounce precedent) admits same-origin relative
 * paths only; the server re-sanitizes on its side of the door
 * (oidcNext), so a hostile value is dropped twice and never rides.
 * A bare "/" resume is dropped too: it is the landing default, not a
 * place to return to.
 */
export function loginDoorUrl(next: unknown): string {
  const n = safeNext(firstScalar(next)) ?? ''
  if (!n || n === '/') return '/login'
  return `/login?next=${encodeURIComponent(n)}`
}
