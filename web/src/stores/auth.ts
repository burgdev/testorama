/**
 * Auth store (M2): whoami + the login lifecycle.
 *
 * The login session token is a Bearer credential exactly like a PAT or
 * admin key — it takes the ONE browser slot (localStorage via storeKey,
 * the spec-08 key model) and dispatches tor:keychange so every surface
 * refetches under the new principal. Logout invalidates server-side
 * BEFORE clearing the slot.
 *
 * State model (GET /me drives it):
 *   'loading'    — probe in flight
 *   'user'       — login session (the full profile shape)
 *   'principal'  — key | admin bearer (the flat summary shape)
 *   'anonymous'  — auth=none: /me answers 200 kind=anonymous. Graceful:
 *                  no login prompt anywhere, the chip stays neutral.
 *   'signed-out' — /me 401 (no or invalid bearer): the login door exists.
 *   'unknown'    — AUTH UNKNOWN (add-settings-redesign §3.3): the probe
 *                  failed for a NETWORK reason (offline, 5xx — anything
 *                  but a 401). The identity is unresolved, not absent:
 *                  the prefs store keeps the last owner's bucket with
 *                  writes pending (never the shared local bucket) and
 *                  this store re-probes on online/visibility until it
 *                  answers. Collapsing this into 'anonymous' (the old
 *                  behavior) silently moved a signed-in browser onto
 *                  the anonymous identity on every blip.
 */
import { defineStore } from 'pinia'
import { api, storeKey } from '@/api/client'
import { __resetReportCache } from '@/lib/reportCache'
import type { LoginResponse, MeProfile } from '@/api/types'

export type AuthState = 'loading' | 'user' | 'principal' | 'anonymous' | 'signed-out' | 'unknown'

/** the auth-unknown re-probe arming flag (module scope: engine
 *  bookkeeping, not rendered state) */
let reprobeArmed = false

