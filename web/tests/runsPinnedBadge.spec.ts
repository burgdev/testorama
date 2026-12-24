/**
 * The pinned badge in the runs list (openspec add-pin-to-cli-and-ui,
 * task 3.1): a pinned run's row shows the chip in the triage exceptions
 * family — the pin glyph and the word, the title sentence naming the
 * exemption and the quota law — in every row form the family serves
 * (the flat table row, the grouped list's row, the narrow tier's
 * two-line row); the card view shows no chip (the card renders neither
 * the hidden flag nor the stability tags — no exceptions family); the
 * list's live consumer patches the row's pinned state in place on the
 * run's pin and unpin events, with no refetch.
 *
 * Mutant this cell reds: M5 the chip is missing.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const apiMock = vi.fn()
vi.mock('@/api/client', async () => {
  const { apiBlob, buildUrl } = await vi.importActual<typeof import('@/api/client')>('@/api/client')
  return {
    buildUrl,
    api: (...a: unknown[]) => apiMock(...a),
    apiBlob,
    storedKey: () => '',
    storeKey: () => {},
    downloadUrl: vi.fn(),
    ApiError: class extends Error {},
  }
})
vi.spyOn(console, 'error').mockImplementation(() => {})
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { series: { itemStyle: { opacity: 0.55 } } } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))

import type { TestRunItem } from '@/api/types'
import TestRunTable from '@/components/TestRunTable.vue'
import RunListRow from '@/components/runs/RunListRow.vue'
import TestRunGroupedList from '@/components/runs/TestRunGroupedList.vue'
import TestRunCard from '@/components/TestRunCard.vue'
const { useLiveStore } = await import('@/stores/live')
const { createRouter, createMemoryHistory } = await import('vue-router')
const TestRunsView = (await import('@/views/TestRunsView.vue')).default

const T0 = 1_700_000_000_000

const run = (over: Partial<TestRunItem> = {}): TestRunItem => ({
  id: 'run_1',
  projectId: 'demo',
  lifecycle: 'finished',
  verdict: 'failed',
  createdAt: T0,
  startedAt: T0,
  endedAt: T0 + 300_000,
  counters: { passed: 8, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 9, flaky: 0, knownFails: 0, newFails: 0 },
  resultSeq: 1,
  ...over,
})

const PIN_TITLE = 'pinned: exempt from the retention sweep and quota tiers; pinned bytes still count toward quota'

let wrappers: VueWrapper[] = []
function track<T extends VueWrapper>(w: T): T {
  wrappers.push(w)
  return w
}

beforeEach(() => {
  setActivePinia(createPinia())
})
afterEach(() => {
  for (const w of wrappers) {
    try {
      w.unmount()
    } catch {
      /* already unmounted */
    }
  }
  wrappers = []
  document.body.innerHTML = ''
})

