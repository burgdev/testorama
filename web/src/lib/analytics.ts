/**
 * The analytics shim (openspec add-pluggable-analytics): the ONLY
 * interface the SPA calls. The server injects the provider's script
 * tag into the shell <head> when [analytics] is configured; this shim
 * detects WHICH native provider landed (window.umami vs
 * window.plausible) and speaks its dialect. No script tag → every call
 * is a no-op (zero telemetry by default).
 *
 * THE DATA-CONTENT BAN: pageView carries the ROUTE NAME (to.name -
 * "testrun-report", "settings"), NEVER the resolved path. The injected
 * tags turn the trackers' own tracking off (umami:
 * data-auto-track="false"; plausible: the manual script variant), so our
 * sanitized name is the only pageview that ever fires.
 *
 * THE COMPLETED-NAVIGATION LAW (openspec fix-page-view-on-cancelled-
 * navigation): a page view is counted for a navigation that COMPLETED,
 * and for no other — pageViewRoute below is the subscription itself, and
 * the law is its doc comment's.
 */
import type { NavigationFailure, RouteLocationNormalizedLoaded } from 'vue-router'

/** The part of Umami's payload the shim reads and writes. */
interface UmamiPayload {
  website?: string
  hostname?: string
  screen?: string
  language?: string
  url?: string
  name?: string
  data?: Record<string, unknown>
}

/** The native provider globals the injected scripts define. */
interface UmamiGlobal {
  track: (build: (current: UmamiPayload) => UmamiPayload) => void
}
type PlausibleGlobal = (
  event: string,
  options?: { u?: string; props?: Record<string, unknown> },
) => void

declare global {
  interface Window {
    umami?: UmamiGlobal
    plausible?: PlausibleGlobal
  }
}

export interface Analytics {
  /** A pageview for a ROUTE NAME (never a resolved path). */
  pageView(route: string): void
  /** A feature-variant event (name + short props, no data content). */
  event(name: string, props?: Record<string, unknown>): void
}

/** Umami sends made before the tracker ran, oldest first. */
const held: Array<(current: UmamiPayload) => UmamiPayload> = []

/** Hand the held sends to the tracker; with no tracker they are dropped. */
function flushHeld(): void {
  const umami = window.umami
  for (const build of held.splice(0)) umami?.track?.(build)
}

/**
 * One Umami send (openspec fix-umami-auto-track).
 *
 * THE FUNCTION FORM, ALWAYS: the tracker's own payload (`current`) holds
 * the resolved path, the page title and the referrer, and a name or an
 * object form would send it or lose the website id. The payload returned
 * here is an allowlist: the tracker's website, hostname, screen and
 * language, plus `fields`. Nothing else of `current` passes.
 *
 * THE TRACKER ARRIVES AFTER THIS BUNDLE: the server's tag runs after the
 * bundle's own script, so window.umami is read at each send, never at
 * import. Before the page's load event a send with no tracker is held; by
 * `load` every deferred script has run.
 */
function sendUmami(fields: Pick<UmamiPayload, 'url' | 'name' | 'data'>): void {
  held.push(({ website, hostname, screen, language }) => ({ website, hostname, screen, language, ...fields }))
  if (window.umami?.track || document.readyState === 'complete') flushHeld()
  else if (held.length === 1) window.addEventListener('load', flushHeld, { once: true })
}

/** Resolve the native adapter (every call is a no-op without its global). */
function native(): Analytics {
  // Plausible is still read once, at import: in the served shell its script
  // has not run yet, so nothing is recorded. Do not move this lookup to the
  // call alone: its script sends document.referrer with every event, and
  // location.href with an event that has no `u`.
  const plausible = typeof window !== 'undefined' ? window.plausible : undefined
  if (plausible) {
    return {
      pageView: (route) => plausible('pageview', { u: route }),
      event: (name, props) => plausible(name, { props }),
    }
  }
  // The last page view's route name: what an event carries as its url.
  let url = ''
  return {
    pageView: (route) => {
      url = route
      sendUmami({ url })
    },
    event: (name, data) => sendUmami({ url, name, data }),
  }
}

/** The settings sections a page view may name: SettingsView's topics (a cell pins the two equal). */
export const SETTINGS_SECTIONS: ReadonlySet<string> = new Set([
  'general', 'spaces', 'virtual-projects', 'reports', 'filters', 'labels', 'defects',
  'detection-policy', 'detectors', 'requirements', 'milestones', 'links', 'variables', 'server',
])

/** Exported for tests: swap the resolved adapter. */
export const analytics: Analytics = native()

/**
 * Route tracking: the ROUTE NAME (+ the settings section when it is a topic) —
 * and the page-view subscription itself: main.ts hands this function to
 * `router.afterEach`, so vue-router calls it for EVERY settled navigation
 * with (to, from, failure) — its NavigationHookAfter. A page view is
 * counted for a navigation that COMPLETED, and for no other: when the
 * router reports a failure, nothing is sent. The failed kinds count none:
 * a navigation a later one supersedes (cancelled — its target is a page the
 * reader never reached), a navigation a guard refuses (aborted) and a
 * navigation to the page already shown (duplicated — no history entry is
 * written). A redirect issued by a guard is no failure that reaches
 * afterEach: the router recurses into the target, and this runs once, for
 * the route it landed on, and counts once. The router hands a
 * NavigationFailure or undefined — never null, 0 or '' — so the one read is
 * `failure !== undefined` (installLayers' own afterEach reads it the same
 * way). `from` is never read: the law is the landing's alone.
 */
export function pageViewRoute(
  to: { name?: unknown; query?: Record<string, unknown>; fullPath?: string },
  _from?: RouteLocationNormalizedLoaded,
  failure?: NavigationFailure | void,
): void {
  if (failure !== undefined) return
  const name = typeof to.name === 'string' && to.name ? to.name : 'unknown'
  if (name === 'settings') {
    // The query is the reader's to type: only a known section leaves.
    const section = to.query?.section
    const known = typeof section === 'string' && SETTINGS_SECTIONS.has(section)
    analytics.pageView(known ? `settings:${section}` : 'settings')
    return
  }
  analytics.pageView(name)
}

// --- the minimal event set (same grammar as the TUI proxy lane) ---------------

/** Which compare variant is in use. */
export function trackCompareMode(mode: 'diff' | 'dual'): void {
  analytics.event('compare_mode', { mode })
}

/** Which filter kind was applied (never the filter's content). */
export function trackFilterApplied(type: 'status' | 'label' | 'search' | 'flaky' | 'retry'): void {
  analytics.event('filter_applied', { type })
}

/** Which export format was used. */
export function trackExportUsed(format: 'static' | 'html'): void {
  analytics.event('export_used', { format })
}

/** Which grouping the report renders. */
export function trackGroupingUsed(grouping: 'suites' | 'flat' | 'behaviors' | 'packages'): void {
  analytics.event('grouping_used', { grouping })
}
