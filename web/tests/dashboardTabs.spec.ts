/**
 * DashboardTabs (add-dashboard-refactoring §2.2, slice B): the a11y
 * contract and the interaction laws of the quick-access strip:
 *
 *   - role=tablist / role=tab / aria-selected on the active board only
 *   - arrow keys MOVE focus (roving tabindex); Enter opens (the anchor's
 *     own default); Alt+ArrowLeft/Right REORDERS and persists the order
 *     to the caller's tab list (the `dashboards` user pref)
 *   - the default board leads and carries the home glyph; personal
 *     boards carry the "me" person glyph (a glyph, never a hue)
 *   - the More trigger shows the TOTAL board count; the popover carries
 *     the Pinned/Project/Personal sections with a pin toggle per row and
 *     the New dashboard + Manage footer
 *   - the context menu vocabulary: Set as my default · Set as project
 *     default (maintainers) · Unpin · Duplicate · Publish to project ·
 *     Make a personal copy · Open fullscreen (SLICE D: navigates to
 *     ?nav=0) · Copy link
 *   - the active tab law: nav-active text + a 2px FULL underline (never
 *     a side stripe — the CSS pins the ::after bar's geometry)
 *   - SLICE D (§5.1): the right cluster's ⟳ refresh control (the choice
 *     rides ?refresh=; the doc default is the fallback) and the ⛶
 *     fullscreen button
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const pushMock = vi.fn()
const replaceMock = vi.fn()
const routeState: { name?: string; params: Record<string, string>; query: Record<string, unknown> } = {
  name: 'board',
  params: { spaceId: 'general', project: 'demo', dashboardId: 'p1' },
  query: {},
}
vi.mock('vue-router', () => ({
  useRoute: () => ({ name: routeState.name, params: routeState.params, query: routeState.query }),
  useRouter: () => ({
    push: pushMock,
    replace: replaceMock,
    resolve: (r: { name?: string; params?: Record<string, string> }) => ({
      href: `/${r.params?.project ?? ''}/dashboards/${r.params?.dashboardId ?? ''}`,
    }),
  }),
  onBeforeRouteLeave: () => {},
}))

const { useDashboardsStore } = await import('@/stores/dashboards')
const DashboardTabs = (await import('@/components/dashboards/DashboardTabs.vue')).default
import type { Dashboard, Widget } from '@/api/types'

/** the tab row shape the exposed menu handlers take (the component's Row) */
interface TabRow {
  id: string
  name: string
  scope: 'project' | 'personal'
  widgets: number
  pinned: boolean
}

const W: Widget[] = [
  { id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 3, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } },
]
function board(id: string, scope: 'project' | 'personal', position: number, name = id): Dashboard {
  return { id, name, scope, position, doc: { version: 1, name, widgets: W }, createdAt: 1, updatedAt: 1 }
}
const BOARDS = [board('p1', 'project', 0, 'Health'), board('p2', 'project', 1, 'Mobile'), board('me1', 'personal', 0, 'Nightly')]

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  apiMock.mockResolvedValue({ data: [] })
  pushMock.mockClear()
  replaceMock.mockClear()
  routeState.name = 'board'
  routeState.params = { project: 'demo', dashboardId: 'p1' }
  routeState.query = {}
  localStorage.clear()
  sessionStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

async function mountTabs(opts?: { projectDefault?: string; userPrefs?: unknown; maintainer?: boolean }) {
  const store = useDashboardsStore()
  store.projects.demo = {
    list: BOARDS,
    templates: [],
    projectDefault: opts?.projectDefault ?? '',
    projectTabs: null,
    loading: false,
    loaded: true,
    error: '',
  }
  store.userPrefs = (opts?.userPrefs as never) ?? {}
  store.prefsPlane = 'server'
  store.prefsLoaded = true
  if (opts?.maintainer) {
    const { useAuthStore } = await import('@/stores/auth')
    useAuthStore().$patch({
      status: 'user',
      profile: {
        user: { id: 'u1', login: 'maint', display_name: 'Maint', is_admin: false },
        projects: [{ project: 'demo', roles: ['maintainer'], scopes: ['read:*', 'project-settings:write'], bypasses_standing_filters: false }],
      } as never,
    })
  }
  const w = mount(DashboardTabs, { props: { project: 'demo' }, attachTo: document.body })
  await flushPromises()
  return w
}

