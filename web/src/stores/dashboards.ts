/**
 * stores/dashboards.ts (add-dashboard-refactoring §2.3–2.4, slice B):
 * the per-project dashboards store — list, project default, project tab
 * order, the caller's `dashboards` user pref, and the maintainer gate —
 * plus THE resolution rules in one home (design 2.4, verbatim):
 *
 *   tabs      = user.tabs ?? project.dashboard_tabs ?? [project boards by
 *               position, then the caller's personal boards by position],
 *               filtered to visible ids; the default board leads.
 *   defaultId = user.default ?? project.default_dashboard ?? tabs[0] ?? null.
 *   landing   = the session's last-viewed board when still visible (the
 *               within-session return: Dashboards → Test runs → Dashboards
 *               comes back where you were), else defaultId. A FRESH
 *               session always lands on defaultId ("default" means what
 *               it says); the last-viewed mirror lives in sessionStorage,
 *               never localStorage, so it dies with the tab.
 *
 * Preferences (design 2.3): the `dashboards` USER pref key
 * `{ [projectId]: { default?, tabs? } }` (self plane, PUT /me/prefs) and
 * the `dashboard_tabs` PROJECT settings key (JSON string[] ≤ 20). Stale
 * ids (deleted, no longer visible) are SKIPPED at read and PRUNED on the
 * next write — that replaces the old "DELETE the stale default" trick a
 * non-maintainer could never perform. Principals that cannot write prefs
 * (401/403) fall back to `localStorage['testorama.dash.<project>.prefs']`
 * with the same per-project shape.
 *
 * Server shapes: the settings planes are open KVs — unknown keys pass
 * with any JSON value ≤ 4096 bytes (internal/query/settings.go
 * maxSettingValue), so both keys persist TODAY; the value-shape
 * validation for `dashboards`/`dashboard_tabs` is a NOTED follow-up on
 * the server side (orgs-slice-2 owns internal/*). The client keeps its
 * writes inside the shapes the server will register (≤ 20 tab ids of
 * ≤ 64 chars; the user map LRU-evicted under the 4 KiB value cap).
 */
import { defineStore } from 'pinia'
import { api, ApiError } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import { canMaintainProject } from '@/lib/collab'
import { migrateDoc } from '@/lib/dashboardLayout'
import type { Dashboard, DashboardTemplate } from '@/api/types'

/**
 * migrate one dashboard row's doc to v2 at the store boundary (design
 * 3.1: the client migration runs on load — the server normalizes at
 * read too, so this is belt-and-suspenders for templates/older rows;
 * idempotent: a v2 doc passes through unchanged)
 */
function v2(d: Dashboard): Dashboard {
  return d.doc ? { ...d, doc: migrateDoc(d.doc) } : d
}

/** the user-pref value shape (design 2.3) */
export interface DashPrefsEntry {
  default?: string
  tabs?: string[]
}
export type DashUserPrefs = Record<string, DashPrefsEntry>

export const USER_PREF_KEY = 'dashboards'
export const PROJECT_TABS_KEY = 'dashboard_tabs'
export const PROJECT_DEFAULT_KEY = 'default_dashboard'

/** shape caps (design 2.3): ≤ 20 tab ids of ≤ 64 chars each */
export const MAX_TABS = 20
const MAX_TAB_ID = 64
/** the server caps one KV value at 4096 bytes (maxSettingValue); keep
 *  headroom for the PUT envelope — entries evict LRU beyond it */
const MAX_PREF_BYTES = 3800

const localMirrorKey = (project: string) => `testorama.dash.${project}.prefs`
const lastViewedKey = (project: string) => `testorama.dash.${project}.last`
/** the CROSS-SESSION last-viewed board (UX batch 5b): written by the
 *  shell whenever a board route is active, read by the landing AFTER
 *  the session restore and BEFORE defaultId */
const lastDashboardKey = (project: string) => `testorama.lastDashboard.${project}`
/** localStorage keys that are dashboards prefs mirrors (capture the project id) */
const mirrorKeyRe = /^testorama\.dash\.(.+)\.prefs$/

/** one project's dashboards slice */
interface ProjectDashboards {
  list: Dashboard[]
  templates: DashboardTemplate[]
  /** project-plane default board id ('' = unset) */
  projectDefault: string
  /** project-plane tab order (null = the key is unset; [] = set empty) */
  projectTabs: string[] | null
  loading: boolean
  loaded: boolean
  error: string
}

