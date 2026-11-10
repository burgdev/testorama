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
 */
import { defineStore } from 'pinia'
import { api, storeKey } from '@/api/client'
import type { LoginResponse, MeProfile } from '@/api/types'

export type AuthState = 'loading' | 'user' | 'principal' | 'anonymous' | 'signed-out'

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
    /** roles summary for the chip menu (whoami projects) */
    rolesSummary(state): string {
      const p = state.profile
      if (!p) return ''
      if (p.global_admin || p.user?.is_admin) return 'Admin · all projects'
      const n = p.projects?.length ?? 0
      if (!n) return 'no project roles'
      const roles = new Set((p.projects ?? []).flatMap((x) => x.roles))
      return `${[...roles].sort((a, b) => a.localeCompare(b)).join('/')} on ${n} project${n === 1 ? '' : 's'}`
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
        this.status = status === 401 ? 'signed-out' : 'anonymous'
        // 401 with a stored key = the key went bad (revoked/expired):
        // keep the key for Settings to show, but every surface re-asks.
      }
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
      storeKey('')
      window.dispatchEvent(new CustomEvent('tor:keychange'))
      this.profile = null
      this.status = 'signed-out'
    },
  },
})
