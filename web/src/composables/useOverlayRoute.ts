/**
 * THE overlay composable (add-design-system S-N, DESIGN.md §7.4/§7.5
 * rung 5): `?fs=<kind>:<key>` — the fullscreen artifact state. A
 * traceback, an attachment, a description, a result: "look at this
 * trace" becomes a LINK, and Back closes the fullscreen instead of
 * leaving the report (the four view-flag offenders of §7's audit:
 * TracebackView, DescriptionSection, the report's rp-fullsize-modal,
 * the AttachmentChip preview — S6 migrates them onto this).
 *
 * THE URL LAW (§7.4): `fs` is a session flag (`CHROME_FLAGS`); every
 * write keeps the other flags through `withFlags`. OPEN pushes (a new
 * place: Back closes it); STEP replaces (switching artifacts is a
 * selection change, not a new place); CLOSE puts `fs` back as it was —
 * Back when the previous entry is this same route apart from `fs`
 * (whatever its `fs` was: none, or the artifact this one was opened
 * over), else a replace that drops it (a deep-link landing).
 *
 * THE GROW ANCHOR (§7.5's motion): the fullscreen grows from the
 * source element's rect. `openOverlay(kind, key, anchor)` captures the
 * anchor's rect; the `TorFullscreen` host reads `takePendingRect()`
 * once when the overlay appears and animates from it (transform only,
 * the move curve, 320ms).
 *
 * THE FIRST-ENTRY RULE (§7.3): a shared `?fs=` link opened as the
 * tab's FIRST entry has no in-app entry for Back to pop — the seed
 * `replace`s the entry with the base URL (the same route without the
 * deep-link flags) and `push`es the deep link back. Back then lands
 * on the report overview; a second Back leaves. Guarded once per app
 * load (the shared guard with `useZen`, which runs first from
 * App.vue's setup and folds `fs` into the same base when both are
 * present).
 */