export const useAuthStore = defineStore('auth', {
  state: () => ({
    profile: null as MeProfile | null,
    status: 'loading' as AuthState,
  }),
  getters: {
    /** display name for the identity chip */
    displayName(state): string {
      const u = state.profile?.user
      if (u) return u.display_name || u.login
      if (state.status === 'principal') return state.profile?.name || 'API key'
      return 'anonymous'
    },
    /** can create projects (openspec add-project-create): the admin
     *  plane's projects:write. Holders: the global-admin flag, the admin
     *  bearer key, auth=none's everyone-admin, an UNRESTRICTED key, or a
     *  key carrying the explicit scope. A project-scoped wildcard never
     *  opens the admin plane (the middleware's KindGlobal gate), so a
     *  wildcard key WITH projects is not a creator. */
    canCreateProjects(state): boolean {
      const p = state.profile
      if (!p) return false
      if (p.global_admin || p.user?.is_admin) return true
      if (p.kind === 'admin' || p.kind === 'anonymous') return true
      const scopes = p.scopes ?? []
      if (scopes.includes('*') || scopes.includes('*:*')) {
        return !p.projects || p.projects.length === 0
      }
      return scopes.includes('projects:write')
    },
    /** can see SOME settings door somewhere (add-settings-redesign
     *  §3.1, the `canCreateProjects` shape next door): true for the
     *  global-admin flag, an admin bearer, auth=none's everyone-admin,
     *  a key whose scopes carry settings:write / project-settings:write
     *  or an unrestricted wildcard, or a project role carrying the
     *  maintainer bundle (a per-project project-settings:write grant —
     *  canMaintainProject's rule, evaluated "anywhere") */
    canWriteSettings(state): boolean {
      const p = state.profile
      if (!p) return false
      if (p.global_admin || p.user?.is_admin) return true
      if (p.kind === 'admin' || p.kind === 'anonymous') return true
      const scopes = p.scopes ?? []
      if (scopes.includes('settings:write') || scopes.includes('project-settings:write')) return true
      if (scopes.includes('*') || scopes.includes('*:*')) {
        return !p.projects || p.projects.length === 0
      }
      // a session principal's per-project roles (the maintainer bundle)
      return (p.projects ?? []).some(
        (x) => Array.isArray(x.scopes) && x.scopes.includes('project-settings:write'),
      )
    },
    /** roles summary for the chip menu (whoami projects) */
    rolesSummary(state): string {
      const p = state.profile
      if (!p) return ''
      if (p.global_admin || p.user?.is_admin) return 'Admin · all projects'
      const n = p.projects?.length ?? 0
      if (!n) return 'No project roles'
      const roles = new Set((p.projects ?? []).flatMap((x) => x.roles))
      const list = [...roles].sort((a, b) => a.localeCompare(b)).join('/')
      // sentence case: the copy laws ban a lowercase-only label
      return `${list.charAt(0).toUpperCase()}${list.slice(1)} on ${n} project${n === 1 ? '' : 's'}`
    },
  },
  actions: {
    /** the login-session shape carries `user`; the flat summary carries `kind` */
    deriveStatus(profile: MeProfile | null): AuthState {
      if (profile?.user) return 'user'
      return profile?.kind === 'anonymous' || !profile?.kind ? 'anonymous' : 'principal'
    },
    async load() {
      try {
        const res = await api<{ data: MeProfile }>('/api/v1/me')
        this.profile = res.data ?? null
        this.status = this.deriveStatus(this.profile)
      } catch (err) {
        const status = (err as { status?: number }).status
        this.profile = null
        if (status === 401) this.status = 'signed-out'
        else {
          // AUTH UNKNOWN: offline / 5xx — the identity is unresolved.
          // The prefs store keeps the last owner's bucket pending; here
          // we re-probe until the server answers (online, tab visible
          // again, or the 20s heartbeat) instead of guessing 'anonymous'
          this.status = 'unknown'
          this.scheduleReprobe()
        }
        // 401 with a stored key = the key went bad (revoked/expired):
        // keep the key for Settings to show, but every surface re-asks.
      }
    },
    /** the auth-unknown re-probe ladder (once per unknown episode) */
    scheduleReprobe() {
      if (reprobeArmed) return
      reprobeArmed = true
      const retry = () => {
        reprobeArmed = false
        window.removeEventListener('online', retry)
        document.removeEventListener('visibilitychange', onVis)
        clearTimeout(beat)
        if (this.status === 'unknown') void this.load()
      }
      const onVis = () => {
        if (document.visibilityState === 'visible') retry()
      }
      window.addEventListener('online', retry)
      document.addEventListener('visibilitychange', onVis)
      const beat = setTimeout(retry, 20_000)
    },
    async login(login: string, password: string, sessionName?: string): Promise<void> {
      const res = await api<LoginResponse>('/api/v1/auth/login', {
        method: 'POST',
        body: { login, password, session_name: sessionName || undefined },
      })
      // Cookie mode (add-security-gates 8.8): the session is the httpOnly
      // __Host-session cookie — no token exists in the body, so the Bearer
      // slot stays empty and /me resolves the user through the cookie.
      // Bearer mode fills the one in-memory slot exactly once.
      if (res.token) storeKey(res.token)
      window.dispatchEvent(new CustomEvent('tor:keychange'))
      await this.load()
    },
    async logout(): Promise<void> {
      // server-side invalidation first; the slot clears either way
      try {
        await api('/api/v1/auth/logout', { method: 'POST' })
      } catch {
        /* the session may already be gone — clearing locally is still right */
      }
      // the report cache must never outlive the session (the retro
      // review's fix 3): the tor.rc.* entries are principal-scoped
      // data — clear them BEFORE the keychange wave refetches, so the
      // next user in this tab never sees the previous user's frozen
      // projections. (reportCache also self-clears on tor:keychange;
      // this is the explicit logout-side guarantee even if the report
      // views never mounted in this tab.)
      __resetReportCache()
      storeKey('')
      window.dispatchEvent(new CustomEvent('tor:keychange'))
      this.profile = null
      this.status = 'signed-out'
    },
  },
})
