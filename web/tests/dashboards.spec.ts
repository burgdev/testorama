/**
 * M5 dashboards spec: the runtime (batched widget-data load, per-widget
 * error isolation, the stacked option builders), the builder (palette
 * adds, config wiring, doc normalization at save), the list view (the
 * template-picker empty state, create-from-template, set-default), and
 * the project-home default redirect.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

// jsdom has no canvas — VChart renders as a stub div
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import("vue")
  const VChartStub = defineComponent({ props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, required: false, default: false } }, setup: () => () => h('div', { class: 'chart-stub' }) })
  const useChartTheme = () => ({ chartTheme: ref("tor-light") })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: "test-font" }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: "quarticOut" }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: "quarticOut", animationEasingUpdate: "quarticOut" }), SERIES_EMPHASIS: { emphasis: { focus: "series" }, blur: { itemStyle: { opacity: 0.55 } } } }
})

const replaceMock = vi.fn()
const pushMock = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'demo' }, query: {} }),
  useRouter: () => ({ replace: replaceMock, push: pushMock, resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  onBeforeRouteLeave: () => {},
  // the manage rows are TorListRow with `href` (the row is the link: task
  // 3.C), so the link component must exist on the mock
  RouterLink: { props: ['to'], template: '<a class="rl" :href="typeof to === \'string\' ? to : \'#\'"><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const DashboardRuntime = (await import('@/components/dashboards/DashboardRuntime.vue')).default
const DashboardBuilder = (await import('@/components/dashboards/DashboardBuilder.vue')).default
const DashboardsManage = (await import('@/views/DashboardsManage.vue')).default
const DashboardNewPopover = (await import('@/components/dashboards/DashboardNewPopover.vue')).default
const WidgetRenderer = (await import('@/components/dashboards/WidgetRenderer.vue')).default
const { verdictTrendOption, verdictPieOption, qualityStackOption, kpiDisplay } = await import('@/lib/dashboardCharts')
import type { DashboardDoc, Widget, WidgetDataResult } from '@/api/types'

const DOC: DashboardDoc = {
  version: 1,
  name: 'Last test runs',
  widgets: [
    { id: 'w1', type: 'kpi', title: 'Pass rate', gridPos: { x: 0, y: 0, w: 3, h: 2 }, query: { source: 'runs', metric: 'pass_rate' } },
    { id: 'w5', type: 'verdict-trend', title: 'Trend', gridPos: { x: 0, y: 2, w: 12, h: 4 }, query: { source: 'runs', window: { limit: 30 } } },
  ],
}

const DATA: WidgetDataResult[] = [
  { ref: 'w1', type: 'kpi', data: { kpi: 'pass_rate', value: 0.923, unit: 'ratio', testrunId: 'l1', createdAt: 1 } },
  {
    ref: 'w5',
    type: 'verdict-trend',
    data: [
      { testrunId: 'l1', createdAt: 1, counts: { passed: 80, failed: 10, broken: 2, skipped: 3, unknown: 0, total: 95, flaky: 1 } },
      { testrunId: 'l2', createdAt: 2, counts: { passed: 85, failed: 5, broken: 0, skipped: 2, unknown: 0, total: 92, flaky: 0 } },
    ],
  },
]

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  apiMock.mockImplementation(() => Promise.resolve({ data: [] }))
  // THE MOUNT (openspec fix-web-red-set task 5; the quarantine rows 82 and
  // 83): the dashboards store's load() awaits the prefs engine, which
  // parks every waiter while the auth store sits at its cold-boot
  // 'loading'; a settled key principal (no maintain reach) lets the
  // store settle, so the manage list leaves "Loading dashboards…"
  useAuthStore().$patch({ status: 'principal', profile: { kind: 'key', id: 'k1', name: 'key', scopes: [], projects: [] } as never })
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('dashboardCharts — the option builders', () => {
  it('verdict-trend builds NATIVE stacked bars per status (5 series, stack=verdicts)', () => {
    const opt = verdictTrendOption(DATA[1].data as never)
    expect(opt.series).toHaveLength(5)
    expect(opt.series.every((s: { stack?: string }) => s.stack === 'verdicts')).toBe(true)
    const failed = opt.series.find((s: { name: string }) => s.name === 'failed')!
    expect(failed.data).toEqual([10, 5])
  })

  it('verdict-pie skips zero-count statuses', () => {
    const opt = verdictPieOption({ testrunId: 'l1', createdAt: 1, counts: { passed: 80, failed: 10, broken: 0, skipped: 0, unknown: 0, total: 90, flaky: 0 } })
    expect(opt.series[0].data).toHaveLength(2) // passed + failed only
  })

  it('quality-stack paints flaky with the UNSTABLE amber, never the broken hue (after-walk: flaky tokens)', () => {
    document.documentElement.dataset.theme = 'light' // deterministic scheme
    const opt = qualityStackOption([
      { testrunId: 'l1', createdAt: 1, knownFails: 1, newFails: 2, flaky: 3 },
      { testrunId: 'l2', createdAt: 2, knownFails: 0, newFails: 1, flaky: 0 },
    ] as never)
    const flaky = opt.series.find((s: { name: string }) => s.name === 'flaky')! as {
      data: (number | { value: number; itemStyle?: { borderRadius?: number[] } })[]
      itemStyle: { color: string }
    }
    // S1b fix round (review finding 5): the topmost non-zero series
    // carries its point as an object with the 2px top radius — l1's
    // stack tops at flaky (3), l2's tops at new fails (flaky = 0)
    expect(flaky.data.map((d) => (typeof d === 'number' ? d : d.value))).toEqual([3, 0])
    expect((flaky.data[0] as { itemStyle: { borderRadius: number[] } }).itemStyle.borderRadius).toEqual([2, 2, 0, 0])
    // l2's flaky point is NOT its stack's top — a plain number, no radius
    expect(typeof flaky.data[1] === 'number').toBe(true)
    // jsdom defaults to the light scheme (pinned deterministic here):
    // THE CHART-STATUS RULING (2026-11-22) — chart marks paint the DARK
    // entries in BOTH schemes, so flaky/unstable takes the FIXED chart
    // amber #f59e0b even under light, NOT the light AA text step
    // #a04a06 (brand.css --tor-status-unstable-text) and NOT
    // statusColor('broken') (#a23b38)
    expect(flaky.itemStyle.color).toBe('#f59e0b')
    expect(flaky.itemStyle.color).not.toBe('#a04a06')
    expect(flaky.itemStyle.color).not.toBe('#a23b38')
  })

  it('kpi formatting: ratio → percent, count → integer', () => {
    expect(kpiDisplay({ kpi: 'pass_rate', value: 0.9231, unit: 'ratio', testrunId: 'l', createdAt: 1 }).text).toBe('92.3%')
    expect(kpiDisplay({ kpi: 'new_fails', value: 4.4, unit: 'count', testrunId: 'l', createdAt: 1 }).text).toBe('4')
  })
})

describe('DashboardRuntime — the batched load', () => {
  it('POSTs every widget in ONE batch (ref-aligned) and renders the grid + KPI', async () => {
    apiMock.mockImplementation((p: string, o?: { method?: string; body?: unknown }) => {
      if (p.endsWith('/dashboards/data') && o?.method === 'POST') {
        const body = o.body as { queries: { ref: string }[] }
        expect(body.queries.map((q) => q.ref)).toEqual(['w1', 'w5'])
        return Promise.resolve({ data: { results: DATA } })
      }
      return Promise.resolve({ data: [] })
    })
    const w = mount(DashboardRuntime, { props: { project: 'demo', doc: DOC }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(true)
    expect(w.find('[data-testid="widget-w1"]').text()).toContain('92.3%')
    expect(w.findAll('[data-testid="dashboard-grid"] .cell')).toHaveLength(2)
    w.unmount()
  })

  it('a per-widget error renders in its slot (the neighbors still render)', async () => {
    apiMock.mockResolvedValue({ data: { results: [
      DATA[0],
      { ref: 'w5', type: 'verdict-trend', error: { code: 'bad-window', message: 'limit must be ≤ 500' } },
    ] } })
    const w = mount(DashboardRuntime, { props: { project: 'demo', doc: DOC }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="widget-error-w5"]').text()).toContain('limit must be')
    expect(w.find('[data-testid="widget-w1"]').text()).toContain('92.3%')
    w.unmount()
  })

  it('a batch-level failure (visibility) fails CLOSED — no partial render', async () => {
    apiMock.mockRejectedValue(new Error('visibility: boundary unresolvable'))
    const w = mount(DashboardRuntime, { props: { project: 'demo', doc: DOC }, attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="dashboard-data-error"]').exists()).toBe(true)
    expect(w.find('[data-testid="dashboard-grid"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('DashboardBuilder — the grid builder', () => {
  it('the palette adds a widget with the type defaults; save emits the normalized v2 doc', async () => {
    const w = mount(DashboardBuilder, { props: { project: 'demo', doc: { version: 1, name: 'New', widgets: [] } }, attachTo: document.body })
    await flushPromises()
    // the palette is a popover list (§3.4): open it, pick a type
    await w.find('[data-testid="add-widget"]').trigger('click')
    await flushPromises()
    const kpiBtn = document.body.querySelector('[data-testid="palette-kpi"]') as HTMLButtonElement
    expect(kpiBtn).toBeTruthy()
    kpiBtn.click()
    await flushPromises()
    expect(w.findAll('.vgl-item:not(.vgl-item--placeholder)')).toHaveLength(1)
    const save = w.find('[data-testid="builder-save"]')
    await save.trigger('click')
    const emitted = w.emitted('save')
    expect(emitted).toBeTruthy()
    const doc = emitted![0][0] as DashboardDoc
    expect(doc.version).toBe(2) // edit mode saves v2 (§3.1)
    expect(doc.widgets[0].type).toBe('kpi')
    expect(doc.widgets[0].query.metric).toBe('pass_rate') // the type default
    expect(doc.widgets[0].gridPos).toEqual({ x: 0, y: 0, w: 4, h: 2 }) // first-fit + the kpi default size
    expect(doc.widgets[0].query.filters).toBeUndefined() // trimmed empties drop
    w.unmount()
  })

  it('the config panel edits the selected widget (title + kpi metric)', async () => {
    const w = mount(DashboardBuilder, { props: { project: 'demo', doc: DOC }, attachTo: document.body })
    await flushPromises()
    // §3.3: the body is click-to-select, which OPENS the config panel
    await w.find('.vgl-item').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="config-title"]').exists()).toBe(true)
    await w.find('[data-testid="config-title"]').setValue('Green rate')
    expect(w.find('[data-testid="widget-config"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('DashboardsManage — the full list (the old DashboardsView, now the manage child)', () => {
  it('EMPTY state lands on the template picker (never a blank page)', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p.endsWith('/dashboards/templates'))
        return Promise.resolve({ data: [
          { key: 'last-test-runs', name: 'Last test runs', description: 'KPIs + trend', doc: DOC },
          { key: 'trends', name: 'Trends', description: 'Trend + quality', doc: DOC },
          { key: 'quality', name: 'Quality', description: 'Quality stack', doc: DOC },
        ] })
      return Promise.resolve({ data: [] }) // no stored dashboards
    })
    const w = mount(DashboardsManage, { attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('No dashboards yet')
    expect(w.findAll('.tpl')).toHaveLength(3)
    // the List anatomy (task 3.C): ONE TorEmptyState owns the picker, the
    // count reads "0 dashboards" above it
    expect(w.findAll('[data-testid="dashboards-empty"]')).toHaveLength(1)
    expect(w.find('[data-testid="tor-page-header-count"]').text()).toBe('0 dashboards')
    w.unmount()
  })

  it('create-from-template POSTs the template doc as a personal dashboard', async () => {
    // (the list GET answers [] so the EMPTY STATE owns the picker; the
    // POST answers the created board — the store auto-pins it after)
    apiMock.mockImplementation((p: string, o?: { method?: string }) => {
      if (p.endsWith('/dashboards/templates'))
        return Promise.resolve({ data: [{ key: 'trends', name: 'Trends', description: '', doc: DOC }] })
      // the LIST GET answers an array (the empty state owns the picker);
      // the POST answers the created board
      if (p.endsWith('/dashboards') && !p.includes('templates') && !p.includes('data')) {
        if (o?.method === 'POST')
          return Promise.resolve({ data: { id: 'd1', name: 'Trends', scope: 'personal', position: 0, doc: DOC, createdAt: 1, updatedAt: 1 } })
        return Promise.resolve({ data: [] })
      }
      return Promise.resolve({ data: [] })
    })
    const w = mount(DashboardsManage, { attachTo: document.body })
    await flushPromises()
    expect(w.find('[data-testid="dashboards-empty"] [data-testid="template-trends"]').exists()).toBe(true)
    await w.find('[data-testid="template-trends"]').trigger('click')
    await flushPromises()
    const post = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/dashboards') && !String(p).includes('templates') && (o as { method?: string })?.method === 'POST')
    expect(post?.[1]).toEqual(expect.objectContaining({ body: expect.objectContaining({ scope: 'personal' }) }))
    expect(pushMock).toHaveBeenCalledWith(expect.objectContaining({ name: 'board' }))
    w.unmount()
  })

  it('set-default writes the project-plane KV row (a maintainer action)', async () => {
    // the store gates project-default writes on the maintainer mirror
    // of SharedWrite (canMaintainProject): patch a maintainer profile
    const auth = useAuthStore()
    auth.$patch({
      status: 'user',
      profile: {
        user: { id: 'u1', login: 'maint', display_name: 'Maint', is_admin: false },
        projects: [{ project: 'demo', roles: ['maintainer'], scopes: ['read:*', 'project-settings:write'], bypasses_standing_filters: false }],
      } as never,
    })
    apiMock.mockImplementation((p: string) => {
      if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: [] })
      if (p.endsWith('/dashboards') && !p.includes('templates') && !p.includes('data'))
        return Promise.resolve({ data: [{ id: 'd1', name: 'Board', scope: 'project', position: 0, doc: DOC, createdAt: 1, updatedAt: 1 }] })
      return Promise.resolve({ data: [] })
    })
    const w = mount(DashboardsManage, { attachTo: document.body })
    await flushPromises()
    // Set default lives in the row's ⋯ menu (§2.5 scope actions) — the
    // NDropdown portals its options, so drive the handler (the
    // TestRunReportView onMenu pattern)
    const view = w.vm as unknown as { onRowMenu: (key: string, d: { id: string }) => void }
    expect(typeof view.onRowMenu).toBe('function')
    view.onRowMenu('default', { id: 'd1' })
    await flushPromises()
    const put = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/settings') && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(expect.objectContaining({ body: { values: { default_dashboard: 'd1' } } }))
    w.unmount()
  })

  // ── the New-dashboard popover (§2.5): the scope chooser + the gate ──
  it('a non-maintainer sees the project option gated with the maintainer hint', async () => {
    const auth = useAuthStore()
    auth.$patch({
      status: 'user',
      profile: {
        user: { id: 'u1', login: 'dev', display_name: 'Dev', is_admin: false },
        projects: [{ project: 'demo', roles: ['viewer'], scopes: ['read:*'], bypasses_standing_filters: false }],
      } as never,
    })
    apiMock.mockImplementation((p: string) => {
      if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: [] })
      if (p.endsWith('/dashboards') && !p.includes('templates')) return Promise.resolve({ data: [] })
      return Promise.resolve({ data: [] })
    })
    const w = mount(DashboardsManage, { attachTo: document.body })
    await flushPromises()
    const view = w.vm as unknown as { canMaintain: boolean }
    expect(view.canMaintain).toBe(false)
    // open the popover: the trigger both shows it and seeds the defaults
    await w.find('[data-testid="new-dashboard"]').trigger('click')
    await flushPromises()
    expect(document.body.textContent).toContain('Project dashboards are curated by maintainers')
    w.unmount()
  })

  it('a maintainer defaults to the project scope on a project with no project boards yet, and creates with it', async () => {
    const auth = useAuthStore()
    auth.$patch({
      status: 'user',
      profile: {
        user: { id: 'u1', login: 'maint', display_name: 'Maint', is_admin: false },
        projects: [{ project: 'demo', roles: ['maintainer'], scopes: ['read:*', 'project-settings:write'], bypasses_standing_filters: true }],
      } as never,
    })
    apiMock.mockImplementation((p: string, o?: { method?: string }) => {
      if (p.endsWith('/dashboards/templates')) return Promise.resolve({ data: [] })
      if (p.endsWith('/dashboards') && o?.method === 'POST')
        return Promise.resolve({ data: { id: 'd9', name: 'Nightly health', scope: 'project', position: 0, doc: DOC, createdAt: 1, updatedAt: 1 } })
      return Promise.resolve({ data: [] })
    })
    const w = mount(DashboardsManage, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="new-dashboard"]').trigger('click')
    await flushPromises()
    // the popover is its own component now (shared with the tabs More
    // menu): drive its exposed form (the portaled fields are body nodes)
    const pop = w.findComponent(DashboardNewPopover)
    expect(pop.exists()).toBe(true)
    const popVm = pop.vm as unknown as { canMaintain: boolean; newForm: { scope: string; name: string; start: string }; create: () => Promise<void> }
    // §2.5 default: maintainer + no project boards yet → project scope
    expect((w.vm as unknown as { canMaintain: boolean }).canMaintain).toBe(true)
    expect(popVm.canMaintain).toBe(true)
    expect(popVm.newForm.scope).toBe('project')
    expect(document.body.textContent).not.toContain('curated by maintainers')
    popVm.newForm.name = 'Nightly health'
    await popVm.create()
    await flushPromises()
    const post = apiMock.mock.calls.find(([p, o]) => String(p).endsWith('/dashboards') && (o as { method?: string })?.method === 'POST')
    expect(post?.[1]).toEqual(expect.objectContaining({ body: expect.objectContaining({ scope: 'project', name: 'Nightly health' }) }))
    w.unmount()
  })
})

// ── fix-a11y-floors-and-popovers, design 2 + design 8: New dashboard's
// popover rides TorPopover (law L38) — P9's second half. Its start-from
// NSelect renders the option menu OUTSIDE the form (Naive's own
// teleport): inside TorPopover that teleport lands in the popover's
// BODY — the popover's layer container — so a pick there is neither an
// outside pointerdown nor a focus leave, and the form stays open.
// ──────────────────────────────────────────────────────────────────────
describe('New dashboard\'s popover rides TorPopover (fix-a11y-floors-and-popovers, P9: the nested select)', () => {
  // the select's virtual list calls scrollTo when its menu mounts
  // (asynchronously), which jsdom lacks
  const proto = Element.prototype as { scrollTo?: unknown }
  let hadScrollTo: unknown
  beforeEach(() => {
    hadScrollTo = proto.scrollTo
    proto.scrollTo = () => {}
  })
  afterEach(() => {
    if (hadScrollTo) proto.scrollTo = hadScrollTo
    else delete proto.scrollTo
  })
  /** click the start-from selection and let the menu render */
  async function openSelect(form: HTMLElement) {
    const sel = form.querySelector<HTMLElement>('.n-base-selection')!
    expect(sel).not.toBeNull()
    sel.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    sel.click()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
  }

  it('P9: an option chosen in the nested start-from select leaves the popover OPEN and applies; the menu sits in the popover\'s layer container', async () => {
    const auth = useAuthStore()
    auth.$patch({
      status: 'user',
      profile: {
        user: { id: 'u1', login: 'maint', display_name: 'Maint', is_admin: false },
        projects: [{ project: 'demo', roles: ['maintainer'], scopes: ['read:*', 'project-settings:write'], bypasses_standing_filters: true }],
      } as never,
    })
    apiMock.mockImplementation((p: string) => {
      if (p.endsWith('/dashboards/templates'))
        return Promise.resolve({ data: [{ key: 'nightly', name: 'Nightly', doc: { version: 1, name: 'Nightly', widgets: [] } }] })
      return Promise.resolve({ data: [] })
    })
    const w = mount(DashboardsManage, { attachTo: document.body })
    await flushPromises()
    const trig = w.find('[data-testid="new-dashboard"]')
    await trig.trigger('click')
    await flushPromises()
    const form = document.body.querySelector<HTMLElement>('[data-testid="new-dashboard-popover"]')!
    expect(form).not.toBeNull()
    const panel = form.closest<HTMLElement>('.tor-pop')!
    expect(panel.getAttribute('role')).toBe('dialog')
    expect(panel.getAttribute('aria-label')).toBe('New dashboard')
    expect(trig.attributes('aria-expanded')).toBe('true')
    // open the start-from select (Naive: a click on its selection)
    await openSelect(form)
    const opt = [...document.querySelectorAll<HTMLElement>('.n-base-select-option')].find((o) => o.textContent?.includes('Template: Nightly'))
    expect(opt, 'the select\'s menu rendered its options').toBeTruthy()
    // OUTSIDE the form element (Naive's teleport), INSIDE the popover's layer container
    expect(form.contains(opt!)).toBe(false)
    expect(panel.contains(opt!)).toBe(false)
    expect(opt!.closest('[data-tor-layer]')).toBe(panel.closest('[data-tor-layer]'))
    // the pick: a pointerdown on the menu, then the click — the popover must not read it as outside
    opt!.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    opt!.click()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 170))
    const popVm = w.findComponent(DashboardNewPopover).vm as unknown as { newForm: { start: string }; show: boolean }
    expect(popVm.newForm.start, 'the choice applied').toBe('tpl:nightly')
    expect(popVm.show, 'the popover stayed open').toBe(true)
    expect(document.body.querySelector('[data-testid="new-dashboard-popover"]'), 'the form is still in the DOM').not.toBeNull()
    expect(trig.attributes('aria-expanded')).toBe('true')
    w.unmount()
  })
})