/** per-store-instance single-flight maps (keyed by the store proxy so
 *  concurrent loads in one pinia dedupe without leaking across pinias) */
const loadInFlight = new WeakMap<object, Map<string, Promise<void>>>()
const prefsInFlight = new WeakMap<object, Promise<void>>()

function blankProject(): ProjectDashboards {
  return {
    list: [],
    templates: [],
    projectDefault: '',
    projectTabs: null,
    loading: false,
    loaded: false,
    error: '',
  }
}

/** sanitize ONE per-project pref entry (the local mirror stores this
 *  shape directly — not the whole map) */
function sanitizeEntry(v: unknown): DashPrefsEntry {
  const entry: DashPrefsEntry = {}
  if (!v || typeof v !== 'object' || Array.isArray(v)) return entry
  const def = (v as Record<string, unknown>).default
  if (typeof def === 'string' && def) entry.default = def
  const tabs = (v as Record<string, unknown>).tabs
  if (Array.isArray(tabs)) {
    const clean = tabs.filter((x): x is string => typeof x === 'string' && x.length > 0 && x.length <= MAX_TAB_ID)
    if (clean.length) entry.tabs = [...new Set(clean)].slice(0, MAX_TABS)
  }
  return entry
}

/** sanitize a stored `dashboards` pref value (the server has no shape
 *  validation yet — the follow-up — so the client refuses junk itself) */
export function sanitizeUserPrefs(v: unknown): DashUserPrefs {
  const out: DashUserPrefs = {}
  if (!v || typeof v !== 'object' || Array.isArray(v)) return out
  for (const [project, raw] of Object.entries(v as Record<string, unknown>)) {
    const entry = sanitizeEntry(raw)
    if (entry.default || entry.tabs) out[project] = entry
  }
  return out
}

function readLocalMirror(project: string): DashPrefsEntry {
  try {
    // the mirror holds the per-project ENTRY (design 2.3: "same shape as
    // the user pref", per project — not the whole cross-project map)
    return sanitizeEntry(JSON.parse(localStorage.getItem(localMirrorKey(project)) ?? '{}'))
  } catch {
    return {}
  }
}

function writeLocalMirror(project: string, entry: DashPrefsEntry) {
  try {
    if (entry.default || entry.tabs?.length) localStorage.setItem(localMirrorKey(project), JSON.stringify(entry))
    else localStorage.removeItem(localMirrorKey(project))
  } catch {
    /* private mode: the session state stands */
  }
}