describe('the pinned chip in the triage exceptions family', () => {
  it('the flat table row: the chip with its glyph, word and title; an unpinned row stays quiet', () => {
    const w = track(mount(TestRunTable, {
      props: { project: 'demo', items: [run({ id: 'pinned1', pinned: true }), run({ id: 'plain1' })], order: 'created:desc', total: 2, loadingMore: false },
      global: { stubs: { RouterLink: true } },
    }))
    const row = w.find('[data-testrun="pinned1"]')
    // M5's teeth: the chip IS the family's own form — glyph + word, the
    // whole sentence in the title, the row's accessible name carrying it
    const chip = row.find('[data-testid="run-pinned-pinned1"]')
    expect(chip.exists()).toBe(true)
    expect(chip.text()).toBe('pinned')
    expect(chip.attributes('title')).toBe(PIN_TITLE)
    expect(chip.find('svg').exists()).toBe(true)
    // the resting state stays quiet
    expect(w.find('[data-testid="run-pinned-plain1"]').exists()).toBe(false)
  })

  it('the grouped list\'s row and the narrow tier\'s two-line row carry the same chip (the family serves every row form)', () => {
    const items = [run({ id: 'pinned1', pinned: true })]
    const leaf = {
      key: 'g1', path: ['failed'], depth: 1, value: 'failed', children: [],
      leaf: { group: { verdict: 'failed' }, testruns: 1, counters: items[0]!.counters, successRatio: 0 },
      counters: items[0]!.counters, testruns: 1,
    }
    const grouped = track(mount(TestRunGroupedList, {
      props: {
        project: 'demo',
        tree: [leaf],
        levels: ['verdict'],
        latest: false,
        expanded: new Set<string>(['g1']),
        rows: { g1: items },
        shown: { g1: 10 },
        loading: {},
        failed: new Set<string>(),
        total: 1,
      },
      global: { stubs: { RouterLink: true } },
    }))
    expect(grouped.find('[data-testid="run-pinned-pinned1"]').exists()).toBe(true)

    const narrow = track(mount(RunListRow, {
      props: { run: items[0]!, project: 'demo' },
      global: { stubs: { RouterLink: true } },
    }))
    expect(narrow.find('[data-testid="run-pinned-pinned1"]').exists()).toBe(true)
    expect(narrow.find('[data-testid="run-pinned-pinned1"]').attributes('title')).toBe(PIN_TITLE)
  })

  it('the card view carries NO chip (the card\'s law: no exceptions family)', () => {
    const w = track(mount(TestRunCard, {
      props: { testrun: run({ id: 'pinned1', pinned: true }) },
      global: { stubs: { RouterLink: true } },
    }))
    expect(w.find('[data-testid^="run-pinned-"]').exists()).toBe(false)
    expect(w.findComponent({ name: 'RunTriage' }).exists()).toBe(false)
  })
})

describe('the list follows the stream in place', () => {
  function mockListApi(items: TestRunItem[]) {
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/testruns') && u.includes('api')) return { data: items, page: { total: items.length, limit: 50, offset: 0 } }
      return { data: [] }
    })
  }

  async function mountList(items: TestRunItem[]) {
    mockListApi(items)
    const pinia = createPinia()
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/projects/:project/testruns', name: 'testruns', component: TestRunsView },
        { path: '/projects/:project/testruns/:testrunId/report', name: 'testrun-report', component: { template: '<div />' } },
      ],
    })
    await router.push('/projects/demo/testruns')
    await router.isReady()
    const w = mount(TestRunsView, { attachTo: document.body, global: { plugins: [pinia, router] } })
    track(w)
    for (let i = 0; i < 6; i++) await flushPromises()
    return { w, pinia }
  }

  const listFetches = () =>
    apiMock.mock.calls.filter(([u]) => String(u).includes('/testruns') && String(u).includes('api')).length

  it('testrun.pinned patches the row in place: the badge appears with NO refetch', async () => {
    const { w, pinia } = await mountList([run({ id: 'live1', lifecycle: 'finished' })])
    expect(w.find('[data-testid="run-pinned-live1"]').exists()).toBe(false)
    const before = listFetches()
    const live = useLiveStore(pinia)
    live._apply({ event: 'testrun.pinned', data: { project: 'demo', testrun: 'live1', pinned: true } })
    await flushPromises()
    await flushPromises()
    const chip = w.find('[data-testid="run-pinned-live1"]')
    expect(chip.exists(), 'the badge appeared in place').toBe(true)
    expect(chip.attributes('title')).toBe(PIN_TITLE)
    expect(listFetches(), 'no refetch fired — the boolean patch is the whole true-up').toBe(before)
  })

  it('testrun.unpinned patches the row in place: the badge leaves with NO refetch', async () => {
    const { w, pinia } = await mountList([run({ id: 'kept1', pinned: true })])
    expect(w.find('[data-testid="run-pinned-kept1"]').exists()).toBe(true)
    const before = listFetches()
    const live = useLiveStore(pinia)
    live._apply({ event: 'testrun.unpinned', data: { project: 'demo', testrun: 'kept1', pinned: false } })
    await flushPromises()
    await flushPromises()
    expect(w.find('[data-testid="run-pinned-kept1"]').exists(), 'the badge left in place').toBe(false)
    expect(listFetches()).toBe(before)
  })
})