// run-6 (widgetrenderer-stored-option-echarts-tooltip-html-injection):
// the stored raw widget.option is author-controlled (project-settings:
// write) and renders for EVERY viewer of a shared dashboard — it rides
// the same render-sanitize pass stored metric prefs use: every tooltip
// at any depth is forced to renderMode 'richText' + confine (ECharts'
// only HTML sink stays closed), and an option that fails the
// function-safety walk falls back to the safe built option instead of
// blanking the widget.
describe('stored widget option — the render-sanitize closure (run-6)', () => {
  const trend: WidgetDataResult = {
    ref: 'wx', type: 'verdict-trend',
    data: [
      { testrunId: 'l1', createdAt: 1, counts: { passed: 80, failed: 10, broken: 2, skipped: 3, unknown: 0, total: 95, flaky: 1 } },
      { testrunId: 'l2', createdAt: 2, counts: { passed: 85, failed: 5, broken: 0, skipped: 2, unknown: 0, total: 92, flaky: 0 } },
    ],
  }
  const mkWidget = (option: unknown): Widget => ({
    id: 'wx', type: 'verdict-trend', title: 'T',
    gridPos: { x: 0, y: 0, w: 6, h: 4 },
    query: { source: 'runs', window: { limit: 2 } },
    option,
  })
  const chartOption = (w: ReturnType<typeof mount>): Record<string, unknown> => {
    const stub = w.findComponent('.chart-stub') as unknown as { props: (name: string) => unknown }
    return stub.props('option') as Record<string, unknown>
  }

  it('a stored HTML tooltip formatter renders richText + confine — never the ECharts HTML sink', async () => {
    const w = mount(WidgetRenderer, {
      props: { widget: mkWidget({
        tooltip: { formatter: '<img src=x onerror=alert(1)>' },
        axisPointer: { tooltip: { formatter: '<script>alert(1)</script>' } },
      }), result: trend },
      attachTo: document.body,
    })
    await flushPromises()
    const opt = chartOption(w)
    // top-level + nested tooltips are both hardened BEFORE VChart
    const tt = opt.tooltip as Record<string, unknown>
    expect(tt.renderMode).toBe('richText')
    expect(tt.confine).toBe(true)
    // the hostile string rides as INERT TEXT (richText canvas), never markup
    expect(tt.formatter).toBe('<img src=x onerror=alert(1)>')
    const nested = (opt.axisPointer as Record<string, unknown>).tooltip as Record<string, unknown>
    expect(nested.renderMode).toBe('richText')
    expect(nested.confine).toBe(true)
    w.unmount()
  })

  it('an eval-ish stored option falls back to the SAFE built option (no crash, no blanked widget)', async () => {
    const w = mount(WidgetRenderer, {
      props: { widget: mkWidget({ tooltip: { formatter: 'v => alert(v)' } }), result: trend },
      attachTo: document.body,
    })
    await flushPromises()
    const opt = chartOption(w)
    // the built verdict-trend option stands (its own series stack), the
    // hostile override never merged
    const series = opt.series as Array<Record<string, unknown>>
    expect(series.length).toBeGreaterThan(0)
    expect((opt.tooltip as Record<string, unknown>)?.formatter).toBeUndefined()
    w.unmount()
  })

  it('prototype-polluting stored keys are rejected before the merge', async () => {
    const before = Object.getPrototypeOf({})
    // the wire shape: JSON.parse keeps "__proto__" a PLAIN KEY (an object
    // literal would trigger the JS setter instead)
    const hostile = JSON.parse('{"__proto__":{"polluted":true},"constructor":{"x":1}}')
    const w = mount(WidgetRenderer, {
      props: { widget: mkWidget(hostile), result: trend },
      attachTo: document.body,
    })
    await flushPromises()
    const opt = chartOption(w)
    expect(Object.getPrototypeOf({})).toBe(before)
    expect(({} as Record<string, unknown>).polluted).toBeUndefined()
    // and the chart still renders the safe built option
    expect(Array.isArray(opt.series)).toBe(true)
    w.unmount()
  })
})
