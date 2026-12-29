/**
 * Nav badge store (openspec add-ux-overhaul, lane G6 +
 * fix-defect-icon-system §2c): the counts behind the rail's badges,
 * polled from ONE aggregate endpoint
 * (GET /api/v1/me/nav-badges?project=&since_runs=&since_cases=).
 *
 * Levels (the user's vocabulary, verbatim):
 *   new     — count of content arrived since the user's last visit to
 *             that surface; CLEARS on visit. The visit stamps are
 *             client-owned (localStorage, keyed by user id): the server
 *             stays stateless, each poll sends the stamps as since_*.
 *   defect-open / defect-suggested — the defect view's OWN lane pair
 *             (owner ruling 2026-11-22: badges "with the same color as
 *             in the defect view"): the live open-defect and
 *             open-suggestion totals; sticky, never visit-cleared.
 *             Defects may carry BOTH at once; every other section
 *             carries at most one badge.
 *   warning / error — storage usage vs the configured cap; the LEVELS
 *             are UI thresholds over pct (no server config surface):
 *             warn at 80% (mirrors the server's soft-limit default),
 *             error at 95%.
 *
 * First-visit baseline: a user with NO stamp gets one stamped NOW —
 * nothing is "new" before the user first opened the app (the badge
 * would otherwise badge the whole world on first login).
 */
import { defineStore } from 'pinia'
import { api } from '@/api/client'
import type { MeProfile } from '@/api/types'

export type BadgeLevel = 'new' | 'defect-open' | 'defect-suggested' | 'warning' | 'error'

export interface NavBadgeStoragePayload {
  used_bytes: number
  cap_bytes: number
  pct: number | null
}

export interface NavBadgesPayload {
  new_testruns: number
  new_testcases: number
  open_defects: number
  suggested_defects: number
  storage: NavBadgeStoragePayload | null
}

/** the badge one nav item renders */
export interface NavBadge {
  level: BadgeLevel
  /** count for the expanded chip (new/sticky: items; storage: pct) */
  count: number
  /** the accessible meaning — the link's aria-label carries it (the
   *  mini rail shows a DOT ONLY, per the user ruling 2026-11-08) */
  aria: string
}

/** storage thresholds (UI-owned levels; 0.8 mirrors ops.DefaultQuotaSoftPct) */
export const STORAGE_WARN_PCT = 0.8
export const STORAGE_ERROR_PCT = 0.95

/** surfaces whose badge is visit-cleared (defects are sticky; storage is state) */
export type VisitSurface = 'testruns' | 'cases'

interface VisitStamps {
  testruns?: number
  cases?: number
}

/** localStorage key per user id — stamps never leak across accounts */
const stampsKey = (uid: string): string => `testorama.navbadges.visits.${uid}`

/** the poll cadence: badges are ambient, not live data (the test runs
 *  table's own 3s poll owns liveness; the rail nudges, it doesn't race) */
export const BADGE_POLL_MS = 60_000

/** the stable per-user key from the auth profile (login id, flat id, or
 *  the shared anonymous slot when auth is off) */
export function badgeUserId(profile: MeProfile | null): string {
  if (profile?.user?.id) return profile.user.id
  if (profile?.id) return profile.id
  return 'anon'
}

function readStamps(uid: string): VisitStamps {
  try {
    const raw = localStorage.getItem(stampsKey(uid))
    return raw ? (JSON.parse(raw) as VisitStamps) : {}
  } catch {
    return {}
  }
}

function writeStamps(uid: string, stamps: VisitStamps): void {
  try {
    localStorage.setItem(stampsKey(uid), JSON.stringify(stamps))
  } catch {
    /* private mode: stamps live for the session only */
  }
}

function plural(n: number, what: string): string {
  return `${n} ${what}${n === 1 ? '' : 's'}`
}

