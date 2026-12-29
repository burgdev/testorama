/**
 * THE ONE PROJECT BEHIND THE SHELL (openspec refine-shell-and-tables R1):
 * the rail's entries, their badges, the `g` keys, the links to Settings,
 * the rail's line and Settings' own fallback all read this answer, so the
 * rail cannot open one project and count another.
 *
 * The chain: the address's project; else, on Settings, its `?project=`;
 * else the project remembered in this browser, while the listing still
 * holds it (a deleted project or a revoked grant falls through once the
 * listing is read, never rides); else the first listed.
 */
import { computed, type ComputedRef } from 'vue'
import { useRoute, type RouteLocationNormalizedLoaded } from 'vue-router'
import { usePrefsStore } from '@/stores/prefs'
import { useProjectsStore } from '@/stores/projects'

export function useShellProject(): ComputedRef<string> {
  const route = useRoute()
  const projects = useProjectsStore()
  const prefs = usePrefsStore()
  return computed(() => {
    const here = route.params.project
    if (typeof here === 'string' && here) return here
    const picked = route.name === 'settings' ? route.query.project : ''
    if (typeof picked === 'string' && picked) return picked
    // the per-browser last-project record (navigation memory, the device
    // bucket's `_lastProject`)
    const last = prefs.lastProject
    if (last && (!projects.loaded || projects.items.some((p) => p.id === last))) return last
    return projects.items[0]?.id ?? ''
  })
}

/** routes that hand on to another address before a reader settles: what
 *  the shell says of a page without a project is not said on them */
const RESOLVERS = new Set(['landing', 'project-space-redirect', 'report-legacy', 'report-legacy-testorama'])

/** whether the reader stands on a page without a project in its address.
 *  An unnamed route is the router's start location: the address is not
 *  read yet, so nothing is said of it either */
export function isOffProject(route: Pick<RouteLocationNormalizedLoaded, 'name' | 'params'>): boolean {
  return !!route.name && !route.params.project && !RESOLVERS.has(String(route.name))
}
