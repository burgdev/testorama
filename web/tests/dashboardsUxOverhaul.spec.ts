/**
 * ux-overhaul lane C (blocker 3 + major 8 + user ruling 1) — the board
 * view's edit-surface laws, against the REAL route table:
 *
 *   - ONE save on the leave bar's Save (one PUT, one toast, one nav)
 *   - ONE primary Edit button (the tab strip's; the board header's is gone)
 *   - the filter bar UNDER the header, which is the first content row
 *     under the tabs (openspec add-ui-page-anatomy task 3.C REVERSES the
 *     ux-overhaul's "directly under the tabs": DESIGN.md "Page anatomy",
 *     Board; the 390 cell's title was the third row and truncated)
 *   - an empty board renders the teaching EmptyState with the Edit verb;
 *     the HEADER's count pluralizes ("1 widget", never "1 widgets"; the
 *     footer line moved into the header's count/meta)
 *   - Esc exits the bare/TV board (focus mode still wins when active; the
 *     alias exit drops only the chrome-off part: `tv` stays, useZen.ts)
 *   - a dirty draft arms beforeunload; the leave bar takes focus on the
 *     safe action (Keep editing) and Esc keeps editing
 *
 * THE MOUNT (openspec fix-web-red-set task 5; the quarantine rows 84 to
 * 91): three causes. (1) The dashboards store's load() awaits the prefs
 * engine, which parks every waiter while the auth store sits at its
 * cold-boot 'loading': the mount settles a PRINCIPAL (a key without
 * maintain reach) first. (2) The layer stack's ROUTER BINDING
 * (composables/useLayerRouter.ts) lives in main.ts since S6b, so a bare
 * harness carries no guard and a router.push never raised the ask: the
 * leave-bar tests raise it the way the binding does, through the stack's
 * own askTopDirtyLayer() (ui/layers.ts); the traversal block itself stays
 * the binding's spec (tests/ui/useLayerRouter.spec.ts). (3) The Esc zen
 * exit is the SHELL's global key (App.vue's installGlobalKeys: the
 * registry's one owner, ui/keys.ts): the harness registers the shell's
 * half of the grammar as App.vue does, so Esc exits zen as in the app.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { toastsOf, waitForFact } from './helpers/stableFact'
import { useAuthStore } from '@/stores/auth'
import { askTopDirtyLayer, openLayers } from '@/components/ui/layers'
import { installGlobalKeys } from '@/components/ui/keys'
import { useZen } from '@/composables/useZen'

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
  useAuthStore().$patch({ status: 'principal', profile: { kind: 'key', id: 'k1', name: 'key', scopes: [], projects: [] } as never })
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(at)
  await router.isReady()
  // the SHELL's half of the key grammar (App.vue's installGlobalKeys): the
  // Esc zen exit is the global binding's, gated on the empty stack
  let unregister: (() => void) | undefined
  const harness = defineComponent({
    setup() {
      const zen = useZen()
      unregister = installGlobalKeys({
        help: () => {},
        filter: () => {},
        zen: () => zen.toggle(),
        zenEsc: () => zen.active.value && openLayers().length === 0,
        goTo: () => {},
        yieldSurface: () => false,
      })
      return {}
    },
    template: '<router-view />',
  })
  const w = mount(harness, { global: { plugins: [pinia, router] }, attachTo: document.body })
  await flushPromises()
  await nextTick()
  await flushPromises()
  await new Promise((resolve) => setTimeout(resolve, 40))
  await flushPromises()
  const u = unregister
  const origUnmount = w.unmount.bind(w)
  w.unmount = () => {
    u?.()
    origUnmount()
  }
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
  it('Save on the leave bar issues exactly ONE PUT, one toast, and returns to the view route', async () => {
    world({ boards: [board('me1', 'personal', W2, 'Nightly'), board('p2', 'project', W2, 'Mobile')] })
    const { router, w } = await boot('/projects/demo/dashboards/me1/edit')
    expect(w.find('[data-testid="builder-grid"]').exists()).toBe(true)
    await dirtyViaPalette(w)
    // the stack is asked (what the binding does on a blocked traversal):
    // the inline bar rises
    expect(askTopDirtyLayer()).toBe(true)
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
    expect(router.currentRoute.value.name).toBe('board')
    expect(router.currentRoute.value.params).toMatchObject({ dashboardId: 'me1' })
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
    // it is the strip's right cluster button, not a board-header twin (the
    // header is TorPageHeader, with no actions slot at all)
    expect(edits[0].element.closest('.right')).toBeTruthy()
    expect(w.find('header.tor-page-header [data-testid="dashboard-edit"]').exists()).toBe(false)
    expect(w.find('header.tor-page-header [role="toolbar"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('major 8 (REVERSED by add-ui-page-anatomy task 3.C): the filter bar sits UNDER the header', () => {
  // row 85's old body pinned the ux-overhaul's "the filter bar precedes
  // the board title"; the Board anatomy reverses it (DESIGN.md "Page
  // anatomy": the strip, then the header, then the bar, then the grid)
  it('the header precedes the filter bar, which precedes the widget grid (the title is the first content row under the strip)', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { w } = await boot('/projects/demo/dashboards/p1')
    const bar = w.find('[data-testid="board-filter-bar"]')
    const grid = w.find('[data-testid="dashboard-grid"]')
    const header = w.find('[data-testid="board-header"]')
    expect(bar.exists()).toBe(true)
    expect(grid.exists()).toBe(true)
    expect(header.exists()).toBe(true)
    // DOM order: the header BEFORE the filter bar BEFORE the grid
    expect(header.element.compareDocumentPosition(bar.element)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    expect(bar.element.compareDocumentPosition(grid.element)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    w.unmount()
  })
})

describe('major 8: the empty board teaches instead of blanking', () => {
  it('a widget-less board renders the EmptyState with the Edit verb; the verb opens edit mode', async () => {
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

  it('a PROJECT board the caller cannot maintain offers the fork verb (Edit a copy)', async () => {
    world({ boards: [board('p1', 'project', [], 'Health')] })
    const { w } = await boot('/projects/demo/dashboards/p1')
    expect(w.find('[data-testid="board-empty-edit"]').text()).toContain('Edit a copy')
    w.unmount()
  })

  it('the header\'s count pluralizes: 1 widget / 2 widgets (never "1 widgets"); no footer line renders under the grid', async () => {
    world({ boards: [board('me1', 'personal', W2.slice(0, 1), 'One'), board('me2', 'personal', W2, 'Two')] })
    const { w } = await boot('/projects/demo/dashboards/me1')
    expect(w.find('[data-testid="tor-page-header-count"]').text()).toMatch(/^1 widget/)
    expect(w.find('.foot-meta').exists()).toBe(false)
    w.unmount()
    const { w: w2 } = await boot('/projects/demo/dashboards/me2')
    expect(w2.find('[data-testid="tor-page-header-count"]').text()).toMatch(/^2 widgets/)
    w2.unmount()
  })
})

describe('major 8: Esc exits the bare/TV board', () => {
  it('Esc on a bare board returns to nav-on, filters riding along', async () => {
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

  it('Esc in TV mode exits the chrome-off state and keeps tv (the surface\'s own state)', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { router, w } = await boot('/projects/demo/dashboards/p1?nav=0&tv=1')
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    // the alias exit drops ONLY the chrome-off part (nav=0): `tv=1` stays,
    // the surface's own state (useZen.ts's header law, DashboardBoardView
    // exitBare); row 89's old body expected both gone, against the product
    expect(router.currentRoute.value.query.nav).toBeUndefined()
    expect(router.currentRoute.value.query.tv).toBe('1')
    w.unmount()
  })

  it('Esc aimed at a text-entry surface never exits the bare board', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { router, w } = await boot('/projects/demo/dashboards/p1?nav=0')
    // the registry's filter law (ui/keys.ts escHeldByTextValue): a text
    // entry WITH a value consumes the first Esc; an empty one passes it on
    const input = document.createElement('input')
    input.value = 'draft'
    document.body.appendChild(input)
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.query.nav).toBe('0')
    w.unmount()
  })
})

describe('major 8: the dirty-draft close guard and the leave bar focus', () => {
  it('a dirty draft arms beforeunload; a clean draft does not', async () => {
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

  it('the leave bar takes focus on Keep editing, and Esc keeps editing (the safe action)', async () => {
    world({ boards: [board('me1', 'personal', W2, 'Nightly'), board('p2', 'project', W2, 'Mobile')] })
    const { router, w } = await boot('/projects/demo/dashboards/me1/edit')
    await dirtyViaPalette(w)
    expect(askTopDirtyLayer()).toBe(true)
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
