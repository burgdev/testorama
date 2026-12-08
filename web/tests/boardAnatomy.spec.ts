/**
 * The Board on the page anatomy (openspec add-ui-page-anatomy, task
 * 3.C; DESIGN.md "Page anatomy", Board; the dashboards delta's
 * scenarios "The filter bar sits under the header", "One menu, in the
 * strip" and "The count sits in the header").
 *
 * The order: the tab strip (the shell's, above everything) →
 * TorPageHeader (the board's name, the scope as the meta, "n widgets"
 * as the count and "updated …" as the meta; NO actions slot: the one
 * Edit is the strip's, and no menu of its own) → the filter bar
 * (DashboardFilterBar, its one TorFilter inside its own TorFilterBar:
 * ONE row, the chips row with Group by at its right end; the board
 * fills no quick slot, the opus UI review of record's item 1) → the
 * grid. The footer's "n widgets · updated" line is gone: it renders
 * once, in the header.
 *
 * The mount is the shell's shape: a bare <router-view> harness over the
 * real routes with a settled PRINCIPAL auth (the dashboards store's
 * load() awaits the prefs engine, which parks every waiter while the
 * auth store sits at its cold-boot 'loading': the mounts of this zone's
 * older specs never settled it, the cause of quarantine rows 62 to 91).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type DOMWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'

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
])
import { useAuthStore } from '@/stores/auth'
import { usePrefsStore } from '@/stores/prefs'
import { waitForFact } from './helpers/stableFact'
import type { Dashboard, Widget } from '@/api/types'

const W2: Widget[] = [
  { id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 4, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } },
  { id: 'w5', type: 'verdict-trend', title: 'Trend', gridPos: { x: 4, y: 0, w: 8, h: 5 }, query: { source: 'runs', window: { limit: 30 } } },
]
function board(id: string, scope: 'project' | 'personal', widgets: Widget[], name = id): Dashboard {
  return { id, name, scope, position: 0, doc: { version: 2, name, widgets, filters: { pinned: 'branch==main', vars: [{ key: 'label.platform', label: 'Platform' }] } }, createdAt: 1, updatedAt: Date.now() - 60_000 }
}

function world(opts: { boards?: Dashboard[] } = {}) {
  const impl = (p: string, o?: { method?: string; body?: unknown }) => {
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
  }
  apiMock.mockImplementation(impl)
  return impl
}

beforeEach(() => {
  apiMock.mockReset()
  localStorage.clear()
  sessionStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

/** `profile`: the principal to settle (a key without maintain reach by
 *  default; an admin or a maintainer where a verb needs maintain).
 *  `userPrefs`: the user's `dashboards` pref (the tabs the user pinned),
 *  written through the prefs store BEFORE the mount so the store's own
 *  load() reads it the way it does on a page open */