import { computed, provide, ref, watch, type Ref } from 'vue'
import { isNavigationFailure, NavigationFailureType, useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import { withFlags, dropDeepLinkFlags } from '@/lib/chromeFlags'
import { setPendingRect } from '@/components/ui/layers'
import { isFirstEntry, claimBaseEntrySeed, __resetZenSeed } from '@/composables/useZen'
import { FS_SHOWN } from '@/lib/attachmentTypes'

/** the parsed `?fs=` value — `<kind>:<key>`; kinds are the callers'
 *  vocabulary (`trace`, `att`, `desc`, `result`, `fixture`), the key
 *  is opaque to this composable (an id, a hash) */
export interface FsRef {
  kind: string
  key: string
}

/** parse `<kind>:<key>`; a malformed value selects nothing (the URL
 *  is the truth — garbage never opens a broken fullscreen) */
export function parseFs(raw: unknown): FsRef | null {
  if (typeof raw !== 'string') return null
  const i = raw.indexOf(':')
  if (i <= 0 || i >= raw.length - 1) return null
  const kind = raw.slice(0, i)
  if (!/^[a-z][a-z0-9-]*$/.test(kind)) return null
  return { kind, key: raw.slice(i + 1) }
}

/** WHAT THE PAGE HAS SHOWN (openspec fix-attachment-viewer-ux, R2): a detail
 *  writes the attachment it shows under `fs`, and the page keeps it until `fs`
 *  names something else. A window crossing 1024 mounts the detail anew, and
 *  that is no arrival; a cold link and a reload find nothing kept */
export function provideShownAtt(overlay: Readonly<Ref<FsRef | null>>): void {
  const shown = ref('')
  watch(
    overlay,
    (now) => {
      if (now?.kind !== 'att' || now.key !== shown.value) shown.value = ''
    },
    { flush: 'sync' },
  )
  provide(FS_SHOWN, shown)
}

export function useOverlayRoute() {
  const route = useRoute()
  const router = useRouter()

  /** the parsed `?fs=` — null when no fullscreen is open */
  const overlay = computed<FsRef | null>(() => parseFs(route.query.fs))
  const isOpen = computed(() => overlay.value !== null)

  /** open: PUSH (Back closes the fullscreen; §7.1's Select law — push
   *  from the overview state). The anchor's rect rides along for the
   *  grow animation. THE HASH RIDES TOO: vue-router does NOT inherit
   *  the current hash into a query-only location — a route with its
   *  own hash grammar (the report's #<rid> selection) would lose the
   *  selection under the fullscreen without it (S6's hand-over fix).
   */
  function openOverlay(kind: string, key: string, anchor?: Element | null): void {
    setPendingRect(anchor?.getBoundingClientRect() ?? null)
    void router.push({ query: withFlags(route, { fs: `${kind}:${key}` }), hash: route.hash })
  }

  /** step between artifacts: REPLACE (however many you step through,
   *  ONE Back returns to the overview) */
  function stepOverlay(kind: string, key: string): void {
    void router.replace({ query: withFlags(route, { fs: `${kind}:${key}` }), hash: route.hash })
  }

  /** close: Back when the previous entry is this route apart from `fs`
   *  (the pushed-open case, over nothing or over another artifact); else
   *  replace with the flag dropped (a deep-link landing) */
  async function closeOverlay(): Promise<void> {
    if (!overlay.value) return
    const back = (window.history.state as { back?: string | null } | null)?.back
    if (typeof back === 'string' && backNamesThisRoute(back, route)) {
      router.back()
      return
    }
    await router.replace({ query: withFlags(route, { fs: undefined }), hash: route.hash })
  }

  /** a raw navigation target that closes the overlay (hosts that
   *  navigate away drop `fs` — withFlags' cross-route rule) */
  function targetWithoutFs(to: RouteLocationRaw): RouteLocationRaw {
    return to
  }

  // ── the first-entry seed (§7.3) ───────────────────────────────────
  // THE RETRY (S6's hand-over note): vue-router RESOLVES an aborted
  // navigation with a NavigationFailure, never rejects — a concurrent
  // boot write (a tab reveal landing on the same tick) cancels the
  // seed's replace and the base entry silently never lands; the dance
  // checks each step's failure and retries once (the competitor has
  // landed by then, the second dance is uncontended). This is the
  // retry fix-attachment-back's view-level seed carried; S6's report
  // migration onto this composable inherited the obligation with it.
  if (isOpen.value && isFirstEntry() && claimBaseEntrySeed()) {
    const deepQuery = withFlags(route)
    const baseQuery = dropDeepLinkFlags(route.query)
    void (async () => {
      for (let attempt = 0; attempt < 2; attempt++) {
        // THE HASH RIDES BOTH STEPS (the opus review's fix 2 — same law
        // as openOverlay): vue-router does not inherit the current hash
        // into a query-only location, so a shared `?fs=result:<rid>#<rid>`
        // first entry lost its selection on load (the seed's replace
        // blanked the hash and the push never re-added it)
        const r = await router.replace({ query: baseQuery, hash: route.hash })
        if (isNavigationFailure(r, NavigationFailureType.cancelled) || isNavigationFailure(r, NavigationFailureType.duplicated)) continue
        const p = await router.push({ query: deepQuery, hash: route.hash })
        if (isNavigationFailure(p, NavigationFailureType.cancelled) || isNavigationFailure(p, NavigationFailureType.duplicated)) continue
        return
      }
    })()
  }

  return { overlay, isOpen, openOverlay, stepOverlay, closeOverlay, targetWithoutFs }
}

/** does `back` name this route apart from `fs` (the router.back() test)? A
 *  trailing slash is no other page: a report's address may arrive with one,
 *  and the pushed entry has none */
function backNamesThisRoute(back: string, route: { path: string; query: Record<string, unknown> }): boolean {
  try {
    const url = new URL(back, window.location.origin)
    const page = (path: string) => path.replace(/\/$/, '')
    if (page(url.pathname) !== page(route.path)) return false
    const base = withFlags(route, { fs: undefined })
    const baseParams = new URLSearchParams(base)
    url.searchParams.delete('fs')
    const keys = new Set([...baseParams.keys(), ...url.searchParams.keys()])
    for (const k of keys) {
      if (baseParams.get(k) !== url.searchParams.get(k)) return false
    }
    return true
  } catch {
    return false
  }
}

/** test hook: reset the once-per-load seed guard */
export function __resetOverlaySeed(): void {
  __resetZenSeed()
}
