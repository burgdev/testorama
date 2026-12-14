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
 * tags disable auto-pageview (umami: data-auto-pageview="false";
 * plausible: the manual script variant), so our sanitized name is the
 * only pageview that ever fires.
 */

/** The native provider globals the injected scripts define. */
interface UmamiGlobal {
  track: (nameOrPayload: string | { url: string }, props?: Record<string, unknown>) => void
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

/** Resolve the native adapter from the injected globals (no-op when absent). */
function native(): Analytics {
  const umami = typeof window !== 'undefined' ? window.umami : undefined
  if (umami?.track) {
    return {
      pageView: (route) => umami.track({ url: route }),
      event: (name, props) => umami.track(name, props),
    }
  }
  const plausible = typeof window !== 'undefined' ? window.plausible : undefined
  if (plausible) {
    return {
      pageView: (route) => plausible('pageview', { u: route }),
      event: (name, props) => plausible(name, { props }),
    }
  }
  return { pageView: () => {}, event: () => {} }
}

/** Exported for tests: swap the resolved adapter. */
export const analytics: Analytics = native()

/** Route tracking: the ROUTE NAME (+ the settings section when present). */
export function pageViewRoute(to: { name?: unknown; query?: Record<string, unknown>; fullPath?: string }): void {
  const name = typeof to.name === 'string' && to.name ? to.name : 'unknown'
  if (name === 'settings') {
    const section = typeof to.query?.section === 'string' && to.query.section ? to.query.section : ''
    analytics.pageView(section ? `settings:${section}` : 'settings')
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