async function boot(
  at: string,
  profile: unknown = { kind: 'key', id: 'k1', name: 'key', scopes: [], projects: [] },
  userPrefs?: unknown,
) {
  const pinia = createPinia()
  setActivePinia(pinia)
  // a settled principal without maintain reach: the prefs engine resolves
  // at once (the local plane), and the store's load() settles
  useAuthStore().$patch({ status: 'principal', profile: profile as never })
  if (userPrefs !== undefined) {
    const prefs = usePrefsStore()
    prefs.ensureStarted()
    prefs.set('dashboards', userPrefs)
  }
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

/** the header's count line as its facts (TorMetaLine paints the "·" as
 *  its own span: the items are read one by one) */
function items(count: DOMWrapper<Element>): string[] {
  return count.findAll('.tor-meta-item').map((i) => i.text())
}

/** the header, the bar and the grid as the page's three content rows */
function rows(w: ReturnType<typeof mount>) {
  return {
    header: w.find('[data-testid="board-header"]'),
    bar: w.find('[data-testid="board-filter-bar"]'),
    grid: w.find('[data-testid="dashboard-grid"]'),
  }
}

describe('the Board anatomy: the header is the first content row under the strip', () => {
  it('the header precedes the filter bar, which precedes the widget grid (DOM order; reverses add-dashboard-refactoring §4.1)', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { w } = await boot('/projects/demo/dashboards/p1')
    const { header, bar, grid } = rows(w)
    expect(header.exists()).toBe(true)
    expect(bar.exists()).toBe(true)
    expect(grid.exists()).toBe(true)
    expect(header.element.compareDocumentPosition(bar.element)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    expect(bar.element.compareDocumentPosition(grid.element)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    // ... and the strip (the shell's) sits above the header
    const strip = w.find('[data-testid="dashboard-tabs"]')
    expect(strip.exists()).toBe(true)
    expect(strip.element.compareDocumentPosition(header.element)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    w.unmount()
  })

  it('the header is TorPageHeader: exactly one h1 reading the board\'s name, no actions slot, no menu of its own', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { w } = await boot('/projects/demo/dashboards/p1')
    const { header } = rows(w)
    expect(header.element.tagName).toBe('HEADER')
    expect(header.findAll('h1')).toHaveLength(1)
    expect(header.find('h1').text()).toBe('Health')
    // the whole page carries ONE h1 (the strip carries none)
    expect(w.findAll('h1')).toHaveLength(1)
    // NO actions: the header renders no toolbar, no Edit, no ⋮ of its own
    expect(header.find('[role="toolbar"]').exists()).toBe(false)
    expect(header.find('[data-testid="dashboard-edit"]').exists()).toBe(false)
    expect(header.find('[data-testid="board-menu"]').exists()).toBe(false)
    expect(header.find('button').exists()).toBe(false)
    w.unmount()
  })

  it('one Edit, in the strip: the page carries exactly one dashboard-edit, and it is the strip\'s', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { w } = await boot('/projects/demo/dashboards/p1')
    const edits = w.findAll('[data-testid="dashboard-edit"]')
    expect(edits).toHaveLength(1)
    expect(edits[0]!.element.closest('[data-testid="dashboard-tabs"]')).toBeTruthy()
    w.unmount()
  })

  it('one menu: the title row carries no menu; Publish and Copy are the active tab\'s', async () => {
    world({ boards: [board('me1', 'personal', W2, 'Nightly')] })
    const { w } = await boot('/projects/demo/dashboards/me1')
    // the title-row menu is gone (its two verbs were a strict subset of the tab's menu)
    expect(w.find('[data-testid="board-menu"]').exists()).toBe(false)
    expect(w.find('[aria-label="Dashboard actions"]').exists()).toBe(false)
    // the strip's own menu trigger stays (the tabs law)
    const strip = w.find('[data-testid="dashboard-tabs"]')
    expect(strip.exists()).toBe(true)
    expect(strip.find('[data-testid="dashboard-edit"]').exists()).toBe(true)
    w.unmount()
  })

  it('the count sits in the header: "2 widgets" through the count prop, "updated …" and the scope as the meta; no meta line under the grid', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { w } = await boot('/projects/demo/dashboards/p1')
    const { header } = rows(w)
    const count = header.find('[data-testid="tor-page-header-count"]')
    expect(count.exists()).toBe(true)
    expect(items(count)).toEqual(['2 widgets', 'Shared with project', 'updated 1m ago'])
    // once: no footer line under the grid
    expect(w.find('.foot-meta').exists()).toBe(false)
    expect(w.text().match(/2 widgets/g)).toHaveLength(1)
    w.unmount()
  })

  it('the count pluralizes: "1 widget" (never "1 widgets"); a personal board reads "Only you"', async () => {
    world({ boards: [board('me1', 'personal', W2.slice(0, 1), 'One')] })
    const { w } = await boot('/projects/demo/dashboards/me1')
    expect(items(w.find('[data-testid="tor-page-header-count"]'))).toEqual(['1 widget', 'Only you', 'updated 1m ago'])
    w.unmount()
  })

  it('a board with zero widgets reads "0 widgets" in the header (the empty state under it)', async () => {
    world({ boards: [board('me1', 'personal', [], 'None')] })
    const { w } = await boot('/projects/demo/dashboards/me1')
    expect(items(w.find('[data-testid="tor-page-header-count"]'))).toEqual(['0 widgets', 'Only you', 'updated 1m ago'])
    expect(w.find('[data-testid="board-empty"]').exists()).toBe(true)
    w.unmount()
  })

  it('the title keeps its whole line at the narrow tier: the header\'s actions slot is absent, so nothing shares the title row', async () => {
    world({ boards: [board('p1', 'project', W2, 'A very long board name that a phone width would truncate beside a menu')] })
    const { w } = await boot('/projects/demo/dashboards/p1')
    const { header } = rows(w)
    const row = header.find('.tor-page-header-row')
    expect(row.exists()).toBe(true)
    // the text block is the row's only child: no actions cluster beside it
    expect(row.element.children).toHaveLength(1)
    expect(header.find('.tor-page-header-actions').exists()).toBe(false)
    w.unmount()
  })
})

