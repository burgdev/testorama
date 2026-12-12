/**
 * DashboardTabs (add-dashboard-refactoring §2.2, slice B): the a11y
 * contract and the interaction laws of the quick-access strip:
 *
 *   - role=tablist / role=tab / aria-selected on the active board only;
 *     the tablist owns TABS ONLY (fix-dashboards-tabs-a11y): the strip row
 *     carries no role, the scroller and the right cluster lie outside the
 *     tablist, the active tab's ⋯ is its sibling placed by flex order, and
 *     the compact More trigger's name holds its visible text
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
 *
 * THE MOUNT (openspec fix-web-red-set task 5; the quarantine rows 78 to
 * 81): the `dashboards` pref rides the prefs ENGINE (add-settings-redesign
 * R1), which writes the server plane only for a signed-in user whose
 * owner is resolved, and coalesces every PUT behind a 400ms timer
 * (stores/prefs.ts queueFlush). The mount signs in (a user, a maintainer
 * when asked) and starts the engine before the strip renders, and the
 * PUT-assertion tests WAIT for the fact (helpers/stableFact: the PUT on
 * the api mock) instead of reading an instant behind two flushes.
 */
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { waitForFact } from './helpers/stableFact'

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
  await signIn(!!opts?.maintainer)
  const w = mount(DashboardTabs, { props: { project: 'demo' }, attachTo: document.body })
  await flushPromises()
  return w
}

/** a signed-in user (a maintainer with the project's write scope when
 *  asked), the prefs engine started and its owner resolved: the account
 *  plane owns the dashboards pref, so a write reaches the server PUT */
async function signIn(maintainer: boolean) {
  const { useAuthStore } = await import('@/stores/auth')
  useAuthStore().$patch({
    status: 'user',
    profile: {
      user: { id: 'u1', login: maintainer ? 'maint' : 'viewer', display_name: maintainer ? 'Maint' : 'Viewer', is_admin: false },
      ...(maintainer ? { projects: [{ project: 'demo', roles: ['maintainer'], scopes: ['read:*', 'project-settings:write'], bypasses_standing_filters: false }] } : {}),
    } as never,
  })
  const { usePrefsStore } = await import('@/stores/prefs')
  const prefs = usePrefsStore()
  prefs.ensureStarted()
  await prefs.whenSettled()
  await flushPromises()
}

/** the prefs PUT on the api mock (the engine coalesces writes 400ms:
 *  stores/prefs.ts queueFlush), read through the stable-fact wait */
const prefsPut = () => apiMock.mock.calls.find(([p, o]) => p === '/api/v1/me/prefs' && (o as { method?: string })?.method === 'PUT')
async function awaitPrefsPut(what: string, body: unknown) {
  await waitForFact(what, () => expect(prefsPut()?.[1]).toEqual(expect.objectContaining({ body })))
}