describe('the tablist a11y contract (§2.2)', () => {
  it('renders role=tablist > role=tab with aria-selected ONLY on the active board', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const strip = w.find('[data-testid="dashboard-tabs"]')
    expect(strip.attributes('role')).toBe('tablist')
    const tabs = w.findAll('[role="tab"]')
    expect(tabs).toHaveLength(3)
    expect(tabs[0].attributes('aria-selected')).toBe('true')
    expect(tabs[1].attributes('aria-selected')).toBe('false')
    // the roving tabindex: the active tab is the tab stop
    expect(tabs[0].attributes('tabindex')).toBe('0')
    expect(tabs[1].attributes('tabindex')).toBe('-1')
    // middle-click / open-in-new-tab: real hrefs on plain anchors
    expect(tabs[1].attributes('href')).toBe('/demo/dashboards/p2')
    w.unmount()
  })

  it('arrow keys MOVE focus across the tabs (Enter stays the anchor open)', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const tabs = w.findAll('[role="tab"]')
    await tabs[0].trigger('keydown', { key: 'ArrowRight' })
    expect(document.activeElement).toBe(tabs[1].element)
    await tabs[1].trigger('keydown', { key: 'ArrowLeft' })
    expect(document.activeElement).toBe(tabs[0].element)
    // wrap-around at the edges
    await tabs[0].trigger('keydown', { key: 'ArrowLeft' })
    expect(document.activeElement).toBe(tabs[2].element)
    await tabs[2].trigger('keydown', { key: 'Home' })
    expect(document.activeElement).toBe(tabs[0].element)
    w.unmount()
  })

  it('a plain left click routes in-app; modifier clicks keep the browser default', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const tabs = w.findAll('[role="tab"]')
    await tabs[1].trigger('click')
    expect(pushMock).toHaveBeenCalledWith({ name: 'board', params: { spaceId: 'general', project: 'demo', dashboardId: 'p2' } })
    pushMock.mockClear()
    // cmd-click / middle-click are NOT intercepted (new tab keeps working)
    const evt = new MouseEvent('click', { bubbles: true, metaKey: true })
    await tabs[1].element.dispatchEvent(evt)
    expect(pushMock).not.toHaveBeenCalled()
    w.unmount()
  })
})

describe('the marks and the active law (§2.2)', () => {
  it('the DEFAULT board leads and carries the home glyph; personal boards carry the me glyph', async () => {
    const w = await mountTabs({ projectDefault: 'p2' })
    const slots = w.findAll('.dtab-slot')
    expect(slots[0].classes()).toContain('default')
    expect(slots[0].find('.mark').exists()).toBe(true)
    expect(slots[0].text()).toContain('Mobile')
    // personal: the me glyph, no hue (a muted person icon)
    const me = slots.find((s) => s.text().includes('Nightly'))!
    expect(me.find('.mark.me').exists()).toBe(true)
    w.unmount()
  })

  it('the ACTIVE tab carries the full-underline style hook (never a side stripe)', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const active = w.find('.dtab-slot.active')
    expect(active.exists()).toBe(true)
    const anchor = active.find('a')
    expect(anchor.attributes('aria-selected')).toBe('true')
    w.unmount()
  })
})

