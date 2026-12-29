/**
 * The analytics shim (openspec add-pluggable-analytics): native-adapter
 * dispatch over the injected globals, the ROUTE-NAME law (never the
 * resolved path), the settings-section composition and the minimal
 * event set. The module resolves its adapter AT IMPORT TIME (it mirrors
 * the browser reality: the provider global exists before the bundle
 * runs), so each case re-imports the module fresh. The last describe is
 * the completed-navigation law (openspec fix-page-view-on-cancelled-
 * navigation): pageViewRoute as the afterEach subscription, on real
 * routers.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { isNavigationFailure, NavigationFailureType, type Router } from 'vue-router'
import type { Analytics } from '@/lib/analytics'

async function loadShim(): Promise<typeof import('@/lib/analytics')> {
  vi.resetModules()
  return await import('@/lib/analytics')
}

/** What an Umami send may carry besides `url` (and `name`, `data` on an event). */
const OWN = { website: 'web-1', hostname: 'tor.example', screen: '1280x720', language: 'en-US' }

/**
 * A tracker as the supported ones are (v2.1.0 on): a name is sent with the
 * tracker's whole payload, an object as it is, and a function's return as it
 * is. Its own payload holds what must never leave: the title, the resolved
 * path, the referrer, a tag and a distinct id. `sent` is what goes on the wire.
 */
function fakeUmami() {
  const sent: Array<Record<string, unknown>> = []
  const current = () => ({
    ...OWN,
    title: 'Nightly #141 · demo · Testorama',
    url: '/projects/acme/testruns/01J9/report',
    referrer: 'https://tor.example/projects/acme/testruns',
    tag: 'acme-build',
    id: 'reader@acme',
  })
  const track = (arg: unknown, data?: unknown) => {
    const payload =
      typeof arg === 'function' ? arg(current()) : typeof arg === 'object' ? arg : { ...current(), name: arg, data }
    sent.push(JSON.parse(JSON.stringify(payload)))
  }
  window.umami = { track } as unknown as NonNullable<Window['umami']>
  return { sent, urls: () => sent.map((p) => p.url) }
}

