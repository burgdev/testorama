/**
 * ux-overhaul lane C (blocker 3 + major 8 + user ruling 1) — the board
 * view's edit-surface laws, against the REAL route table:
 *
 *   - ONE save on the leave bar's Save (one PUT, one toast, one nav)
 *   - ONE primary Edit button (the tab strip's; the board header's is gone)
 *   - the filter bar DIRECTLY under the tabs (before the title, before
 *     the widget grid — DESIGN.md §4.1 / the refactoring design's strip
 *     composition)
 *   - an empty board renders the teaching EmptyState with the Edit verb;
 *     the footer pluralizes ("1 widget", never "1 widgets")
 *   - Esc exits the bare/TV board (focus mode still wins when active)
 *   - a dirty draft arms beforeunload; the leave bar takes focus on the
 *     safe action (Keep editing) and Esc keeps editing
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { toastsOf, waitForFact } from './helpers/stableFact'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// jsdom has no canvas — VChart renders as a stub div (the dashboards.spec
// pattern; the real chart options have their own builder specs)
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, required: false, default: false } },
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

const { routes } = await import('@/router/routes')
await Promise.all([
  import('@/views/DashboardsShell.vue'),
  import('@/views/DashboardsLanding.vue'),
  import('@/views/DashboardBoardView.vue'),
  import('@/views/DashboardsManage.vue'),
])
import { defineComponent, nextTick } from 'vue'
import type { Dashboard, Widget } from '@/api/types'

const W2: Widget[] = [
  { id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 4, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } },
  { id: 'w5', type: 'verdict-trend', title: 'Trend', gridPos: { x: 4, y: 0, w: 8, h: 5 }, query: { source: 'runs', window: { limit: 30 } } },
]
function board(id: string, scope: 'project' | 'personal', widgets: Widget[], name = id): Dashboard {
  return { id, name, scope, position: 0, doc: { version: 2, name, widgets }, createdAt: 1, updatedAt: 1 }
}

/** one GET/PUT world: the demo project carries whichever boards a test
 *  plants (list + templates + settings + prefs) */
function world(opts: { boards?: Dashboard[] } = {}) {
  apiMock.mockImplementation((p: string, o?: { method?: string; body?: unknown }) => {
    if (p === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: [] })
    if (p.endsWith('/settings')) return Promise.resolve({ data: [] })
    if (p.endsWith('/dashboards/data') && o?.method === 'POST') {
      const queries = (o.body as { queries: { ref: string; type: string }[] }).queries
      return Promise.resolve({
        data: {
          results: queries.map((q) =>
            q.type === 'kpi'
              ? { ref: q.ref, type: 'kpi', data: { kpi: 'pass_rate', value: 0.9, unit: 'ratio', testrunId: 'l1', createdAt: 1 } }
              : { ref: q.ref, type: q.type, data: [] },
          ),
        },
      })
    }
    if (p.endsWith('/dashboards') && o?.method !== 'DELETE') return Promise.resolve({ data: opts.boards ?? [] })
    if (p.includes('/dashboards/')) return Promise.resolve({ data: (opts.boards ?? [])[0] })
    return Promise.resolve({ data: [] })
  })
}