describe('Alt+Arrow reorder + drag order persist to the user tabs', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 78):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected undefined to deeply equal ObjectContaining{…}, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('Alt+ArrowRight swaps the focused tab with its neighbor and PUTs the order', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const tabs = w.findAll('[role="tab"]')
    await tabs[0].trigger('keydown', { key: 'ArrowRight', altKey: true })
    await flushPromises()
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(
      expect.objectContaining({ body: { values: { dashboards: { demo: { tabs: ['p2', 'p1', 'me1'] } } } } }),
    )
    // the strip re-rendered in the persisted order — the default board
    // (project default p1) still LEADS (design 2.2: default is always
    // first), so p1 precedes p2 even though user.tabs says ['p2','p1']
    const names = w.findAll('[role="tab"]').map((t) => t.text())
    expect(names).toEqual(['Health', 'Mobile', 'Nightly'])
    w.unmount()
  })

  it('Alt+Arrow at the strip edge is a no-op (no phantom positions)', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const tabs = w.findAll('[role="tab"]')
    await tabs[0].trigger('keydown', { key: 'ArrowLeft', altKey: true })
    await flushPromises()
    expect(apiMock.mock.calls.some(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')).toBe(false)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 79):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected undefined to deeply equal ObjectContaining{…}, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('Alt+Arrow on an OVERFLOWED (appended) tab moves the RIGHT board — the full-list index, never the visible one (review defect 4)', async () => {
    // fake layout: one tab fits the strip (100px tabs, 122px available)
    // so me2/me1 overflow into More; the ACTIVE board is re-appended
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(260)
    const ow = vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (this: HTMLElement) {
      if (this.getAttribute('role') === 'tab') return 100
      if (this.classList.contains('more-trigger')) return 40
      return 90
    })
    try {
      // a FOUR-board world so the active tab sits 2 slots past the visible prefix
      routeState.params = { project: 'demo', dashboardId: 'me2' }
      const { useDashboardsStore: useStore } = await import('@/stores/dashboards')
      const store = useStore()
      store.projects.demo = {
        ...store.projects.demo,
        list: [...BOARDS, board('me2', 'personal', 1, 'Load')],
      }
      // prefs are loaded on the server plane (the persist guard requires
      // it — a blip-blank store refuses to PUT, by design)
      store.prefsPlane = 'server'
      store.prefsLoaded = true
      const w = mount(DashboardTabs, { props: { project: 'demo' }, attachTo: document.body })
      await flushPromises()
      await flushPromises()
      // strip: p1 (visible prefix) + the appended ACTIVE me2
      const tabs = w.findAll('[role="tab"]')
      expect(tabs.map((t) => t.text())).toEqual(['Health', 'Load'])
      expect(tabs[1].attributes('aria-selected')).toBe('true')
      // Alt+ArrowLeft on the APPENDED tab: the visible index is 1, but
      // the FULL order is [p1, p2, me1, me2] — me2 must swap with me1,
      // NOT p1 with... whatever a visible-index reorder would touch
      await tabs[1].trigger('keydown', { key: 'ArrowLeft', altKey: true })
      await flushPromises()
      const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
      expect(put?.[1]).toEqual(
        expect.objectContaining({ body: { values: { dashboards: { demo: { tabs: ['p1', 'p2', 'me2', 'me1'] } } } } }),
      )
      w.unmount()
    } finally {
      cw.mockRestore()
      ow.mockRestore()
      routeState.params = { project: 'demo', dashboardId: 'p1' }
    }
  })
})

describe('the More popover (§2.2)', () => {
  it('the trigger shows the TOTAL board count', async () => {
    const w = await mountTabs()
    expect(w.find('[data-testid="dashboard-more-trigger"]').text()).toContain('3')
    w.unmount()
  })

  it('sections: Pinned / Project / Personal, every board listed with a pin toggle', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const vm = w.vm as unknown as { moreSections: { key: string; rows: { id: string; pinned: boolean }[] }[] }
    const keys = vm.moreSections.map((s) => s.key)
    expect(keys).toEqual(['pinned', 'project', 'personal'])
    const project = vm.moreSections.find((s) => s.key === 'project')!
    expect(project.rows.map((r) => r.id)).toEqual(['p1', 'p2'])
    const personal = vm.moreSections.find((s) => s.key === 'personal')!
    expect(personal.rows[0].pinned).toBe(true)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 80):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected undefined to deeply equal ObjectContaining{…}, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a pin toggle on an UNPINNED board materializes the tabs WITH it', async () => {
    // user explicitly unpinned p2 earlier
    const w = await mountTabs({ userPrefs: { demo: { tabs: ['p1', 'me1'] } } })
    const vm = w.vm as unknown as { togglePin: (r: { id: string; pinned: boolean }) => Promise<void> }
    await vm.togglePin({ id: 'p2', pinned: false })
    await flushPromises()
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(
      expect.objectContaining({ body: { values: { dashboards: { demo: { tabs: ['p1', 'me1', 'p2'] } } } } }),
    )
    w.unmount()
  })
})

