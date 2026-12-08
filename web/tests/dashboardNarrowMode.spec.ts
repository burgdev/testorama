/**
 * R4 spec (fable Block 0 §2.4, the dashboards row of THE MOBILE LAW):
 * the tiers own the board's geometry, the tab strip and the toolbar.
 *
 *   layout    narrowFlow: sub-6-col widgets promote to 6, KPI tiles to
 *             12 (tiles 2-up), heights untouched, the re-flow resolves
 *             the promotions' overlaps; readingOrder/stackHeight are
 *             the compact stack's math
 *   runtime   wide = the doc's own placement BYTE-FOR-BYTE (the 1440
 *             pair is pixel-stable); narrow = the 24-col grid keeps its
 *             template but cells carry the promoted spans; compact =
 *             the stack (no grid placement, honest h×ROW_H heights,
 *             (y,x) order, KPI cells flagged for the 2-up flex pair)
 *   tabs      narrow = the strip scroll-fades every pinned tab (the
 *             measured prefix is wide-only); compact = the 24px chip
 *             strip + the ONE More (the shell's grammar: aria-expanded
 *             trigger + bottom sheet) carrying the ⟳ cadence, Open
 *             fullscreen and the D4 note; ⟳/⛶/Edit never render at
 *             compact (D4, the owner's word: "Hidden")
 *   view      board-edit at compact redirects to the view (D4); the
 *             empty board's Edit verb hides too
 *   css pins  the KPI value clamp (B0-20: scale with the tile, wrap —
 *             never clip on the left), the 150px 2-up floor, the chip
 *             grammar (jsdom stubs SFC styles, so the source rules are
 *             the pin — the scrollLaw precedent)
 *
 * jsdom computes no media queries — the tiers are driven by stubbed
 * MediaQueryLists routed per query (the viewport.spec steerable
 * pattern; a blanket matches:true stub would assert two tiers at once,
 * viewport.ts's own law).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { NDrawer } from 'naive-ui'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// jsdom has no canvas — VChart renders as a stub div (dashboards.spec pattern)
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return {
    VChart: VChartStub,
    REGISTERED: [],
    CHART_TEXT_STYLE: { fontFamily: 'test-font' },
    useChartTheme,
    CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }),
    SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } },
  }
})

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

// reactive: tier flips must re-run the components' watches
const routeState = reactive({
  name: 'board' as string,
  params: { spaceId: 'general', project: 'demo', dashboardId: 'p1' } as Record<string, string>,
  query: {} as Record<string, unknown>,
  fullPath: '/demo/dashboards/p1',
  meta: {} as Record<string, unknown>,
})
const pushMock = vi.fn()
const replaceMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({
    push: pushMock,
    // a faithful mini-router for the guard tests: a replace onto the
    // board view actually flips the reactive route name (the real
    // router does this; a bare mock leaves the builder mounted)
    replace: (to: { name?: string }) => {
      replaceMock(to)
      if (to?.name === 'board') routeState.name = 'board'
      return Promise.resolve()
    },
    resolve: (r: { name?: string; params?: Record<string, string>; query?: Record<string, string> }) => ({
      href: `/${r.params?.project ?? ''}/dashboards/${r.params?.dashboardId ?? ''}${r.query ? `?${new URLSearchParams(r.query).toString()}` : ''}`,
    }),
  }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
  onBeforeRouteLeave: () => {},
}))

const DashboardRuntime = (await import('@/components/dashboards/DashboardRuntime.vue')).default
const DashboardTabs = (await import('@/components/dashboards/DashboardTabs.vue')).default
const DashboardBoardView = (await import('@/views/DashboardBoardView.vue')).default
const { useDashboardsStore } = await import('@/stores/dashboards')
const { GAP, GRID_COLS, NARROW_TILE_COLS, ROW_H, narrowFlow, readingOrder, stackHeight } = await import('@/lib/dashboardLayout')
const { COMPACT_MAX } = await import('@/lib/viewport')
import type { Dashboard, DashboardDoc, Widget } from '@/api/types'

/** the demo board's shape: 4 KPI tiles in a w=6 row + the full-width trend */
const DEMO_WIDGETS: Widget[] = [
  { id: 't1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 6, h: 4 }, query: { source: 'runs', metric: 'pass_rate' } },
  { id: 't2', type: 'kpi', title: 'New fails', gridPos: { x: 6, y: 0, w: 6, h: 4 }, query: { source: 'runs', metric: 'new_fails' } },
  { id: 't3', type: 'kpi', title: 'Flaky cases', gridPos: { x: 12, y: 0, w: 6, h: 4 }, query: { source: 'runs', metric: 'flaky_cases' } },
  { id: 't4', type: 'kpi', title: 'Results', gridPos: { x: 18, y: 0, w: 6, h: 4 }, query: { source: 'runs', metric: 'total_results' } },
  { id: 'c1', type: 'verdict-trend', title: 'Verdicts over the last runs', gridPos: { x: 0, y: 4, w: 24, h: 7 }, query: { source: 'runs', window: { limit: 60 } } },
]
const DEMO_DOC: DashboardDoc = { version: 2, name: 'Last test runs', widgets: DEMO_WIDGETS }

function boardDoc(): Dashboard {
  return { id: 'p1', name: 'Health', scope: 'project', position: 0, doc: DEMO_DOC, createdAt: 1, updatedAt: 1 }
}

// ── the steerable MediaQueryList stubs (viewport.spec's pattern) ──────

function makeMql(initial: boolean) {
  const listeners = new Set<(e: { matches: boolean }) => void>()
  return {
    matches: initial,
    addEventListener: vi.fn((_kind: string, fn: (e: { matches: boolean }) => void) => {
      listeners.add(fn)
    }),
    removeEventListener: vi.fn((_kind: string, fn: (e: { matches: boolean }) => void) => {
      listeners.delete(fn)
    }),
    fire(matches: boolean) {
      this.matches = matches
      for (const fn of listeners) fn({ matches })
    },
  }
}
type Mql = ReturnType<typeof makeMql>

/** route the two tier queries to their own mql */
function stubMedia(compactMql: Mql, narrowMql: Mql) {
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => (query.includes(`max-width: ${COMPACT_MAX}px)`) ? compactMql : narrowMql)),
  )
}

