/**
 * THE selection composable (add-design-system S-N, DESIGN.md §7.1's
 * Select verb): the generic URL <-> selection sync for every
 * master-detail surface. One implementation for report, defects,
 * cases and compare — the generalization of `useDefectsRoute`'s
 * URL law (that composable rewires onto this in its own zone, S4).
 *
 * THE LAW (§7.1, the table's Select row):
 *   open from the overview   PUSH    (Back returns to the overview)
 *   step between items       REPLACE (however many you step through,
 *                                    ONE Back returns to the overview)
 *   close to the overview    PUSH    (the overview is a destination;
 *                                    Forward can still return)
 *
 * THE OVERVIEW IS A DESTINATION (§7.2): nothing selected = the
 * surface's base URL without the selection parameter — shareable,
 * bookmarkable, and what Back from a selection lands on.
 *
 * QUERY PRESERVATION (§7.4): every write goes through `withFlags` —
 * the session flags (`CHROME_FLAGS`) survive every step, and a
 * cross-route write drops `fs` and keeps `zen` only onto a
 * `ZEN_ROUTES` target.
 *
 * THE FIRST-ENTRY RULE (§7.3): a deep link that carries a selection
 * as the tab's FIRST entry seeds a base entry — `replace` the entry
 * with the overview URL, `push` the deep link back — so Back lands on
 * the overview state instead of leaving the app. The shared
 * once-per-load guard (`claimBaseEntrySeed`) keeps zen/fs/selection
 * seeds from stacking.
 */
import { computed } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import { withFlags } from '@/lib/chromeFlags'
import { isFirstEntry, claimBaseEntrySeed, __resetZenSeed } from '@/composables/useZen'

export interface SelectionRouteOptions {
  /** the query key carrying the selected id (e.g. 'sel', 's') */
  key: string
  /** the optional overview route (defaults to the CURRENT route with
   *  the key dropped — a path-param selection passes its overview
   *  target here) */
  overview?: () => RouteLocationRaw
}

export function useSelectionRoute(opts: SelectionRouteOptions) {
  const route = useRoute()
  const router = useRouter()

  /** the selected id ('' = the overview state — a first-class URL,
   *  not an empty pane) */
  const selected = computed(() => {
    const raw = route.query[opts.key]
    if (typeof raw === 'string') return raw
    if (Array.isArray(raw) && typeof raw[0] === 'string') return raw[0]
    return ''
  })
  const isOpen = computed(() => selected.value !== '')

  /** open: PUSH from the overview state, REPLACE on a step (§7.1) */
  function open(id: string): void {
    if (!id) return
    const step = isOpen.value
    const query = withFlags(route, { [opts.key]: id })
    if (step) void router.replace({ query })
    else void router.push({ query })
  }

  /** step: always REPLACE — j/k, arrows, clicking the next row */
  function step(id: string): void {
    if (!id || id === selected.value) return
    void router.replace({ query: withFlags(route, { [opts.key]: id }) })
  }

  /** close to the overview (§7.2): the "Overview" link's target — the
   *  base URL, every other key riding along */
  function close(): void {
    if (!isOpen.value) return
    if (opts.overview) void router.push(opts.overview())
    else void router.push({ query: withFlags(route, { [opts.key]: undefined }) })
  }

  // ── the first-entry seed (§7.3): a deep-linked selection lands on a
  //     REAL overview entry beneath it, so Back returns to the
  //     overview instead of leaving the app
  if (isOpen.value && isFirstEntry() && claimBaseEntrySeed()) {
    const deepQuery = withFlags(route)
    const base = opts.overview?.() ?? { query: withFlags(route, { [opts.key]: undefined }) }
    void (async () => {
      await router.replace(base)
      await router.push({ query: deepQuery })
    })()
  }

  return { selected, isOpen, open, step, close }
}

/** test hook: the shared once-per-load seed guard (see useZen) */
export function __resetSelectionSeed(): void {
  __resetZenSeed()
}