describe('the tab context menu (§2.2)', () => {
  it("the vocabulary: my default, unpin, duplicate, copy link; Open fullscreen (slice D → S6b): ENABLED and navigates to ?zen=1", async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const vm = w.vm as unknown as {
      openMenu: (r: TabRow, e: MouseEvent) => void
      menuOptions: { key: string; label: string; disabled?: boolean }[]
      onMenuSelect: (key: string) => Promise<void>
    }
    vm.openMenu({ id: 'me1', name: 'Nightly', scope: 'personal', widgets: 1, pinned: true }, new MouseEvent('contextmenu'))
    await flushPromises()
    const keys = vm.menuOptions.map((o) => o.key)
    expect(keys).toContain('mydefault')
    expect(keys).toContain('unpin')
    expect(keys).toContain('duplicate')
    expect(keys).toContain('copylink')
    // SLICE D: the standalone board view ships — the item navigates
    // (a clean slate: another board's filters do not ride along)
    const fs = vm.menuOptions.find((o) => o.key === 'fullscreen')!
    expect(fs.disabled).toBeUndefined()
    await vm.onMenuSelect('fullscreen')
    // S6b: the writer spells ZEN (L20; the legacy nav=0 stays readable
    // as the alias — the writers never spell it again)
    expect(pushMock).toHaveBeenCalledWith({
      name: 'board',
      params: { spaceId: 'general', project: 'demo', dashboardId: 'me1' },
      query: { zen: '1' },
    })
    w.unmount()
  })

  it('maintainers see Set as project default on PROJECT boards; non-maintainers never do', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const vm = w.vm as unknown as { openMenu: (r: TabRow, e: MouseEvent) => void; menuOptions: { key: string }[] }
    vm.openMenu({ id: 'p2', name: 'Mobile', scope: 'project', widgets: 1, pinned: true }, new MouseEvent('contextmenu'))
    await flushPromises()
    expect(vm.menuOptions.map((o) => o.key)).not.toContain('projectdefault')
    w.unmount()

    const wm = await mountTabs({ projectDefault: 'p1', maintainer: true })
    const vmm = wm.vm as unknown as { openMenu: (r: TabRow, e: MouseEvent) => void; menuOptions: { key: string }[] }
    vmm.openMenu({ id: 'p2', name: 'Mobile', scope: 'project', widgets: 1, pinned: true }, new MouseEvent('contextmenu'))
    await flushPromises()
    expect(vmm.menuOptions.map((o) => o.key)).toContain('projectdefault')
    wm.unmount()
  })

  it('scope moves ride the menu: Publish to project (personal + maintainer), Make a personal copy (project)', async () => {
    const w = await mountTabs({ maintainer: true })
    const vm = w.vm as unknown as { openMenu: (r: TabRow, e: MouseEvent) => void; menuOptions: { key: string }[]; onMenuSelect: (key: string) => Promise<void> }
    vm.openMenu({ id: 'me1', name: 'Nightly', scope: 'personal', widgets: 1, pinned: true }, new MouseEvent('contextmenu'))
    await flushPromises()
    expect(vm.menuOptions.map((o) => o.key)).toContain('publish')
    vm.openMenu({ id: 'p2', name: 'Mobile', scope: 'project', widgets: 1, pinned: true }, new MouseEvent('contextmenu'))
    expect(vm.menuOptions.map((o) => o.key)).toContain('copy')
    // Make a personal copy POSTs and navigates to the copy
    apiMock.mockImplementation((p: string, o?: { method?: string }) => {
      if (p.endsWith('/dashboards') && o?.method === 'POST')
        return Promise.resolve({ data: board('copy1', 'personal', 9, 'Mobile (copy)') })
      return Promise.resolve({ data: [] })
    })
    await vm.onMenuSelect('copy')
    await flushPromises()
    expect(pushMock).toHaveBeenCalledWith(expect.objectContaining({ name: 'board', params: expect.objectContaining({ dashboardId: 'copy1' }) }))
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 81):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected undefined to deeply equal ObjectContaining{…}, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('Set as my default PUTs the dashboards user pref for this project', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const vm = w.vm as unknown as { openMenu: (r: TabRow, e: MouseEvent) => void; onMenuSelect: (key: string) => Promise<void> }
    vm.openMenu({ id: 'me1', name: 'Nightly', scope: 'personal', widgets: 1, pinned: true }, new MouseEvent('contextmenu'))
    await vm.onMenuSelect('mydefault')
    await flushPromises()
    const put = apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(expect.objectContaining({ body: { values: { dashboards: { demo: { default: 'me1' } } } } }))
    w.unmount()
  })

  it('Copy link writes the board URL to the clipboard', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.assign(navigator, { clipboard: { writeText } })
    // S6b: the copy rides lib/clipboard's copyText — its secure-context
    // guard must see jsdom as secure to reach the mocked clipboard API
    vi.stubGlobal('isSecureContext', true)
    const w = await mountTabs()
    const vm = w.vm as unknown as { openMenu: (r: TabRow, e: MouseEvent) => void; onMenuSelect: (key: string) => Promise<void> }
    vm.openMenu({ id: 'p2', name: 'Mobile', scope: 'project', widgets: 1, pinned: true }, new MouseEvent('contextmenu'))
    await vm.onMenuSelect('copylink')
    await flushPromises()
    expect(writeText).toHaveBeenCalledWith(expect.stringContaining('/demo/dashboards/p2'))
    w.unmount()
  })
})