function src(rel: string): string {
  return readFileSync(fileURLToPath(new URL(rel, import.meta.url)), 'utf8')
}

/** true when a CSS rule `selector { … decl … }` exists in source */
function ruleHas(source: string, selector: string, decl: string): boolean {
  const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  return new RegExp(`(^|[{};\n])${esc(selector)}\\s*\\{[^}]*${esc(decl)}`).test(source)
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  apiMock.mockImplementation((p: string, o?: { method?: string; body?: unknown }) => {
    if (p.endsWith('/dashboards/data') && o?.method === 'POST') {
      const queries = (o.body as { queries: { ref: string; type: string }[] }).queries
      return Promise.resolve({
        data: {
          results: queries.map((q) =>
            q.type === 'kpi'
              ? { ref: q.ref, type: 'kpi', data: { kpi: 'pass_rate', value: 0.923, unit: 'ratio', testrunId: 'l1', createdAt: 1 } }
              : { ref: q.ref, type: q.type, data: [] },
          ),
        },
      })
    }
    return Promise.resolve({ data: [] })
  })
  routeState.name = 'board'
  routeState.params = { spaceId: 'general', project: 'demo', dashboardId: 'p1' }
  routeState.query = {}
  localStorage.clear()
  sessionStorage.clear()
})
afterEach(() => {
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

// ── the layout math (§2.4) ─────────────────────────────────────────────

describe('narrowFlow / readingOrder / stackHeight (the tier geometry)', () => {
  it('promotes sub-6-col widgets to 6 and KPI tiles to 12 — tiles pair 2-up, heights untouched', () => {
    const flow = narrowFlow(DEMO_WIDGETS)
    // tile 1 stays at its own x (already 6 cols → promoted to 12)
    expect(flow.get('t1')).toMatchObject({ x: 0, y: 0, w: 12, h: 4 })
    // tile 2 promoted 6→12 lands at x=12 — the PAIR on row 0
    expect(flow.get('t2')).toMatchObject({ x: 12, y: 0, w: 12, h: 4 })
    // the row no longer fits 4: tiles 3/4 pair on the next row
    expect(flow.get('t3')).toMatchObject({ x: 0, y: 4, w: 12, h: 4 })
    expect(flow.get('t4')).toMatchObject({ x: 12, y: 4, w: 12, h: 4 })
    // the full-width chart re-flows BELOW the promoted tiles, its own h
    expect(flow.get('c1')).toMatchObject({ x: 0, y: 8, w: 24, h: 7 })
    // every position in bounds, no overlap (the promotion is honest)
    const rects = [...flow.values()]
    for (const r of rects) expect(r.x + r.w).toBeLessThanOrEqual(GRID_COLS)
    for (const a of rects) for (const b of rects) {
      if (a === b) continue
      expect(a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h).toBe(false)
    }
  })

  it('promotes a sub-6 CHART to 6 (the non-tile floor) without touching heights', () => {
    const w: Widget[] = [{ ...DEMO_WIDGETS[4], gridPos: { x: 0, y: 0, w: 4, h: 5 } }]
    expect(narrowFlow(w).get('c1')).toMatchObject({ x: 0, y: 0, w: 6, h: 5 })
    expect(NARROW_TILE_COLS).toBe(12)
  })

  it('readingOrder sorts by (y, x); stackHeight keeps the h×ROW_H footprint with inner gaps', () => {
    const scrambled = [DEMO_WIDGETS[4], DEMO_WIDGETS[3], DEMO_WIDGETS[0], DEMO_WIDGETS[1], DEMO_WIDGETS[2]]
    expect(readingOrder(scrambled).map((w) => w.id)).toEqual(['t1', 't2', 't3', 't4', 'c1'])
    expect(stackHeight(4)).toBe(4 * ROW_H + 3 * GAP)
    expect(stackHeight(1)).toBe(ROW_H)
  })
})

// ── the runtime's three postures ───────────────────────────────────────

describe('DashboardRuntime — the tier owns the grid', () => {
  async function mountRuntime() {
    const w = mount(DashboardRuntime, { props: { project: 'demo', doc: DEMO_DOC }, attachTo: document.body })
    await flushPromises()
    return w
  }
  const cells = (w: ReturnType<typeof mount>) => w.findAll('.cell')

  it('WIDE: the doc\'s own placement, byte-for-byte (the 1440 pair is pixel-stable)', async () => {
    const compactMql = makeMql(false)
    const narrowMql = makeMql(false)
    stubMedia(compactMql, narrowMql)
    const w = await mountRuntime()
    const grid = w.find('[data-testid="dashboard-grid"]')
    expect(grid.classes()).not.toContain('stack')
    const st = grid.attributes('style') ?? ''
    expect(st).toContain(`grid-template-columns: repeat(${GRID_COLS}, minmax(0, 1fr))`)
    expect(st).toContain(`grid-template-rows: repeat(11, ${ROW_H}px)`) // tiles(4) + chart(7)
    const s = cells(w).map((c) => c.attributes('style'))
    expect(s[0]).toContain('grid-column: 1 / span 6')
    expect(s[1]).toContain('grid-column: 7 / span 6')
    expect(s[4]).toContain('grid-column: 1 / span 24')
    expect(s[4]).toContain('grid-row: 5 / span 7')
    w.unmount()
  })

  it('NARROW: the 24-col grid keeps its template, cells carry the promoted spans (tiles 2-up)', async () => {
    const compactMql = makeMql(false)
    const narrowMql = makeMql(true)
    stubMedia(compactMql, narrowMql)
    const w = await mountRuntime()
    const grid = w.find('[data-testid="dashboard-grid"]')
    expect(grid.classes()).not.toContain('stack')
    expect(grid.attributes('style') ?? '').toContain(`grid-template-columns: repeat(${GRID_COLS}, minmax(0, 1fr))`)
    const s = cells(w).map((c) => c.attributes('style'))
    expect(s[0]).toContain('grid-column: 1 / span 12')
    expect(s[1]).toContain('grid-column: 13 / span 12')
    expect(s[2]).toContain('grid-column: 1 / span 12')
    expect(s[3]).toContain('grid-column: 13 / span 12')
    expect(s[4]).toContain('grid-column: 1 / span 24')
    expect(s[4]).toContain('grid-row: 9 / span 7') // below the promoted tile rows
    w.unmount()
  })

  it('COMPACT: the stack — no grid placement, honest h×ROW_H heights, (y,x) order, KPI cells flagged 2-up', async () => {
    const compactMql = makeMql(true)
    const narrowMql = makeMql(false)
    stubMedia(compactMql, narrowMql)
    const w = await mountRuntime()
    const grid = w.find('[data-testid="dashboard-grid"]')
    expect(grid.classes()).toContain('stack')
    const cs = cells(w)
    // (y,x) reading order — the doc's own order here already is one
    // (the testid rides the widget inside each cell)
    expect(cs.map((c) => c.find('[data-testid^="widget-"]').attributes('data-testid'))).toEqual([
      'widget-t1',
      'widget-t2',
      'widget-t3',
      'widget-t4',
      'widget-c1',
    ])
    for (const c of cs) {
      const st = c.attributes('style') ?? ''
      expect(st).not.toContain('grid-column')
      expect(st).not.toContain('grid-row')
    }
    // heights: h×ROW_H + (h-1)×GAP — the honest footprint (B0-03);
    // I2 (audit cluster 2): a KPI tile drops to its CONTENT at compact
    // — no inline height at all (the 150px pairing floor rides the
    // .cell.kpi flex basis), so "Pass rate 0.0%" never sits in an
    // empty 190px card; the chart widgets keep their honest heights
    expect(cs[0].attributes('style')).toBeUndefined()
    expect(cs[4].attributes('style')).toContain(`height: ${stackHeight(7)}px`)
    // the KPI pair flag drives the 2-up flex floor (CSS pin below)
    expect(cs[0].classes()).toContain('kpi')
    expect(cs[4].classes()).not.toContain('kpi')
    w.unmount()
  })

  it('a live tier flip re-flows the mounted board (wide → narrow promotes, no remount)', async () => {
    const compactMql = makeMql(false)
    const narrowMql = makeMql(false)
    stubMedia(compactMql, narrowMql)
    const w = await mountRuntime()
    expect((cells(w)[1].attributes('style') ?? '')).toContain('grid-column: 7 / span 6')
    narrowMql.fire(true)
    await flushPromises()
    expect((cells(w)[1].attributes('style') ?? '')).toContain('grid-column: 13 / span 12')
    w.unmount()
  })
})

// ── the tab strip and the toolbar ──────────────────────────────────────

describe('DashboardTabs — the strip per tier', () => {
  async function mountTabs(mqls: { c: Mql; n: Mql }, opts?: { projectDefault?: string }, justMounted?: (w: ReturnType<typeof mount>) => void) {
    const store = useDashboardsStore()
    store.projects.demo = {
      list: [
        boardDoc(),
        { ...boardDoc(), id: 'p2', name: 'Mobile', position: 1 },
        { ...boardDoc(), id: 'me1', name: 'Nightly', scope: 'personal' as const, position: 0 },
      ],
      templates: [],
      projectDefault: opts?.projectDefault ?? '',
      projectTabs: null,
      loading: false,
      loaded: true,
      error: '',
    }
    store.userPrefs = {}
    store.prefsPlane = 'server'
    store.prefsLoaded = true
    stubMedia(mqls.c, mqls.n)
    const w = mount(DashboardTabs, { props: { project: 'demo' }, attachTo: document.body })
    justMounted?.(w) // synchronous: before the tier entry's flush, for a pin that must see every call
    await flushPromises()
    return w
  }

  it('WIDE: the measured strip and the full right cluster (⟳ ⛶ More Edit) render', async () => {
    const w = await mountTabs({ c: makeMql(false), n: makeMql(false) }, { projectDefault: 'p1' })
    expect(w.find('.dtabs').exists()).toBe(true)
    expect(w.find('.dchips').exists()).toBe(false)
    expect(w.find('[data-testid="board-refresh"]').exists()).toBe(true)
    expect(w.find('[data-testid="board-fullscreen"]').exists()).toBe(true)
    expect(w.find('[data-testid="dashboard-edit"]').exists()).toBe(true)
    // the boards More popover stays the wide trigger (no sheet)
    expect(w.findComponent(NDrawer).exists()).toBe(false)
    w.unmount()
  })

  it('NARROW: the strip scroll-fades — every pinned tab renders, the scroller carries data-scroll', async () => {
    const w = await mountTabs({ c: makeMql(false), n: makeMql(true) }, { projectDefault: 'p1' })
    const list = w.find('.dtabs-list')
    expect(list.classes()).toContain('scroll')
    expect(list.attributes('data-scroll')).toBeDefined()
    // no measured hiding below wide: all three boards are in the strip
    expect(w.findAll('[role="tab"]')).toHaveLength(3)
    expect(w.find('[data-testid="dashboard-edit"]').exists()).toBe(true)
    w.unmount()
  })

  it('COMPACT on a board route: the ACTIVE chip leads beside the More switcher (E2\'s strip half amended by improve-dashboards-2 R2.3); ⟳/⛶/Edit never render', async () => {
    routeState.name = 'board'
    const w = await mountTabs({ c: makeMql(true), n: makeMql(false) }, { projectDefault: 'p1' })
    expect(w.find('.dtabs').exists()).toBe(false)
    // R2.3 (DSH-2, the owner's word, amends E2): on a board route at
    // compact the ACTIVE board's chip LEADS (aria-selected, the roving
    // stop) beside the More trigger; the rest are the hidden count
    // (jsdom's no-layout fallback hides none here)
    expect(w.find('.dchips').exists()).toBe(true)
    const chips = w.findAll('[role="tab"]')
    expect(chips.length).toBeGreaterThanOrEqual(1)
    expect(chips[0].attributes('aria-selected')).toBe('true')
    expect(chips[0].attributes('tabindex')).toBe('0')
    const more = w.find('[data-testid="dashboard-more-trigger"]')
    expect(more.exists()).toBe(true) // the tools' door (its count the hidden chips, R2.1)
    // the toolbar collapsed: no ⟳, no ⛶, no Edit — D4's "Hidden"
    expect(w.find('[data-testid="board-refresh"]').exists()).toBe(false)
    expect(w.find('[data-testid="board-fullscreen"]').exists()).toBe(false)
    expect(w.find('[data-testid="dashboard-edit"]').exists()).toBe(false)
    w.unmount()
  })

  it('COMPACT: the More sheet — the shell\'s grammar (aria-expanded + dialog), the ⟳ cadence rows, fullscreen, and the D4 note', async () => {
    const w = await mountTabs({ c: makeMql(true), n: makeMql(false) }, { projectDefault: 'p1' })
    const btn = w.find('[data-testid="dashboard-more-trigger"]')
    expect(btn.attributes('aria-haspopup')).toBe('dialog')
    expect(btn.attributes('aria-expanded')).toBe('false')
    // jsdom does not focus a button on click — focus it the way the
    // real browser does, so the layer's opener (focus at push time,
    // §7.3) is the trigger and the close path can return to it
    ;(btn.element as HTMLElement).focus()
    await btn.trigger('click')
    await flushPromises()
    await flushPromises()
    expect(btn.attributes('aria-expanded')).toBe('true')
    const dialog = document.querySelector('[role="dialog"]')
    expect(dialog).toBeTruthy()
    const text = dialog?.textContent ?? ''
    // the ⟳ cadence vocabulary rides the sheet, the effective mode marked
    for (const label of ['Off', 'Every 30 seconds', 'Every minute', 'Every 5 minutes', 'On run finish']) {
      expect(text).toContain(label)
    }
    expect(dialog?.querySelector('[data-testid="sheet-refresh-off"]')?.getAttribute('aria-current')).toBe('true')
    expect(dialog?.querySelector('[data-testid="sheet-fullscreen"]')).toBeTruthy()
    // D4's honest note, the owner's wording
    const note = dialog?.querySelector('[data-testid="sheet-edit-note"]')
    expect(note?.textContent).toContain('Edit needs a wider screen')
    // the boards browser rides the sheet too (search + sections + footer)
    expect(dialog?.querySelector('[data-testid="more-search"]')).toBeTruthy()
    expect(dialog?.querySelector('[data-testid="more-manage"]')).toBeTruthy()
    expect(text).toContain('Pinned')
    // a cadence pick writes the SAME ?refresh= token the desktop menu writes, then closes
    replaceMock.mockClear()
    ;(dialog?.querySelector('[data-testid="sheet-refresh-30"]') as HTMLElement).click()
    await flushPromises()
    expect(replaceMock).toHaveBeenCalledWith(expect.objectContaining({ query: { refresh: '30' } }))
    expect(btn.attributes('aria-expanded')).toBe('false')
    // focus returns to the opener — the layer stack's popLayer owns it
    // now (S6b: TorSheet; the opener is the focused element at push
    // time, §7.3)
    await vi.waitFor(() => expect(document.activeElement?.getAttribute('data-testid')).toBe('dashboard-more-trigger'))
    w.unmount()
  })

  it('COMPACT on a non-board route: the sheet carries the boards browser but no board-route verbs', async () => {
    routeState.name = 'dashboards-manage'
    const w = await mountTabs({ c: makeMql(true), n: makeMql(false) })
    await w.find('[data-testid="dashboard-more-trigger"]').trigger('click')
    await flushPromises()
    await flushPromises()
    const dialog = document.querySelector('[role="dialog"]')
    expect(dialog?.querySelector('[data-testid="sheet-refresh-off"]')).toBeNull()
    expect(dialog?.querySelector('[data-testid="sheet-fullscreen"]')).toBeNull()
    expect(dialog?.querySelector('[data-testid="sheet-edit-note"]')).toBeNull()
    expect(dialog?.querySelector('[data-testid="more-search"]')).toBeTruthy()
    w.unmount()
    routeState.name = 'board'
  })

  it('a live tier flip wide → compact swaps the strip in place (the chips answer the keyboard walk)', async () => {
    routeState.name = 'dashboards-manage' // E2: the chips' home at compact (board routes take the More-switcher)
    const c = makeMql(false)
    const n = makeMql(false)
    const w = await mountTabs({ c, n }, { projectDefault: 'p1' })
    expect(w.find('.dtabs').exists()).toBe(true)
    c.fire(true)
    await flushPromises()
    expect(w.find('.dtabs').exists()).toBe(false)
    expect(w.find('.dchips').exists()).toBe(true)
    // the roving tabindex survives the swap: the active chip is the tab stop
    const chips = w.findAll('.dchip')
    expect(chips[0].attributes('tabindex')).toBe('0')
    await chips[0].trigger('keydown', { key: 'ArrowRight' })
    expect(document.activeElement).toBe(chips[1].element)
    w.unmount()
  })

  // ── fix-micro-2026-12-06, item 10: the active tab rides into view ──────
  // jsdom lays nothing out, so the narrow scroller's geometry is MODELLED
  // here after the two offset frames a real page gives this DOM (the
  // change's design 8): a tab anchor's offsetParent is its OWN
  // `position: relative` slot (li.dtab-slot), so its offsetLeft is its
  // offset inside that slot (an inset, about 0) — never its place in the
  // scroller; the scroller's own offsetLeft is read in its offsetParent's
  // frame (the page's: it sits after the rail); and getBoundingClientRect
  // is one frame for both (the viewport): a tab's left is the scroller's
  // left + the tab's offset in the content − the scroller's scrollLeft.
  describe('narrow: the active tab rides into view (one frame read: on tier entry and on a route change)', () => {
    const PAGE_X = 72 // the scroller's x on the page (after the rail)
    const TAB_W = 120
    const TAB_INSET = 4 // the anchor's offset inside its own slot
    const CLIENT_W = 300 // three 120px tabs overflow it
    const MARGIN = 8

    /** the modelled geometry on a mounted narrow strip; the scroller's
     *  scrollTo is a mock that moves the modelled scrollLeft as a browser
     *  would */
    function modelStrip(w: ReturnType<typeof mount>) {
      const scroller = w.find('.dtabs-list').element as HTMLElement
      const tabs = w.findAll('[role="tab"]')
      const state = { scrollLeft: 0 }
      const rect = (left: number, width: number) => ({ left, width, right: left + width, top: 0, bottom: 0, height: 0, x: left, y: 0, toJSON: () => ({}) }) as DOMRect
      Object.defineProperty(scroller, 'offsetLeft', { configurable: true, get: () => PAGE_X })
      Object.defineProperty(scroller, 'clientWidth', { configurable: true, get: () => CLIENT_W })
      Object.defineProperty(scroller, 'scrollLeft', { configurable: true, get: () => state.scrollLeft })
      scroller.getBoundingClientRect = () => rect(PAGE_X, CLIENT_W)
      const scrollTo = vi.fn((arg: ScrollToOptions) => {
        state.scrollLeft = arg.left ?? state.scrollLeft
      })
      scroller.scrollTo = scrollTo as unknown as Element['scrollTo']
      const offsetOf = (id: string) => tabs.findIndex((t) => t.attributes('data-testid') === `tab-${id}`)
      tabs.forEach((t, i) => {
        const el = t.element as HTMLElement
        Object.defineProperty(el, 'offsetLeft', { configurable: true, get: () => TAB_INSET })
        Object.defineProperty(el, 'offsetWidth', { configurable: true, get: () => TAB_W })
        el.getBoundingClientRect = () => rect(PAGE_X + i * TAB_W - state.scrollLeft, TAB_W)
      })
      return { scrollTo, state, offsetOf }
    }
    /** mount at NARROW with the geometry in place BEFORE the component's
     *  first read (the tier entry fires the check on mount) */
    async function mountModelled() {
      let g!: ReturnType<typeof modelStrip>
      const w = await mountTabs({ c: makeMql(false), n: makeMql(true) }, { projectDefault: 'p1' }, (x) => { g = modelStrip(x) })
      return { w, g }
    }
    /** a route change to a board: the reactive route the component reads */
    const routeTo = async (dashboardId: string) => {
      routeState.params = { ...routeState.params, dashboardId }
      await flushPromises()
      await flushPromises()
    }

    it('mounted with the FIRST board active, the strip at its start: tier entry needs no scroll', async () => {
      const { w, g } = await mountModelled()
      expect(g.offsetOf('p1')).toBe(0)
      expect(g.scrollTo).not.toHaveBeenCalled()
      w.unmount()
    })

    it('a tab beyond the scroller\'s right edge rides into view on a route change: its offset in the content, less the margin', async () => {
      const { w, g } = await mountModelled()
      // the LAST board (240..360) lies past the 300px window (0..300)
      const i = g.offsetOf('me1')
      expect(i).toBe(2)
      await routeTo('me1')
      expect(g.scrollTo).toHaveBeenCalledTimes(1)
      expect(g.scrollTo).toHaveBeenCalledWith({ left: i * TAB_W - MARGIN })
      expect(g.state.scrollLeft).toBe(i * TAB_W - MARGIN)
      w.unmount()
    })

    it('the reader\'s scroll is KEPT when the active tab is already in view (never sent back to 0 on a route change)', async () => {
      const { w, g } = await mountModelled()
      // the reader scrolled one tab along: the window is 120..420
      g.state.scrollLeft = TAB_W
      // the middle board (120..240) is inside it
      expect(g.offsetOf('p2')).toBe(1)
      await routeTo('p2')
      expect(g.scrollTo).not.toHaveBeenCalled()
      expect(g.state.scrollLeft).toBe(TAB_W)
      w.unmount()
    })

    it('mounted on the LAST board, it rides into view at tier entry; routing back to the FIRST returns the strip to its start', async () => {
      routeState.params = { ...routeState.params, dashboardId: 'me1' }
      const { w, g } = await mountModelled()
      expect(g.offsetOf('me1')).toBe(2)
      // tier entry: the last board (240..360) is beyond the window (0..300)
      expect(g.scrollTo).toHaveBeenCalledTimes(1)
      expect(g.scrollTo).toHaveBeenLastCalledWith({ left: 2 * TAB_W - MARGIN })
      expect(g.state.scrollLeft).toBe(2 * TAB_W - MARGIN)
      // the window is now 232..532; the FIRST board (0..120) lies left of it
      expect(g.offsetOf('p1')).toBe(0)
      await routeTo('p1')
      expect(g.scrollTo).toHaveBeenCalledTimes(2)
      expect(g.scrollTo).toHaveBeenLastCalledWith({ left: 0 })
      expect(g.state.scrollLeft).toBe(0)
      w.unmount()
    })
  })
})

// ── the view's D4 gate ─────────────────────────────────────────────────

describe('DashboardBoardView — D4: Edit is Hidden at compact', () => {
  async function mountView(mqls: { c: Mql; n: Mql }) {
    const store = useDashboardsStore()
    store.projects.demo = {
      list: [{ ...boardDoc(), scope: 'personal' as const }], // maintainable by its owner: editIsCopy=false
      templates: [],
      projectDefault: '',
      projectTabs: null,
      loading: false,
      loaded: true,
      error: '',
    }
    stubMedia(mqls.c, mqls.n)
    const w = mount(DashboardBoardView, { props: {}, attachTo: document.body })
    await flushPromises()
    return w
  }

  it('a board-edit URL at compact redirects to the view — the builder never mounts (D4)', async () => {
    routeState.name = 'board-edit'
    replaceMock.mockClear()
    const w = await mountView({ c: makeMql(true), n: makeMql(false) })
    expect(replaceMock).toHaveBeenCalledWith({ name: 'board', params: { spaceId: 'general', project: 'demo', dashboardId: 'p1' } })
    expect(w.findComponent({ name: 'DashboardBuilder' }).exists()).toBe(false)
    w.unmount()
    routeState.name = 'board'
  })

  it('a live shrink to compact kicks an open builder back to the view', async () => {
    const c = makeMql(false)
    routeState.name = 'board-edit'
    replaceMock.mockClear()
    const w = await mountView({ c, n: makeMql(false) })
    expect(replaceMock).not.toHaveBeenCalled() // wide keeps the builder
    c.fire(true)
    await flushPromises()
    expect(replaceMock).toHaveBeenCalledWith({ name: 'board', params: { spaceId: 'general', project: 'demo', dashboardId: 'p1' } })
    w.unmount()
    routeState.name = 'board'
  })
})

// ── the CSS pins (jsdom stubs SFC styles — the source rules are the law) ──

describe('the tier CSS pins (the scrollLaw precedent)', () => {
  const runtimeVue = src('../src/components/dashboards/DashboardRuntime.vue')
  const rendererVue = src('../src/components/dashboards/WidgetRenderer.vue')
  const tabsVue = src('../src/components/dashboards/DashboardTabs.vue')

  it('the compact stack: flex flow, full-width cells, the 150px 2-up KPI floor', () => {
    expect(ruleHas(runtimeVue, '.grid.stack', 'display: flex')).toBe(true)
    expect(ruleHas(runtimeVue, '.grid.stack', 'flex-wrap: wrap')).toBe(true)
    expect(ruleHas(runtimeVue, '.grid.stack .cell', 'flex: 1 1 100%')).toBe(true)
    expect(ruleHas(runtimeVue, '.grid.stack .cell.kpi', 'flex: 1 0 150px')).toBe(true)
  })

  it('B0-20: the KPI value scales with its tile and wraps — never clips on the left', () => {
    expect(ruleHas(rendererVue, '.kpi', 'container-type: inline-size')).toBe(true)
    expect(ruleHas(rendererVue, '.kpi-value', 'font-size: clamp(var(--tor-text-lg), 16cqw, calc(var(--tor-text-kpi) * var(--tor-dash-scale)))')).toBe(true)
    expect(ruleHas(rendererVue, '.kpi-value', 'overflow-wrap: anywhere')).toBe(true)
    expect(ruleHas(rendererVue, '.wtitle-text', 'min-width: 0')).toBe(true)
  })

  it('the compact chips are the picker\'s 24px grammar; the narrow strip scroll-fades', () => {
    expect(ruleHas(tabsVue, '.dchips a.dchip', 'height: var(--tor-filter-token-h)')).toBe(true)
    expect(ruleHas(tabsVue, '.dtabs-list.scroll', 'overflow-x: auto')).toBe(true)
    expect(ruleHas(tabsVue, '.dchips', 'overflow-x: auto')).toBe(true)
    // the active chip is the picker\'s tint pill, never an underline
    expect(ruleHas(tabsVue, '.dchips a.dchip.active', 'background: var(--color-nav-item-bg-active)')).toBe(true)
    expect(ruleHas(tabsVue, ".dchips a.dchip[aria-selected='true']::after", 'content: none')).toBe(true)
  })
})