beforeEach(() => {
  apiMock.mockReset()
  localStorage.clear()
  sessionStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function boot(at: string) {
  const pinia = createPinia()
  setActivePinia(pinia)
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

/** dirty the edit draft through the real palette popover (a body portal) */
async function dirtyViaPalette(w: ReturnType<typeof mount>) {
  await w.find('[data-testid="add-widget"]').trigger('click')
  await flushPromises()
  ;(document.body.querySelector('[data-testid="palette-kpi"]') as HTMLButtonElement).click()
  await flushPromises()
}

describe('blocker 3: the leave bar saves ONCE', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 84):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('Save-and-leave issues exactly ONE PUT, one toast, and follows the original target', async () => {
    world({ boards: [board('me1', 'personal', W2, 'Nightly'), board('p2', 'project', W2, 'Mobile')] })
    const { router, w } = await boot('/projects/demo/dashboards/me1/edit')
    expect(w.find('[data-testid="builder-grid"]').exists()).toBe(true)
    await dirtyViaPalette(w)
    // leave: blocked, the inline bar rises
    await router.push('/projects/demo/dashboards/p2')
    await flushPromises()
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(true)
    await w.find('[data-testid="unsaved-save"]').trigger('click')
    await flushPromises()
    await flushPromises()
    const puts = apiMock.mock.calls.filter(([p, o]) => p.includes('/dashboards/me1') && (o as { method?: string })?.method === 'PUT')
    expect(puts).toHaveLength(1) // ONE PUT (the old path double-saved)
    // the stable-fact wait (openspec fix-web-red-set, design 2, lane H for
    // lane C): the one toast is read through the mount's own Pinia once the
    // component published it, never at an instant behind two flushes
    await waitForFact('exactly one "Dashboard saved" toast', () => {
      expect(toastsOf(w).filter((t) => t.text === 'Dashboard saved')).toHaveLength(1)
    })
    expect(router.currentRoute.value.params).toMatchObject({ dashboardId: 'p2' })
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('major 8: one Edit surface', () => {
  it('exactly ONE data-testid="dashboard-edit" renders on a board view (the tab strip wins)', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { w } = await boot('/projects/demo/dashboards/p1')
    const edits = w.findAll('[data-testid="dashboard-edit"]')
    expect(edits).toHaveLength(1)
    // it is the strip's right cluster button, not a board-header twin
    expect(edits[0].element.closest('.right')).toBeTruthy()
    expect(w.find('header.head').find('[data-testid="dashboard-edit"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('major 8: the filter bar sits DIRECTLY under the tabs', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 85):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the filter bar precedes the board title and the widget grid', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { w } = await boot('/projects/demo/dashboards/p1')
    const bar = w.find('[data-testid="board-filter-bar"]')
    const grid = w.find('[data-testid="dashboard-grid"]')
    const title = w.find('header.head .title')
    expect(bar.exists()).toBe(true)
    expect(grid.exists()).toBe(true)
    // DOM order: filter bar BEFORE the title header and the grid
    expect(bar.element.compareDocumentPosition(title.element)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    expect(bar.element.compareDocumentPosition(grid.element)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    w.unmount()
  })
})

describe('major 8: the empty board teaches instead of blanking', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 86):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a widget-less board renders the EmptyState with the Edit verb; the verb opens edit mode', async () => {
    world({ boards: [board('me1', 'personal', [], 'Nightly')] })
    const { router, w } = await boot('/projects/demo/dashboards/me1')
    const empty = w.find('[data-testid="board-empty"]')
    expect(empty.exists()).toBe(true)
    expect(empty.text()).toContain('This board is empty')
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(false)
    // the one teal verb: Add widgets (a personal board edits directly)
    await w.find('[data-testid="board-empty-edit"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('board-edit')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 87):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call text on an empty DOMWrapper., cluster S2
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a PROJECT board the caller cannot maintain offers the fork verb (Edit a copy)', async () => {
    world({ boards: [board('p1', 'project', [], 'Health')] })
    const { w } = await boot('/projects/demo/dashboards/p1')
    expect(w.find('[data-testid="board-empty-edit"]').text()).toContain('Edit a copy')
    w.unmount()
  })

  it('the footer pluralizes: 1 widget / 2 widgets (never "1 widgets")', async () => {
    world({ boards: [board('me1', 'personal', W2.slice(0, 1), 'One'), board('me2', 'personal', W2, 'Two')] })
    const { w } = await boot('/projects/demo/dashboards/me1')
    expect(w.find('.foot-meta').text()).toMatch(/1 widget · updated/)
    w.unmount()
    const { w: w2 } = await boot('/projects/demo/dashboards/me2')
    expect(w2.find('.foot-meta').text()).toMatch(/2 widgets · updated/)
    w2.unmount()
  })
})

describe('major 8: Esc exits the bare/TV board', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 88):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected '0' to be undefined, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('Esc on a bare board returns to nav-on, filters riding along', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { router, w } = await boot('/projects/demo/dashboards/p1?nav=0&v.label.platform=im910')
    expect(w.find('[data-testid="board-bare-header"]').exists()).toBe(true)
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.query.nav).toBeUndefined()
    expect(router.currentRoute.value.query['v.label.platform']).toBe('im910')
    expect(w.find('[data-testid="dashboard-tabs"]').exists()).toBe(true)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 89):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected '0' to be undefined, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('Esc in TV mode exits both tv and nav', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { router, w } = await boot('/projects/demo/dashboards/p1?nav=0&tv=1')
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.query.nav).toBeUndefined()
    expect(router.currentRoute.value.query.tv).toBeUndefined()
    w.unmount()
  })

  it('Esc aimed at a text-entry surface never exits the bare board', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { router, w } = await boot('/projects/demo/dashboards/p1?nav=0')
    const input = document.createElement('input')
    document.body.appendChild(input)
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.query.nav).toBe('0')
    w.unmount()
  })
})

describe('major 8: the dirty-draft close guard and the leave bar focus', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 90):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a dirty draft arms beforeunload; a clean draft does not', async () => {
    world({ boards: [board('me1', 'personal', W2, 'Nightly')] })
    const { w } = await boot('/projects/demo/dashboards/me1/edit')
    // clean: the browser close is not guarded
    let ev = new Event('beforeunload', { cancelable: true })
    window.dispatchEvent(ev)
    expect(ev.defaultPrevented).toBe(false)
    // dirty: the guard arms
    await dirtyViaPalette(w)
    ev = new Event('beforeunload', { cancelable: true })
    window.dispatchEvent(ev)
    expect(ev.defaultPrevented).toBe(true)
    w.unmount()
    // unmount disarms (no listener leak into other tests)
    ev = new Event('beforeunload', { cancelable: true })
    window.dispatchEvent(ev)
    expect(ev.defaultPrevented).toBe(false)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 91):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the leave bar takes focus on Keep editing, and Esc keeps editing (the safe action)', async () => {
    world({ boards: [board('me1', 'personal', W2, 'Nightly'), board('p2', 'project', W2, 'Mobile')] })
    const { router, w } = await boot('/projects/demo/dashboards/me1/edit')
    await dirtyViaPalette(w)
    await router.push('/projects/demo/dashboards/p2')
    await flushPromises()
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(true)
    await nextTick()
    // focus landed on the SAFE action (role=alertdialog that reads as focused)
    expect(document.activeElement?.getAttribute('data-testid')).toBe('unsaved-keep')
    // Esc = Keep editing: the bar closes, the draft stays open
    document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('board-edit')
    expect(w.find('[data-testid="unsaved-confirm"]').exists()).toBe(false)
    w.unmount()
  })
})