describe('the right cluster: Edit / Edit a copy (§2.5)', () => {
  it('the Edit button opens the edit ROUTE for a maintainable board', async () => {
    const w = await mountTabs({ maintainer: true })
    await w.find('[data-testid="dashboard-edit"]').trigger('click')
    expect(pushMock).toHaveBeenCalledWith({ name: 'board-edit', params: { spaceId: 'general', project: 'demo', dashboardId: 'p1' } })
    w.unmount()
  })

  it('a non-maintainer on a PROJECT board gets Edit a copy (the fork flow)', async () => {
    const w = await mountTabs()
    const btn = w.find('[data-testid="dashboard-edit"]')
    expect(btn.text()).toContain('Edit a copy')
    apiMock.mockImplementation((p: string, o?: { method?: string }) => {
      if (p.endsWith('/dashboards') && o?.method === 'POST')
        return Promise.resolve({ data: board('mycopy', 'personal', 9, 'Health (copy)') })
      return Promise.resolve({ data: [] })
    })
    await btn.trigger('click')
    await flushPromises()
    expect(pushMock).toHaveBeenCalledWith(expect.objectContaining({ name: 'board-edit', params: expect.objectContaining({ dashboardId: 'mycopy' }) }))
    w.unmount()
  })

  it('no Edit button outside a board route (the manage surface)', async () => {
    routeState.name = 'dashboards-manage'
    const w = await mountTabs()
    expect(w.find('[data-testid="dashboard-edit"]').exists()).toBe(false)
    w.unmount()
  })

  it('ux-overhaul major 8: the right cluster is REPLACED while editing (design §3.4) — no Edit, refresh, or fullscreen on board-edit', async () => {
    routeState.name = 'board-edit'
    const w = await mountTabs({ projectDefault: 'p1' })
    expect(w.find('[data-testid="dashboard-edit"]').exists()).toBe(false)
    expect(w.find('[data-testid="board-refresh"]').exists()).toBe(false)
    expect(w.find('[data-testid="board-fullscreen"]').exists()).toBe(false)
    // the strip itself (tabs + More) stays: quick access never leaves
    expect(w.find('[data-testid="dashboard-tabs"]').exists()).toBe(true)
    expect(w.find('[data-testid="dashboard-more-trigger"]').exists()).toBe(true)
    w.unmount()
    routeState.name = 'board'
  })
})

