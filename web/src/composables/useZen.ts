/**
 * THE zen composable (add-design-system S-N, DESIGN.md §7.6): zen is
 * sustained work on a whole surface without app chrome. It is a FLAG
 * ON THE SAME ROUTE — never an input to `embedMode`, never a remount:
 * the shell hides its chrome through the `.shell.is-zen` class, so
 * selection, tabs, filters, scroll and split widths survive entering
 * and exiting. Exit returns you exactly where you were.
 *
 * THE URL LAW (§7.4): `?zen=1` on a `ZEN_ROUTES` surface, plus the
 * legacy aliases read IN PLACE (`board ?nav=0`, `defect-detail
 * ?nav=0&full=1` — `lib/chromeFlags.ts` owns the table). Zen is never
 * sticky across sessions: a fresh visit starts with chrome on.
 *
 * ENTER: a toolbar button, the `f` key (ui/keys.ts, suppressed in text
 * fields), a pushed `?zen=1` URL. EXIT: the "Exit zen" pill
 * (ui/TorZenPill), Esc when no layer is open above (the keys
 * registry), `f` again, and Back.
 *
 * EXIT WITHOUT DUPLICATE ENTRIES (§7.6): `router.back()` when the
 * previous entry is the same route without the chrome-off state
 * (`history.state.back` matches the base query); otherwise `replace`
 * with the flag dropped — the deep-link and alias-landing cases. An
 * alias exit drops ONLY the chrome-off part (`nav=0`): `full=1` and
 * `tv=1` are the surface's own state and stay.
 *
 * THE FIRST-ENTRY RULE (§7.3): when the app BOOTS on a zen URL as the
 * tab's first entry (a wall screen's `?nav=0&tv=1`), Back has no
 * in-app entry to pop — so the composable seeds one: `replace` the
 * entry with the surface's BASE URL (the same route without the
 * deep-link flags) and `push` the zen URL back. That is history
 * bookkeeping BENEATH the alias — the current entry still carries
 * `nav=0`, nothing remounts, nothing redirects (§7.4's
 * disambiguation). Away from the first entry, aliases are read in
 * place with no history surgery at all.
 */
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ZEN_ROUTES,
  chromeOf,
  dropZenFlags,
  withFlags,
  flagValue,
  dropDeepLinkFlags,
} from '@/lib/chromeFlags'

/** the seed guard (§7.3): ONE base-entry surgery per app load — the
 *  first composable that finds deep-link state on a first entry claims
 *  it (useZen runs from App.vue's setup, so zen/fs URLs are seeded
 *  before any surface mounts; a selection deep link is seeded by
 *  `useSelectionRoute` when no chrome deep link is present) */
let seededThisLoad = false

/** true when the tab's current entry is its FIRST (`history.state.back
 *  === null` — vue-router writes `back: null` on the entry it creates
 *  at boot); a Back here would leave the app, which is why §7.3 seeds
 *  a base entry beneath deep-linked state */
export function isFirstEntry(): boolean {
  const state = window.history.state as { back?: string | null } | null
  return state == null || state.back === null || state.back === undefined
}

/** claim the once-per-load seed; false when another composable took
 *  it — shared with useOverlayRoute/useSelectionRoute so a zen+fs (or
 *  selection) deep link seeds exactly ONE base entry */
export function claimBaseEntrySeed(): boolean {
  if (seededThisLoad) return false
  seededThisLoad = true
  return true
}

/** does `back` (a vue-router full path string) name THIS route without
 *  any deep-link flags? — the `router.back()` exit test (§7.6) */
function backIsBase(back: string, route: { path: string; query: Record<string, unknown> }): boolean {
  try {
    const url = new URL(back, window.location.origin)
    if (url.pathname !== route.path) return false
    const base = dropZenFlags(route)
    const baseParams = new URLSearchParams(base)
    const backParams = url.searchParams
    const keys = new Set([...baseParams.keys(), ...backParams.keys()])
    for (const k of keys) {
      if (baseParams.get(k) !== backParams.get(k)) return false
    }
    return true
  } catch {
    return false
  }
}

export function useZen() {
  const route = useRoute()
  const router = useRouter()

  const chrome = computed(() => chromeOf(route))
  /** §7.6: zen is active exactly when the chrome table says so —
   *  `chromeOf` folds the aliases and the embed no-op into one truth */
  const active = computed(() => chrome.value.zen)
  /** true when THIS route is zen-capable (the enter paths no-op
   *  elsewhere: settings and lists of lists do not get zen) */
  const capable = computed(() => ZEN_ROUTES.has(String(route.name ?? '')))

  /** enter: PUSH `?zen=1` keeping every flag (§7.4's contract); THE
   *  HASH RIDES TOO (the S6 fix round's hand-back, same class as the
   *  seed below): S6 put zen on the hash-grammar report, where a
   *  query-only push drops the `#<rid>` selection — vue-router never
   *  inherits the hash into a query-only location */
  function enter(): void {
    if (active.value || !capable.value) return
    void router.push({ query: withFlags(route, { zen: flagValue(true) }), hash: route.hash })
  }

  /** exit: Back when the previous entry is this same route without the
   *  chrome-off state; else replace with the flag (and only the flag)
   *  dropped — §7.6 "Exit without duplicate entries" */
  async function exit(): Promise<void> {
    if (!active.value) return
    const back = (window.history.state as { back?: string | null } | null)?.back
    if (typeof back === 'string' && backIsBase(back, route)) {
      router.back()
      return
    }
    await router.replace({ query: dropZenFlags(route), hash: route.hash })
  }

  function toggle(): void {
    if (active.value) void exit()
    else enter()
  }

  // ── the first-entry seed (§7.3 + §7.4's disambiguation) ────────────
  // runs ONCE per load, REACTIVELY: at app boot App.vue's setup runs
  // BEFORE the initial route resolves (route = START, no query), so a
  // setup-time check never sees the deep link — the watch fires when
  // the resolved route makes zen ACTIVE (a boot-time alias/zen URL)
  // while the entry is still the tab's FIRST. Entering zen later (the
  // f key, a click) pushes its own entry, so `isFirstEntry()` is false
  // there and no surgery runs — aliases are read in place away from
  // the first entry. The seed `replace`s the entry with the base URL
  // (deep-link flags dropped — including `fs`, so a shared zen+
  // fullscreen link seeds one honest base), then `push`es the
  // deep-linked URL back: the user-visible URL never changes.
  watch(
    active,
    (on) => {
      if (!on || seededThisLoad || !isFirstEntry() || !claimBaseEntrySeed()) return
      const deepQuery = withFlags(route)
      const baseQuery = dropDeepLinkFlags(route.query)
      void (async () => {
        // THE HASH RIDES BOTH STEPS (the opus review's fix 3, the same
        // class as useOverlayRoute's seed): a shared `?zen=1#<rid>`
        // first entry kept losing its selection — the seed's replace
        // blanked the hash and the push never re-added it
        await router.replace({ query: baseQuery, hash: route.hash })
        await router.push({ query: deepQuery, hash: route.hash })
      })()
    },
    { immediate: true },
  )

  return { active, capable, enter, exit, toggle }
}

/** test hook: reset the once-per-load seed guard (a fresh jsdom app
 *  mount per test must be able to seed again) */
export function __resetZenSeed(): void {
  seededThisLoad = false
}
