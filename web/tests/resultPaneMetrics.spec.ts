/**
 * ResultReportPane metric section (add-metric-history slice 2): the
 * testorama annotation on the per-result dataset drives value + unit +
 * sparkline cards (case-scoped series fetch, this run highlighted) and
 * the "View full series" deep link to the case metrics route.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import ResultReportPane from '@/components/ResultReportPane.vue'
import type { ResultItem } from '@/api/types'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const result: ResultItem = {
  id: 'res-1', caseId: 'case-9', stableKey: 'sk', status: 'passed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, name: 'test boots',
}

function detail() {
  return {
    id: 'res-1', name: 'test boots', status: 'passed', start: 100, stop: 105,
    duration: 5, labels: [], groupedLabels: {}, steps: [], error: {},
    history: [], retries: [], breadcrumbs: [], attachments: [],
    testorama: {
      project: 'demo',
      caseId: 'case-9',
      metrics: [{ name: 'boot_ms', unit: 'ms', type: 'number' }],
    },
  }
}

function testRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'root', component: { template: '<div />' } },
      {
        path: '/projects/:project/testcases/:caseId/metrics',
        name: 'case-metrics',
        component: { template: '<div />' },
      },
    ],
  })
}

beforeEach(() => apiMock.mockReset())
afterEach(() => vi.restoreAllMocks())

describe('ResultReportPane metrics', () => {
  it('renders sparkline cards from the testorama block with the case series', async () => {
    apiMock.mockImplementation(async (...args: unknown[]) => {
      const path = String(args[0] ?? 'NO-PATH')
      if (args[0] === undefined) return { data: [] }
      if (path.includes('test-results/')) return detail()
      if (path.includes('/attachments')) return { data: [] }
      if (path.includes('/metrics/series')) {
        return {
          data: {
            metric: { name: 'boot_ms', type: 'number', points: 3 },
            series: [{
              group: '',
              points: [
                { capturedAt: 10, value: 1100, unit: 'ms', caseId: 'case-9', testrunId: 'r1', resultId: 'other' },
                { capturedAt: 20, value: 1200, unit: 'ms', caseId: 'case-9', testrunId: 'r2', resultId: 'res-1' },
                { capturedAt: 30, value: 1300, unit: 'ms', caseId: 'case-9', testrunId: 'r3', resultId: 'other' },
              ],
            }],
            runs: null,
            total: 3,
          },
        }
      }
      throw new Error('unexpected fetch ' + path)
    })
    const pinia = createPinia()
    setActivePinia(pinia)
    const wrapper = mount(ResultReportPane, {
      props: { project: 'demo', testrunId: 'run-1', result, reportMode: 'embedded' },
      global: { plugins: [pinia, testRouter()] },
    })
    await flushPromises()
    await flushPromises()

    // case-scoped series fetch
    const seriesCall = apiMock.mock.calls.find((c) => String(c[0]).includes('/metrics/series'))!
    expect(String(seriesCall[0])).toContain('name=boot_ms')
    expect(String(seriesCall[0])).toContain('case=case-9')

    const spark = wrapper.find('[data-testid="metric-spark-boot_ms"]')
    expect(spark.exists()).toBe(true)
    expect(spark.text()).toContain('boot_ms')
    expect(spark.text()).toContain('1,300')
    expect(spark.text()).toContain('ms')
    // this run's point is the highlighted dot (capturedAt=20)
    expect(spark.findAll('circle').length).toBe(1)

    const link = wrapper.find('.metrics-open')
    expect(link.exists()).toBe(true)
    expect(link.attributes('href')).toContain('/projects/demo/testcases/case-9/metrics')
  })

  it('a slow metrics fetch for result A must not overwrite result B (seq guard, metric-s2 F2)', async () => {
    let releaseA: (() => void) = () => {}
    const gateA = new Promise<void>((resolve) => {
      releaseA = resolve
    })
    const detailFor = (caseId: string, rid: string) => ({
      ...detail(),
      id: rid,
      testorama: { project: 'demo', caseId, metrics: [{ name: 'boot_ms', unit: 'ms', type: 'number' }] },
    })
    const seriesFor = (v: number, rid: string) => ({
      data: {
        metric: { name: 'boot_ms', type: 'number', points: 1 },
        series: [{ group: '', points: [{ capturedAt: 10, value: v, unit: 'ms', caseId: 'c', testrunId: 'r', resultId: rid }] }],
        runs: null,
        total: 1,
      },
    })
    apiMock.mockImplementation(async (...args: unknown[]) => {
      const path = String(args[0] ?? 'NO-PATH')
      if (args[0] === undefined) return { data: [] }
      if (path.includes('test-results/res-1')) return detailFor('case-A', 'res-1')
      if (path.includes('test-results/res-2')) return detailFor('case-B', 'res-2')
      if (path.includes('/attachments')) return { data: [] }
      if (path.includes('/metrics/series')) {
        if (path.includes('case=case-A')) {
          await gateA // result A's series fetch stalls (slow network)
          return seriesFor(1111, 'res-1')
        }
        return seriesFor(222, 'res-2') // result B's fetch is fast
      }
      throw new Error('unexpected fetch ' + path)
    })
    const pinia = createPinia()
    setActivePinia(pinia)
    const wrapper = mount(ResultReportPane, {
      props: { project: 'demo', testrunId: 'run-1', result, reportMode: 'embedded' },
      global: { plugins: [pinia, testRouter()] },
    })
    await flushPromises()
    expect(wrapper.find('[data-testid="metric-spark-boot_ms"]').exists()).toBe(false) // A still stalled

    // switch to result B: its detail + fast series land while A's fetch stalls.
    // SAFETY: cast is types-only — @vue/test-utils' setProps signature types
    // against raw VNode props and misses script-setup component props
    // (known upstream gap); at runtime the key reaches props.result.
    const resultB = { ...result, id: 'res-2' }
    await wrapper.setProps({ result: resultB } as never)
    await flushPromises()
    const spark = wrapper.find('[data-testid="metric-spark-boot_ms"]')
    expect(spark.exists()).toBe(true)
    expect(spark.text()).toContain('222') // B's series rendered

    // A's stalled fetch finally resolves — it must NOT overwrite B
    releaseA()
    await flushPromises()
    await flushPromises()
    const sparkAfter = wrapper.find('[data-testid="metric-spark-boot_ms"]')
    expect(sparkAfter.text()).toContain('222')
    expect(sparkAfter.text()).not.toContain('1,111')
  })

  it('no testorama block → no metrics section (ordinary results stay lean)', async () => {
    apiMock.mockImplementation(async (...args: unknown[]) => {
      const path = String(args[0] ?? 'NO-PATH')
      if (args[0] === undefined) return { data: [] }
      if (path.includes('test-results/')) return { ...detail(), testorama: undefined }
      if (path.includes('/attachments')) return { data: [] }
      throw new Error('unexpected fetch ' + path)
    })
    const pinia = createPinia()
    setActivePinia(pinia)
    const wrapper = mount(ResultReportPane, {
      props: { project: 'demo', testrunId: 'run-1', result, reportMode: 'embedded' },
      global: { plugins: [pinia, testRouter()] },
    })
    await flushPromises()
    expect(wrapper.find('[data-testid="metric-spark-boot_ms"]').exists()).toBe(false)
    expect(wrapper.find('.metrics-open').exists()).toBe(false)
  })
})