describe('analytics shim (lib/analytics.ts)', () => {
  beforeEach(() => {
    delete (window as { umami?: unknown }).umami
    delete (window as { plausible?: unknown }).plausible
  })

  it('speaks umami: every send carries the allowed keys and no others, with the route name as url', async () => {
    const { sent } = fakeUmami()
    const { analytics } = await loadShim()
    analytics.pageView('testrun-report')
    analytics.event('compare_mode', { mode: 'dual' })
    analytics.event('tui_connected')
    expect(sent).toEqual([
      { ...OWN, url: 'testrun-report' },
      { ...OWN, url: 'testrun-report', name: 'compare_mode', data: { mode: 'dual' } },
      { ...OWN, url: 'testrun-report', name: 'tui_connected' },
    ])
  })

  it('speaks plausible: pageView → pageview {u}, event → {props}', async () => {
    const plausible = vi.fn()
    window.plausible = plausible
    const { analytics } = await loadShim()
    analytics.pageView('settings')
    analytics.event('grouping_used', { grouping: 'flat' })
    expect(plausible).toHaveBeenCalledWith('pageview', { u: 'settings' })
    expect(plausible).toHaveBeenCalledWith('grouping_used', { props: { grouping: 'flat' } })
  })

  it('is a compiled-in no-op when no provider global exists (zero telemetry)', async () => {
    const { analytics } = await loadShim()
    expect(() => {
      analytics.pageView('dashboards')
      analytics.event('export_used', { format: 'static' })
    }).not.toThrow()
  })

  it('pageViewRoute sends the ROUTE NAME, never the resolved path', async () => {
    const { sent } = fakeUmami()
    const { pageViewRoute } = await loadShim()
    pageViewRoute({ name: 'testrun-report', fullPath: '/projects/acme/testruns/123/report' })
    expect(sent).toEqual([{ ...OWN, url: 'testrun-report' }])
  })

  it('settings carries the section', async () => {
    const plausible = vi.fn()
    window.plausible = plausible
    const { pageViewRoute } = await loadShim()
    pageViewRoute({ name: 'settings', query: { section: 'labels' } })
    pageViewRoute({ name: 'settings' })
    expect(plausible).toHaveBeenNthCalledWith(1, 'pageview', { u: 'settings:labels' })
    expect(plausible).toHaveBeenNthCalledWith(2, 'pageview', { u: 'settings' })
  })

  it('a section outside the settings topics is never sent: the bare route name stands', async () => {
    const { sent } = fakeUmami()
    const { pageViewRoute } = await loadShim()
    for (const section of ['secret-project', 'labels?q=secret-project', ['labels', 'secret-project']]) {
      pageViewRoute({ name: 'settings', query: { section } })
      expect(sent.splice(0)).toEqual([{ ...OWN, url: 'settings' }])
    }
  })

  it('the sections the shim knows are the settings topics', async () => {
    const { readFileSync } = await import('node:fs')
    const view = readFileSync('src/views/SettingsView.vue', 'utf8')
    const from = view.indexOf('const TOPICS')
    const topics = view.slice(from, view.indexOf('\n]', from))
    const { SETTINGS_SECTIONS } = await loadShim()
    expect([...SETTINGS_SECTIONS]).toEqual([...topics.matchAll(/key: '([^']+)'/g)].map((m) => m[1]))
    expect([...SETTINGS_SECTIONS]).toEqual([
      'general', 'spaces', 'virtual-projects', 'reports', 'filters', 'labels', 'defects',
      'detection-policy', 'detectors', 'requirements', 'milestones', 'links', 'variables', 'server',
    ])
  })

  it('unknown/missing route names degrade to "unknown", never leak paths', async () => {
    const { sent } = fakeUmami()
    const { pageViewRoute } = await loadShim()
    pageViewRoute({ name: undefined, fullPath: '/projects/secret-project/testruns/9' })
    expect(sent).toEqual([{ ...OWN, url: 'unknown' }])
  })

  it('the minimal event set carries feature variants only', async () => {
    const { sent } = fakeUmami()
    const m = await loadShim()
    m.trackCompareMode('diff')
    m.trackFilterApplied('flaky')
    m.trackExportUsed('static')
    m.trackGroupingUsed('behaviors')
    expect(sent.map((p) => [p.name, p.data])).toEqual([
      ['compare_mode', { mode: 'diff' }],
      ['filter_applied', { type: 'flaky' }],
      ['export_used', { format: 'static' }],
      ['grouping_used', { grouping: 'behaviors' }],
    ])
  })
})

// The browser's order (openspec fix-umami-auto-track): the server's tag runs
// after the bundle's own script, so the shim is imported while window.umami
// does not exist yet and the page has not loaded.
describe('analytics shim: the tracker arrives after the bundle', () => {
  let readyState: DocumentReadyState
  beforeEach(() => {
    delete (window as { umami?: unknown }).umami
    delete (window as { plausible?: unknown }).plausible
    readyState = 'interactive'
    Object.defineProperty(document, 'readyState', { configurable: true, get: () => readyState })
  })
  afterEach(() => {
    delete (document as { readyState?: unknown }).readyState
  })

  function load(): void {
    readyState = 'complete'
    window.dispatchEvent(new Event('load'))
  }

  it('holds what is sent before the tracker has run, and sends it in order, once each', async () => {
    const { analytics } = await loadShim()
    analytics.pageView('dashboard')
    analytics.pageView('testruns')
    const { urls } = fakeUmami() // the tracker runs
    analytics.pageView('defects') // before load: still behind the two held
    load()
    expect(urls()).toEqual(['dashboard', 'testruns', 'defects'])
  })

  it('sends on load what was held, with no later call to carry it', async () => {
    const { analytics } = await loadShim()
    analytics.pageView('dashboard')
    const { urls } = fakeUmami()
    expect(urls()).toEqual([])
    load()
    expect(urls()).toEqual(['dashboard'])
  })

  it('drops what was held when the page loads without a tracker', async () => {
    const { analytics } = await loadShim()
    analytics.pageView('dashboard')
    load()
    const { urls } = fakeUmami()
    analytics.pageView('testruns')
    expect(urls()).toEqual(['testruns'])
  })

  it('drops a send made after load with no tracker', async () => {
    readyState = 'complete'
    const { analytics } = await loadShim()
    analytics.pageView('dashboard')
    const { urls } = fakeUmami()
    analytics.pageView('testruns')
    expect(urls()).toEqual(['testruns'])
  })
})

// The Analytics interface shape is the contract the (out-of-lane)
// component call-sites will consume — pin it compiles with the shim's
// structural type.
it('satisfies the exported Analytics interface', async () => {
  window.umami = { track: vi.fn() }
  const { analytics } = await loadShim()
  const a: Analytics = analytics
  expect(a).toBeTruthy()
})

// THE COMPLETED-NAVIGATION LAW (openspec fix-page-view-on-cancelled-navigation,
// the spec's P2; design §1, §3): pageViewRoute IS the page-view subscription —
// main.ts hands it to `router.afterEach` — and vue-router calls that hook for
// EVERY settled navigation, the failed ones included, with the failure as the
// third argument (its NavigationHookAfter). A page view is counted for a
// navigation that COMPLETED, and for no other.
//
// The mechanics: a minimal REAL router (a memory history, a six-route table),
// a fresh router per shape; the shim loaded fresh with `window.umami`
// recording and the production function from that same fresh module installed
// by main.ts's own line. The views sent, IN ORDER, are compared whole — the
// observation the spec names. Each cell first proves its shape is the real
// thing (the router's own failure kind, or the landing), so a mechanics drift
// reads as its own red and never as a green pin.
//
//   shape                                  counts    the check removed / inverted
//   a plain navigation (a, then b)         a, b      a, b / (none)
//   b held in a guard, c supersedes it     c         c, b / b
//   x refused by a guard                   a         a, x / x
//   a pushed while on a                    a         a, a / a — inverted is green
//                                                       on this shape alone; the
//                                                       plain and redirected
//                                                       cells carry it
//   y redirected by a guard to z           a, z      a, z / (none)
//
// The partial mutants (the spec review's, for the code review), as measured:
// cancelled only excluded → refused and duplicated red; aborted + cancelled
// only → duplicated red; duplicated only → superseded and refused red too
// (P1's red, spaceRouting.spec, is the named one); the subscription wired to
// beforeEach instead → superseded red — its guard chain runs to the end
// before the router cancels it — and P1 red, while refused and redirected
// stay green HERE: the shape's own guard is registered ahead (main.ts's
// order: the guards first, the subscription last) and ends the navigation
// before a guard-shaped subscriber runs.
//
// THE SIXTH CELL (openspec fix-test-mechanics-batch-9, item 3): the five
// standing shapes tell afterEach from beforeEach ALONE. Measured on
// vue-router 4.6.5: `navigate` runs the phases leave → beforeEach →
// beforeRouteUpdate → beforeEnter → beforeRouteEnter → beforeResolve, each
// closed by its cancelled-navigation check, never between a phase's guards —
// so a navigation cancelled while held in a beforeEach guard never REACHES a
// beforeResolve guard, and a subscription wired to beforeResolve through a
// wrapper that hands the route alone (`r.beforeResolve((to) =>
// pageViewRoute(to))`) is green on all five (and on P1: its hold is a
// beforeEach guard too). The raw wirings hang every navigation (a
// three-parameter guard is next-style to the router: its return is ignored
// and it never calls next) — a red by timeout, a dead app at the first
// navigation; recorded, not pinned. THE SIXTH SHAPE: the hold sits in a
// beforeResolve guard registered AFTER the subscription (the deferred
// action's guard, useDeferredAction's install, is registered per mounted
// component — after the subscription — so the order is real): such a
// subscription runs for b BEFORE the hold and counts it though cancelled
// (`b, c`: M3-a, the mis-wiring the standing cells cannot see); afterEach
// counts c alone. The law's own M1 (the failure check removed) reads `b, c`
// here too and M2 (inverted) `b`.
describe('pageViewRoute as the afterEach subscription: a page view for a navigation that completed, and for no other', () => {
  /** a fresh router with the production subscription; `guard` is registered before it (main.ts's order), `after` after it; `sent` = the route names the shim sent, in order */
  async function shapedRouter(guard?: (r: Router) => void, after?: (r: Router) => void): Promise<{ router: Router; sent: string[] }> {
    const sent: string[] = []
    window.umami = {
      track: (build) => {
        sent.push(build({ website: 'web-1' }).url as string)
      },
    }
    const { pageViewRoute } = await loadShim()
    const { createRouter, createMemoryHistory } = await import('vue-router')
    const Leaf = defineComponent({ render: () => null })
    const table = ['a', 'b', 'c', 'x', 'y', 'z'].map((n) => ({ path: `/${n}`, name: n, component: Leaf }))
    const router = createRouter({ history: createMemoryHistory(), routes: table })
    guard?.(router)
    router.afterEach(pageViewRoute) // main.ts's line, verbatim
    after?.(router)
    return { router, sent }
  }

  it('P2 plain: a navigation that lands counts one, for its route (a, then b → a, b)', async () => {
    const { router, sent } = await shapedRouter()
    await router.push('/a')
    await router.push('/b')
    expect(sent).toEqual(['a', 'b'])
  })

  it('P2 superseded: a navigation a later one supersedes (cancelled) counts none; the later one counts its own (→ c alone)', async () => {
    let release!: () => void
    const hold = new Promise<void>((resolve) => {
      release = resolve
    })
    const { router, sent } = await shapedRouter((r) => {
      r.beforeEach(async (to) => {
        if (to.name === 'b') await hold
        return true
      })
    })
    const pending = router.push('/b') // held inside the guard
    await flushPromises()
    await router.push('/c') // supersedes b
    release() // the hold lets b settle — as cancelled
    const failure = await pending
    expect(isNavigationFailure(failure, NavigationFailureType.cancelled), 'the mechanics: b settled as cancelled').toBe(true)
    expect(router.currentRoute.value.name, 'the mechanics: c is the route').toBe('c')
    expect(sent).toEqual(['c'])
  })

  it('P2 refused: a navigation a guard refuses (aborted) counts none (x refused → a alone)', async () => {
    const { router, sent } = await shapedRouter((r) => {
      r.beforeEach((to) => to.name !== 'x')
    })
    await router.push('/a')
    const failure = await router.push('/x')
    expect(isNavigationFailure(failure, NavigationFailureType.aborted), 'the mechanics: x settled as aborted').toBe(true)
    expect(sent).toEqual(['a'])
  })

  it('P2 duplicated: a navigation to the page already shown counts none (a pushed while on a → a alone)', async () => {
    const { router, sent } = await shapedRouter()
    await router.push('/a')
    const failure = await router.push('/a')
    expect(isNavigationFailure(failure, NavigationFailureType.duplicated), 'the mechanics: the second a settled as duplicated').toBe(true)
    expect(sent).toEqual(['a'])
  })

  it('P2 superseded in a later guard: a navigation a later one supersedes while held in a beforeResolve guard registered AFTER the subscription counts none (→ c alone)', async () => {
    // THE SIXTH CELL (fix-test-mechanics-batch-9, item 3): the standing superseded
    // cell holds b in a beforeEach guard — a phase a cancelled navigation never
    // leaves — so it cannot see a beforeResolve subscription; here the hold is a
    // beforeResolve guard registered after the subscription, which therefore runs
    // for b before the hold: under that mis-wiring b is counted though cancelled.
    let release!: () => void
    const hold = new Promise<void>((resolve) => {
      release = resolve
    })
    const { router, sent } = await shapedRouter(undefined, (r) => {
      r.beforeResolve(async (to) => {
        if (to.name === 'b') await hold
        return true
      })
    })
    const pending = router.push('/b') // held inside the later beforeResolve guard
    await flushPromises()
    await router.push('/c') // supersedes b
    release() // the hold lets b settle — as cancelled
    const failure = await pending
    expect(isNavigationFailure(failure, NavigationFailureType.cancelled), 'the mechanics: b settled as cancelled').toBe(true)
    expect(router.currentRoute.value.name, 'the mechanics: c is the route').toBe('c')
    expect(sent).toEqual(['c'])
  })

  it('P2 redirected: a navigation a guard redirects counts once, for the route it landed on (y → z: a, z)', async () => {
    const { router, sent } = await shapedRouter((r) => {
      r.beforeEach((to) => (to.name === 'y' ? '/z' : true))
    })
    await router.push('/a')
    const failure = await router.push('/y')
    expect(failure, 'the mechanics: y landed — no failure handed to afterEach').toBeUndefined()
    expect(router.currentRoute.value.name, 'the mechanics: the redirect landed on z').toBe('z')
    expect(sent).toEqual(['a', 'z'])
  })
})
