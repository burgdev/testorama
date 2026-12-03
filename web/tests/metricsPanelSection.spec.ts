/**
 * The metric history panel's heading on the section grammar (openspec
 * add-ui-page-anatomy, task 3.C; design 3, L27): the plot's `.plot-title`
 * h3 (an h3 at md/600, a title-named class: L27's finding in this reach)
 * is a TorSection: an h3 at sm/600 sentence case reading the metric's
 * name, "n points" as its count badge, the unit and the breakdown as the
 * facts line; the card frame where the plot is one unit. No hand title
 * rule stays in the file (L27 reads its style block).
 *
 * MetricPlot (echarts canvas) is stubbed; the mount is the panel's own
 * (metricsPanel.spec.ts's shape).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import MetricHistoryPanel from '@/components/MetricHistoryPanel.vue'
import type { ChartView, RegistryItem, SeriesResult } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))
vi.mock('@/composables/useTheme', () => ({
  reapplyTheme: vi.fn(),
  useTheme: () => ({ mode: { value: 'system' as const }, resolved: { value: 'light' as const }, set: vi.fn(), toggle: vi.fn() }),
}))

const registry: RegistryItem[] = [
  { name: 'boot_ms', type: 'number', units: ['ms'], quarantined: 0, unitConflict: false, cases: 1, points: 12, dense: false, scalar: true, earliestAt: 1, latestAt: 2 },
  { name: 'battery_v', type: 'number', units: ['v'], quarantined: 0, unitConflict: false, cases: 1, points: 48, dense: true, scalar: false, earliestAt: 1, latestAt: 2 },
]
function seriesResponse(name: string, groups: { group: string; points: unknown[] }[], quarantined = 0): { data: SeriesResult } {
  return {
    data: {
      metric: { ...registry[0], name, quarantined, points: groups.reduce((n, g) => n + g.points.length, 0) },
      series: groups.map((g) => ({ group: g.group, points: g.points as never })),
      runs: null,
      total: groups.reduce((n, g) => n + g.points.length, 0),
    },
  }
}
const chartView: { data: ChartView } = {
  data: {
    name: 'boot_ms', type: 'number', scalar: true,
    effective: { query: {}, option: { tooltip: { trigger: 'axis' }, xAxis: { type: 'time' }, yAxis: { type: 'value', name: 'boot_ms' }, series: [{ type: 'line', name: 'boot_ms', symbol: 'none' }] } },
    default: { query: {}, option: {} },
  },
}
function point(t: number, v: number, dims?: Record<string, string>) {
  return { capturedAt: t, value: v, unit: 'ms', caseId: 'case-1', testrunId: 'run-1', resultId: 'res-1', ...(dims ? { dims } : {}) }
}

async function mountPanel(query: Record<string, string> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', name: 'root', component: { template: '<div />' } }] })
  await router.push(`/?${new URLSearchParams(query).toString()}`)
  const wrapper = mount(MetricHistoryPanel, {
    props: { project: 'demo' },
    global: { plugins: [pinia, router], stubs: { MetricPlot: { template: '<div class="plot-stub" />' } } },
  })
  await flushPromises()
  return wrapper
}

// block bodies: an arrow returning the mock would be run by vitest as a
// cleanup hook (a hook that returns a function registers it)
beforeEach(() => {
  apiMock.mockReset()
})
afterEach(() => {
  vi.restoreAllMocks()
})

describe('the plot\'s heading is a TorSection (the section grammar)', () => {
  it('a card TorSection: the h3 reads the metric\'s name at the section rule, "2 points" is the count badge, the unit is the facts line', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/metrics')) return { data: registry }
      if (path.includes('/metrics/series')) return seriesResponse('boot_ms', [{ group: '', points: [point(1, 1100), point(2, 1200)] }])
      if (path.includes('/chart')) return chartView
      if (path.includes('/results')) return { data: [] }
      throw new Error('unexpected fetch ' + path)
    })
    const w = await mountPanel()
    const section = w.find('[data-testid="metric-history-plot"]')
    expect(section.exists()).toBe(true)
    expect(section.element.tagName).toBe('SECTION')
    expect(section.classes()).toContain('tor-section')
    expect(section.classes()).toContain('tor-section-card')
    const h3 = section.find('h3.tor-section-title')
    expect(h3.exists()).toBe(true)
    expect(h3.find('.tor-section-label').text()).toBe('boot_ms')
    expect(h3.find('[data-testid="tor-section-count"]').text()).toBe('2 points')
    expect(section.find('.tor-meta').text()).toContain('unit: ms')
    expect(section.find('[data-testid="tor-meta"]').exists()).toBe(true)
    // the hand heading is gone
    expect(w.find('.plot-title').exists()).toBe(false)
    expect(w.find('.plot-head').exists()).toBe(false)
    expect(w.findAll('h3')).toHaveLength(1)
    // the chart sits inside the section, under the facts
    expect(section.find('.plot-stub').exists()).toBe(true)
    w.unmount()
  })

  it('"1 point" pluralizes; the breakdown and the quarantined count ride the facts line', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/metrics')) return { data: registry }
      if (path.includes('/metrics/series')) return seriesResponse('boot_ms', [{ group: 'im910', points: [point(1, 1100, { env: 'im910' })] }], 3)
      if (path.includes('/chart')) return chartView
      if (path.includes('/results')) return { data: [] }
      throw new Error('unexpected fetch ' + path)
    })
    const w = await mountPanel({ group_by: 'env.' })
    const section = w.find('[data-testid="metric-history-plot"]')
    expect(section.find('[data-testid="tor-section-count"]').text()).toBe('1 point')
    const facts = section.find('[data-testid="tor-meta"]').text()
    expect(facts).toContain('unit: ms')
    expect(facts).toContain('quarantined (unit drift)')
    expect(section.find('.plot-sub').exists()).toBe(false)
    w.unmount()
  })

  // fix round 2, N1: the lane's L27 conversion carried the unit, the
  // breakdown and the quarantine into the facts line but dropped the
  // notice the hand sub-line wore when the server rejects the stored
  // preference (ChartView.invalid: the default is in effect, and the
  // reader is told why)
  it('a stored preference the server rejected (invalid: true) renders "stored chart preference invalid: default applied" on the facts line', async () => {
    const invalidChart: { data: ChartView } = {
      data: {
        ...chartView.data,
        invalid: true,
        stored: { query: {}, option: { series: [{ name: 'function evil()' }] } },
        effective: { ...chartView.data.effective },
      },
    }
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/metrics')) return { data: registry }
      if (path.includes('/metrics/series')) return seriesResponse('boot_ms', [{ group: '', points: [point(1, 1100), point(2, 1200)] }])
      if (path.includes('/chart')) return invalidChart
      if (path.includes('/results')) return { data: [] }
      throw new Error('unexpected fetch ' + path)
    })
    const w = await mountPanel()
    const section = w.find('[data-testid="metric-history-plot"]')
    const facts = section.find('.plot-facts')
    expect(facts.exists()).toBe(true)
    expect(facts.text()).toContain('stored chart preference invalid: default applied')
    // the default renders, and the notice rides the facts line alone
    expect(section.find('.plot-stub').exists()).toBe(true)
    expect(section.find('.pref-note').exists()).toBe(false)
    w.unmount()
  })

  // fix round 2, N5: TorSection's count badge hides zero, so the facts
  // line says what the badge would have (the hand sub-line's "0 points")
  it('at zero points the count badge hides and the facts line says "0 points"', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (path.endsWith('/metrics')) return { data: registry }
      if (path.includes('/metrics/series')) return seriesResponse('boot_ms', [])
      if (path.includes('/chart')) return chartView
      if (path.includes('/results')) return { data: [] }
      throw new Error('unexpected fetch ' + path)
    })
    const w = await mountPanel()
    const section = w.find('[data-testid="metric-history-plot"]')
    expect(section.find('[data-testid="tor-section-count"]').exists()).toBe(false)
    expect(section.find('.plot-facts').text()).toContain('0 points')
    expect(section.find('.plot-stub').exists()).toBe(true)
    w.unmount()
  })

  it('L27 on the file: no hand title rule stays in the style block (the `.plot-title` rule is retired)', async () => {
    const { readFileSync } = await import('node:fs')
    const { join } = await import('node:path')
    const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'MetricHistoryPanel.vue'), 'utf8')
    const style = src.slice(src.indexOf('<style'), src.indexOf('</style>'))
    expect(style).not.toMatch(/\.plot-title/)
    expect(style).not.toMatch(/\.plot-head/)
    expect(src).toMatch(/import TorSection from '@\/components\/ui\/TorSection\.vue'/)
  })
})
