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
 * selection change, not a new place); CLOSE drops the flag — Back
 * when the previous entry is this same route without `fs`, else a
 * replace (the pushed-enter case vs the deep-link landing).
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
import { computed } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import { withFlags, dropDeepLinkFlags } from '@/lib/chromeFlags'
import { setPendingRect } from '@/components/ui/layers'
import { isFirstEntry, claimBaseEntrySeed, __resetZenSeed } from '@/composables/useZen'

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

export function useOverlayRoute() {
  const route = useRoute()
  const router = useRouter()

  /** the parsed `?fs=` — null when no fullscreen is open */
  const overlay = computed<FsRef | null>(() => parseFs(route.query.fs))
  const isOpen = computed(() => overlay.value !== null)

  /** open: PUSH (Back closes the fullscreen; §7.1's Select law — push
   *  from the overview state). The anchor's rect rides along for the
   *  grow animation. */
  function openOverlay(kind: string, key: string, anchor?: Element | null): void {
    setPendingRect(anchor?.getBoundingClientRect() ?? null)
    void router.push({ query: withFlags(route, { fs: `${kind}:${key}` }) })
  }

  /** step between artifacts: REPLACE (however many you step through,
   *  ONE Back returns to the overview) */
  function stepOverlay(kind: string, key: string): void {
    void router.replace({ query: withFlags(route, { fs: `${kind}:${key}` }) })
  }

  /** close: Back when the previous entry is this route without `fs`
   *  (the pushed-open case); else replace with the flag dropped (a
   *  deep-link landing, a step history) */
  async function closeOverlay(): Promise<void> {
    if (!overlay.value) return
    const back = (window.history.state as { back?: string | null } | null)?.back
    if (typeof back === 'string' && backNamesBaseWithoutFs(back, route)) {
      router.back()
      return
    }
    await router.replace({ query: withFlags(route, { fs: undefined }) })
  }

  /** a raw navigation target that closes the overlay (hosts that
   *  navigate away drop `fs` — withFlags' cross-route rule) */
  function targetWithoutFs(to: RouteLocationRaw): RouteLocationRaw {
    return to
  }

  // ── the first-entry seed (§7.3) ───────────────────────────────────
  if (isOpen.value && isFirstEntry() && claimBaseEntrySeed()) {
    const deepQuery = withFlags(route)
    const baseQuery = dropDeepLinkFlags(route.query)
    void (async () => {
      await router.replace({ query: baseQuery })
      await router.push({ query: deepQuery })
    })()
  }

  return { overlay, isOpen, openOverlay, stepOverlay, closeOverlay, targetWithoutFs }
}

/** does `back` name this route minus `fs` (the router.back() test)? */
function backNamesBaseWithoutFs(back: string, route: { path: string; query: Record<string, unknown> }): boolean {
  try {
    const url = new URL(back, window.location.origin)
    if (url.pathname !== route.path) return false
    const base = withFlags(route, { fs: undefined })
    const baseParams = new URLSearchParams(base)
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
