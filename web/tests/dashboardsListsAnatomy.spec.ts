/**
 * The dashboards section's two Lists on the page anatomy (openspec
 * add-ui-page-anatomy, task 3.C; DESIGN.md "Page anatomy", List): the
 * manage list (`DashboardsManage.vue`) and the zero-board landing
 * (`DashboardsLanding.vue`, route `dashboards`: a page when the project
 * has no board, design 9).
 *
 * Manage: TorPageHeader (the page name, the count "n dashboards"
 * through `count`, the one-line description, the New dashboard door in
 * `actions`), the two groups' rows are TorListRow (the row is the link
 * to the board), and the empty state is ONE TorEmptyState with the
 * template picker as its body (L35: the hand empty section's hint
 * paragraph is gone).
 *
 * Landing: TorPageHeader (the title "Dashboards", the count "0
 * dashboards"), the picker as the body under ONE TorEmptyState ("No
 * dashboards yet", the hint as its `hint`, the "or" line with the New
 * dashboard door after it); the hand `h1.empty-title` rule (the
 * eleventh copy of the page-title rule, L27) is retired; with a board
 * the landing still replace()s onto it.
 *
 * The mount is the shell's shape: a bare <router-view> harness over the
 * real routes with a settled PRINCIPAL auth (the dashboards store's
 * load() awaits the prefs engine, which parks every waiter while the
 * auth store sits at its cold-boot 'loading': quarantine rows 72 to 83).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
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
import { waitForFact } from './helpers/stableFact'
import type { Dashboard, DashboardTemplate, Widget } from '@/api/types'

const W: Widget[] = [{ id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 3, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } }]
const DOC = { version: 1, name: 'Last test runs', widgets: W }
function board(id: string, scope: 'project' | 'personal', position: number, name = id, widgets: Widget[] = W): Dashboard {
  return { id, name, scope, position, doc: { version: 1, name, widgets }, createdAt: 1, updatedAt: Date.now() - 60_000 }
}
const TEMPLATES: DashboardTemplate[] = [
  { key: 'last-test-runs', name: 'Last test runs', description: 'KPIs + trend', doc: DOC },
  { key: 'trends', name: 'Trends', description: 'Trend + quality', doc: DOC },
  { key: 'quality', name: 'Quality', description: 'Quality stack', doc: DOC },
] as DashboardTemplate[]

function world(opts: { boards?: Dashboard[]; projectDefault?: string; templates?: DashboardTemplate[] } = {}) {
  apiMock.mockImplementation((p: string, o?: { method?: string }) => {
    if (p === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: opts.templates ?? TEMPLATES })
    if (p.endsWith('/settings'))
      return Promise.resolve({ data: opts.projectDefault ? [{ key: 'default_dashboard', value: opts.projectDefault }] : [] })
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
  const harness = defineComponent({ template: '<router-view />' })
  const w = mount(harness, { global: { plugins: [pinia, router] }, attachTo: document.body })
  await flushPromises()
  await nextTick()
  await nextTick()
  await flushPromises()
  await new Promise((resolve) => setTimeout(resolve, 40))
  await flushPromises()
  return { router, w }
}

const items = (count: Element | null): string[] => (count ? [...count.querySelectorAll('.tor-meta-item')].map((i) => i.textContent?.trim() ?? '') : [])

describe('DashboardsManage on the List anatomy', () => {
  it('TorPageHeader: one h1 "Dashboards", the count "2 dashboards" through `count`, the description on one line, no hand header', async () => {
    world({ boards: [board('p1', 'project', 0, 'Health'), board('me1', 'personal', 0, 'Nightly')] })
    const { w } = await boot('/projects/demo/dashboards/manage')
    const header = w.find('header.tor-page-header')
    expect(header.exists()).toBe(true)
    expect(w.findAll('h1')).toHaveLength(1)
    expect(header.find('h1').text()).toBe('Dashboards')
    expect(items(header.find('[data-testid="tor-page-header-count"]').element)).toEqual(['2 dashboards'])
    expect(header.find('.tor-page-header-desc').text()).toContain('Project boards are shared')
    expect(w.find('header.head').exists()).toBe(false)
    expect(w.find('h1.title').exists()).toBe(false)
    // the New dashboard door is the header's ONE primary: a tor-btn primary
    // with the plus glyph, never a browser-default button (the opus UI
    // review of record, item 5)
    const door = header.find('[data-testid="new-dashboard"]')
    expect(door.exists()).toBe(true)
    expect(door.classes()).toContain('tor-btn')
    expect(door.classes()).toContain('primary')
    expect(door.findComponent({ name: 'TorIcon' }).exists() || door.find('svg').exists()).toBe(true)
    expect(door.text()).toBe('New dashboard')
    w.unmount()
  })

  it('the rows are TorListRow and the row is the link: the name in title, the facts in meta, the menu in actions; no hand <li class="row">', async () => {
    world({ boards: [board('p1', 'project', 0, 'Health'), board('me1', 'personal', 0, 'Nightly', W.slice(0, 1))] })
    const { w } = await boot('/projects/demo/dashboards/manage')
    const lists = w.findAll('ul.list')
    expect(lists).toHaveLength(2)
    const rows = w.findAll('ul.list > li')
    expect(rows).toHaveLength(2)
    for (const r of rows) {
      expect(r.classes()).toContain('tor-list-row')
      expect(r.find('a.tor-list-row-link').exists()).toBe(true)
    }
    expect(w.find('ul.list > li:not(.tor-list-row)').exists()).toBe(false)
    expect(w.find('.row-open').exists()).toBe(false)
    const first = w.find('[data-testid="dashboard-row-p1"]')
    expect(first.find('.tor-list-row-title .row-name').text()).toBe('Health')
    expect(first.find('.tor-list-row-meta').text()).toContain('1 widget')
    expect(first.find('.tor-list-row-meta').text()).toContain('updated 1m ago')
    expect(first.find('.tor-list-row-actions [data-testid="row-menu-p1"]').exists()).toBe(true)
    expect(first.find('a.tor-list-row-link').attributes('href')).toBe('/spaces/general/projects/demo/dashboards/p1')
    // pluralized facts
    expect(w.find('[data-testid="dashboard-row-me1"] .tor-list-row-meta').text()).toContain('1 widget')
    w.unmount()
  })

  it('the default board wears its chip in the actions, beside the menu', async () => {
    world({ boards: [board('p1', 'project', 0, 'Health')], projectDefault: 'p1' })
    const { w } = await boot('/projects/demo/dashboards/manage')
    const row = w.find('[data-testid="dashboard-row-p1"]')
    expect(row.find('.tor-list-row-actions .default-chip').text()).toBe('default')
    expect(row.find('[data-testid="row-menu-p1"]').exists()).toBe(true)
    w.unmount()
  })

  it('empty: ONE TorEmptyState ("No dashboards yet", the hint) with the template picker as its body; the count reads "0 dashboards"; no hand empty section', async () => {
    world({ boards: [] })
    const { w } = await boot('/projects/demo/dashboards/manage')
    expect(items(w.find('[data-testid="tor-page-header-count"]').element)).toEqual(['0 dashboards'])
    const states = w.findAll('[data-testid="dashboards-empty"]')
    expect(states).toHaveLength(1)
    expect(states[0]!.classes()).toContain('state')
    expect(states[0]!.find('.state-title').text()).toBe('No dashboards yet')
    expect(states[0]!.find('.state-hint').text()).toContain('your personal copy')
    expect(states[0]!.find('[data-testid="dashboard-template-picker"]').exists()).toBe(true)
    expect(states[0]!.findAll('.tpl')).toHaveLength(3)
    // the state is `block`: the picker spans the frame (the opus UI review of record, item 4)
    expect(states[0]!.find('.state-body').classes()).toContain('block')
    expect(states[0]!.find('.state-action').classes()).toContain('block')
    // the hand section is gone: no h2 reading the empty title, no hint paragraph of its own
    expect(w.find('h2.empty-title, h1.empty-title').exists()).toBe(false)
    expect(w.find('.empty-hint').exists()).toBe(false)
    expect(w.findAll('h2').filter((h) => h.text() === 'No dashboards yet')).toHaveLength(0)
    w.unmount()
  })

  it('loading: the skeleton, never a prose line', async () => {
    world({ boards: [board('p1', 'project', 0, 'Health')] })
    // hold the list read: the view shows its loading rung
    const impl = apiMock.getMockImplementation()!
    apiMock.mockImplementation((p: string, o?: { method?: string }) => (p.endsWith('/dashboards') && o?.method !== 'DELETE' ? new Promise(() => {}) : impl(p, o)))
    const { w } = await boot('/projects/demo/dashboards/manage')
    expect(w.find('.skel, [data-testid="tor-skeleton"]').exists()).toBe(true)
    expect(w.text()).not.toContain('Loading dashboards')
    w.unmount()
  })
})

describe('DashboardsLanding (the zero-board landing) on the List anatomy', () => {
  it('with NO boards the landing stays: TorPageHeader "Dashboards" with the count "0 dashboards", ONE TorEmptyState over the picker, no hand title', async () => {
    world({ boards: [] })
    const { router, w } = await boot('/projects/demo/dashboards')
    expect(router.currentRoute.value.name).toBe('dashboards')
    const header = w.find('header.tor-page-header')
    expect(header.exists()).toBe(true)
    expect(w.findAll('h1')).toHaveLength(1)
    expect(header.find('h1').text()).toBe('Dashboards')
    expect(items(header.find('[data-testid="tor-page-header-count"]').element)).toEqual(['0 dashboards'])
    // the hand page-title rule's element is gone (L27's eleventh copy)
    expect(w.find('h1.empty-title').exists()).toBe(false)
    expect(w.find('.empty-title').exists()).toBe(false)
    // ONE empty state over the picker, the "or" line with the New dashboard door after it
    const states = w.findAll('[data-testid="dashboards-landing-empty"]')
    expect(states).toHaveLength(1)
    expect(states[0]!.classes()).toContain('state')
    expect(states[0]!.find('.state-title').text()).toBe('No dashboards yet')
    expect(states[0]!.find('.state-hint').text()).toContain('your personal copy')
    const picker = states[0]!.find('[data-testid="dashboard-template-picker"]')
    expect(picker.exists()).toBe(true)
    expect(picker.findAll('.tpl')).toHaveLength(3)
    const alt = states[0]!.find('.empty-alt')
    expect(alt.exists()).toBe(true)
    expect(alt.text()).toContain('or')
    // the state is `block`: the picker lays out over the frame, three across at the wide tier (item 4)
    expect(states[0]!.find('.state-body').classes()).toContain('block')
    expect(states[0]!.find('.state-action').classes()).toContain('block')
    // the door under the picker is the PLAIN verb (the picker is the landing's primary path), a tor-btn (item 5)
    const door = alt.find('[data-testid="new-dashboard"]')
    expect(door.exists()).toBe(true)
    expect(door.classes()).toContain('tor-btn')
    expect(door.classes()).toContain('ghost')
    expect(door.classes()).not.toContain('primary')
    expect(door.text()).toBe('New dashboard')
    expect(w.findAll('h2')).toHaveLength(0)
    // the landing's own style block declares no `.state` rule: a parent's
    // scoped rule reaches its child's ROOT, and the hand loading line's
    // `.state { padding }` overrode TorEmptyState's, so the picker's cards
    // sat on the frame's border (the opus UI review of record, item 4's
    // 390 half; the lines are `.notice` now)
    const { readFileSync } = await import('node:fs')
    const { join } = await import('node:path')
    const src = readFileSync(join(import.meta.dirname, '../src/views/DashboardsLanding.vue'), 'utf8')
    const css = (/<style scoped>([\s\S]*?)<\/style>/.exec(src)?.[1] ?? '').replace(/\/\*[\s\S]*?\*\//g, '')
    expect(css).not.toMatch(/(^|[\s,}])\.state\b/)
    expect(src).not.toMatch(/class="state/)
    // the header precedes the state (the List's order)
    expect(header.element.compareDocumentPosition(states[0]!.element)).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    w.unmount()
  })

  it('with a board the landing still replace()s onto it: no header of its own renders', async () => {
    world({ boards: [board('p1', 'project', 0, 'Health')], projectDefault: 'p1' })
    const { router, w } = await boot('/projects/demo/dashboards')
    expect(router.currentRoute.value.name).toBe('board')
    expect(w.find('[data-testid="dashboards-landing"]').exists()).toBe(false)
    expect(w.find('[data-testid="dashboards-landing-header"]').exists()).toBe(false)
    w.unmount()
  })

  it('from the landing, a template click creates a personal copy and opens it (the create flow works through the state)', async () => {
    world({ boards: [] })
    const impl = apiMock.getMockImplementation()!
    apiMock.mockImplementation((p: string, o?: { method?: string }) => {
      if (p.endsWith('/dashboards') && o?.method === 'POST')
        return Promise.resolve({ data: board('d1', 'personal', 0, 'Last test runs') })
      return impl(p, o)
    })
    const { router, w } = await boot('/projects/demo/dashboards')
    await w.find('[data-testid="template-trends"]').trigger('click')
    await flushPromises()
    const post = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/dashboards') && (o as { method?: string })?.method === 'POST')
    expect(post?.[1]).toEqual(expect.objectContaining({ body: expect.objectContaining({ scope: 'personal' }) }))
    await waitForFact('the created board\'s route after the template click', () => expect(router.currentRoute.value.name).toBe('board'))
    w.unmount()
  })
})