describe('the Board\'s filter bar on the anatomy: its TorFilter inside its own TorFilterBar', () => {
  it('the bar\'s root is a TorFilterBar whose search landmark holds the FILTERS as one row, and whose quick row carries the grouping (improve-dashboards design 1: Group by in the quick slot)', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health')] })
    const { w } = await boot('/projects/demo/dashboards/p1')
    const { bar } = rows(w)
    expect(bar.exists()).toBe(true)
    expect(bar.classes()).toContain('tor-filter-bar')
    const search = bar.find('[role="search"]')
    expect(search.exists()).toBe(true)
    expect(search.attributes('aria-label')).toBe('Board filters')
    // the chips row (pinned, the vars, + Filter, the time range) is the search row
    expect(search.find('.fbar').exists()).toBe(true)
    expect(search.find('[data-testid="filter-adhoc-trigger"]').exists()).toBe(true)
    expect(search.find('[data-testid="filter-pinned-chip"]').exists()).toBe(true)
    // the FILTERS are one row: no status row; the bar's children are the
    // search landmark, then the quick row
    expect(bar.find('.tor-filter-bar-status').exists()).toBe(false)
    expect(bar.element.children).toHaveLength(2)
    expect(bar.element.firstElementChild).toBe(search.element)
    // improve-dashboards design 1 (superseding the one-row ruling for the
    // grouping only): TorGroupLevels lives in the QUICK row, never in the
    // search row; + Filter stays the search row's own
    const row = search.find('.fbar')
    expect(row.find('[data-testid="board-group-by"]').exists()).toBe(false)
    const quick = bar.find('.tor-filter-bar-quick')
    expect(quick.exists()).toBe(true)
    expect(quick.find('[data-testid="board-group-by"]').exists()).toBe(true)
    expect(quick.element.contains(row.element)).toBe(false)
    expect(row.find('[data-testid="filter-adhoc-trigger"]').exists()).toBe(true)
    w.unmount()
  })

  it('the one TorFilter sits inside the bar in the SOURCE (the + Filter popover teleports when open, so the DOM cannot show it): L28\'s letter on the file', async () => {
    // the law gate reads the real file once the view is in MIGRATED_VIEWS;
    // this pin reads the same two facts the spec\'s scenario names
    const { readFileSync } = await import('node:fs')
    const { join } = await import('node:path')
    const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'dashboards', 'DashboardFilterBar.vue'), 'utf8')
    const tpl = src.slice(src.indexOf('<template>'), src.lastIndexOf('</template>'))
    const bar = tpl.indexOf('<TorFilterBar')
    const filter = tpl.search(/<TorFilter\b/)
    expect(bar).toBeGreaterThan(-1)
    expect(filter).toBeGreaterThan(bar)
    expect(tpl.indexOf('</TorFilterBar>')).toBeGreaterThan(filter)
    // exactly one TorFilter in the bar (L29)
    expect(tpl.match(/<TorFilter\b/g)).toHaveLength(1)
  })

  it('edit mode: the draft-bound bar (editable) is the same TorFilterBar under the edit bar', async () => {
    world({ boards: [board('me1', 'personal', W2, 'Nightly')] })
    const { w } = await boot('/projects/demo/dashboards/me1/edit')
    const editbar = w.find('[data-testid="builder-editbar"]')
    expect(editbar.exists()).toBe(true)
    // the builder\'s own mount carries the component\'s testid
    const bar = w.find('[data-testid="dashboard-filter-bar"]')
    expect(bar.exists()).toBe(true)
    expect(bar.classes()).toContain('tor-filter-bar')
    expect(bar.find('[role="search"] .fbar').exists()).toBe(true)
    expect(bar.find('.tor-filter-bar-quick [data-testid="board-group-by"]').exists()).toBe(true)
    // the bar sits under the edit bar (the builder\'s own mount)
    expect(editbar.element.compareDocumentPosition(bar.element)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    w.unmount()
  })

  it('a collapsed board (nothing declared) still carries the bar: + Filter in the search row, the grouping in the quick row', async () => {
    world({ boards: [{ ...board('me1', 'personal', W2, 'Nightly'), doc: { version: 2, name: 'Nightly', widgets: W2 } }] })
    const { w } = await boot('/projects/demo/dashboards/me1')
    const bar = w.find('[data-testid="board-filter-bar"]')
    expect(bar.classes()).toContain('collapsed')
    expect(bar.find('[role="search"] [data-testid="filter-adhoc-trigger"]').exists()).toBe(true)
    expect(bar.find('.tor-filter-bar-quick [data-testid="board-group-by"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('one menu, in the strip, at COMPACT too (the opus UI review of record, item 2: the delta\'s scenario must hold where the strip renders no tabs)', () => {
  // jsdom computes no media queries: the compact tier is driven by a
  // routed matchMedia stub (the dashboardNarrowMode precedent)
  function compactMedia() {
    const mql = (matches: boolean) => ({ matches, addEventListener: vi.fn(), removeEventListener: vi.fn() })
    vi.stubGlobal('matchMedia', vi.fn((q: string) => (q.includes('max-width: 640px)') ? mql(true) : mql(false))))
  }
  afterEach(() => vi.unstubAllGlobals())

  async function openSheet(w: ReturnType<typeof mount>): Promise<Element | null> {
    const btn = w.find('[data-testid="dashboard-more-trigger"]')
    // jsdom does not focus a button on click: focus it the way the browser
    // does, so the layer stack's opener is the trigger
    ;(btn.element as HTMLElement).focus()
    await btn.trigger('click')
    await flushPromises()
    await flushPromises()
    return document.querySelector('[role="dialog"]')
  }

  it('a PROJECT board at compact: the More sheet carries "Make a personal copy", the strip\'s own verb, and the row runs it (the copy POST) and closes the sheet', async () => {
    compactMedia()
    const impl = world({ boards: [board('p1', 'project', W2, 'Health')] })
    apiMock.mockImplementation((p: string, o?: { method?: string }) =>
      p.endsWith('/dashboards') && o?.method === 'POST' ? Promise.resolve({ data: board('c1', 'personal', W2, 'Health (copy)') }) : impl(p, o),
    )
    const { w, router } = await boot('/projects/demo/dashboards/p1')
    // R2.3 (DSH-2): the active chip leads at this tier now — the sheet
    // stays the verbs' door (the chip strip carries no verbs)
    expect(w.find('[data-testid="dashboard-tabs"]').exists()).toBe(true)
    expect(w.find('[role="tab"]').attributes('aria-selected')).toBe('true')
    const dialog = await openSheet(w)
    expect(dialog).toBeTruthy()
    const copy = dialog?.querySelector('[data-testid="sheet-copy"]')
    expect(copy?.textContent).toContain('Make a personal copy')
    // a project board carries no Publish verb
    expect(dialog?.querySelector('[data-testid="sheet-publish"]')).toBeNull()
    // the row is the strip\'s handler: the copy\'s POST, then the sheet closes
    ;(copy as HTMLElement).click()
    await flushPromises()
    const post = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/dashboards') && (o as { method?: string })?.method === 'POST')
    expect(post?.[1]).toEqual(expect.objectContaining({ body: expect.objectContaining({ scope: 'personal' }) }))
    await waitForFact('the copy\'s board route after the sheet\'s copy row', () => expect(router.currentRoute.value.params.dashboardId).toBe('c1'))
    expect(w.find('[data-testid="dashboard-more-trigger"]').attributes('aria-expanded')).toBe('false')
    w.unmount()
  })

  it('a PERSONAL board at compact: "Publish to project" for a maintainer (the PUT, the sheet closes); a viewer without maintain gets no Publish and no Copy', async () => {
    compactMedia()
    const impl = world({ boards: [board('me1', 'personal', W2, 'Nightly')] })
    apiMock.mockImplementation((p: string, o?: { method?: string }) =>
      String(p).endsWith('/dashboards/me1') && o?.method === 'PUT' ? Promise.resolve({ data: board('me1', 'project', W2, 'Nightly') }) : impl(p, o),
    )
    const { w } = await boot('/projects/demo/dashboards/me1', { kind: 'admin', id: 'admin', name: 'admin', scopes: ['*:*'], projects: [] })
    let dialog = await openSheet(w)
    const publish = dialog?.querySelector('[data-testid="sheet-publish"]')
    expect(publish?.textContent).toContain('Publish to project')
    expect(dialog?.querySelector('[data-testid="sheet-copy"]')).toBeNull()
    ;(publish as HTMLElement).click()
    await flushPromises()
    const put = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/dashboards/me1') && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(expect.objectContaining({ body: expect.objectContaining({ scope: 'project' }) }))
    expect(w.find('[data-testid="dashboard-more-trigger"]').attributes('aria-expanded')).toBe('false')
    w.unmount()
    // a viewer: neither verb (the tab menu\'s own conditions)
    const { w: wv } = await boot('/projects/demo/dashboards/me1')
    dialog = await openSheet(wv)
    expect(dialog?.querySelector('[data-testid="sheet-publish"]')).toBeNull()
    expect(dialog?.querySelector('[data-testid="sheet-copy"]')).toBeNull()
    wv.unmount()
  })
})

describe('one menu, in the strip, for an UNPINNED board at 640 and up (the sonnet code review of record, round 1, item 1: the strip renders no tab for a board the user unpinned, so the More popover is the door; the delta\'s scenario must hold for every board)', () => {
  // jsdom computes no media queries: the strip sits at the WIDE tier, where
  // the More popover is the NPopover; at narrow it is the same popover, the
  // same door (the strip's non-compact branch)
  async function openMore(w: ReturnType<typeof mount>): Promise<Element | null> {
    const btn = w.find('[data-testid="dashboard-more-trigger"]')
    // jsdom does not focus a button on click: focus it the way the browser does
    ;(btn.element as HTMLElement).focus()
    await btn.trigger('click')
    await flushPromises()
    await flushPromises()
    return document.querySelector('[data-testid="dashboard-more"]')
  }

  it('a PROJECT board the user unpinned: no tab-menu in the strip; the More popover carries "Make a personal copy", its click is the copy POST, the route lands on the copy, the popover closes', async () => {
    const impl = world({ boards: [board('p1', 'project', W2, 'Health'), board('p2', 'project', W2, 'Nightly')] })
    apiMock.mockImplementation((p: string, o?: { method?: string }) =>
      p.endsWith('/dashboards') && o?.method === 'POST' ? Promise.resolve({ data: board('c1', 'personal', W2, 'Nightly (copy)') }) : impl(p, o),
    )
    // the user pinned Health alone; Nightly is opened by its URL (the More
    // popover's row, Manage's link-row): no tab of its own, so no menu
    const { w, router } = await boot('/projects/demo/dashboards/p2', undefined, { demo: { tabs: ['p1'] } })
    expect(w.find('[data-testid="tab-p2"]').exists()).toBe(false)
    expect(w.findAll('[data-testid^="tab-menu-"]').length).toBe(0)
    const pop = await openMore(w)
    expect(pop).toBeTruthy()
    const copy = pop?.querySelector('[data-testid="more-copy"]')
    expect(copy?.textContent).toContain('Make a personal copy')
    // a project board carries no Publish verb
    expect(pop?.querySelector('[data-testid="more-publish"]')).toBeNull()
    // the verb is the tab menu\'s own handler: the copy\'s POST, then the popover closes
    ;(copy as HTMLElement).click()
    await flushPromises()
    const post = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/dashboards') && (o as { method?: string })?.method === 'POST')
    expect(post?.[1]).toEqual(expect.objectContaining({ body: expect.objectContaining({ scope: 'personal' }) }))
    await waitForFact('the copy\'s board route after the popover\'s copy verb', () => expect(router.currentRoute.value.params.dashboardId).toBe('c1'))
    expect(w.find('[data-testid="dashboard-more-trigger"]').attributes('aria-expanded')).toBe('false')
    w.unmount()
  })

  it('a PERSONAL board the user unpinned: "Publish to project" for a maintainer (the PUT, the popover closes); a viewer without maintain gets neither verb', async () => {
    const impl = world({ boards: [board('p1', 'project', W2, 'Health'), board('me1', 'personal', W2, 'Nightly')] })
    apiMock.mockImplementation((p: string, o?: { method?: string }) =>
      String(p).endsWith('/dashboards/me1') && o?.method === 'PUT' ? Promise.resolve({ data: board('me1', 'project', W2, 'Nightly') }) : impl(p, o),
    )
    const { w } = await boot('/projects/demo/dashboards/me1', { kind: 'admin', id: 'admin', name: 'admin', scopes: ['*:*'], projects: [] }, { demo: { tabs: ['p1'] } })
    let pop = await openMore(w)
    const publish = pop?.querySelector('[data-testid="more-publish"]')
    expect(publish?.textContent).toContain('Publish to project')
    expect(pop?.querySelector('[data-testid="more-copy"]')).toBeNull()
    ;(publish as HTMLElement).click()
    await flushPromises()
    const put = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/dashboards/me1') && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(expect.objectContaining({ body: expect.objectContaining({ scope: 'project' }) }))
    expect(w.find('[data-testid="dashboard-more-trigger"]').attributes('aria-expanded')).toBe('false')
    w.unmount()
    // a viewer: neither verb (the tab menu\'s own conditions)
    const { w: wv } = await boot('/projects/demo/dashboards/me1', undefined, { demo: { tabs: ['p1'] } })
    pop = await openMore(wv)
    expect(pop?.querySelector('[data-testid="more-publish"]')).toBeNull()
    expect(pop?.querySelector('[data-testid="more-copy"]')).toBeNull()
    wv.unmount()
  })

  it('a PINNED board keeps the one door: its tab carries the menu, and the More popover repeats no verb', async () => {
    world({ boards: [board('p1', 'project', W2, 'Health'), board('p2', 'project', W2, 'Nightly')] })
    const { w } = await boot('/projects/demo/dashboards/p2', undefined, { demo: { tabs: ['p1', 'p2'] } })
    expect(w.find('[data-testid="tab-menu-p2"]').exists()).toBe(true)
    const pop = await openMore(w)
    expect(pop?.querySelector('[data-testid="more-verbs"]')).toBeNull()
    expect(pop?.querySelector('[data-testid="more-copy"]')).toBeNull()
    w.unmount()
  })
})