describe('the tablist a11y contract (§2.2)', () => {
  it('renders role=tablist > role=tab with aria-selected ONLY on the active board', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    // fix-dashboards-tabs-a11y: the role lives on the tablist INSIDE the
    // strip row (the row itself carries none)
    const strip = w.find('[data-testid="dashboard-tabs"]')
    const tablist = w.find('[role="tablist"]')
    expect(tablist.exists()).toBe(true)
    expect(strip.element.contains(tablist.element)).toBe(true)
    expect(tablist.attributes('aria-label')).toBe('Project dashboards')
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
    tabs[1].element.dispatchEvent(evt)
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
  it('Alt+ArrowRight swaps the focused tab with its neighbor and PUTs the order', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const tabs = w.findAll('[role="tab"]')
    await tabs[0].trigger('keydown', { key: 'ArrowRight', altKey: true })
    await flushPromises()
    await awaitPrefsPut('the prefs PUT carrying the reordered tabs', { values: { dashboards: { demo: { tabs: ['p2', 'p1', 'me1'] } } } })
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

  it('Alt+Arrow on an OVERFLOWED (appended) tab moves the RIGHT board — the full-list index, never the visible one (review defect 4)', async () => {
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
      await signIn(false)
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
      await awaitPrefsPut('the prefs PUT moving the overflowed tab in the FULL order', { values: { dashboards: { demo: { tabs: ['p1', 'p2', 'me2', 'me1'] } } } })
      w.unmount()
    } finally {
      cw.mockRestore()
      ow.mockRestore()
      routeState.params = { project: 'demo', dashboardId: 'p1' }
    }
  })
})

describe('the More popover (§2.2)', () => {
  it('R2.1: the trigger reads the HIDDEN count, or none — nothing hidden at jsdom reads "More"; a faked one-slot strip reads "More 2"', async () => {
    const w = await mountTabs()
    expect(w.find('[data-testid="dashboard-more-trigger"]').text()).toBe('More')
    w.unmount()
    // fake the strip's layout: one 100px tab fits beside the reserved cluster
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(260)
    const ow = vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (this: HTMLElement) {
      if (this.getAttribute('role') === 'tab') return 100
      if (this.classList.contains('more-trigger')) return 40
      return 90
    })
    try {
      const w2 = await mountTabs()
      const hidden = (w2.vm as unknown as { moreHidden: number }).moreHidden
      expect(hidden).toBe(2) // three boards, one shown (the active leads the prefix)
      expect(w2.find('[data-testid="dashboard-more-trigger"]').text()).toBe(`More ${hidden}`)
      w2.unmount()
    } finally {
      cw.mockRestore()
      ow.mockRestore()
    }
  })

  it('the More trigger is reserved ONCE (fix round 2, the re-check\u2019s I2): it rides inside `.right`, whose width carries it — 345px strip (the active tab\u2019s \u22ef reserved, F-OP-4: 25 more than the bare 320), 100px tabs, a 90px right cluster fit TWO tabs (the double reserve fit one)', async () => {
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(345)
    const ow = vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (this: HTMLElement) {
      if (this.getAttribute('role') === 'tab') return 100
      if (this.classList.contains('more-trigger')) return 40
      return 90
    })
    try {
      const w = await mountTabs()
      expect((w.vm as unknown as { moreHidden: number }).moreHidden).toBe(1) // three boards, two shown
      w.unmount()
    } finally {
      cw.mockRestore()
      ow.mockRestore()
    }
  })

  it('the ACTIVE tab beyond the prefix is BUDGETED (fix round 3, the final review\u2019s F1): a 460px strip, 100px tabs, a 90px right cluster fit three of four — with the active board the fourth, the prefix yields to its appended tab and its \u22ef and the trigger reads "More 1" (the unbudgeted prefix showed all four and read "More" while the active tab hung past the scroller)', async () => {
    // the row's real width: the prefix (104 a tab, gap included) + the
    // appended tab (4 + 100) + its \u22ef (4 + 24 - 3 = MENU_W). Room 460 -
    // 90 - 8 = 362: three tabs fill 312 and the active pair needs 129 more
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(460)
    const ow = vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (this: HTMLElement) {
      if (this.getAttribute('role') === 'tab') return 100
      if (this.classList.contains('more-trigger')) return 40
      return 90
    })
    try {
      routeState.params = { project: 'demo', dashboardId: 'me2' }
      const { useDashboardsStore: useStore } = await import('@/stores/dashboards')
      const store = useStore()
      store.projects.demo = {
        ...store.projects.demo,
        list: [...BOARDS, board('me2', 'personal', 1, 'Load')],
      }
      store.prefsPlane = 'server'
      store.prefsLoaded = true
      await signIn(false)
      const w = mount(DashboardTabs, { props: { project: 'demo' }, attachTo: document.body })
      await flushPromises()
      await flushPromises()
      // the prefix is TWO (208 + the active pair 129 = 337 inside the 362 room), the active tab appended
      const tabs = w.findAll('[role="tab"]')
      expect(tabs.map((t) => t.text())).toEqual(['Health', 'Mobile', 'Load'])
      expect(tabs[2]!.attributes('aria-selected')).toBe('true')
      expect(tabs[2]!.attributes('data-testid')).toBe('tab-me2')
      // the \u22ef rides right after the appended tab, inside the scroller
      const menu = w.get('[data-testid="tab-menu-me2"]')
      expect(menu.element.parentElement?.classList.contains('dtabs-list')).toBe(true)
      // THE COUNT IS THE HIDDEN COUNT: one board behind More
      expect((w.vm as unknown as { moreHidden: number }).moreHidden).toBe(1)
      expect(w.find('[data-testid="dashboard-more-trigger"]').text()).toBe('More 1')
      w.unmount()
    } finally {
      cw.mockRestore()
      ow.mockRestore()
      routeState.params = { project: 'demo', dashboardId: 'p1' }
    }
  })

  it('F-OP-4: the active tab\u2019s \u22ef is budgeted when the active board is the prefix\u2019s LAST member — a 418px strip (320 of room after the 90px cluster and gaps), 100px tabs fit all three without the \u22ef (312) but not with it (337) and hang it past the scroller; with it reserved the prefix yields and More counts the hidden boards', async () => {
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(418)
    const ow = vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (this: HTMLElement) {
      if (this.getAttribute('role') === 'tab') return 100
      if (this.classList.contains('more-trigger')) return 40
      return 90
    })
    try {
      routeState.params = { project: 'demo', dashboardId: 'me1' }
      const w = await mountTabs()
      expect(w.findAll('[role="tab"]').find((t) => t.attributes('aria-selected') === 'true')?.attributes('data-testid')).toBe('tab-me1')
      expect((w.vm as unknown as { moreHidden: number }).moreHidden).toBeGreaterThan(0)
      w.unmount()
    } finally {
      cw.mockRestore()
      ow.mockRestore()
      routeState.params = { project: 'demo', dashboardId: 'p1' }
    }
  })

  it('R2.2: ONE entry per board — a pinned board files under Pinned alone; the scope sections list the UNPINNED', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const vm = w.vm as unknown as { moreSections: { key: string; rows: { id: string; pinned: boolean }[] }[] }
    // every seeded board pinned: Pinned alone; no scope section repeats them
    expect(vm.moreSections.map((s) => s.key)).toEqual(['pinned'])
    expect(vm.moreSections[0]!.rows.map((r) => r.id)).toEqual(['p1', 'me1', 'p2']) // position, then name
    w.unmount()
    // p2 unpinned: the Project section lists the UNPINNED board alone
    const w2 = await mountTabs({ projectDefault: 'p1', userPrefs: { demo: { tabs: ['p1', 'me1'] } } })
    const vm2 = w2.vm as unknown as { moreSections: { key: string; rows: { id: string; pinned: boolean }[] }[] }
    const project = vm2.moreSections.find((s) => s.key === 'project')!
    expect(project.rows.map((r) => r.id)).toEqual(['p2'])
    expect(project.rows.every((r) => !r.pinned)).toBe(true)
    w2.unmount()
  })

  it('a pin toggle on an UNPINNED board materializes the tabs WITH it', async () => {
    // user explicitly unpinned p2 earlier
    const w = await mountTabs({ userPrefs: { demo: { tabs: ['p1', 'me1'] } } })
    const vm = w.vm as unknown as { togglePin: (r: { id: string; pinned: boolean }) => Promise<void> }
    await vm.togglePin({ id: 'p2', pinned: false })
    await flushPromises()
    await awaitPrefsPut('the prefs PUT materializing the tabs WITH the unpinned board', { values: { dashboards: { demo: { tabs: ['p1', 'me1', 'p2'] } } } })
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

  it('Set as my default PUTs the dashboards user pref for this project', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const vm = w.vm as unknown as { openMenu: (r: TabRow, e: MouseEvent) => void; onMenuSelect: (key: string) => Promise<void> }
    vm.openMenu({ id: 'me1', name: 'Nightly', scope: 'personal', widgets: 1, pinned: true }, new MouseEvent('contextmenu'))
    await vm.onMenuSelect('mydefault')
    await flushPromises()
    await awaitPrefsPut('the prefs PUT setting my default board', { values: { dashboards: { demo: { default: 'me1' } } } })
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

// ── E2 (fix-ux-escalations), its strip half amended by improve-
// dashboards-2 R2.3: the board name reads ONCE at compact, and at a
// board route the active board's chip leads the row beside the More
// trigger; the rest are the hidden count. Other children (manage) keep
// their chips — no h1 duplicates a board name there.

describe('E2 (fix-ux-escalations), its strip half amended by improve-dashboards-2 R2.3: at compact on a board the ACTIVE chip leads, the rest are the hidden count', () => {
  function stubCompact(on: boolean) {
    vi.stubGlobal(
      'matchMedia',
      vi.fn((q: string) => ({ matches: on ? q.includes('max-width: 640px)') : !q.includes('max-width: 640px)'), addEventListener: vi.fn(), removeEventListener: vi.fn() })),
    )
  }
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('R2.3 (DSH-2, RULED yes): compact + board route — the ACTIVE chip leads (aria-selected, the roving stop, the home glyph kept), the More trigger beside it', async () => {
    stubCompact(true)
    routeState.name = 'board'
    routeState.params = { project: 'demo', dashboardId: 'p1' }
    const w = await mountTabs()
    const chips = w.findAll('[role="tab"]')
    expect(chips.length).toBeGreaterThanOrEqual(1)
    expect(chips[0].attributes('aria-selected')).toBe('true') // the active board's chip leads
    expect(chips[0].attributes('tabindex')).toBe('0') // the roving stop
    expect(chips[0].find('.mark').exists()).toBe(true) // the default board's home glyph kept
    // the More trigger stays (the sheet is the tools' door); its count
    // is the HIDDEN count — jsdom's no-layout fallback hides none
    const more = w.find('[data-testid="dashboard-more-trigger"]')
    expect(more.exists()).toBe(true)
    expect((w.vm as unknown as { moreHidden: number }).moreHidden).toBe(0)
    // the wide strip never rendered at this tier either
    expect(w.find('.dtabs-list').exists()).toBe(false)
    w.unmount()
  })

  it('R2.3 (the review\'s F6, the pin): three chips fit at 390 with the pill present — the row\'s room beside More is reserved ONCE', async () => {
    stubCompact(true)
    routeState.name = 'board'
    routeState.params = { project: 'demo', dashboardId: 'p1' }
    routeState.query = { zen: '1' }
    // the pill IS present (zen mounts it) and the viewport is 390: the
    // reserve sits bottom right there, so the row keeps its full room.
    // The row leaves 274px beside the 84px trigger; chips are 75px:
    // THREE fit (the double reservation rendered two).
    Object.defineProperty(window, 'innerWidth', { configurable: true, writable: true, value: 390 })
    const pill = document.createElement('div')
    pill.className = 'tor-zen-pill'
    pill.getBoundingClientRect = () => ({ left: 306, width: 84, right: 390, top: 806, bottom: 838, height: 32, x: 306, y: 806, toJSON: () => ({}) }) as DOMRect
    document.body.appendChild(pill)
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(274)
    const ow = vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (this: HTMLElement) {
      if (this.getAttribute('role') === 'tab') return 75
      if (this.classList.contains('more-trigger')) return 84
      return 0
    })
    try {
      const w = await mountTabs()
      // the defect's fixture: seven boards (three fit, four hide — the
      // trigger renders in zen while tabs hide)
      const { useDashboardsStore: useStore } = await import('@/stores/dashboards')
      const store = useStore()
      store.projects.demo = {
        ...store.projects.demo,
        list: [...(store.projects.demo?.list ?? []), board('b4', 'project', 4, 'Board Four'), board('b5', 'project', 5, 'Board Five'), board('b6', 'project', 6, 'Board Six'), board('b7', 'project', 7, 'Board Seven')],
      }
      await flushPromises()
      // the compact row carries the pill's spacer (zen, present) …
      expect(w.find('.dchips-row .pill-reserve').exists()).toBe(true)
      // … and STILL three chips render beside More (reserved once). The
      // hidden count reads the MOUNT (this file's census law: the
      // fork-flow tests bleed copies into the module BOARDS, so no
      // literal total) — three shown, the rest behind More.
      const vm = w.vm as unknown as { allRows: unknown[]; moreHidden: number }
      expect(w.findAll('[role="tab"]').length).toBe(3)
      expect(vm.moreHidden).toBe(vm.allRows.length - 3)
      expect(vm.moreHidden).toBeGreaterThan(0)
      expect(w.find('[data-testid="dashboard-more-trigger"]').exists()).toBe(true)
      w.unmount()
    } finally {
      cw.mockRestore()
      ow.mockRestore()
      pill.remove()
      Object.defineProperty(window, 'innerWidth', { configurable: true, writable: true, value: 1024 })
      routeState.query = {}
    }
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

// ── fix-dashboards-tabs-a11y: the tablist owns tabs only (design 3) ──────
// The pins read the accessibility tree the way axe does: a role is the
// explicit `role` attribute, else the element's implicit role (a bare `ul`
// is a list, never skipped); `presentation`/`none` and role-less elements
// (div, span) are transparent on the walk up. The census is never a literal:
// the fork-flow tests above bleed copies into BOARDS, so every count reads
// the mount itself.

/** the implicit roles a tab strip can hold (axe's lookup, the subset) */
const IMPLICIT_ROLE: Record<string, string> = {
  ul: 'list',
  ol: 'list',
  li: 'listitem',
  nav: 'navigation',
  button: 'button',
  main: 'main',
}

/** the role an element itself carries, read as the tree reads it */
function ownRole(el: Element): string | null {
  const explicit = el.getAttribute('role')
  if (explicit) return explicit === 'none' ? 'presentation' : explicit
  if (el.tagName === 'A' && el.hasAttribute('href')) return 'link'
  return IMPLICIT_ROLE[el.tagName.toLowerCase()] ?? null
}

/** the nearest role ancestor: walking up from an element past
 *  presentational and role-less elements; null when none is met */
function nearestRole(el: Element): string | null {
  for (let n = el.parentElement; n; n = n.parentElement) {
    const role = ownRole(n)
    if (!role || role === 'presentation') continue
    return role
  }
  return null
}

const orderOf = (el: Element) => (el as HTMLElement).style.order

describe('the tablist owns tabs only (fix-dashboards-tabs-a11y R1)', () => {
  it('P1: the strip row carries no role; the tablist inside it holds tabs alone through presentational wrappers, no button, and the scroller and the right cluster lie outside it', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const strip = w.find('[data-testid="dashboard-tabs"]')
    expect(strip.exists()).toBe(true)
    expect(strip.attributes('role')).toBeUndefined()
    expect(strip.attributes('aria-label')).toBeUndefined()
    const tablists = w.findAll('[role="tablist"]')
    expect(tablists).toHaveLength(1)
    const tablist = tablists[0]!
    // inside the strip row, and not the row
    expect(strip.element.contains(tablist.element)).toBe(true)
    expect(tablist.element).not.toBe(strip.element)
    // the APG's anchor-tabs shape: a list element carrying the strip's name
    expect(tablist.element.tagName).toBe('UL')
    expect(tablist.attributes('aria-label')).toBe('Project dashboards')
    // every entry under it: a presentational wrapper holding exactly one tab
    const tabs = w.findAll('[role="tab"]')
    expect(tabs.length).toBeGreaterThanOrEqual(3)
    const slots = Array.from(tablist.element.children)
    expect(slots).toHaveLength(tabs.length)
    for (const slot of slots) {
      expect(slot.getAttribute('role')).toBe('presentation')
      const kids = Array.from(slot.children)
      expect(kids).toHaveLength(1)
      expect(kids[0]!.getAttribute('role')).toBe('tab')
    }
    expect(tablist.findAll('[role="tab"]')).toHaveLength(tabs.length)
    // no button under the tablist: the ⋯ is its sibling, the right cluster the scroller's
    expect(tablist.find('button').exists()).toBe(false)
    for (const sel of [
      '.dtabs-list',
      '.right',
      '[data-testid="dashboard-more-trigger"]',
      '[data-testid="board-refresh"]',
      '[data-testid="board-fullscreen"]',
      '[data-testid="dashboard-edit"]',
    ]) {
      const el = w.find(sel)
      expect(el.exists(), sel).toBe(true)
      expect(tablist.element.contains(el.element), `${sel} lies outside the tablist`).toBe(false)
      expect(strip.element.contains(el.element), `${sel} lies inside the strip row`).toBe(true)
    }
    // the scroller is the tablist's parent: a div (no list, no role)
    const scroller = w.find('.dtabs-list')
    expect(scroller.element.tagName).toBe('DIV')
    expect(scroller.attributes('role')).toBeUndefined()
    expect(tablist.element.parentElement).toBe(scroller.element)
    w.unmount()
  })

  it('P2: every tab\u2019s nearest role ancestor is the tablist (the walk reads implicit roles: a bare ul is a list, never skipped)', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const tabs = w.findAll('[role="tab"]')
    expect(tabs.length).toBeGreaterThanOrEqual(3)
    for (const t of tabs) expect(nearestRole(t.element), `the tab "${t.text()}"`).toBe('tablist')
    // the walk's own control: strip the tablist's role and the walk meets the list
    const tablist = w.find('[role="tablist"]')
    tablist.element.removeAttribute('role')
    expect(nearestRole(tabs[0]!.element)).toBe('list')
    w.unmount()
  })

  it('P3: no bare list in the strip: every ul/ol under the strip row carries an explicit role', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const lists = w.findAll('[data-testid="dashboard-tabs"] ul, [data-testid="dashboard-tabs"] ol')
    expect(lists.length).toBeGreaterThanOrEqual(1)
    for (const l of lists) expect(l.attributes('role'), l.element.outerHTML.slice(0, 80)).toBeTruthy()
    w.unmount()
  })
})

describe('the ⋯ stays on the active tab, outside the tablist (fix-dashboards-tabs-a11y R2)', () => {
  it('P4: exactly one ⋯ renders, the active tab\u2019s, the tablist\u2019s next sibling inside the scroller, its order 2·i(active)+1 over the VISIBLE index (the active tab first: order 1)', async () => {
    const w = await mountTabs({ projectDefault: 'p1' })
    const menus = w.findAll('[data-testid^="tab-menu-"]')
    expect(menus).toHaveLength(1)
    expect(menus[0]!.attributes('data-testid')).toBe('tab-menu-p1')
    const tablist = w.find('[role="tablist"]')
    const menu = w.find('[data-testid="tab-menu-p1"]')
    expect(tablist.element.contains(menu.element)).toBe(false)
    expect(tablist.element.nextElementSibling).toBe(menu.element)
    expect(menu.element.parentElement).toBe(w.find('.dtabs-list').element)
    // the active tab's VISIBLE index is 0 (the default leads) → 2·0+1
    const tabs = w.findAll('[role="tab"]')
    expect(tabs[0]!.attributes('data-testid')).toBe('tab-p1')
    expect(orderOf(menu.element)).toBe('1')
    w.unmount()
  })

  it('P4: the active tab NOT first: the ⋯\u2019s order follows its visible index (the second tab: order 3)', async () => {
    routeState.params = { project: 'demo', dashboardId: 'p2' }
    const w = await mountTabs({ projectDefault: 'p1' })
    expect(w.findAll('[data-testid^="tab-menu-"]')).toHaveLength(1)
    const menu = w.find('[data-testid="tab-menu-p2"]')
    expect(menu.exists()).toBe(true)
    const tabs = w.findAll('[role="tab"]')
    expect(tabs.map((t) => t.attributes('data-testid'))).toContain('tab-p2')
    expect(tabs[1]!.attributes('data-testid')).toBe('tab-p2')
    expect(orderOf(menu.element)).toBe('3')
    expect(w.find('[role="tablist"]').element.contains(menu.element)).toBe(false)
    w.unmount()
    routeState.params = { project: 'demo', dashboardId: 'p1' }
  })

  it('P4: the APPENDED active tab (the overflow pin\u2019s world): the order reads the visible index, never the full-list one', async () => {
    // fake layout: one tab fits the strip (100px tabs, 122px available) so
    // me2 overflows; the ACTIVE board is re-appended after the prefix
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(260)
    const ow = vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (this: HTMLElement) {
      if (this.getAttribute('role') === 'tab') return 100
      if (this.classList.contains('more-trigger')) return 40
      return 90
    })
    try {
      routeState.params = { project: 'demo', dashboardId: 'me2' }
      const store = useDashboardsStore()
      store.projects.demo = {
        ...store.projects.demo,
        list: [...BOARDS, board('me2', 'personal', 1, 'Load')],
      }
      store.prefsPlane = 'server'
      store.prefsLoaded = true
      await signIn(false)
      const w = mount(DashboardTabs, { props: { project: 'demo' }, attachTo: document.body })
      await flushPromises()
      await flushPromises()
      // strip: p1 (visible prefix) + the appended ACTIVE me2
      const tabs = w.findAll('[role="tab"]')
      expect(tabs.map((t) => t.text())).toEqual(['Health', 'Load'])
      expect(w.findAll('[data-testid^="tab-menu-"]')).toHaveLength(1)
      const menu = w.find('[data-testid="tab-menu-me2"]')
      expect(menu.exists()).toBe(true)
      // the visible index of me2 is 1 → 2·1+1 = 3 (its FULL index is 3: an
      // order read from the full list would say 7)
      expect(orderOf(menu.element)).toBe('3')
      // after the tablist in DOM, the scroller's child
      expect(w.find('[role="tablist"]').element.nextElementSibling).toBe(menu.element)
      w.unmount()
    } finally {
      cw.mockRestore()
      ow.mockRestore()
      routeState.params = { project: 'demo', dashboardId: 'p1' }
    }
  })
})

describe('the compact More trigger\u2019s name holds its visible text (fix-dashboards-tabs-a11y R3)', () => {
  function stubCompactTier(on: boolean) {
    vi.stubGlobal(
      'matchMedia',
      vi.fn((q: string) => ({ matches: on ? q.includes('max-width: 640px)') : !q.includes('max-width: 640px)'), addEventListener: vi.fn(), removeEventListener: vi.fn() })),
    )
  }
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('P5 (R2.1): at compact the trigger\u2019s accessible name opens with its visible text \u2014 the HIDDEN count, none when none', async () => {
    stubCompactTier(true)
    routeState.name = 'board'
    // fake the chip row's layout: two 100px chips fit beside a 40px More
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(260)
    const ow = vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (this: HTMLElement) {
      if (this.getAttribute('role') === 'tab') return 100
      if (this.classList.contains('more-trigger')) return 40
      return 0
    })
    try {
      const w = await mountTabs()
      const more = w.find('[data-testid="dashboard-more-trigger"]')
      expect(more.exists()).toBe(true)
      const hidden = (w.vm as unknown as { moreHidden: number }).moreHidden
      expect(hidden).toBeGreaterThanOrEqual(1) // three boards, two chips in the row
      // the visible text IS "More N" (N the hidden chips)
      expect(more.text()).toMatch(new RegExp(`More\\s*${hidden}\\b`))
      // the accessible name of a labelled button IS its aria-label: it
      // opens with the visible "More N" (axe label-content-name-mismatch)
      expect(more.attributes('aria-label')).toBe(`More ${hidden}: open the dashboard tools (boards, auto-refresh, fullscreen)`)
      expect(more.attributes('aria-label')?.toLowerCase()).toContain(`more ${hidden}`)
      await more.trigger('click')
      expect(more.attributes('aria-expanded')).toBe('true')
      expect(more.attributes('aria-label')).toBe(`More ${hidden}: close the dashboard tools`)
      expect(more.attributes('aria-label')?.toLowerCase()).toContain(`more ${hidden}`)
      w.unmount()
    } finally {
      cw.mockRestore()
      ow.mockRestore()
    }
  })

  it('P5 (R2.1): the manage route renders every chip (off a board nothing hides): the name reads "More" with no count', async () => {
    stubCompactTier(true)
    routeState.name = 'dashboards-manage'
    const w = await mountTabs()
    const more = w.find('[data-testid="dashboard-more-trigger"]')
    expect((w.vm as unknown as { moreHidden: number }).moreHidden).toBe(0)
    expect(more.attributes('aria-label')).toBe('More: open the dashboard tools (boards, auto-refresh, fullscreen)')
    w.unmount()
  })
})

// ── fix-a11y-floors-and-popovers, design 2 + design 8: the More popover
// rides TorPopover (law L38), so the popover keyboard contract reaches it:
// P8. Before the move the popover was a raw Naive one outside the layer
// stack — Escape did nothing, Tab skipped its content and a widget's ⋯
// left two popovers open (the review's F2 and F8). Real focus moves: the
// elements are attached to the document.
// ──────────────────────────────────────────────────────────────────────
describe('the More popover answers the keyboard (fix-a11y-floors-and-popovers, P8: the engine\'s contract through the migrated site)', () => {
  const settle = (ms = 30) => new Promise((r) => setTimeout(r, ms))
  const $ = (sel: string) => document.querySelector<HTMLElement>(sel)!
  function key(target: HTMLElement, k: string, shift = false): KeyboardEvent {
    const e = new KeyboardEvent('keydown', { key: k, shiftKey: shift, bubbles: true, cancelable: true })
    target.dispatchEvent(e)
    return e
  }
  /** open by KEYBOARD: the trigger focused, its click — what Enter and
   *  Space dispatch on a native button (jsdom fires no click for them) */
  async function openByKeyboard(w: Awaited<ReturnType<typeof mountTabs>>) {
    const trig = $('[data-testid="dashboard-more-trigger"]')
    trig.focus()
    expect(trig.getAttribute('aria-haspopup')).toBe('dialog')
    trig.click()
    await settle()
    const panel = document.getElementById(trig.getAttribute('aria-controls')!)!
    expect(panel, 'the panel the trigger controls').not.toBeNull()
    const hidden = (w.vm as unknown as { moreHidden: number }).moreHidden
    const expected = hidden > 0 ? `More ${hidden}` : 'More'
    expect(w.find('[data-testid="dashboard-more-trigger"]').text()).toContain(expected) // the visible "More N" is the hidden count (R2.1)
    return { trig, panel }
  }

  it('P8: opened by Enter it takes focus; Escape closes it and focus returns to the trigger', async () => {
    const w = await mountTabs()
    const { trig, panel } = await openByKeyboard(w)
    expect(panel.getAttribute('role')).toBe('dialog')
    expect(panel.getAttribute('aria-label')).toBe('More dashboards')
    expect(panel.closest('[data-tor-layer]'), 'on the LAYER STACK (the one Escape owner reaches it)').not.toBeNull()
    expect(document.activeElement).toBe(panel) // K2: focus moved in
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    await settle(170)
    expect(document.querySelector('[data-testid="dashboard-more"]'), 'closed').toBeNull()
    expect(document.activeElement, 'focus returned to the trigger').toBe(trig)
    expect(trig.getAttribute('aria-expanded')).toBe('false')
    w.unmount()
  })

  it('P8: Tab from the trigger enters the panel; Tab from the panel\'s last control (Manage dashboards) closes it and lands on the NEXT CONTROL AFTER THE TRIGGER (Edit), never past the app', async () => {
    const w = await mountTabs()
    const { trig, panel } = await openByKeyboard(w)
    trig.focus() // a refocused trigger
    expect(key(trig, 'Tab').defaultPrevented).toBe(true)
    expect(document.activeElement).toBe($('[data-testid="more-search"]')) // the panel's first control
    const manage = $('[data-testid="more-manage"]')
    expect(panel.contains(manage)).toBe(true)
    manage.focus()
    expect(key(manage, 'Tab').defaultPrevented, 'the panel owns this Tab').toBe(true)
    const edit = $('[data-testid="dashboard-edit"]')
    expect(edit, 'the control after the trigger in the right cluster').not.toBeNull()
    expect(document.activeElement).toBe(edit)
    await settle(170)
    expect(document.querySelector('[data-testid="dashboard-more"]')).toBeNull()
    expect(trig.getAttribute('aria-expanded')).toBe('false')
    w.unmount()
  })

  it('P8: Shift+Tab from the panel\'s first control returns to the trigger', async () => {
    const w = await mountTabs()
    const { trig } = await openByKeyboard(w)
    const search = $('[data-testid="more-search"]')
    search.focus()
    expect(key(search, 'Tab', true).defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(trig)
    await settle(170)
    expect(document.querySelector('[data-testid="dashboard-more"]')).toBeNull()
    w.unmount()
  })

  it('P8: a widget\'s ⋯ trigger taking focus closes it (one popover at a time), focus staying on that menu\'s trigger; a pin toggle INSIDE keeps it open', async () => {
    const w = await mountTabs()
    const { trig } = await openByKeyboard(w)
    const pin = $('[data-testid="more-pin-p2"]')
    pin.focus()
    await settle()
    expect(document.querySelector('[data-testid="dashboard-more"]'), 'inside: still open').not.toBeNull()
    // the board's widget ⋯ trigger: a control outside the strip, focused by the keyboard
    const widgetMenu = document.createElement('button')
    widgetMenu.type = 'button'
    widgetMenu.dataset.testid = 'widget-menu'
    document.body.append(widgetMenu)
    widgetMenu.focus()
    await settle(170)
    expect(document.querySelector('[data-testid="dashboard-more"]'), 'closed: one popover at a time').toBeNull()
    expect(document.activeElement, 'focus stays where it went').toBe(widgetMenu)
    expect(trig.getAttribute('aria-expanded')).toBe('false')
    widgetMenu.remove()
    w.unmount()
  })
})

describe('F-OP-3 (the opus UI review), the watch\u2019s OWN half: a direct load scrolls the active tab into view once the tabs RENDER', () => {
  // The unit suite runs where no ResizeObserver exists (jsdom), so the
  // scroll has ONE trigger here: the watch's rendered-tab-count source
  // (3d7ea06c). The journey pins the behaviour in a browser, where the
  // scroller's ResizeObserver (c105a2cc) covers that count — the count
  // dropped alone stays green there — so this pin keeps the count's own
  // path honest: the no-observer environment, a direct load's order.
  const geometry = { list: { left: 100, width: 300 }, tab: { left: 600, width: 120 } }
  let scrollTo: unknown[]
  let ownGBR: typeof HTMLElement.prototype.getBoundingClientRect
  beforeEach(() => {
    vi.stubGlobal(
      'matchMedia',
      vi.fn((q: string) => ({ matches: q.includes('max-width: 1023px)') && !q.includes('max-width: 640px)'), addEventListener: vi.fn(), removeEventListener: vi.fn() })),
    )
    scrollTo = []
    ;(Element.prototype as { scrollTo?: unknown }).scrollTo = function (this: Element, o: unknown) {
      scrollTo.push(o)
    }
    ownGBR = HTMLElement.prototype.getBoundingClientRect
    HTMLElement.prototype.getBoundingClientRect = function (this: HTMLElement) {
      const g = this.classList.contains('dtabs-list') ? geometry.list : this.getAttribute('aria-selected') === 'true' ? geometry.tab : { left: 0, width: 0 }
      return { left: g.left, width: g.width, right: g.left + g.width, top: 0, bottom: 0, height: 0, x: g.left, y: 0, toJSON: () => ({}) } as DOMRect
    }
  })
  afterEach(() => {
    vi.unstubAllGlobals()
    delete (Element.prototype as { scrollTo?: unknown }).scrollTo
    HTMLElement.prototype.getBoundingClientRect = ownGBR
  })

  it('narrow, the board already set, the list arriving AFTER the mount: the tier\u2019s own entry saw no tabs and scrolled nothing; the rendered count then scrolls the active tab (past the scroller\u2019s edge) to its offset minus 8', async () => {
    routeState.params = { project: 'demo', dashboardId: 'me1' }
    const store = useDashboardsStore()
    // the direct load's first frame: the project's boards still loading, no tab to scroll
    store.projects.demo = { list: [], templates: [], projectDefault: '', projectTabs: null, loading: true, loaded: false, error: '' }
    store.userPrefs = {}
    store.prefsPlane = 'server'
    store.prefsLoaded = true
    await signIn(false)
    const w = mount(DashboardTabs, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    expect(w.find('.dtabs-list').exists(), 'the narrow strip is mounted').toBe(true)
    expect(w.findAll('[role="tab"]')).toHaveLength(0)
    expect(scrollTo, 'the tier\u2019s entry (narrow settles in onMounted) found no tab').toEqual([])
    // the boards arrive (the pin's OWN list: another test grows the shared BOARDS)
    store.projects.demo.list = [board('p1', 'project', 0, 'Health'), board('p2', 'project', 1, 'Mobile'), board('me1', 'personal', 0, 'Nightly')]
    store.projects.demo.loading = false
    store.projects.demo.loaded = true
    await flushPromises()
    expect(w.findAll('[role="tab"]')).toHaveLength(3)
    expect(w.find('[role="tab"][aria-selected="true"]').text()).toContain('Nightly')
    expect(scrollTo).toEqual([{ left: geometry.tab.left - geometry.list.left - 8 }])
    w.unmount()
  })
})

// ── fix-l21-muted-words-on-class-fills: the muted-on-fill law (design-system's
// L21) at a site its landed scanner cannot see (the row's fill arrives through a
// :class binding, beyond its template arm). THE SOURCE LAW, the contrast gate's
// `ruleDecl` reading of the file's own style: the step-up names the secondary
// token, the plain rule keeps the muted one ───────────────────────────────────

/** the file's style text: every <style> block, comments blanked (a token
 *  quoted in a comment is never read as a declaration) */
function styleText(rel: string): string {
  return [...readFileSync(join(import.meta.dirname, '..', rel), 'utf8').matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)]
    .map((m) => m[1]!.replace(/\/\*[\s\S]*?\*\//g, ''))
    .join('\n')
}

/** the LAST `color` of the rule `selector { … }`: the selector stands alone
 *  or on its own line of a comma group (the first and the last line too); a
 *  later rule of the same selector wins, as in the cascade; null when no rule
 *  of that selector declares the property */
function ruleColor(style: string, selector: string): string | null {
  const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const ruleRe = new RegExp(`(^|[{};\\n])[ \\t]*${esc(selector)}\\s*(,[^{]*)?\\{([^}]*)\\}`, 'g')
  let value: string | null = null
  for (const rule of style.matchAll(ruleRe)) {
    for (const d of rule[3]!.matchAll(/(?:^|[;\n])\s*color\s*:\s*([^;\n]+)/g)) value = d[1]!.trim()
  }
  return value
}

describe('the More browser steps the widget count on the active board\'s row (fix-l21-muted-words-on-class-fills, the muted-on-fill law L21)', () => {
  const FILE = 'src/components/dashboards/DashboardTabs.vue'
  it('the step-up rule names --color-text-secondary on the hovered row and on the active board\'s row (one rule for the popover and the sheet); the plain .more-count keeps --color-text-muted', () => {
    const css = styleText(FILE)
    expect(ruleColor(css, '.more-row.active .more-count'), 'the active board\'s row (at rest)').toBe('var(--color-text-secondary)')
    expect(ruleColor(css, '.more-open:hover .more-count'), 'the hovered row').toBe('var(--color-text-secondary)')
    expect(ruleColor(css, '.more-count'), 'a plain row keeps the muted token').toBe('var(--color-text-muted)')
  })
  it('the step-up is ONE rule: the hover part leads on its own line, the at-rest part closes the group', () => {
    const raw = readFileSync(join(import.meta.dirname, '..', FILE), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')
    expect(raw).toMatch(/^\.more-open:hover \.more-count,\n\.more-row\.active \.more-count \{/m)
  })
})

describe('Item 3 (fix-product-follow-ups-batch-3): P3 DashboardTabs search inputs & P5 tree search law', () => {
  const FILE = 'src/components/dashboards/DashboardTabs.vue'

  function stubCompactMode(on: boolean) {
    vi.stubGlobal(
      'matchMedia',
      vi.fn((q: string) => ({
        matches: on ? q.includes('max-width: 640px)') : !q.includes('max-width: 640px)'),
        addEventListener: vi.fn(),
        removeEventListener: vi.fn(),
      })),
    )
  }

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('P3: wide popover and compact sheet more-search use type="text"; clear verb is absent when empty, clears & refocuses input when filled; source pins .tor-hit, coarse 44px width, and hover media', async () => {
    // Wide popover leg
    {
      stubCompactMode(false)
      const w = await mountTabs()
      const trig = document.querySelector<HTMLElement>('[data-testid="dashboard-more-trigger"]')!
      trig.click()
      await flushPromises()
      const input = document.querySelector<HTMLInputElement>('[data-testid="more-search"]')!
      expect(input, 'wide more-search mounted').not.toBeNull()
      expect(input.type, 'wide more-search must be type="text"').toBe('text')
      expect(document.querySelector('[data-testid="more-search-clear"]'), 'clear verb absent when empty').toBeNull()

      input.value = 'Health'
      input.dispatchEvent(new Event('input', { bubbles: true }))
      await flushPromises()
      const clearBtn = document.querySelector<HTMLButtonElement>('[data-testid="more-search-clear"]')
      expect(clearBtn, 'clear verb visible when non-empty').not.toBeNull()
      expect(clearBtn!.getAttribute('type')).toBe('button')
      expect(clearBtn!.getAttribute('aria-label')).toBe('Clear dashboard search')
      expect(clearBtn!.classList.contains('tor-hit')).toBe(true)

      clearBtn!.click()
      await flushPromises()
      expect(input.value, 'clear verb empties moreQuery').toBe('')
      expect(document.activeElement, 'clear verb returns focus to input').toBe(input)
      expect(document.querySelector('[data-testid="more-search-clear"]'), 'clear verb hides once empty').toBeNull()
      w.unmount()
    }

    // Compact 390 sheet leg
    {
      stubCompactMode(true)
      const w = await mountTabs()
      const trig = document.querySelector<HTMLElement>('[data-testid="dashboard-more-trigger"]')!
      trig.click()
      await flushPromises()
      const input = document.querySelector<HTMLInputElement>('[data-testid="more-search"]')!
      expect(input, 'compact sheet more-search mounted').not.toBeNull()
      expect(input.type, 'compact sheet more-search must be type="text"').toBe('text')
      expect(document.querySelector('[data-testid="more-search-clear"]'), 'sheet clear verb absent when empty').toBeNull()

      input.value = 'Mobile'
      input.dispatchEvent(new Event('input', { bubbles: true }))
      await flushPromises()
      const clearBtn = document.querySelector<HTMLButtonElement>('[data-testid="more-search-clear"]')
      expect(clearBtn, 'sheet clear verb visible when non-empty').not.toBeNull()
      clearBtn!.click()
      await flushPromises()
      expect(input.value, 'sheet clear verb empties moreQuery').toBe('')
      expect(document.activeElement, 'sheet clear verb returns focus to input').toBe(input)
      w.unmount()
    }

    // Source CSS pins: .tor-hit on both clear verbs, @media (pointer: coarse) min-width: 44px, @media (hover: hover) on :hover
    const raw = readFileSync(join(import.meta.dirname, '..', FILE), 'utf8')
      .replace(/<!--[\s\S]*?-->/g, '')
    const css = styleText(FILE)
    expect((raw.match(/data-testid="more-search-clear"/g) ?? []).length, 'clear verb on both wide popover and compact sheet').toBe(2)
    expect((raw.match(/class="more-search-x tor-hit"/g) ?? []).length, 'both clear verbs wear .tor-hit').toBe(2)
    expect(css, 'coarse floor sets min-width: 44px on .more-search-x').toMatch(
      /@media\s*\(pointer:\s*coarse\)\s*\{[\s\S]*?\.more-search-x\s*\{[^}]*min-width:\s*44px/,
    )
    expect(css, '.more-search-x:hover sits inside @media (hover: hover)').toMatch(
      /@media\s*\(hover:\s*hover\)\s*\{[\s\S]*?\.more-search-x:hover\s*\{/,
    )
    // No bare .more-search-x:hover outside @media (hover: hover)
    const strippedHoverBlocks = css.replace(/@media\s*\(hover:\s*hover\)\s*\{[\s\S]*?\n\}/g, '')
    expect(strippedHoverBlocks, 'no bare .more-search-x:hover outside @media (hover: hover)').not.toMatch(/\.more-search-x:hover/)
  })

  it('P5: zero <input ... type="search"> elements across web/src/**/*.vue outside comments', () => {
    const srcRoot = join(import.meta.dirname, '..', 'src')
    const offenders: string[] = []
    const walk = (dir: string) => {
      for (const entry of readdirSync(dir)) {
        const p = join(dir, entry)
        if (statSync(p).isDirectory()) walk(p)
        else if (p.endsWith('.vue')) {
          const text = readFileSync(p, 'utf8')
            .replace(/<!--[\s\S]*?-->/g, '')
            .replace(/\/\*[\s\S]*?\*\//g, '')
          for (const m of text.matchAll(/<input\b[^>]*\btype\s*=\s*["']search["'][^>]*>/gi)) {
            offenders.push(`${p.slice(srcRoot.length + 1)}: ${m[0].replace(/\s+/g, ' ').slice(0, 80)}`)
          }
        }
      }
    }
    walk(srcRoot)
    expect(offenders, 'no Vue template under web/src/ may render <input type="search">').toEqual([])
  })
})