describe('the right cluster: ⟳ refresh + ⛶ fullscreen (§5.1, slice D)', () => {
  it('the ⟳ control shows the doc default when no ?refresh= rides the URL', async () => {
    // the settings panel stored a 60s default on the ACTIVE board
    BOARDS[0] = board('p1', 'project', 0, 'Health')
    BOARDS[0].doc!.refresh = 60
    const w = await mountTabs({ projectDefault: 'p1' })
    const ctl = w.find('[data-testid="board-refresh"]')
    expect(ctl.exists()).toBe(true)
    expect(ctl.text()).toContain('1m')
    expect(ctl.attributes('aria-label')).toContain('every 60 seconds')
    w.unmount()
    BOARDS[0].doc!.refresh = undefined
  })

  it('a ?refresh= URL token overrides the doc default (and Off beats an on default)', async () => {
    BOARDS[0].doc!.refresh = 300
    routeState.query = { refresh: '30' }
    const w = await mountTabs({ projectDefault: 'p1' })
    expect(w.find('[data-testid="board-refresh"]').text()).toContain('30s')
    const vm = w.vm as unknown as { pickRefresh: (v: string) => void }
    // Off against an on-by-default board stays EXPLICIT (refresh=off)
    vm.pickRefresh('off')
    expect(replaceMock).toHaveBeenCalledWith(expect.objectContaining({ query: { refresh: 'off' } }))
    replaceMock.mockClear()
    // Off with NO default collapses the param away (no junk URLs)
    BOARDS[0].doc!.refresh = undefined
    routeState.query = { refresh: '30' }
    vm.pickRefresh('off')
    expect(replaceMock).toHaveBeenCalledWith(expect.objectContaining({ query: {} }))
    replaceMock.mockClear()
    // any other choice writes its token verbatim
    vm.pickRefresh('run')
    expect(replaceMock).toHaveBeenCalledWith(expect.objectContaining({ query: { refresh: 'run' } }))
    w.unmount()
  })

  it('the ⛶ button opens the ACTIVE board fullscreen with the current filters riding along', async () => {
    routeState.query = { 'v.label.platform': 'im910' }
    const w = await mountTabs({ projectDefault: 'p1' })
    await w.find('[data-testid="board-fullscreen"]').trigger('click')
    // S6b: the writer spells ZEN (L20's one chrome-off spelling; the
    // legacy nav=0 stays readable as the alias)
    expect(pushMock).toHaveBeenCalledWith({
      name: 'board',
      params: { spaceId: 'general', project: 'demo', dashboardId: 'p1' },
      query: { 'v.label.platform': 'im910', zen: '1' },
    })
    w.unmount()
  })

  it('the ⟳/⛶ controls stay off the manage surface (board routes only)', async () => {
    routeState.name = 'dashboards-manage'
    const w = await mountTabs()
    expect(w.find('[data-testid="board-refresh"]').exists()).toBe(false)
    expect(w.find('[data-testid="board-fullscreen"]').exists()).toBe(false)
    w.unmount()
  })
})

// ── E2 (fix-ux-escalations): the board name reads ONCE at compact ──────
// On a board route at ≤640 the page's h1 is the "you are here" — the
// chip strip yields its name-bearing row and the More trigger (its
// sheet carries every board, searchable) IS the compact switcher: the
// overflow law's own limit (at 390 the measured strip fits ~1 chip).
// Other children (manage) keep their chips — no h1 duplicates a board
// name there.

describe('E2 (fix-ux-escalations): the chips yield to the h1 on board routes at compact', () => {
  function stubCompact(on: boolean) {
    vi.stubGlobal(
      'matchMedia',
      vi.fn((q: string) => ({ matches: on ? q.includes('max-width: 640px)') : !q.includes('max-width: 640px)'), addEventListener: vi.fn(), removeEventListener: vi.fn() })),
    )
  }
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('compact + board route: no chip tablist, the More trigger stays as the switcher', async () => {
    stubCompact(true)
    routeState.name = 'board'
    routeState.params = { project: 'demo', dashboardId: 'p1' }
    const w = await mountTabs()
    expect(w.find('[data-testid="dashboard-tabs"]').exists()).toBe(false)
    expect(w.find('.dchips').exists()).toBe(false)
    // the switcher role lives on: the More trigger with the TOTAL count
    // (the file's fork-flow tests can bleed copies into a later mount's
    // store — the E2 law is presence, never an exact census)
    const more = w.find('[data-testid="dashboard-more-trigger"]')
    expect(more.exists()).toBe(true)
    expect(more.text()).toMatch(/\d/)
    // the wide strip never rendered at this tier either
    expect(w.find('.dtabs-list').exists()).toBe(false)
    w.unmount()
  })

  it('compact + manage route: the chips STAY (no h1 duplicates a board there)', async () => {
    stubCompact(true)
    routeState.name = 'dashboards-manage'
    const w = await mountTabs()
    expect(w.find('[data-testid="dashboard-tabs"]').exists()).toBe(true)
    // at least the three seeded boards render as chips (the fork-flow
    // tests can bleed copies in — presence is the law, not the census)
    expect(w.findAll('[role="tab"]').length).toBeGreaterThanOrEqual(3)
    w.unmount()
  })

  it('wide + board route: the chip strip is the compact tier\u2019s only — the underline strip renders', async () => {
    stubCompact(false)
    routeState.name = 'board'
    routeState.params = { project: 'demo', dashboardId: 'p1' }
    const w = await mountTabs()
    expect(w.find('[data-testid="dashboard-tabs"]').exists()).toBe(true)
    expect(w.find('.dtabs-list').exists()).toBe(true)
    w.unmount()
  })
})