export const useNavBadgesStore = defineStore('navBadges', {
  state: () => ({
    userId: '' as string,
    stamps: {} as VisitStamps,
    /** the project the four project counts below were asked for
     *  (refine-shell-and-tables R2); the storage figure is the instance's */
    project: '' as string,
    counts: {
      new_testruns: 0,
      new_testcases: 0,
      open_defects: 0,
      suggested_defects: 0,
      storage: null as NavBadgeStoragePayload | null,
    },
    loaded: false,
  }),
  getters: {
    /** the badges for one nav item name (0..2): the defect rail carries
     *  BOTH lane badges when both counts are live — open first (the
     *  urgent lane), then suggested; every other section 0 or 1 */
    badgesFor(state): (name: string) => NavBadge[] {
      return (name: string) => {
        switch (name) {
          case 'testruns': {
            const n = state.counts.new_testruns
            if (n <= 0) return []
            return [{ level: 'new', count: n, aria: `${plural(n, 'new test run')}` }]
          }
          case 'cases': {
            const n = state.counts.new_testcases
            if (n <= 0) return []
            return [{ level: 'new', count: n, aria: `${plural(n, 'new test case')}` }]
          }
          case 'defects': {
            const out: NavBadge[] = []
            const open = state.counts.open_defects
            const sug = state.counts.suggested_defects
            if (open > 0) out.push({ level: 'defect-open', count: open, aria: `${plural(open, 'open defect')}` })
            if (sug > 0) out.push({ level: 'defect-suggested', count: sug, aria: `${plural(sug, 'suggestion')}` })
            return out
          }
          case 'storage': {
            const st = state.counts.storage
            if (!st || st.pct == null) return []
            const pct = Math.round(st.pct * 100)
            if (pct >= STORAGE_ERROR_PCT * 100)
              return [{ level: 'error', count: pct, aria: `storage at ${pct}% of quota cap (error)` }]
            if (pct >= STORAGE_WARN_PCT * 100)
              return [{ level: 'warning', count: pct, aria: `storage at ${pct}% of quota cap (warning)` }]
            return []
          }
          default:
            return []
        }
      }
    },
  },
  actions: {
    /** bind the stamp store to a user; a FIRST visit baselines to now
     *  (nothing is "new" from before the user first opened the app) */
    setUser(uid: string) {
      if (this.userId === uid) return
      this.userId = uid
      const stamps = readStamps(uid)
      if (!stamps.testruns && !stamps.cases) {
        stamps.testruns = Date.now()
        stamps.cases = Date.now()
        writeStamps(uid, stamps)
      }
      this.stamps = stamps
    },
    /** fetch the aggregate for the shell's project (quiet on error —
     *  badges are ambient and must never surface as UI failures). A badge
     *  counts the project it stands beside (refine-shell-and-tables R2):
     *  a switch clears the project counts at once, an answer for another
     *  project is dropped, and a failed read keeps this project's last
     *  counts, never another's */
    async load(project: string) {
      if (project !== this.project) {
        this.project = project
        this.counts = {
          new_testruns: 0,
          new_testcases: 0,
          open_defects: 0,
          suggested_defects: 0,
          storage: this.counts.storage,
        }
      }
      if (!project || !this.userId) return
      // the stamps as this fetch sees them: a visit that changes them
      // mid-flight owns the surface (identity compare — clock-free)
      const startedStamps = {
        testruns: this.stamps.testruns ?? 0,
        cases: this.stamps.cases ?? 0,
      }
      try {
        const res = await api<{ data: NavBadgesPayload }>('/api/v1/me/nav-badges', {
          params: {
            project,
            since_runs: startedStamps.testruns,
            since_cases: startedStamps.cases,
          },
        })
        // the shell has moved on: this answer counts a project that no
        // badge stands beside any more
        if (this.project !== project) return
        const next = { ...this.counts, ...res.data }
        // a visit that landed while this fetch was in flight OWNS the
        // surface: never resurrect what the visit just cleared (the
        // next poll re-asks with the new stamp)
        if ((this.stamps.testruns ?? 0) !== startedStamps.testruns) next.new_testruns = 0
        if ((this.stamps.cases ?? 0) !== startedStamps.cases) next.new_testcases = 0
        this.counts = next
        this.loaded = true
      } catch {
        /* offline/forbidden: keep this project's last counts; the next
           poll retries */
      }
    },
    /** VISIT-CLEARS: stamp the surface as seen now and drop its live
     *  count immediately (content that arrived before the visit is no
     *  longer new; content after the stamp still counts on next poll) */
    markVisited(surface: VisitSurface) {
      if (!this.userId) return
      this.stamps = { ...this.stamps, [surface]: Date.now() }
      writeStamps(this.userId, this.stamps)
      if (surface === 'testruns' && this.counts.new_testruns > 0) this.counts.new_testruns = 0
      if (surface === 'cases' && this.counts.new_testcases > 0) this.counts.new_testcases = 0
    },
  },
})
