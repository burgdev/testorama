/**
 * The SSO loop guard + the refused-session state (openspec
 * fix-report-viewer-session-cookie, design §4 "Ruling C"):
 *
 * THE LOOP (the owner's P0): the viewer mount 401'd a browser with a
 * live session, the shell bounced to /login, the server 302'd into the
 * OIDC flow, the provider returned to /login?sso=ok, the login view
 * replaced back to the report, the mount 401'd again — each turn spent
 * the per-IP login limiter until it answered 429. The guard bounds it:
 * AT MOST ONE automatic single sign-on redirect per page load.
 *
 * WHY A MODULE FLAG: the provider's round trip is a FULL-PAGE load (the
 * door pass is window.location.replace), which RESETS this module — the
 * flag is unset at boot and set ONLY when the return lands in the new
 * document (LoginView's ?sso=ok handler calls markSsoReturnLanded).
 * That reset IS the mechanism: the pre-return document spent the one
 * automatic redirect; the post-return document never spends another
 * (its flag is set), so the loop cannot form, and a fresh page load (a
 * new document without the ?sso=ok landing) starts its own budget of
 * one. History state cannot carry this (the full-page replace wipes
 * history state; the issuer chain never reads our origin's state) and a
 * persistent store (local/sessionStorage) would survive the reader's
 * own fresh load and wedge the second visit — neither is used.
 *
 * THE PROBE: when the flag is set and a 401 fires, the shell probes
 * /api/v1/me ONCE before anything else. 200 → the session is live and
 * the 401 is its own failure kind — the page renders the refused-session
 * state instead of any redirect. 401 → the session is dead; the honest
 * door applies as before (the guard never blocks re-authentication,
 * only the loop).
 *
 * THE STATE: the correlation id quoted whole is the 401 body's own
 * (carried on the tor:unauthorized event by the api client); the SPA
 * never invents one. Views read refusedSession (a reactive ref) and
 * render their own error surface — the report view's refused-session
 * state (TorErrorState) is the spec's host; other pages keep their own
 * error states, never a second redirect.
 */
import { ref } from 'vue'
import { api } from '@/api/client'

/** the refused-session record the host views render */
export interface RefusedSession {
  /** the 401 body's correlation id, whole as sent (absent when the
   *  refusal's body carried none — the state then shows no id line) */
  correlationId?: string
}

/** THE FLAG: set by the ?sso=ok landing in THIS document, never
 * persisted, reset by every full-page load (the mechanism, above). */
let ssoReturn = false

/** the refused-session state: non-null once the shell's probe proved
 *  the session live under a 401; cleared by the host's Retry before it
 *  re-runs the failed loads. */
export const refusedSession = ref<RefusedSession | null>(null)

/** the probe's in-flight latch: a 401 arriving while the probe runs
 *  must not start a second probe (nor bounce — the answer is owed). */
let probing = false

/** LoginView's ?sso=ok handler sets the flag: this page load arrived
 *  through the provider's return, so its budget of ONE automatic
 *  redirect was spent by the PRE-return document — none is left here. */
export function markSsoReturnLanded(): void {
  ssoReturn = true
}

/** does this page load carry the SSO-return budget? */
export function ssoReturnLanded(): boolean {
  return ssoReturn
}

/** tests only: the flag is module state (page-lifetime by design); the
 *  specs reset it between cases so one spec's landing never answers the
 *  next one's bounce. */
export function resetSsoLoopGuard(): void {
  ssoReturn = false
  refusedSession.value = null
  probing = false
}

/** The 401's correlation id, read off the tor:unauthorized event the
 *  api client dispatches (the id the REFUSING response's body carried,
 *  never one the SPA invents). */
export function unauthorizedCorrelationId(ev: Event): string | undefined {
  const detail = (ev as CustomEvent<{ correlationId?: string }>).detail
  return typeof detail?.correlationId === 'string' && detail.correlationId !== ''
    ? detail.correlationId
    : undefined
}

/** The shell's one decision on a 401 under the guard (design §4):
 *
 *   - the page did not arrive through the SSO return → the honest door
 *     (the bounce the caller performs, unchanged);
 *   - it did, and a probe is already in flight → WAIT (neither door
 *     nor state — the probe's answer decides this 401 too);
 *   - it did, and the probe says the session is live → the
 *     refused-session state latched with the 401's own correlation id;
 *   - it did, and the probe says the session is dead → the honest door
 *     (re-authentication, never the loop).
 *
 * Returns 'bounce' | 'wait' | 'refused'. */
export async function unauthorizedUnderGuard(ev: Event): Promise<'bounce' | 'wait' | 'refused'> {
  if (!ssoReturn) return 'bounce'
  if (probing) return 'wait'
  probing = true
  try {
    await api('/api/v1/me')
    // 200: the session the server says is live, on a page that refused
    // it — the 401 is its own failure kind. Latch the state with the
    // 401's own id.
    refusedSession.value = { correlationId: unauthorizedCorrelationId(ev) }
    return 'refused'
  } catch {
    // 401 (or the probe itself failed): the session is dead — the
    // honest door applies as before.
    return 'bounce'
  } finally {
    probing = false
  }
}

/** The host's Retry (design §4): probe once, then re-run the page's
 *  failed loads. Answered here so every host keeps the same rule —
 *  'live' re-arms the state (the caller clears it before re-running,
 *  a further 401 re-latches it), 'dead' hands the reader to the honest
 *  door. */
export async function retryRefusedSession(): Promise<'live' | 'dead'> {
  try {
    await api('/api/v1/me')
    return 'live'
  } catch {
    return 'dead'
  }
}