export const useDashboardsStore = defineStore('dashboards', {
  state: () => ({
    projects: {} as Record<string, ProjectDashboards>,
    /** the parsed `dashboards` user-pref value (server plane) */
    userPrefs: {} as DashUserPrefs,
    prefsLoaded: false,
    /** 'unknown' until the first prefs read; 'local' when /me/prefs is
     *  refused (401/403 — the offline/anonymous fallback plane) */
    prefsPlane: 'unknown' as 'unknown' | 'server' | 'local',
  }),

  getters: {
    /** the caller's dashboards pref for one project — the REACTIVE map
     *  only (never storage): on the local plane the map is hydrated from
     *  the mirrors (loadPrefs + load), so mutations re-render and writes
     *  never clobber un-hydrated mirror data */
    prefsFor(state) {
      return (project: string): DashPrefsEntry => state.userPrefs[project] ?? {}
    },

    /** SharedWrite mirrored client-side (collab.ts, slice A's ONE home):
     *  can the caller create/publish PROJECT dashboards here? */
    canMaintain(): (project: string) => boolean {
      return (project: string) => canMaintainProject(useAuthStore().profile, project)
    },

    /** can the caller see this board id (the list is visibility-scoped) */
    visible(state) {
      return (project: string, id: string): boolean => state.projects[project]?.list.some((d) => d.id === id) ?? false
    },

    board(state) {
      return (project: string, id: string): Dashboard | null =>
        state.projects[project]?.list.find((d) => d.id === id) ?? null
    },

    /** the RAW resolved order BEFORE the default-first move (design 2.4) */
    rawTabs(state) {
      return (project: string): string[] => {
        const st = state.projects[project]
        if (!st) return []
        const visible = new Set(st.list.map((d) => d.id))
        const user = this.prefsFor(project)
        let order: string[]
        if (user.tabs?.length) {
          order = user.tabs.filter((id) => visible.has(id))
        } else if (st.projectTabs?.length) {
          order = st.projectTabs.filter((id) => visible.has(id))
        } else {
          // the fallback default order: project boards by position, then
          // the caller's personal boards by position (the list IS
          // visibility-scoped, so "personal" is already the caller's own)
          const byPos = (a: Dashboard, b: Dashboard) => a.position - b.position || a.name.localeCompare(b.name)
          order = [
            ...st.list.filter((d) => d.scope === 'project').sort(byPos).map((d) => d.id),
            ...st.list.filter((d) => d.scope === 'personal').sort(byPos).map((d) => d.id),
          ]
        }
        return [...new Set(order)]
      }
    },

    /** defaultId = user.default ?? project.default_dashboard ?? tabs[0] */
    defaultId(state) {
      return (project: string): string | null => {
        const visible = new Set(state.projects[project]?.list.map((d) => d.id) ?? [])
        const user = this.prefsFor(project)
        if (user.default && visible.has(user.default)) return user.default
        const pd = state.projects[project]?.projectDefault
        if (pd && visible.has(pd)) return pd
        return this.rawTabs(project)[0] ?? null
      }
    },

    /** the effective tab order; the DEFAULT board always leads (design 2.2) */
    tabs(): (project: string) => string[] {
      return (project: string) => {
        const order = this.rawTabs(project)
        const def = this.defaultId(project)
        if (!def) return order
        return [def, ...order.filter((id) => id !== def)]
      }
    },

    /** the '' shell child target: the session's last-viewed board when
     *  still visible (same-session return), else the CROSS-SESSION
     *  lastDashboard mirror (UX batch 5c — reopening the app lands on
     *  the board the caller was last viewing, not always the default;
     *  stale/invisible ids fall through), else defaultId (fresh land) */
    landingId(): (project: string) => string | null {
      return (project: string) => {
        try {
          const last = sessionStorage.getItem(lastViewedKey(project))
          if (last && this.visible(project, last)) return last
          const cross = localStorage.getItem(lastDashboardKey(project))
          if (cross && this.visible(project, cross)) return cross
        } catch {
          /* storage blocked: a fresh landing it is */
        }
        return this.defaultId(project)
      }
    },
  },

  actions: {
    /** load one project's whole slice (list + templates + settings +
     *  prefs); idempotent per project unless forced */
    async load(project: string, force = false) {
      // create the key first, then RE-READ through the store's reactive
      // proxy: mutating the raw blank object would bypass reactivity and
      // the resolution getters would cache their first (empty) evaluation
      if (!this.projects[project]) this.projects[project] = blankProject()
      const st = this.projects[project]
      if (st.loaded && !force) return
      // per-instance single-flight: the shell's watch and the landing's
      // onMounted race the same project; concurrent projects share ONE
      // prefs read (the second load joins the first's promise instead of
      // issuing a duplicate GET)
      const flights = loadInFlight.get(this) ?? new Map()
      loadInFlight.set(this, flights)
      if (!force && flights.has(project)) return flights.get(project)
      st.loading = true
      const run = (async () => {
      st.error = ''
      let prefsReady: Promise<void>
      if (this.prefsLoaded) prefsReady = Promise.resolve()
      else if (prefsInFlight.has(this)) prefsReady = prefsInFlight.get(this)!
      else {
        const p = this.loadPrefs().finally(() => prefsInFlight.delete(this))
        prefsInFlight.set(this, p)
        prefsReady = p
      }
      try {
        const [list, tpl, settings] = await Promise.all([
          api<{ data?: Dashboard[] }>(`/api/v1/projects/${encodeURIComponent(project)}/dashboards`),
          api<{ data?: DashboardTemplate[] }>(`/api/v1/projects/${encodeURIComponent(project)}/dashboards/templates`),
          api<{ data?: { key: string; value?: unknown }[] }>(`/api/v1/projects/${encodeURIComponent(project)}/settings`),
        ])
        // Array.isArray guard: a malformed envelope (or a future shape
        // change) must never wedge the whole slice into the error state
        // via .slice() on a non-array
        st.list = (Array.isArray(list.data) ? [...list.data] : []).map(v2).sort((a, b) => a.position - b.position || a.name.localeCompare(b.name))
        st.templates = Array.isArray(tpl.data) ? tpl.data.map((t) => ({ ...t, doc: migrateDoc(t.doc) })) : []
        const def = (settings.data ?? []).find((e) => e.key === PROJECT_DEFAULT_KEY)
        st.projectDefault = typeof def?.value === 'string' ? def.value : ''
        const tabsRow = (settings.data ?? []).find((e) => e.key === PROJECT_TABS_KEY)
        st.projectTabs = sanitizeProjectTabs(tabsRow?.value)
      } catch (err) {
        st.error = (err as Error).message
      } finally {
        await prefsReady.catch(() => {})
        // local plane: hydrate this project's entry from its mirror so
        // the reactive map (and writes through it) start from the truth
        if (this.prefsPlane === 'local' && !this.userPrefs[project]) {
          const fromMirror = readLocalMirror(project)
          if (fromMirror.default || fromMirror.tabs?.length) this.userPrefs[project] = fromMirror
        }
        st.loading = false
        st.loaded = !st.error
        flights.delete(project)
      }
      })()
      flights.set(project, run)
      return run
    },

    /** read the `dashboards` user pref once; a refused read (401/403 or
     *  unreachable) moves the whole pref plane to the local mirrors AND
     *  hydrates them into the reactive map (reads stay reactive, writes
     *  can never clobber un-hydrated mirror data) */
    async loadPrefs() {
      try {
        const res = await api<{ data?: { key: string; value?: unknown }[] }>('/api/v1/me/prefs')
        const row = (res.data ?? []).find((e) => e.key === USER_PREF_KEY)
        this.userPrefs = sanitizeUserPrefs(row?.value)
        this.prefsPlane = 'server'
        this.prefsLoaded = true
      } catch (err) {
        // mirror-image review fix: ONLY auth refusals fail over to the
        // local plane — a 500 or a network blip keeps the server plane
        // with the prefs UNLOADED (prefsLoaded stays false so the next
        // load() retries; the write guard in persistUserPrefs refuses
        // to PUT over unloaded state, or a blip + one pin would wipe
        // the user's real server prefs for every project)
        if (err instanceof ApiError && (err.status === 401 || err.status === 403)) {
          this.userPrefs = {}
          this.prefsPlane = 'local'
          this.hydrateLocalMirrors()
          this.prefsLoaded = true
        } else {
          this.userPrefs = {}
          if (this.prefsPlane !== 'server') this.prefsPlane = 'unknown'
          this.prefsLoaded = false
        }
      }
    },

    /** fold every localStorage prefs mirror into the reactive map (the
     *  local plane's source of truth after a reload) */
    hydrateLocalMirrors() {
      let keys: string[]
      try {
        keys = Object.keys(localStorage)
      } catch {
        return
      }
      for (const k of keys) {
        const m = mirrorKeyRe.exec(k)
        if (!m) continue
        const entry = readLocalMirror(m[1])
        if (entry.default || entry.tabs?.length) this.userPrefs[m[1]] = entry
      }
    },

    /** re-read one board into the list (post-save refresh) */
    async refreshBoard(project: string, id: string) {
      try {
        const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project)}/dashboards/${encodeURIComponent(id)}`)
        if (res.data) this.upsert(project, res.data)
      } catch {
        /* the list copy stands */
      }
    },

    upsert(project: string, d: Dashboard) {
      // create the key first, then RE-READ through the store's reactive
      // proxy: mutating the raw blank object would bypass reactivity and
      // the resolution getters would cache their first (empty) evaluation
      if (!this.projects[project]) this.projects[project] = blankProject()
      const st = this.projects[project]
      const row = v2(d)
      const i = st.list.findIndex((x) => x.id === row.id)
      if (i >= 0) st.list.splice(i, 1, row)
      else st.list.push(row)
    },

    drop(project: string, id: string) {
      const st = this.projects[project]
      if (st) st.list = st.list.filter((d) => d.id !== id)
    },

    // ── writes: the caller's dashboards pref (user plane) ───────────────

    /** persist the user-pref map: stale ids pruned, the touched project
     *  re-inserted LAST (true LRU), entries evicted under the 4 KiB
     *  server value cap. Returns false when the write failed on the
     *  SERVER plane (a blip: the optimistic session state stands, the
     *  next write retries) — only an auth refusal (401/403) switches the
     *  plane to the local mirrors, where the data is safe */
    async persistUserPrefs(touchedProject: string): Promise<boolean> {
      // the data-loss guard (review re-ver 2): never PUT over UNLOADED
      // prefs — a transient read blip + one pin would otherwise replace
      // the user's whole server-side dashboards value with a {}-built one
      if (!this.prefsLoaded && this.prefsPlane !== 'local') return false
      // prune stale ids for every LOADED project (unverifiable entries
      // survive until their project loads — LRU eventually drops them)
      const pruned: DashUserPrefs = {}
      for (const [p, entry] of Object.entries(this.userPrefs)) {
        const next: DashPrefsEntry = {}
        const vis = new Set(this.projects[p]?.list.map((d) => d.id) ?? [])
        if (entry.default && (!vis.size || vis.has(entry.default))) next.default = entry.default
        if (entry.tabs?.length) {
          const tabs = entry.tabs.filter((id) => !vis.size || vis.has(id))
          if (tabs.length) next.tabs = tabs
        }
        if (next.default || next.tabs) pruned[p] = next
      }
      // TRUE LRU: re-insert the touched project LAST, after the build —
      // re-inserting mid-loop kept its OLD position (touch A,B,A,C
      // evicted A first, exactly backwards)
      const touched = pruned[touchedProject]
      if (touched) {
        delete pruned[touchedProject]
        pruned[touchedProject] = touched
      }
      this.userPrefs = { ...pruned }
      // LRU eviction under the KV value cap (oldest insertion first;
      // the touched project is last, so the oldest always goes first)
      const keys = Object.keys(pruned)
      while (keys.length > 1 && JSON.stringify(pruned).length > MAX_PREF_BYTES) {
        const evict = keys[0] === touchedProject ? keys[1] : keys[0]
        delete pruned[evict]
        keys.splice(keys.indexOf(evict), 1)
      }
      this.userPrefs = { ...pruned }
      if (this.prefsPlane === 'local') {
        writeLocalMirror(touchedProject, pruned[touchedProject] ?? {})
        return true
      }
      try {
        await api('/api/v1/me/prefs', { method: 'PUT', body: { values: { [USER_PREF_KEY]: pruned } } })
        return true
      } catch (err) {
        if (err instanceof ApiError && (err.status === 401 || err.status === 403)) {
          // the server plane refuses THIS PRINCIPAL: prefs move to the
          // local mirrors from now on (the data is safe there)
          this.prefsPlane = 'local'
          writeLocalMirror(touchedProject, pruned[touchedProject] ?? {})
          return true
        }
        // a 500 / network blip / 409: the plane STAYS server — the
        // optimistic in-memory value stands for this session and the
        // next write retries (false = the caller surfaces the failure)
        return false
      }
    },

    /** Set as my default (the tab context menu); resolves false when the
     *  pref write failed on the server plane (callers surface it) */
    async setMyDefault(project: string, id: string): Promise<boolean> {
      if (!this.visible(project, id)) return false
      this.userPrefs[project] = { ...(this.userPrefs[project] ?? {}), default: id }
      return this.persistUserPrefs(project)
    },

    /** persist a new tab ORDER (drag / Alt+arrow reorder, pin, unpin) */
    async setMyTabs(project: string, ids: string[]): Promise<boolean> {
      const visible = new Set(this.projects[project]?.list.map((d) => d.id) ?? [])
      const tabs = [...new Set(ids.filter((id) => visible.has(id)))].slice(0, MAX_TABS)
      this.userPrefs[project] = { ...(this.userPrefs[project] ?? {}), tabs }
      return this.persistUserPrefs(project)
    },

    /** the effective tabs materialized as the caller's own order */
    materializeTabs(project: string): string[] {
      return this.tabs(project)
    },

    /** pin = make sure the board is in the caller's tabs (materializing
     *  the explicit list when it was the fallback order). The pinned
     *  board APPENDS: a pin never hijacks the leading/default position */
    async pin(project: string, id: string): Promise<boolean> {
      if (!this.visible(project, id)) return false
      if (this.prefsFor(project).tabs?.includes(id)) return true
      const order = this.materializeTabs(project).filter((x) => x !== id)
      // at the cap, the oldest tail entry makes room for the new pin
      let tabs: string[]
      if (order.length >= MAX_TABS) {
        tabs = [...order.slice(0, MAX_TABS - 1), id]
      } else {
        tabs = [...order, id]
      }
      return this.setMyTabs(project, tabs)
    },

    /** unpin = drop the board from the caller's tabs */
    async unpin(project: string, id: string): Promise<boolean> {
      return this.setMyTabs(project, this.materializeTabs(project).filter((x) => x !== id))
    },

    /** a full drag/keyboard reorder: the moved board lands at `to` */
    async reorder(project: string, from: number, to: number) {
      const order = this.materializeTabs(project)
      if (from === to || from < 0 || from >= order.length || to < 0 || to >= order.length) return
      const [moved] = order.splice(from, 1)
      order.splice(to, 0, moved)
      await this.setMyTabs(project, order)
    },

    // ── writes: the project plane (maintainers) ─────────────────────────

    /** Set as project default (maintainers; the landing for everyone) */
    async setProjectDefault(project: string, id: string) {
      if (!this.canMaintain(project) || !this.visible(project, id)) return
      await api(`/api/v1/projects/${encodeURIComponent(project)}/settings`, {
        method: 'PUT',
        body: { values: { [PROJECT_DEFAULT_KEY]: id } },
      })
      const st = this.projects[project]
      if (st) st.projectDefault = id
    },

    /** maintainers: pin the project's default quick-access set */
    async setProjectTabs(project: string, ids: string[]) {
      if (!this.canMaintain(project)) return
      const visible = new Set(this.projects[project]?.list.map((d) => d.id) ?? [])
      const tabs = [...new Set(ids.filter((id) => visible.has(id) && id.length <= MAX_TAB_ID))].slice(0, MAX_TABS)
      await api(`/api/v1/projects/${encodeURIComponent(project)}/settings`, {
        method: 'PUT',
        body: { values: { [PROJECT_TABS_KEY]: tabs } },
      })
      const st = this.projects[project]
      if (st) st.projectTabs = tabs
    },

    // ── board writes (create / save / scope moves / delete) ─────────────

    async create(
      project: string,
      body: { name: string; scope: 'project' | 'personal'; doc?: Dashboard['doc'] },
    ): Promise<Dashboard | null> {
      const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project)}/dashboards`, {
        method: 'POST',
        body,
      })
      const d = res.data ?? null
      if (d) {
        this.upsert(project, d)
        // design 2.5: a fresh board is auto-pinned to the caller's tabs
        await this.pin(project, d.id).catch(() => {})
      }
      return d
    },

    async saveDoc(project: string, id: string, doc: Dashboard['doc']): Promise<Dashboard | null> {
      const cur = this.board(project, id)
      if (!cur || !doc) return null
      const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project)}/dashboards/${encodeURIComponent(id)}`, {
        method: 'PUT',
        body: { name: doc.name, scope: cur.scope, position: cur.position, doc },
      })
      const d = res.data ?? { ...cur, doc, updatedAt: Date.now() }
      this.upsert(project, d)
      return d
    },

    /** Publish to project (personal → project, maintainers; §2.5) */
    async publishToProject(project: string, id: string): Promise<boolean> {
      const d = this.board(project, id)
      if (!d || !this.canMaintain(project)) return false
      const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project)}/dashboards/${encodeURIComponent(id)}`, {
        method: 'PUT',
        body: { name: d.name, scope: 'project', position: d.position, doc: d.doc },
      })
      this.upsert(project, res.data ?? { ...d, scope: 'project' })
      return true
    },

    /** Make a personal copy (project → personal POST; §2.5) */
    async makePersonalCopy(project: string, id: string): Promise<Dashboard | null> {
      const d = this.board(project, id)
      if (!d) return null
      const res = await api<{ data?: Dashboard }>(`/api/v1/projects/${encodeURIComponent(project)}/dashboards`, {
        method: 'POST',
        body: { name: `${d.name} (copy)`, scope: 'personal', doc: d.doc },
      })
      const copy = res.data ?? null
      if (copy) this.upsert(project, copy)
      return copy
    },

    async remove(project: string, id: string) {
      await api(`/api/v1/projects/${encodeURIComponent(project)}/dashboards/${encodeURIComponent(id)}`, { method: 'DELETE' })
      this.drop(project, id)
      // stale ids are skipped at read; the next pref WRITE prunes them
    },
  },
})

function sanitizeProjectTabs(v: unknown): string[] | null {
  if (!Array.isArray(v)) return null
  const tabs = v.filter((x): x is string => typeof x === 'string' && x.length > 0 && x.length <= MAX_TAB_ID)
  return [...new Set(tabs)].slice(0, MAX_TABS)
}

export { lastViewedKey, lastDashboardKey }
