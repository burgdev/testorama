/**
 * The single-widget route (add-dashboard-refactoring §5.2, slice D):
 * `/projects/:p/dashboards/:id/widgets/:wid` (name `board-widget`,
 * meta.bare) — one widget edge to edge. The route INHERITS the board's
 * URL filter grammar (?v.*, ?filter, ?from/&to compose into the ONE
 * widget's request — the same client-side composition as the board, the
 * server boundary still ANDs on top), the refresh cadence (?refresh=,
 * the doc default), an optional title bar (?title=0 hides it), and the
 * scheme (?theme=light|dark, restored when the surface goes away).
 *
 * THE MOUNT (openspec fix-web-red-set task 5; the quarantine rows 62 to
 * 66): the dashboards store's load() awaits the prefs engine, which parks
 * every waiter while the auth store sits at its cold-boot 'loading' (the
 * probe that never comes in a bare mount), so the view stayed on
 * "Loading widget…" and no widget request ever left. The mount settles a
 * PRINCIPAL without maintain reach first (the prefs engine resolves at
 * once on the local plane).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter, routeLocationKey } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  return {
    VChart: defineComponent({ setup: () => () => h('div') }),
    REGISTERED: [],
    CHART_TEXT_STYLE: {},
    useChartTheme: () => ({ chartTheme: ref('tor-light') }),
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: {},
  }
})

const { routes } = await import('@/router/routes')
await Promise.all([
  import('@/views/DashboardsShell.vue'),
  import('@/views/DashboardsLanding.vue'),
  import('@/views/DashboardBoardView.vue'),
  import('@/views/DashboardsManage.vue'),
  import('@/components/dashboards/BoardWidgetView.vue'),
])
import { defineComponent, h, markRaw, nextTick, provide, shallowReactive } from 'vue'
import type { Dashboard, Widget } from '@/api/types'

const W: Widget[] = [
  { id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 4, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } },
  { id: 'w5', type: 'verdict-trend', title: 'Trend', gridPos: { x: 4, y: 0, w: 8, h: 5 }, query: { source: 'runs', window: { limit: 30 } } },
]
const BOARD: Dashboard = {
  id: 'p1',
  name: 'Health',
  scope: 'project',
  position: 0,
  doc: {
    version: 2,
    name: 'Health',
    widgets: W,
    filters: { pinned: 'branch==main', vars: [{ key: 'label.platform', label: 'Platform' }] },
  },
  createdAt: 1,
  updatedAt: 1,
}

function world() {
  apiMock.mockImplementation((p: string, o?: { method?: string; body?: unknown }) => {
    if (p === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: [] })
    if (p.endsWith('/settings')) return Promise.resolve({ data: [] })
    if (p.endsWith('/dashboards/data') && o?.method === 'POST') {
      const refs = (o.body as { queries: { ref: string }[] }).queries.map((q) => q.ref)
      return Promise.resolve({
        data: {
          results: [
            { ref: 'w1', type: 'kpi', data: { kpi: 'pass_rate', value: 0.9, unit: 'ratio', testrunId: 'l1', createdAt: 1 } },
            ...refs.filter((r) => r !== 'w1').map((r) => ({ ref: r, type: 'verdict-trend', data: [] })),
          ],
        },
      })
    }
    if (p.endsWith('/dashboards')) return Promise.resolve({ data: [BOARD] })
    return Promise.resolve({ data: [] })
  })
}

function dataCalls(): { refs: string[]; filters?: string }[] {
  return apiMock.mock.calls
    .filter(([p, o]) => p.endsWith('/dashboards/data') && (o as { method?: string })?.method === 'POST')
    .map(([, o]) => {
      const body = (o as { body: { queries: { ref: string; query?: { filters?: string } }[] } }).body
      return { refs: body.queries.map((q) => q.ref), filters: body.queries[0]?.query?.filters }
    })
}

beforeEach(() => {
  apiMock.mockReset()
  localStorage.clear()
  sessionStorage.clear()
  localStorage.setItem('testorama.theme', 'light')
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.useRealTimers()
})

async function boot(at: string) {
  const pinia = createPinia()
  setActivePinia(pinia)
  useAuthStore().$patch({ status: 'principal', profile: { kind: 'key', id: 'k1', name: 'key', scopes: [], projects: [] } as never })
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(at)
  await router.isReady()
  const harness = defineComponent({ template: '<router-view />' })
  const w = mount(harness, { global: { plugins: [pinia, router] }, attachTo: document.body })
  await flushPromises()
  await nextTick()
  await flushPromises()
  await new Promise((resolve) => setTimeout(resolve, 40))
  await flushPromises()
  return { router, w }
}

describe('the route', () => {
  it('resolves by name with meta.bare, and renders the widget SOLO (one request for ONE widget)', async () => {
    world()
    const router = createRouter({ history: createMemoryHistory(), routes })
    const target = router.resolve({ name: 'board-widget', params: { spaceId: 'general', project: 'demo', dashboardId: 'p1', wid: 'w5' } })
    expect(target.meta.bare).toBe(true)
    const { w } = await boot('/spaces/general/projects/demo/dashboards/p1/widgets/w5')
    expect(w.find('[data-testid="board-widget-view"]').exists()).toBe(true)
    // SOLO: the fetch covers ONLY the embedded widget (never the board)
    const calls = dataCalls()
    expect(calls).toHaveLength(1)
    expect(calls[0].refs).toEqual(['w5'])
    // the widget renders, the sibling does not
    expect(w.find('[data-testid="widget-w5"]').exists()).toBe(true)
    expect(w.find('[data-testid="widget-w1"]').exists()).toBe(false)
    w.unmount()
  })

  it('not-found states: an unknown board, an unknown widget', async () => {
    world()
    const { w } = await boot('/spaces/general/projects/demo/dashboards/zzz/widgets/w1')
    expect(w.text()).toContain('Dashboard not found')
    w.unmount()
    const { w: w2 } = await boot('/spaces/general/projects/demo/dashboards/p1/widgets/nope')
    expect(w2.text()).toContain('Widget not found')
    w2.unmount()
  })
})

describe('the inherited URL filter grammar (§5.2)', () => {
  it('?v.*, ?filter, ?from/&to compose into the widget request (pinned AND quick AND ad-hoc)', async () => {
    world()
    const { w } = await boot('/spaces/general/projects/demo/dashboards/p1/widgets/w1?v.label.platform=im910&filter=env==prod&from=1000&to=2000')
    const calls = dataCalls()
    expect(calls).toHaveLength(1)
    // the composed RSQL: (pinned);(quick var);(ad-hoc) — a pure AND
    expect(calls[0].filters).toBe('(branch==main);(label.platform==im910);(env==prod)')
    // the time layer rides the window, not the RSQL
    const body = (apiMock.mock.calls.find(([p]) => p.endsWith('/dashboards/data'))?.[1] as { body: { queries: { query: { window?: { from?: number; to?: number } } }[] } }).body
    expect(body.queries[0].query.window).toMatchObject({ from: 1000, to: 2000 })
    w.unmount()
  })
})

describe('the title bar (?title=0 hides)', () => {
  it('shows the widget title by default, hides with ?title=0', async () => {
    world()
    const { w } = await boot('/spaces/general/projects/demo/dashboards/p1/widgets/w1')
    expect(w.find('.bw-title').text()).toContain('Pass rate')
    w.unmount()
    const { w: w2 } = await boot('/spaces/general/projects/demo/dashboards/p1/widgets/w1?title=0')
    expect(w2.find('.bw-title').exists()).toBe(false)
    w2.unmount()
  })
})

describe('the scheme (?theme=light|dark, §5.2)', () => {
  it('forces the theme while open and restores the viewer\u2019s mode when the surface goes away', async () => {
    world()
    expect(document.documentElement.getAttribute('data-theme')).toBe('light')
    const { w } = await boot('/spaces/general/projects/demo/dashboards/p1/widgets/w1?theme=dark')
    expect(document.documentElement.getAttribute('data-theme')).toBe('dark')
    w.unmount()
    await flushPromises()
    // the override is per-URL: the viewer's stored mode comes back
    expect(document.documentElement.getAttribute('data-theme')).toBe('light')
  })
})

describe('the inherited refresh cadence (?refresh=)', () => {
  it('re-fetches the widget on the timer (the URL token overrides the doc default; a change re-arms)', async () => {
    world()
    const { router, w } = await boot('/spaces/general/projects/demo/dashboards/p1/widgets/w1?refresh=60')
    expect(dataCalls()).toHaveLength(1)
    vi.useFakeTimers()
    // a cadence CHANGE re-arms the interval (the URL is the source of
    // truth) — the new 30s interval now lives on the clock under test.
    // The query replace also refetches once (every query change is a
    // selection re-read); the TIMER is what this test pins down.
    void router.replace({ query: { ...router.currentRoute.value.query, refresh: '30' } })
    await flushPromises()
    const beforeTick = dataCalls().length
    vi.advanceTimersByTime(31_000)
    await flushPromises()
    expect(dataCalls()).toHaveLength(beforeTick + 1)
    // and it keeps ticking
    vi.advanceTimersByTime(30_000)
    await flushPromises()
    expect(dataCalls()).toHaveLength(beforeTick + 2)
    w.unmount()
  })
})

describe('B1B-08 (fix-b1b-musts): the bare error states carry the design tokens', () => {
  it('the not-found/loading states are token-styled AND centered in the embed viewport (no chrome)', async () => {
    world()
    const { w } = await boot('/spaces/general/projects/demo/dashboards/zzz/widgets/w1')
    const p = w.find('.bw-state')
    expect(p.exists()).toBe(true)
    expect(p.text()).toContain('Dashboard not found')
    // no Retry/Back chrome on the bare route (the FABLE ruling)
    expect(w.find('a').exists()).toBe(false)
    // source-scan law (jsdom cannot lay out): the state centers in the
    // viewport and reads the muted sm tokens
    const { readFileSync } = await import('node:fs')
    const { join } = await import('node:path')
    const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'dashboards', 'BoardWidgetView.vue'), 'utf8')
    const style = src.slice(src.indexOf('<style'), src.indexOf('</style>'))
    const block = style.slice(style.indexOf('.bw-state'))
    expect(block).toContain('var(--tor-text-sm)')
    expect(block).toContain('var(--color-text-muted)')
    expect(style).toMatch(/\.bw-state\.bad\s*\{[^}]*--color-status-failed-text/)
    // centered: the state is the flex child that fills + centers
    expect(block).toMatch(/flex:\s*1/)
    expect(block).toMatch(/justify-content:\s*center/)
    expect(block).toMatch(/align-items:\s*center/)
    w.unmount()
  })
})

describe('R7.2 (DSH-7, pin 26) — the title once and the way back', () => {
  it('the solo surface prints ONE title: the bar names the widget, the card\u2019s own title yields', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1/widgets/w1')
    expect(w.find('.bw-title').text()).toContain('Pass rate')
    // the card's title row yields on the solo surface (R7.2): the
    // renderer prints no second "Pass rate" (no .wtitle-text in the DOM)
    expect(w.find('.wtitle-text').exists()).toBe(false)
    w.unmount()
  })

  it('top-level: the bar\u2019s start carries \u2019\u2039 <board name>\u2019 linking to the board with focus=<wid> and this page\u2019s filter params (never title nor theme)', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1/widgets/w1?v.label.platform=im910&refresh=60&theme=dark&title=1')
    const back = w.find('[data-testid="board-widget-back"]')
    expect(back.exists()).toBe(true)
    expect(back.text()).toContain('Health')
    const href = back.attributes('href')!
    expect(href).toContain('focus=w1')
    expect(href).toContain('v.label.platform=im910')
    expect(href).toContain('refresh=60')
    expect(href).not.toContain('theme=')
    expect(href).not.toContain('title=')
    w.unmount()
  })

  it('?title=0 hides the whole bar: no name, no way back (the embed spelling)', async () => {
    world()
    const { w } = await boot('/projects/demo/dashboards/p1/widgets/w1?title=0')
    expect(w.find('.bw-title').exists()).toBe(false)
    expect(w.find('[data-testid="board-widget-back"]').exists()).toBe(false)
    w.unmount()
  })

  it('framed: an iframe never shows the way back (window.self !== window.top)', async () => {
    world()
    const top = window.top
    Object.defineProperty(window, 'top', { value: {}, configurable: true })
    try {
      const { w } = await boot('/projects/demo/dashboards/p1/widgets/w1')
      expect(w.find('.bw-title').exists()).toBe(true) // the bar stays
      expect(w.find('[data-testid="board-widget-back"]').exists()).toBe(false) // the link is gone
      w.unmount()
    } finally {
      Object.defineProperty(window, 'top', { value: top, configurable: true })
    }
  })
})

describe('fix-codeql-spa-sweep M2 — BoardWidgetView backHref drops prototype-chain keys', () => {
  it('real router: omits constructor and prototype while keeping focus and valid filter params verbatim', async () => {
    world()
    const { w } = await boot(
      '/projects/demo/dashboards/p1/widgets/w1?constructor=x&prototype=y&v.label.platform=im910&filter=branch==main',
    )
    const href = w.find('[data-testid="board-widget-back"]').attributes('href')!
    expect(href).toContain('focus=w1')
    expect(href).toContain('v.label.platform=im910')
    expect(href).toContain('filter=branch==main')
    expect(href).not.toContain('constructor=')
    expect(href).not.toContain('prototype=')
    expect(href).not.toContain('function+Object')
    expect(href).not.toContain('function+Array')
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    w.unmount()
  })

  it('synthetic own __proto__ (object and array): never mutates local or resolved query prototype and never leaks polluted keys into backHref', async () => {
    const BoardWidgetView = (await import('@/components/dashboards/BoardWidgetView.vue')).default
    async function mountWithQuery(rawJson: string) {
      world()
      const pinia = createPinia()
      setActivePinia(pinia)
      useAuthStore().$patch({ status: 'principal', profile: { kind: 'key', id: 'k1', name: 'key', scopes: [], projects: [] } as never })
      const router = createRouter({ history: createMemoryHistory(), routes })
      await router.push('/spaces/general/projects/demo/dashboards/p1/widgets/w1?filter=branch==main')
      await router.isReady()
      const qObj = markRaw(JSON.parse(rawJson))
      const fakeRoute = shallowReactive({
        ...router.currentRoute.value,
        params: { ...router.currentRoute.value.params },
        query: qObj,
      })
      const resolveSpy = vi.spyOn(router, 'resolve')
      const Host = defineComponent({
        setup() {
          provide(routeLocationKey, fakeRoute as never)
          return () => h(BoardWidgetView)
        },
      })
      const w = mount(Host, { global: { plugins: [pinia, router] } })
      await flushPromises()
      await new Promise((r) => setTimeout(r, 40))
      await flushPromises()
      return { w, resolveSpy }
    }

    // (a) synthetic own __proto__ carrying an object { polluted: 'yes' }
    const a = await mountWithQuery('{"__proto__":{"polluted":"yes"},"filter":"branch==main","constructor":"x","prototype":"y"}')
    const hrefObj = a.w.find('[data-testid="board-widget-back"]').attributes('href')!
    expect(hrefObj).toContain('focus=w1')
    expect(hrefObj).toContain('filter=branch==main')
    expect(hrefObj).not.toContain('polluted=yes')
    expect(hrefObj).not.toContain('__proto__')
    expect(hrefObj).not.toContain('constructor=')
    expect(hrefObj).not.toContain('prototype=')
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    a.resolveSpy.mockRestore()
    a.w.unmount()

    // (b) synthetic own __proto__ carrying an array ['a','b']: without isSafeQueryKey,
    // vue-router normalizeQuery mutates resolved.query's prototype to that Array
    const b = await mountWithQuery('{"__proto__":["a","b"],"filter":"branch==main"}')
    const hrefArr = b.w.find('[data-testid="board-widget-back"]').attributes('href')!
    expect(hrefArr).toContain('focus=w1')
    expect(hrefArr).toContain('filter=branch==main')
    expect(hrefArr).not.toContain('__proto__')
    const resolved = b.resolveSpy.mock.results
      .map((r) => r.value as { name?: unknown; query?: Record<string, unknown> } | undefined)
      .find((v) => v?.name === 'board')
    expect(resolved?.query).toBeTruthy()
    expect(Object.getPrototypeOf(resolved!.query)).toBe(Object.prototype)
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    b.resolveSpy.mockRestore()
    b.w.unmount()
  })
})
